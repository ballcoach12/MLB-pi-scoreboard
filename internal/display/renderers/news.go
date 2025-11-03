package renderers

import (
	"context"
	"fmt"
	"image/color"
	"strings"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
)

// NewsRenderer handles the display of scrolling news headlines
type NewsRenderer struct {
	display    display.Display
	config     NewsRenderConfig
	logger     Logger
	ticker     *NewsTicker
	isActive   bool
	mutex      sync.RWMutex
	stopChan   chan struct{}
	updateChan chan []models.NewsItem
}

// NewsRenderConfig holds configuration for news rendering
type NewsRenderConfig struct {
	ScrollSpeed     int           `json:"scroll_speed"`     // Pixels per second
	FontSize        int           `json:"font_size"`        // Font size for headlines
	MaxHeadlineLen  int           `json:"max_headline_len"` // Maximum characters per headline
	DisplayDuration time.Duration `json:"display_duration"` // How long each item displays
	FadeTransition  bool          `json:"fade_transition"`  // Enable fade transitions
	ShowSource      bool          `json:"show_source"`      // Display news source
	ShowTimestamp   bool          `json:"show_timestamp"`   // Show publication time
	TeamNewsFilter  []string      `json:"team_news_filter"` // Filter for specific teams
	CategoryFilter  []string      `json:"category_filter"`  // Filter for news categories
	MaxItems        int           `json:"max_items"`        // Maximum news items to rotate
	BackgroundColor color.Color   `json:"background_color"` // Background color
	HeadlineColor   color.Color   `json:"headline_color"`   // Primary text color
	SourceColor     color.Color   `json:"source_color"`     // Source/metadata color
	HighlightColor  color.Color   `json:"highlight_color"`  // Highlight color for important news
}

// DefaultNewsRenderConfig returns default configuration for news rendering
func DefaultNewsRenderConfig() NewsRenderConfig {
	return NewsRenderConfig{
		ScrollSpeed:     30,  // 30 pixels per second
		FontSize:        8,   // 8px font
		MaxHeadlineLen:  100, // 100 character limit
		DisplayDuration: 8 * time.Second,
		FadeTransition:  false, // Keep simple for LED matrix
		ShowSource:      true,
		ShowTimestamp:   false,                          // Skip timestamp to save space
		TeamNewsFilter:  []string{},                     // No filter by default
		CategoryFilter:  []string{},                     // No filter by default
		MaxItems:        20,                             // Keep 20 most recent items
		BackgroundColor: color.RGBA{0, 0, 0, 255},       // Black
		HeadlineColor:   color.RGBA{255, 255, 255, 255}, // White
		SourceColor:     color.RGBA{0, 255, 0, 255},     // Green
		HighlightColor:  color.RGBA{255, 255, 0, 255},   // Yellow
	}
}

// Logger interface for news renderer
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// NewNewsRenderer creates a new news display renderer
func NewNewsRenderer(display display.Display, config NewsRenderConfig, logger Logger) *NewsRenderer {
	renderer := &NewsRenderer{
		display:    display,
		config:     config,
		logger:     logger,
		stopChan:   make(chan struct{}),
		updateChan: make(chan []models.NewsItem, 10), // Buffer for news updates
	}

	renderer.ticker = NewNewsTicker(config, logger)
	return renderer
}

// Start begins the news display rendering
func (nr *NewsRenderer) Start(ctx context.Context) error {
	nr.mutex.Lock()
	defer nr.mutex.Unlock()

	if nr.isActive {
		return fmt.Errorf("news renderer already active")
	}

	nr.isActive = true
	nr.logger.Info("Starting news renderer")

	// Start the rendering goroutine
	go nr.renderLoop(ctx)

	return nil
}

// Stop halts the news display rendering
func (nr *NewsRenderer) Stop() error {
	nr.mutex.Lock()
	defer nr.mutex.Unlock()

	if !nr.isActive {
		return nil
	}

	nr.logger.Info("Stopping news renderer")
	nr.isActive = false

	close(nr.stopChan)
	return nil
}

// UpdateNews updates the news items to be displayed
func (nr *NewsRenderer) UpdateNews(newsItems []models.NewsItem) {
	filteredItems := nr.filterNews(newsItems)

	// Limit to max items
	if len(filteredItems) > nr.config.MaxItems {
		filteredItems = filteredItems[:nr.config.MaxItems]
	}

	nr.logger.Debug("Updating news renderer with %d items (filtered from %d)",
		len(filteredItems), len(newsItems))

	select {
	case nr.updateChan <- filteredItems:
	default:
		nr.logger.Warn("News update channel full, dropping update")
	}
}

// renderLoop is the main rendering loop that handles news display
func (nr *NewsRenderer) renderLoop(ctx context.Context) {
	defer nr.logger.Info("News renderer loop stopped")

	var currentItems []models.NewsItem
	currentIndex := 0
	displayStart := time.Now()

	ticker := time.NewTicker(50 * time.Millisecond) // 20 FPS update rate
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-nr.stopChan:
			return
		case newsItems := <-nr.updateChan:
			currentItems = newsItems
			currentIndex = 0
			displayStart = time.Now()
			nr.logger.Debug("News renderer received %d new items", len(newsItems))

		case <-ticker.C:
			if len(currentItems) == 0 {
				// No news to display, show placeholder
				nr.renderNoNews()
				continue
			}

			// Check if it's time to rotate to next item
			if time.Since(displayStart) > nr.config.DisplayDuration {
				currentIndex = (currentIndex + 1) % len(currentItems)
				displayStart = time.Now()
				nr.logger.Debug("Rotating to news item %d of %d", currentIndex+1, len(currentItems))
			}

			// Render current news item
			if err := nr.renderNewsItem(currentItems[currentIndex]); err != nil {
				nr.logger.Error("Failed to render news item: %v", err)
			}
		}
	}
}

// renderNewsItem renders a single news item with scrolling text
func (nr *NewsRenderer) renderNewsItem(item models.NewsItem) error {
	canvas := nr.display.GetCanvas()
	bounds := canvas.Bounds()

	// Clear the canvas
	canvas.Clear()

	// Prepare headline text (truncate if too long)
	headline := item.Title
	if len(headline) > nr.config.MaxHeadlineLen {
		headline = headline[:nr.config.MaxHeadlineLen-3] + "..."
	}

	// Add source if enabled
	displayText := headline
	if nr.config.ShowSource && item.Source != "" {
		displayText = fmt.Sprintf("%s - %s", headline, item.Source)
	}

	// Calculate text position for scrolling
	scrollOffset := nr.ticker.GetScrollOffset(displayText)
	textY := bounds.Max.Y / 2 // Center vertically

	// Load font (placeholder - would need actual font implementation)
	font := nr.getFont()

	// Determine text color based on category
	textColor := nr.config.HeadlineColor
	if nr.isHighPriorityNews(item) {
		textColor = nr.config.HighlightColor
	}

	// Draw the scrolling text
	if err := canvas.DrawText(displayText, scrollOffset, textY, textColor, font); err != nil {
		return fmt.Errorf("failed to draw text: %v", err)
	}

	// Show source information at bottom if enabled and space allows
	if nr.config.ShowSource && bounds.Max.Y >= 20 {
		sourceText := fmt.Sprintf("Source: %s", item.Source)
		sourceY := bounds.Max.Y - 8
		if err := canvas.DrawText(sourceText, 2, sourceY, nr.config.SourceColor, font); err != nil {
			nr.logger.Warn("Failed to draw source text: %v", err)
		}
	}

	return nr.display.Show()
}

// renderNoNews displays a message when no news is available
func (nr *NewsRenderer) renderNoNews() error {
	canvas := nr.display.GetCanvas()
	bounds := canvas.Bounds()

	canvas.Clear()

	noNewsText := "No MLB news available"
	textX := (bounds.Max.X - len(noNewsText)*6) / 2 // Center horizontally (approximate)
	textY := bounds.Max.Y / 2                       // Center vertically

	font := nr.getFont()

	if err := canvas.DrawText(noNewsText, textX, textY, nr.config.HeadlineColor, font); err != nil {
		return fmt.Errorf("failed to draw no news text: %v", err)
	}

	return nr.display.Show()
}

// filterNews filters news items based on configuration
func (nr *NewsRenderer) filterNews(items []models.NewsItem) []models.NewsItem {
	var filtered []models.NewsItem

	for _, item := range items {
		// Apply team filter if configured
		if len(nr.config.TeamNewsFilter) > 0 {
			found := false
			for _, teamFilter := range nr.config.TeamNewsFilter {
				if item.Team == teamFilter || strings.Contains(strings.ToLower(item.Title), strings.ToLower(teamFilter)) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		// Apply category filter if configured
		if len(nr.config.CategoryFilter) > 0 {
			found := false
			for _, categoryFilter := range nr.config.CategoryFilter {
				if item.Category == categoryFilter {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		filtered = append(filtered, item)
	}

	nr.logger.Debug("Filtered %d items from %d total", len(filtered), len(items))
	return filtered
}

// isHighPriorityNews determines if a news item should be highlighted
func (nr *NewsRenderer) isHighPriorityNews(item models.NewsItem) bool {
	title := strings.ToLower(item.Title)

	// Highlight breaking news, trades, and major events
	highPriorityKeywords := []string{
		"breaking", "traded", "signs", "injured", "playoff", "world series",
		"no-hitter", "perfect game", "record", "suspended", "released",
	}

	for _, keyword := range highPriorityKeywords {
		if strings.Contains(title, keyword) {
			return true
		}
	}

	return false
}

// getFont returns the font to use for text rendering
// This is a placeholder - actual implementation would load font from display package
func (nr *NewsRenderer) getFont() display.Font {
	// Would return actual font based on config.FontSize
	// For now, return nil and let display package handle default
	return nil
}

// IsActive returns whether the renderer is currently active
func (nr *NewsRenderer) IsActive() bool {
	nr.mutex.RLock()
	defer nr.mutex.RUnlock()
	return nr.isActive
}

// GetConfig returns the current renderer configuration
func (nr *NewsRenderer) GetConfig() NewsRenderConfig {
	return nr.config
}

// UpdateConfig updates the renderer configuration
func (nr *NewsRenderer) UpdateConfig(config NewsRenderConfig) {
	nr.config = config
	nr.ticker.UpdateConfig(config)
	nr.logger.Info("News renderer configuration updated")
}
