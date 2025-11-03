package renderers

import (
	"context"
	"fmt"
	"image/color"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/services/events"
)

// CountdownRenderer handles the display of baseball event countdowns
type CountdownRenderer struct {
	display           display.Display
	config            CountdownRenderConfig
	logger            Logger
	countdownService  *events.CountdownService
	isActive          bool
	mutex             sync.RWMutex
	stopChan          chan struct{}
	updateChan        chan events.CountdownUpdate
	currentCountdowns []events.EventCountdown
	currentIndex      int
	displayStart      time.Time
}

// CountdownRenderConfig holds configuration for countdown rendering
type CountdownRenderConfig struct {
	FontSize        int           `json:"font_size"`        // Font size for countdown text
	DisplayDuration time.Duration `json:"display_duration"` // How long each countdown displays
	ScrollSpeed     int           `json:"scroll_speed"`     // Pixels per second for long text
	MaxCountdowns   int           `json:"max_countdowns"`   // Maximum countdowns to rotate through
	ShowCompleted   bool          `json:"show_completed"`   // Show completed events
	ShowDaysOnly    bool          `json:"show_days_only"`   // Only show days, not hours/minutes
	HighlightUrgent bool          `json:"highlight_urgent"` // Highlight events happening soon
	UrgentThreshold int           `json:"urgent_threshold"` // Days to consider urgent
	CategoryFilter  []string      `json:"category_filter"`  // Filter by event categories
	PriorityFilter  []string      `json:"priority_filter"`  // Filter by event priorities
	BackgroundColor color.Color   `json:"background_color"` // Background color
	TextColor       color.Color   `json:"text_color"`       // Primary text color
	UrgentColor     color.Color   `json:"urgent_color"`     // Color for urgent events
	CompletedColor  color.Color   `json:"completed_color"`  // Color for completed events
	HeaderColor     color.Color   `json:"header_color"`     // Color for headers/labels
	ShowIcons       bool          `json:"show_icons"`       // Show event type icons
	CompactMode     bool          `json:"compact_mode"`     // Use compact display format
}

// DefaultCountdownRenderConfig returns default configuration for countdown rendering
func DefaultCountdownRenderConfig() CountdownRenderConfig {
	return CountdownRenderConfig{
		FontSize:        8,                              // 8px font
		DisplayDuration: 6 * time.Second,                // 6 seconds per countdown
		ScrollSpeed:     25,                             // 25 pixels per second
		MaxCountdowns:   10,                             // Show up to 10 countdowns
		ShowCompleted:   true,                           // Show recently completed events
		ShowDaysOnly:    false,                          // Show full detail
		HighlightUrgent: true,                           // Highlight urgent events
		UrgentThreshold: 7,                              // 7 days or less is urgent
		CategoryFilter:  []string{},                     // No category filter
		PriorityFilter:  []string{},                     // No priority filter
		BackgroundColor: color.RGBA{0, 0, 0, 255},       // Black background
		TextColor:       color.RGBA{255, 255, 255, 255}, // White text
		UrgentColor:     color.RGBA{255, 255, 0, 255},   // Yellow for urgent
		CompletedColor:  color.RGBA{0, 255, 0, 255},     // Green for completed
		HeaderColor:     color.RGBA{0, 192, 255, 255},   // Light blue for headers
		ShowIcons:       true,                           // Show event icons
		CompactMode:     false,                          // Full display format
	}
}

// NewCountdownRenderer creates a new countdown display renderer
func NewCountdownRenderer(display display.Display, service *events.CountdownService, config CountdownRenderConfig, logger Logger) *CountdownRenderer {
	return &CountdownRenderer{
		display:           display,
		countdownService:  service,
		config:            config,
		logger:            logger,
		stopChan:          make(chan struct{}),
		updateChan:        make(chan events.CountdownUpdate, 10),
		currentCountdowns: make([]events.EventCountdown, 0),
		currentIndex:      0,
	}
}

// Start begins the countdown display rendering
func (cr *CountdownRenderer) Start(ctx context.Context) error {
	cr.mutex.Lock()
	defer cr.mutex.Unlock()

	if cr.isActive {
		return fmt.Errorf("countdown renderer already active")
	}

	cr.isActive = true
	cr.logger.Info("Starting countdown renderer")

	// Subscribe to countdown updates
	if cr.countdownService != nil {
		updateChan := cr.countdownService.Subscribe()
		go cr.handleCountdownUpdates(updateChan)
	}

	// Start the rendering goroutine
	go cr.renderLoop(ctx)

	return nil
}

// Stop halts the countdown display rendering
func (cr *CountdownRenderer) Stop() error {
	cr.mutex.Lock()
	defer cr.mutex.Unlock()

	if !cr.isActive {
		return nil
	}

	cr.logger.Info("Stopping countdown renderer")
	cr.isActive = false

	close(cr.stopChan)
	return nil
}

// handleCountdownUpdates processes updates from the countdown service
func (cr *CountdownRenderer) handleCountdownUpdates(updateChan chan events.CountdownUpdate) {
	defer cr.logger.Debug("Countdown update handler stopped")

	for {
		select {
		case <-cr.stopChan:
			return
		case update, ok := <-updateChan:
			if !ok {
				cr.logger.Info("Countdown update channel closed")
				return
			}

			if update.Error != nil {
				cr.logger.Error("Countdown update error: %v", update.Error)
				continue
			}

			// Filter and process countdowns
			filtered := cr.filterCountdowns(update.Countdowns)

			// Send to display channel
			select {
			case cr.updateChan <- events.CountdownUpdate{Countdowns: filtered, Timestamp: update.Timestamp}:
			default:
				cr.logger.Warn("Countdown renderer update channel full")
			}
		}
	}
}

// renderLoop is the main rendering loop that handles countdown display
func (cr *CountdownRenderer) renderLoop(ctx context.Context) {
	defer cr.logger.Info("Countdown renderer loop stopped")

	ticker := time.NewTicker(50 * time.Millisecond) // 20 FPS update rate
	defer ticker.Stop()

	cr.displayStart = time.Now()

	for {
		select {
		case <-ctx.Done():
			return
		case <-cr.stopChan:
			return
		case update := <-cr.updateChan:
			cr.currentCountdowns = update.Countdowns
			cr.currentIndex = 0
			cr.displayStart = time.Now()
			cr.logger.Debug("Countdown renderer received %d countdowns", len(update.Countdowns))

		case <-ticker.C:
			if len(cr.currentCountdowns) == 0 {
				// No countdowns to display, show placeholder
				cr.renderNoCountdowns()
				continue
			}

			// Check if it's time to rotate to next countdown
			if time.Since(cr.displayStart) > cr.config.DisplayDuration {
				cr.currentIndex = (cr.currentIndex + 1) % len(cr.currentCountdowns)
				cr.displayStart = time.Now()
				cr.logger.Debug("Rotating to countdown %d of %d", cr.currentIndex+1, len(cr.currentCountdowns))
			}

			// Render current countdown
			if err := cr.renderCountdown(cr.currentCountdowns[cr.currentIndex]); err != nil {
				cr.logger.Error("Failed to render countdown: %v", err)
			}
		}
	}
}

// renderCountdown renders a single countdown event
func (cr *CountdownRenderer) renderCountdown(countdown events.EventCountdown) error {
	canvas := cr.display.GetCanvas()

	// Clear the canvas
	canvas.Clear()

	// Determine colors based on event status and urgency
	textColor := cr.config.TextColor
	if countdown.IsCompleted {
		textColor = cr.config.CompletedColor
	} else if cr.config.HighlightUrgent && countdown.DaysUntil <= cr.config.UrgentThreshold {
		textColor = cr.config.UrgentColor
	}

	font := cr.getFont()

	if cr.config.CompactMode {
		return cr.renderCompactCountdown(canvas, countdown, textColor, font)
	} else {
		return cr.renderFullCountdown(canvas, countdown, textColor, font)
	}
}

// renderFullCountdown renders a countdown in full detail mode
func (cr *CountdownRenderer) renderFullCountdown(canvas display.Canvas, countdown events.EventCountdown, textColor color.Color, font display.Font) error {
	bounds := canvas.Bounds()

	// Event name on top line
	eventName := countdown.Event.Name
	if len(eventName) > 20 { // Truncate long names
		eventName = eventName[:17] + "..."
	}

	nameY := 10
	if err := canvas.DrawText(eventName, 2, nameY, cr.config.HeaderColor, font); err != nil {
		return fmt.Errorf("failed to draw event name: %v", err)
	}

	// Countdown on main line
	countdownText := countdown.DisplayText
	if len(countdownText) > 25 { // Truncate if too long
		countdownText = countdownText[:22] + "..."
	}

	countdownY := bounds.Max.Y/2 + 2
	if err := canvas.DrawText(countdownText, 2, countdownY, textColor, font); err != nil {
		return fmt.Errorf("failed to draw countdown text: %v", err)
	}

	// Event type/category on bottom line (if space available)
	if bounds.Max.Y >= 24 {
		categoryText := fmt.Sprintf("%s • %s", countdown.Event.Category, countdown.Event.Priority)
		categoryY := bounds.Max.Y - 6
		if err := canvas.DrawText(categoryText, 2, categoryY, cr.config.HeaderColor, font); err != nil {
			cr.logger.Warn("Failed to draw category text: %v", err)
		}
	}

	// Show icon if enabled and space available
	if cr.config.ShowIcons && bounds.Max.X >= 64 {
		icon := cr.getEventIcon(countdown.Event.Type)
		if icon != "" {
			iconX := bounds.Max.X - 20
			iconY := bounds.Max.Y / 2
			if err := canvas.DrawText(icon, iconX, iconY, textColor, font); err != nil {
				cr.logger.Warn("Failed to draw event icon: %v", err)
			}
		}
	}

	return cr.display.Show()
}

// renderCompactCountdown renders a countdown in compact mode
func (cr *CountdownRenderer) renderCompactCountdown(canvas display.Canvas, countdown events.EventCountdown, textColor color.Color, font display.Font) error {
	bounds := canvas.Bounds()

	// Single line with event name and countdown
	displayText := fmt.Sprintf("%s: %s", countdown.Event.Name, cr.formatCompactCountdown(countdown))

	// Truncate if too long
	maxLen := bounds.Max.X / 6 // Approximate character width
	if len(displayText) > maxLen {
		displayText = displayText[:maxLen-3] + "..."
	}

	textY := bounds.Max.Y / 2

	if err := canvas.DrawText(displayText, 2, textY, textColor, font); err != nil {
		return fmt.Errorf("failed to draw compact countdown: %v", err)
	}

	return cr.display.Show()
}

// renderNoCountdowns displays a message when no countdowns are available
func (cr *CountdownRenderer) renderNoCountdowns() error {
	canvas := cr.display.GetCanvas()
	bounds := canvas.Bounds()

	canvas.Clear()

	noCountdownText := "No upcoming events"
	textX := (bounds.Max.X - len(noCountdownText)*6) / 2 // Center horizontally (approximate)
	textY := bounds.Max.Y / 2                            // Center vertically

	font := cr.getFont()

	if err := canvas.DrawText(noCountdownText, textX, textY, cr.config.TextColor, font); err != nil {
		return fmt.Errorf("failed to draw no countdown text: %v", err)
	}

	return cr.display.Show()
}

// filterCountdowns filters countdowns based on configuration
func (cr *CountdownRenderer) filterCountdowns(countdowns []events.EventCountdown) []events.EventCountdown {
	var filtered []events.EventCountdown

	for _, countdown := range countdowns {
		// Skip completed events if not configured to show them
		if countdown.IsCompleted && !cr.config.ShowCompleted {
			continue
		}

		// Apply category filter if configured
		if len(cr.config.CategoryFilter) > 0 {
			found := false
			for _, categoryFilter := range cr.config.CategoryFilter {
				if string(countdown.Event.Category) == categoryFilter {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		// Apply priority filter if configured
		if len(cr.config.PriorityFilter) > 0 {
			found := false
			for _, priorityFilter := range cr.config.PriorityFilter {
				if string(countdown.Event.Priority) == priorityFilter {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		filtered = append(filtered, countdown)
	}

	// Limit to max countdowns
	if len(filtered) > cr.config.MaxCountdowns {
		filtered = filtered[:cr.config.MaxCountdowns]
	}

	cr.logger.Debug("Filtered %d countdowns from %d total", len(filtered), len(countdowns))
	return filtered
}

// formatCompactCountdown formats countdown text for compact mode
func (cr *CountdownRenderer) formatCompactCountdown(countdown events.EventCountdown) string {
	if countdown.IsCompleted {
		if countdown.DaysUntil > 0 {
			return fmt.Sprintf("%dd ago", countdown.DaysUntil)
		}
		return "ended"
	}

	if cr.config.ShowDaysOnly {
		if countdown.DaysUntil > 0 {
			return fmt.Sprintf("%dd", countdown.DaysUntil)
		}
		return "today"
	}

	if countdown.DaysUntil > 0 {
		return fmt.Sprintf("%dd %dh", countdown.DaysUntil, countdown.HoursUntil)
	} else if countdown.HoursUntil > 0 {
		return fmt.Sprintf("%dh %dm", countdown.HoursUntil, countdown.MinutesUntil)
	} else {
		return fmt.Sprintf("%dm", countdown.MinutesUntil)
	}
}

// getEventIcon returns an icon character for the event type
func (cr *CountdownRenderer) getEventIcon(eventType events.EventType) string {
	switch eventType {
	case events.EventTypeSeasonStart:
		return "⚾" // Baseball
	case events.EventTypeSeasonEnd:
		return "🏁" // Checkered flag
	case events.EventTypePlayoffsStart:
		return "🏆" // Trophy
	case events.EventTypeWorldSeries:
		return "👑" // Crown
	case events.EventTypeTradeDeadline:
		return "🔄" // Exchange
	case events.EventTypeAllStarGame:
		return "⭐" // Star
	case events.EventTypeHallOfFame:
		return "🎖️" // Medal
	case events.EventTypeDraftDay:
		return "📋" // Clipboard
	case events.EventTypeSpringTraining:
		return "🌱" // Seedling
	case events.EventTypeArbitration:
		return "⚖️" // Scale
	case events.EventTypeFreeAgency:
		return "🆓" // Free
	case events.EventTypeGameStart:
		return "▶️" // Play button
	default:
		return "📅" // Calendar
	}
}

// getFont returns the font to use for text rendering
func (cr *CountdownRenderer) getFont() display.Font {
	// Return nil to use default font - actual implementation would load font based on config.FontSize
	return nil
}

// IsActive returns whether the renderer is currently active
func (cr *CountdownRenderer) IsActive() bool {
	cr.mutex.RLock()
	defer cr.mutex.RUnlock()
	return cr.isActive
}

// GetConfig returns the current renderer configuration
func (cr *CountdownRenderer) GetConfig() CountdownRenderConfig {
	return cr.config
}

// UpdateConfig updates the renderer configuration
func (cr *CountdownRenderer) UpdateConfig(config CountdownRenderConfig) {
	cr.config = config
	cr.logger.Info("Countdown renderer configuration updated")
}

// GetCurrentCountdown returns the currently displayed countdown
func (cr *CountdownRenderer) GetCurrentCountdown() *events.EventCountdown {
	cr.mutex.RLock()
	defer cr.mutex.RUnlock()

	if len(cr.currentCountdowns) == 0 || cr.currentIndex >= len(cr.currentCountdowns) {
		return nil
	}

	return &cr.currentCountdowns[cr.currentIndex]
}

// SetCurrentIndex manually sets the current countdown index
func (cr *CountdownRenderer) SetCurrentIndex(index int) {
	cr.mutex.Lock()
	defer cr.mutex.Unlock()

	if len(cr.currentCountdowns) > 0 && index >= 0 && index < len(cr.currentCountdowns) {
		cr.currentIndex = index
		cr.displayStart = time.Now() // Reset display timer
		cr.logger.Debug("Manually set countdown index to %d", index)
	}
}
