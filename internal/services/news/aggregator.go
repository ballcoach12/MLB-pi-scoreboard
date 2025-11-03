package news

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/api/rss"
	"mlb-led-scoreboard/internal/models"
)

// Aggregator coordinates multiple news sources and provides unified news feed
type Aggregator struct {
	rssClient       *rss.Client
	config          AggregatorConfig
	logger          Logger
	cache           *NewsCache
	subscribers     []chan []models.NewsItem
	subscriberMutex sync.RWMutex
	isRunning       bool
	runMutex        sync.RWMutex
	stopChan        chan struct{}
	updateTicker    *time.Ticker
}

// AggregatorConfig holds configuration for the news aggregator
type AggregatorConfig struct {
	UpdateInterval      time.Duration `json:"update_interval"`      // How often to fetch news
	MaxItems            int           `json:"max_items"`            // Maximum items to keep
	MaxAge              time.Duration `json:"max_age"`              // Maximum age of news items
	DedupeSimilar       bool          `json:"dedupe_similar"`       // Remove similar headlines
	PrioritizeTeams     []string      `json:"prioritize_teams"`     // Teams to prioritize
	IncludeGeneral      bool          `json:"include_general"`      // Include general MLB news
	IncludeTradeNews    bool          `json:"include_trade_news"`   // Include trade rumors
	IncludeInjuries     bool          `json:"include_injuries"`     // Include injury reports
	SimilarityThreshold float64       `json:"similarity_threshold"` // Threshold for deduplication (0-1)
	DefaultFeeds        []FeedConfig  `json:"default_feeds"`        // Default RSS feeds
	TeamFeeds           []FeedConfig  `json:"team_feeds"`           // Team-specific feeds
}

// FeedConfig represents configuration for a news feed
type FeedConfig struct {
	Name       string        `json:"name"`        // Human-readable name
	URL        string        `json:"url"`         // RSS feed URL
	Priority   int           `json:"priority"`    // Feed priority (1-10)
	Categories []string      `json:"categories"`  // News categories
	UpdateFreq time.Duration `json:"update_freq"` // Update frequency
	Enabled    bool          `json:"enabled"`     // Whether feed is active
	TeamFilter string        `json:"team_filter"` // Optional team filter
}

// NewsCache manages cached news items with expiration
type NewsCache struct {
	items     []models.NewsItem
	mutex     sync.RWMutex
	maxItems  int
	maxAge    time.Duration
	lastClean time.Time
}

// NewNewsCache creates a new news cache
func NewNewsCache(maxItems int, maxAge time.Duration) *NewsCache {
	return &NewsCache{
		items:     make([]models.NewsItem, 0),
		maxItems:  maxItems,
		maxAge:    maxAge,
		lastClean: time.Now(),
	}
}

// GetAll returns all cached news items
func (nc *NewsCache) GetAll() []models.NewsItem {
	nc.mutex.RLock()
	defer nc.mutex.RUnlock()

	// Clean expired items if needed
	if time.Since(nc.lastClean) > time.Hour {
		go nc.cleanExpired()
	}

	// Return copy of items
	items := make([]models.NewsItem, len(nc.items))
	copy(items, nc.items)
	return items
}

// Update replaces cached items with new items
func (nc *NewsCache) Update(newItems []models.NewsItem) {
	nc.mutex.Lock()
	defer nc.mutex.Unlock()

	nc.items = newItems
	nc.cleanExpiredLocked()
}

// Count returns the number of cached items
func (nc *NewsCache) Count() int {
	nc.mutex.RLock()
	defer nc.mutex.RUnlock()
	return len(nc.items)
}

// cleanExpired removes expired items from cache
func (nc *NewsCache) cleanExpired() {
	nc.mutex.Lock()
	defer nc.mutex.Unlock()
	nc.cleanExpiredLocked()
}

// cleanExpiredLocked removes expired items (must be called with lock held)
func (nc *NewsCache) cleanExpiredLocked() {
	cutoff := time.Now().Add(-nc.maxAge)
	var validItems []models.NewsItem

	for _, item := range nc.items {
		if item.PublishedAt.After(cutoff) {
			validItems = append(validItems, item)
		}
	}

	nc.items = validItems
	nc.lastClean = time.Now()

	// Also enforce max items limit
	if len(nc.items) > nc.maxItems {
		nc.items = nc.items[:nc.maxItems]
	}
}

// Logger interface for news aggregator
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// DefaultAggregatorConfig returns default configuration for news aggregator
func DefaultAggregatorConfig() AggregatorConfig {
	return AggregatorConfig{
		UpdateInterval:      30 * time.Minute,
		MaxItems:            100,
		MaxAge:              24 * time.Hour,
		DedupeSimilar:       true,
		PrioritizeTeams:     []string{},
		IncludeGeneral:      true,
		IncludeTradeNews:    true,
		IncludeInjuries:     true,
		SimilarityThreshold: 0.8,
		DefaultFeeds: []FeedConfig{
			{
				Name:       "MLB Official",
				URL:        "https://www.mlb.com/feeds/news/rss.xml",
				Priority:   10,
				Categories: []string{"general", "news"},
				UpdateFreq: 15 * time.Minute,
				Enabled:    true,
			},
			{
				Name:       "ESPN MLB",
				URL:        "https://www.espn.com/espn/rss/mlb/news",
				Priority:   8,
				Categories: []string{"news", "analysis"},
				UpdateFreq: 30 * time.Minute,
				Enabled:    true,
			},
		},
		TeamFeeds: []FeedConfig{},
	}
}

// NewAggregator creates a new news aggregator
func NewAggregator(rssClient *rss.Client, config AggregatorConfig, logger Logger) *Aggregator {
	return &Aggregator{
		rssClient:   rssClient,
		config:      config,
		logger:      logger,
		cache:       NewNewsCache(config.MaxItems, config.MaxAge),
		subscribers: make([]chan []models.NewsItem, 0),
		stopChan:    make(chan struct{}),
	}
}

// Start begins the news aggregation process
func (na *Aggregator) Start(ctx context.Context) error {
	na.runMutex.Lock()
	defer na.runMutex.Unlock()

	if na.isRunning {
		return fmt.Errorf("news aggregator already running")
	}

	na.logger.Info("Starting news aggregator with %d default feeds, update interval: %v",
		len(na.config.DefaultFeeds), na.config.UpdateInterval)

	na.isRunning = true
	na.updateTicker = time.NewTicker(na.config.UpdateInterval)

	// Start aggregation goroutine
	go na.aggregationLoop(ctx)

	// Perform initial fetch
	go func() {
		if err := na.fetchAllNews(ctx); err != nil {
			na.logger.Error("Initial news fetch failed: %v", err)
		}
	}()

	return nil
}

// Stop halts the news aggregation process
func (na *Aggregator) Stop() error {
	na.runMutex.Lock()
	defer na.runMutex.Unlock()

	if !na.isRunning {
		return nil
	}

	na.logger.Info("Stopping news aggregator")
	na.isRunning = false

	if na.updateTicker != nil {
		na.updateTicker.Stop()
	}

	close(na.stopChan)
	return nil
}

// Subscribe adds a subscriber to receive news updates
func (na *Aggregator) Subscribe() <-chan []models.NewsItem {
	na.subscriberMutex.Lock()
	defer na.subscriberMutex.Unlock()

	ch := make(chan []models.NewsItem, 5) // Buffer for updates
	na.subscribers = append(na.subscribers, ch)

	na.logger.Debug("Added news subscriber (total: %d)", len(na.subscribers))

	// Send current cached items to new subscriber
	go func() {
		items := na.cache.GetAll()
		if len(items) > 0 {
			select {
			case ch <- items:
			default:
				na.logger.Warn("Failed to send initial news to new subscriber")
			}
		}
	}()

	return ch
}

// Unsubscribe removes a subscriber
func (na *Aggregator) Unsubscribe(ch <-chan []models.NewsItem) {
	na.subscriberMutex.Lock()
	defer na.subscriberMutex.Unlock()

	for i, subscriber := range na.subscribers {
		if subscriber == ch {
			// Remove from slice
			na.subscribers = append(na.subscribers[:i], na.subscribers[i+1:]...)
			close(subscriber)
			na.logger.Debug("Removed news subscriber (total: %d)", len(na.subscribers))
			break
		}
	}
}

// GetLatestNews returns the most recent news items
func (na *Aggregator) GetLatestNews(limit int) []models.NewsItem {
	items := na.cache.GetAll()

	if len(items) <= limit {
		return items
	}

	return items[:limit]
}

// GetTeamNews returns news items for specific teams
func (na *Aggregator) GetTeamNews(teamNames []string, limit int) []models.NewsItem {
	allItems := na.cache.GetAll()
	var teamItems []models.NewsItem

	for _, item := range allItems {
		for _, team := range teamNames {
			if item.Team == team || na.containsTeam(item.Title, team) {
				teamItems = append(teamItems, item)
				break
			}
		}
	}

	if len(teamItems) <= limit {
		return teamItems
	}

	return teamItems[:limit]
}

// GetNewsByCategory returns news items for specific categories
func (na *Aggregator) GetNewsByCategory(categories []string, limit int) []models.NewsItem {
	allItems := na.cache.GetAll()
	var categoryItems []models.NewsItem

	for _, item := range allItems {
		for _, category := range categories {
			if item.Category == category {
				categoryItems = append(categoryItems, item)
				break
			}
		}
	}

	if len(categoryItems) <= limit {
		return categoryItems
	}

	return categoryItems[:limit]
}

// aggregationLoop is the main loop that fetches and processes news
func (na *Aggregator) aggregationLoop(ctx context.Context) {
	defer na.logger.Info("News aggregation loop stopped")

	for {
		select {
		case <-ctx.Done():
			return
		case <-na.stopChan:
			return
		case <-na.updateTicker.C:
			if err := na.fetchAllNews(ctx); err != nil {
				na.logger.Error("Failed to fetch news: %v", err)
			}
		}
	}
}

// fetchAllNews retrieves news from all configured sources
func (na *Aggregator) fetchAllNews(ctx context.Context) error {
	na.logger.Debug("Fetching news from all sources")

	var allItems []models.NewsItem
	var feedURLs []string

	// Collect URLs from default feeds
	for _, feed := range na.config.DefaultFeeds {
		if feed.Enabled {
			feedURLs = append(feedURLs, feed.URL)
		}
	}

	// Collect URLs from team feeds
	for _, feed := range na.config.TeamFeeds {
		if feed.Enabled {
			feedURLs = append(feedURLs, feed.URL)
		}
	}

	if len(feedURLs) == 0 {
		na.logger.Warn("No enabled news feeds configured")
		return nil
	}

	// Fetch news from RSS feeds
	items, err := na.rssClient.FetchNews(ctx, feedURLs)
	if err != nil {
		return fmt.Errorf("failed to fetch RSS news: %v", err)
	}

	allItems = append(allItems, items...)

	// Process and filter items
	processedItems := na.processNewsItems(allItems)

	// Update cache
	na.cache.Update(processedItems)

	// Notify subscribers
	na.notifySubscribers(processedItems)

	na.logger.Info("Fetched and processed %d news items from %d feeds",
		len(processedItems), len(feedURLs))

	return nil
}

// processNewsItems filters, deduplicates, and sorts news items
func (na *Aggregator) processNewsItems(items []models.NewsItem) []models.NewsItem {
	// Filter by age
	cutoff := time.Now().Add(-na.config.MaxAge)
	var recentItems []models.NewsItem

	for _, item := range items {
		if item.PublishedAt.After(cutoff) {
			recentItems = append(recentItems, item)
		}
	}

	// Deduplicate if enabled
	if na.config.DedupeSimilar {
		recentItems = na.deduplicateItems(recentItems)
	}

	// Sort by priority and publication date
	na.sortItems(recentItems)

	// Limit to max items
	if len(recentItems) > na.config.MaxItems {
		recentItems = recentItems[:na.config.MaxItems]
	}

	return recentItems
}

// deduplicateItems removes similar news items
func (na *Aggregator) deduplicateItems(items []models.NewsItem) []models.NewsItem {
	var deduplicated []models.NewsItem

	for i, item1 := range items {
		isDuplicate := false

		for j := 0; j < i; j++ {
			item2 := items[j]
			similarity := na.calculateSimilarity(item1.Title, item2.Title)

			if similarity > na.config.SimilarityThreshold {
				isDuplicate = true
				break
			}
		}

		if !isDuplicate {
			deduplicated = append(deduplicated, item1)
		}
	}

	na.logger.Debug("Deduplicated %d similar items (original: %d, final: %d)",
		len(items)-len(deduplicated), len(items), len(deduplicated))

	return deduplicated
}

// sortItems sorts news items by priority and publication date
func (na *Aggregator) sortItems(items []models.NewsItem) {
	sort.Slice(items, func(i, j int) bool {
		// Priority 1: Check if either item is for a prioritized team
		iPrioritized := na.isTeamPrioritized(items[i])
		jPrioritized := na.isTeamPrioritized(items[j])

		if iPrioritized && !jPrioritized {
			return true
		}
		if !iPrioritized && jPrioritized {
			return false
		}

		// Priority 2: Sort by publication date (newer first)
		return items[i].PublishedAt.After(items[j].PublishedAt)
	})
}

// isTeamPrioritized checks if news item is for a prioritized team
func (na *Aggregator) isTeamPrioritized(item models.NewsItem) bool {
	for _, team := range na.config.PrioritizeTeams {
		if item.Team == team || na.containsTeam(item.Title, team) {
			return true
		}
	}
	return false
}

// containsTeam checks if text contains team name
func (na *Aggregator) containsTeam(text, team string) bool {
	// Simple case-insensitive check
	// In production, would use more sophisticated matching
	return len(team) > 0 && len(text) > 0 &&
		(strings.Contains(strings.ToLower(text), strings.ToLower(team)) ||
			strings.Contains(strings.ToLower(text), strings.ToLower(na.getTeamAbbreviation(team))))
}

// calculateSimilarity calculates similarity between two headlines (simplified)
func (na *Aggregator) calculateSimilarity(title1, title2 string) float64 {
	// Simplified similarity check - in production would use more advanced algorithms
	if len(title1) == 0 || len(title2) == 0 {
		return 0.0
	}

	// Basic Jaccard similarity using word sets
	words1 := na.getWords(title1)
	words2 := na.getWords(title2)

	intersection := 0
	for word1 := range words1 {
		if _, exists := words2[word1]; exists {
			intersection++
		}
	}

	union := len(words1) + len(words2) - intersection
	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}

// getWords extracts words from text as a set
func (na *Aggregator) getWords(text string) map[string]struct{} {
	words := make(map[string]struct{})
	// Simplified word extraction - split on spaces and convert to lowercase
	for _, word := range strings.Fields(strings.ToLower(text)) {
		// Remove punctuation (simplified)
		cleaned := strings.Trim(word, ".,!?;:")
		if len(cleaned) > 2 { // Ignore very short words
			words[cleaned] = struct{}{}
		}
	}
	return words
}

// getTeamAbbreviation returns team abbreviation for matching
func (na *Aggregator) getTeamAbbreviation(teamName string) string {
	// Simplified abbreviation mapping
	abbreviations := map[string]string{
		"New York Yankees":  "NYY",
		"Boston Red Sox":    "BOS",
		"Toronto Blue Jays": "TOR",
		// Add more mappings as needed
	}

	if abbr, exists := abbreviations[teamName]; exists {
		return abbr
	}

	// Fallback: use first 3 characters
	if len(teamName) >= 3 {
		return strings.ToUpper(teamName[:3])
	}

	return strings.ToUpper(teamName)
}

// notifySubscribers sends updates to all subscribers
func (na *Aggregator) notifySubscribers(items []models.NewsItem) {
	na.subscriberMutex.RLock()
	defer na.subscriberMutex.RUnlock()

	for _, subscriber := range na.subscribers {
		select {
		case subscriber <- items:
		default:
			na.logger.Warn("Subscriber channel full, dropping news update")
		}
	}
}

// UpdateConfig updates the aggregator configuration
func (na *Aggregator) UpdateConfig(config AggregatorConfig) {
	na.config = config
	na.cache.maxItems = config.MaxItems
	na.cache.maxAge = config.MaxAge

	if na.updateTicker != nil {
		na.updateTicker.Reset(config.UpdateInterval)
	}

	na.logger.Info("News aggregator configuration updated")
}

// GetStats returns aggregation statistics
func (na *Aggregator) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"is_running":      na.isRunning,
		"cached_items":    na.cache.Count(),
		"subscribers":     len(na.subscribers),
		"update_interval": na.config.UpdateInterval.String(),
		"max_items":       na.config.MaxItems,
		"max_age":         na.config.MaxAge.String(),
	}
}
