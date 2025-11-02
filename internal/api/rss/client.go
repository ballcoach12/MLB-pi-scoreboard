package rss

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"

	"mlb-led-scoreboard/internal/errors"
	"mlb-led-scoreboard/internal/models"
)

// Client provides RSS feed parsing capabilities
type Client struct {
	parser     *gofeed.Parser
	httpClient *http.Client
	logger     Logger
	userAgent  string
}

// Logger interface for RSS client
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// Config represents RSS client configuration
type Config struct {
	Timeout   time.Duration
	UserAgent string
}

// DefaultConfig returns default RSS client configuration
func DefaultConfig() Config {
	return Config{
		Timeout:   30 * time.Second,
		UserAgent: "MLB-LED-Scoreboard/1.0",
	}
}

// NewClient creates a new RSS client
func NewClient(config Config, logger Logger) *Client {
	parser := gofeed.NewParser()
	parser.Client = &http.Client{
		Timeout: config.Timeout,
	}

	// Set custom user agent for the HTTP client
	parser.Client.Transport = &userAgentTransport{
		Transport: http.DefaultTransport,
		UserAgent: config.UserAgent,
	}

	return &Client{
		parser:     parser,
		httpClient: parser.Client,
		logger:     logger,
		userAgent:  config.UserAgent,
	}
}

// userAgentTransport wraps http.RoundTripper to set User-Agent
type userAgentTransport struct {
	Transport http.RoundTripper
	UserAgent string
}

func (t *userAgentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("User-Agent", t.UserAgent)
	return t.Transport.RoundTrip(req)
}

// FetchNews retrieves news items from RSS feeds
func (c *Client) FetchNews(ctx context.Context, feedURLs []string) ([]models.NewsItem, error) {
	var allNews []models.NewsItem

	for _, feedURL := range feedURLs {
		c.logger.Debug("Fetching RSS feed: %s", feedURL)

		news, err := c.parseFeed(ctx, feedURL)
		if err != nil {
			c.logger.Error("Failed to parse RSS feed %s: %v", feedURL, err)
			// Continue with other feeds on error
			continue
		}

		allNews = append(allNews, news...)
		c.logger.Debug("Retrieved %d news items from %s", len(news), feedURL)
	}

	c.logger.Info("Retrieved total of %d news items from %d feeds", len(allNews), len(feedURLs))
	return allNews, nil
}

// FetchTeamNews retrieves team-specific news
func (c *Client) FetchTeamNews(ctx context.Context, teamNames []string) ([]models.NewsItem, error) {
	feedURLs := GetFeedURLsForTeams(teamNames)

	if len(feedURLs) == 0 {
		c.logger.Warn("No valid team feed URLs found, using default feeds")
		feedURLs = GetDefaultFeedURLs()
	}

	return c.FetchNews(ctx, feedURLs)
}

// ParseGameDataFromFeed attempts to extract basic game information from RSS feeds
// This is a fallback when the main MLB API is unavailable
func (c *Client) ParseGameDataFromFeed(ctx context.Context, feedURL string) ([]models.Game, error) {
	c.logger.Debug("Attempting to parse game data from RSS feed: %s", feedURL)

	feed, err := c.parser.ParseURLWithContext(feedURL, ctx)
	if err != nil {
		return nil, errors.WrapRetryableError(err, errors.ErrNewsSourceFailed,
			"Failed to parse RSS feed for game data", "rss-client")
	}

	var games []models.Game

	// Look for game-related news items and extract basic information
	for _, item := range feed.Items {
		if game := c.extractGameFromNewsItem(item); game != nil {
			games = append(games, *game)
		}
	}

	c.logger.Info("Extracted %d games from RSS feed", len(games))
	return games, nil
}

// parseFeed parses a single RSS feed and returns news items
func (c *Client) parseFeed(ctx context.Context, feedURL string) ([]models.NewsItem, error) {
	feed, err := c.parser.ParseURLWithContext(feedURL, ctx)
	if err != nil {
		return nil, errors.WrapRetryableError(err, errors.ErrNewsSourceFailed,
			"Failed to parse RSS feed", "rss-client").WithContext("feed_url", feedURL)
	}

	var newsItems []models.NewsItem

	for _, item := range feed.Items {
		newsItem := models.NewsItem{
			Title:    item.Title,
			Summary:  c.extractSummary(item),
			Source:   c.extractSource(feed.Title, feedURL),
			URL:      item.Link,
			Category: c.categorizeNews(item.Title, item.Description),
		}

		// Parse published date
		if item.PublishedParsed != nil {
			newsItem.PublishedAt = *item.PublishedParsed
		} else if item.Published != "" {
			// Try to parse various date formats
			if parsedTime, err := c.parseFlexibleDate(item.Published); err == nil {
				newsItem.PublishedAt = parsedTime
			} else {
				c.logger.Warn("Failed to parse date '%s' for news item: %s", item.Published, item.Title)
				newsItem.PublishedAt = time.Now() // Fallback to current time
			}
		} else {
			newsItem.PublishedAt = time.Now()
		}

		newsItems = append(newsItems, newsItem)
	}

	return newsItems, nil
}

// extractSummary extracts a summary from RSS item
func (c *Client) extractSummary(item *gofeed.Item) string {
	// Try description first
	if item.Description != "" {
		// Clean HTML tags and limit length
		summary := c.stripHTML(item.Description)
		if len(summary) > 200 {
			summary = summary[:197] + "..."
		}
		return summary
	}

	// Fallback to content
	if item.Content != "" {
		summary := c.stripHTML(item.Content)
		if len(summary) > 200 {
			summary = summary[:197] + "..."
		}
		return summary
	}

	return ""
}

// extractSource determines the news source
func (c *Client) extractSource(feedTitle, feedURL string) string {
	if feedTitle != "" {
		return feedTitle
	}

	// Extract domain from URL as fallback
	if strings.Contains(feedURL, "mlb.com") {
		return "MLB.com"
	}
	if strings.Contains(feedURL, "espn.com") {
		return "ESPN"
	}
	if strings.Contains(feedURL, "bleacherreport.com") {
		return "Bleacher Report"
	}

	return "RSS Feed"
}

// categorizeNews attempts to categorize news items
func (c *Client) categorizeNews(title, description string) string {
	content := strings.ToLower(title + " " + description)

	if strings.Contains(content, "trade") || strings.Contains(content, "traded") {
		return "trade"
	}
	if strings.Contains(content, "injury") || strings.Contains(content, "injured") || strings.Contains(content, "IL") {
		return "injury"
	}
	if strings.Contains(content, "game") || strings.Contains(content, "win") || strings.Contains(content, "loss") {
		return "game"
	}
	if strings.Contains(content, "sign") || strings.Contains(content, "contract") {
		return "signing"
	}
	if strings.Contains(content, "playoff") || strings.Contains(content, "postseason") {
		return "playoff"
	}

	return "general"
}

// extractGameFromNewsItem attempts to extract game information from a news item
func (c *Client) extractGameFromNewsItem(item *gofeed.Item) *models.Game {
	// Look for score patterns in title/description
	content := item.Title + " " + item.Description

	// Pattern to match "TeamA X, TeamB Y" or "TeamA beats TeamB X-Y"
	scorePattern := regexp.MustCompile(`(\w+)\s+(\d+)[,\s-]+(\w+)\s+(\d+)`)
	matches := scorePattern.FindStringSubmatch(content)

	if len(matches) >= 5 {
		awayTeam := matches[1]
		awayScore, _ := strconv.Atoi(matches[2])
		homeTeam := matches[3]
		homeScore, _ := strconv.Atoi(matches[4])

		// Create a basic game structure
		game := &models.Game{
			ID:     fmt.Sprintf("rss-%d", time.Now().Unix()),
			Status: models.StatusFinal, // Assume final if we found a score
			AwayTeam: models.Team{
				Name:         awayTeam,
				Abbreviation: c.getTeamAbbreviation(awayTeam),
			},
			HomeTeam: models.Team{
				Name:         homeTeam,
				Abbreviation: c.getTeamAbbreviation(homeTeam),
			},
			Score: models.Score{
				Away: awayScore,
				Home: homeScore,
			},
			LastUpdated: time.Now(),
		}

		// Try to parse game date from published time
		if item.PublishedParsed != nil {
			game.Date = *item.PublishedParsed
			game.StartTime = *item.PublishedParsed
		}

		return game
	}

	return nil
}

// getTeamFeedURL returns the RSS feed URL for a specific team
func (c *Client) getTeamFeedURL(teamName string) string {
	// Map team names to their RSS feed URLs
	teamFeeds := map[string]string{
		"New York Yankees":  "https://www.mlb.com/yankees/feeds/news/rss.xml",
		"Boston Red Sox":    "https://www.mlb.com/redsox/feeds/news/rss.xml",
		"Toronto Blue Jays": "https://www.mlb.com/bluejays/feeds/news/rss.xml",
		// Add more team feeds as needed
	}

	if feedURL, exists := teamFeeds[teamName]; exists {
		return feedURL
	}

	// Try to construct URL from team name (this may not always work)
	teamSlug := c.getTeamSlug(teamName)
	if teamSlug != "" {
		return fmt.Sprintf("https://www.mlb.com/%s/feeds/news/rss.xml", teamSlug)
	}

	return ""
}

// getTeamSlug converts team name to URL slug
func (c *Client) getTeamSlug(teamName string) string {
	slugs := map[string]string{
		"New York Yankees":  "yankees",
		"Boston Red Sox":    "redsox",
		"Toronto Blue Jays": "bluejays",
		"Tampa Bay Rays":    "rays",
		"Baltimore Orioles": "orioles",
		// Add more mappings as needed
	}

	return slugs[teamName]
}

// getTeamAbbreviation converts team name to abbreviation
func (c *Client) getTeamAbbreviation(teamName string) string {
	abbreviations := map[string]string{
		"Yankees":   "NYY",
		"Red Sox":   "BOS",
		"Blue Jays": "TOR",
		"Rays":      "TB",
		"Orioles":   "BAL",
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

// stripHTML removes HTML tags from text
func (c *Client) stripHTML(html string) string {
	// Simple HTML tag removal
	re := regexp.MustCompile(`<[^>]*>`)
	text := re.ReplaceAllString(html, "")

	// Clean up extra whitespace
	text = strings.TrimSpace(text)
	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")

	return text
}

// parseFlexibleDate attempts to parse various date formats
func (c *Client) parseFlexibleDate(dateStr string) (time.Time, error) {
	formats := []string{
		time.RFC3339,
		time.RFC1123,
		time.RFC1123Z,
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
		"Jan 2, 2006 3:04 PM",
		"January 2, 2006 3:04 PM",
		"2006-01-02",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateStr)
}
