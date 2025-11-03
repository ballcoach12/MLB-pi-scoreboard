package renderers

import (
	"sync"
	"time"
)

// NewsTicker handles scrolling text animation for news headlines
type NewsTicker struct {
	config       NewsRenderConfig
	logger       Logger
	scrollOffset int
	textWidth    int
	displayWidth int
	lastUpdate   time.Time
	mutex        sync.RWMutex
}

// TickerState represents the current state of the scrolling ticker
type TickerState struct {
	Offset       int       `json:"offset"`
	TextWidth    int       `json:"text_width"`
	DisplayWidth int       `json:"display_width"`
	Speed        int       `json:"speed"`
	Direction    int       `json:"direction"` // 1 for left-to-right, -1 for right-to-left
	LastUpdate   time.Time `json:"last_update"`
	IsScrolling  bool      `json:"is_scrolling"`
}

// NewNewsTicker creates a new scrolling ticker for news display
func NewNewsTicker(config NewsRenderConfig, logger Logger) *NewsTicker {
	return &NewsTicker{
		config:       config,
		logger:       logger,
		scrollOffset: 0,
		lastUpdate:   time.Now(),
		displayWidth: 64, // Default display width, will be updated
	}
}

// UpdateConfig updates the ticker configuration
func (nt *NewsTicker) UpdateConfig(config NewsRenderConfig) {
	nt.mutex.Lock()
	defer nt.mutex.Unlock()

	nt.config = config
	nt.logger.Debug("News ticker configuration updated")
}

// SetDisplayWidth updates the display width for scroll calculations
func (nt *NewsTicker) SetDisplayWidth(width int) {
	nt.mutex.Lock()
	defer nt.mutex.Unlock()

	nt.displayWidth = width
}

// GetScrollOffset calculates the current scroll offset for given text
func (nt *NewsTicker) GetScrollOffset(text string) int {
	nt.mutex.Lock()
	defer nt.mutex.Unlock()

	now := time.Now()
	elapsed := now.Sub(nt.lastUpdate)

	// Estimate text width (6 pixels per character is rough estimate)
	estimatedTextWidth := len(text) * 6
	nt.textWidth = estimatedTextWidth

	// If text fits on screen, center it
	if nt.textWidth <= nt.displayWidth {
		nt.scrollOffset = (nt.displayWidth - nt.textWidth) / 2
		nt.lastUpdate = now
		return nt.scrollOffset
	}

	// Calculate scroll movement based on elapsed time and speed
	pixelsPerSecond := nt.config.ScrollSpeed
	pixelMovement := int(elapsed.Seconds() * float64(pixelsPerSecond))

	if pixelMovement > 0 {
		nt.scrollOffset -= pixelMovement

		// Reset scroll when text has completely moved off screen
		resetPoint := -(nt.textWidth + 20) // Add padding
		if nt.scrollOffset < resetPoint {
			nt.scrollOffset = nt.displayWidth
		}

		nt.lastUpdate = now
	}

	return nt.scrollOffset
}

// GetTickerState returns the current state of the ticker
func (nt *NewsTicker) GetTickerState() TickerState {
	nt.mutex.RLock()
	defer nt.mutex.RUnlock()

	return TickerState{
		Offset:       nt.scrollOffset,
		TextWidth:    nt.textWidth,
		DisplayWidth: nt.displayWidth,
		Speed:        nt.config.ScrollSpeed,
		Direction:    -1, // Left scrolling
		LastUpdate:   nt.lastUpdate,
		IsScrolling:  nt.textWidth > nt.displayWidth,
	}
}

// Reset resets the ticker to initial state
func (nt *NewsTicker) Reset() {
	nt.mutex.Lock()
	defer nt.mutex.Unlock()

	nt.scrollOffset = nt.displayWidth
	nt.lastUpdate = time.Now()
	nt.logger.Debug("News ticker reset")
}

// SetScrollPosition manually sets the scroll position
func (nt *NewsTicker) SetScrollPosition(offset int) {
	nt.mutex.Lock()
	defer nt.mutex.Unlock()

	nt.scrollOffset = offset
	nt.lastUpdate = time.Now()
}

// CalculateScrollDuration estimates how long it takes to scroll through text
func (nt *NewsTicker) CalculateScrollDuration(text string) time.Duration {
	textWidth := len(text) * 6 // Approximate character width

	if textWidth <= nt.displayWidth {
		// Text fits, no scrolling needed
		return 0
	}

	totalDistance := textWidth + nt.displayWidth // Full scroll distance
	pixelsPerSecond := nt.config.ScrollSpeed

	if pixelsPerSecond <= 0 {
		return time.Duration(0)
	}

	duration := time.Duration(float64(totalDistance)/float64(pixelsPerSecond)*1000) * time.Millisecond
	return duration
}

// IsTextScrolling returns true if the text is longer than display width
func (nt *NewsTicker) IsTextScrolling(text string) bool {
	textWidth := len(text) * 6 // Approximate character width
	return textWidth > nt.displayWidth
}

// GetOptimalScrollSpeed calculates optimal scroll speed based on text length
func (nt *NewsTicker) GetOptimalScrollSpeed(text string, targetDuration time.Duration) int {
	textWidth := len(text) * 6

	if textWidth <= nt.displayWidth || targetDuration <= 0 {
		return nt.config.ScrollSpeed
	}

	totalDistance := textWidth + nt.displayWidth
	optimalSpeed := int(float64(totalDistance) / targetDuration.Seconds())

	// Clamp speed to reasonable bounds
	const minSpeed, maxSpeed = 10, 100
	if optimalSpeed < minSpeed {
		optimalSpeed = minSpeed
	} else if optimalSpeed > maxSpeed {
		optimalSpeed = maxSpeed
	}

	return optimalSpeed
}

// StartScrollCycle starts a new scroll cycle for the given text
func (nt *NewsTicker) StartScrollCycle(text string) {
	nt.mutex.Lock()
	defer nt.mutex.Unlock()

	// Start from right edge of display
	nt.scrollOffset = nt.displayWidth
	nt.textWidth = len(text) * 6
	nt.lastUpdate = time.Now()

	nt.logger.Debug("Started scroll cycle for text: '%.50s%s'",
		text,
		func() string {
			if len(text) > 50 {
				return "..."
			}
			return ""
		}())
}

// GetScrollProgress returns scroll progress as percentage (0-100)
func (nt *NewsTicker) GetScrollProgress(text string) float64 {
	nt.mutex.RLock()
	defer nt.mutex.RUnlock()

	textWidth := len(text) * 6
	if textWidth <= nt.displayWidth {
		return 100.0 // Text fits, consider 100% complete
	}

	totalDistance := float64(textWidth + nt.displayWidth)
	currentProgress := float64(nt.displayWidth - nt.scrollOffset)

	if totalDistance <= 0 {
		return 0.0
	}

	progress := (currentProgress / totalDistance) * 100.0

	// Clamp to 0-100 range
	if progress < 0 {
		progress = 0
	} else if progress > 100 {
		progress = 100
	}

	return progress
}
