package events

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// CountdownService manages countdown timers for important baseball events
type CountdownService struct {
	calendar     *EventCalendar
	config       CountdownConfig
	logger       Logger
	isRunning    bool
	mutex        sync.RWMutex
	stopChan     chan struct{}
	updateTicker *time.Ticker
	subscribers  []chan CountdownUpdate
	subMutex     sync.RWMutex
}

// CountdownConfig holds configuration for countdown service
type CountdownConfig struct {
	UpdateInterval  time.Duration `json:"update_interval"`   // How often to update countdowns
	DisplayFormat   string        `json:"display_format"`    // "days", "days_hours", "full"
	ShowCompleted   bool          `json:"show_completed"`    // Show events that have passed
	MaxCompletedAge time.Duration `json:"max_completed_age"` // How long to keep completed events
	MaxFutureRange  time.Duration `json:"max_future_range"`  // Maximum future range to show
	EnableNotify    bool          `json:"enable_notify"`     // Enable countdown notifications
	NotifyThreshold []int         `json:"notify_threshold"`  // Days before event to notify
}

// CountdownUpdate represents a countdown data update
type CountdownUpdate struct {
	Countdowns []EventCountdown `json:"countdowns"`
	Timestamp  time.Time        `json:"timestamp"`
	Error      error            `json:"error,omitempty"`
}

// EventCountdown represents a countdown to a specific event
type EventCountdown struct {
	Event         BaseballEvent `json:"event"`
	TimeRemaining time.Duration `json:"time_remaining"`
	DaysUntil     int           `json:"days_until"`
	HoursUntil    int           `json:"hours_until"`
	MinutesUntil  int           `json:"minutes_until"`
	IsCompleted   bool          `json:"is_completed"`
	DisplayText   string        `json:"display_text"`
}

// BaseballEvent represents an important baseball event
type BaseballEvent struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Description     string            `json:"description"`
	Date            time.Time         `json:"date"`
	Type            EventType         `json:"type"`
	Priority        EventPriority     `json:"priority"`
	Category        EventCategory     `json:"category"`
	Teams           []string          `json:"teams,omitempty"`    // Associated teams (optional)
	Metadata        map[string]string `json:"metadata,omitempty"` // Additional event data
	IsRecurring     bool              `json:"is_recurring"`
	RecurringConfig *RecurringConfig  `json:"recurring_config,omitempty"`
}

// EventType represents the type of baseball event
type EventType string

const (
	EventTypeSeasonStart    EventType = "season_start"
	EventTypeSeasonEnd      EventType = "season_end"
	EventTypePlayoffsStart  EventType = "playoffs_start"
	EventTypeWorldSeries    EventType = "world_series"
	EventTypeTradeDeadline  EventType = "trade_deadline"
	EventTypeAllStarGame    EventType = "all_star_game"
	EventTypeHallOfFame     EventType = "hall_of_fame"
	EventTypeDraftDay       EventType = "draft_day"
	EventTypeSpringTraining EventType = "spring_training"
	EventTypeArbitration    EventType = "arbitration"
	EventTypeFreeAgency     EventType = "free_agency"
	EventTypeGameStart      EventType = "game_start"
	EventTypeCustom         EventType = "custom"
)

// EventPriority represents the importance level of an event
type EventPriority string

const (
	PriorityHigh   EventPriority = "high"
	PriorityMedium EventPriority = "medium"
	PriorityLow    EventPriority = "low"
)

// EventCategory represents the category of baseball event
type EventCategory string

const (
	CategorySeason      EventCategory = "season"
	CategoryPostseason  EventCategory = "postseason"
	CategoryOffseason   EventCategory = "offseason"
	CategoryGame        EventCategory = "game"
	CategoryMilestone   EventCategory = "milestone"
	CategoryTransaction EventCategory = "transaction"
)

// RecurringConfig represents configuration for recurring events
type RecurringConfig struct {
	Frequency  RecurringFrequency `json:"frequency"`
	Interval   int                `json:"interval"`     // Every N frequency units
	EndDate    *time.Time         `json:"end_date"`     // When to stop recurring
	MaxOccurs  int                `json:"max_occurs"`   // Maximum occurrences
	ByMonth    []time.Month       `json:"by_month"`     // Specific months
	ByWeekday  []time.Weekday     `json:"by_weekday"`   // Specific weekdays
	ByMonthDay []int              `json:"by_month_day"` // Specific days of month
}

// RecurringFrequency represents how often an event recurs
type RecurringFrequency string

const (
	FrequencyDaily   RecurringFrequency = "daily"
	FrequencyWeekly  RecurringFrequency = "weekly"
	FrequencyMonthly RecurringFrequency = "monthly"
	FrequencyYearly  RecurringFrequency = "yearly"
)

// Logger interface for countdown service
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// DefaultCountdownConfig returns default configuration for countdown service
func DefaultCountdownConfig() CountdownConfig {
	return CountdownConfig{
		UpdateInterval:  1 * time.Minute,      // Update every minute
		DisplayFormat:   "days",               // Show days until
		ShowCompleted:   true,                 // Show completed events briefly
		MaxCompletedAge: 24 * time.Hour,       // Keep completed events for 1 day
		MaxFutureRange:  365 * 24 * time.Hour, // Show events up to 1 year ahead
		EnableNotify:    true,                 // Enable notifications
		NotifyThreshold: []int{30, 7, 1},      // Notify at 30, 7, and 1 days before
	}
}

// NewCountdownService creates a new countdown service
func NewCountdownService(calendar *EventCalendar, config CountdownConfig, logger Logger) *CountdownService {
	return &CountdownService{
		calendar:    calendar,
		config:      config,
		logger:      logger,
		stopChan:    make(chan struct{}),
		subscribers: make([]chan CountdownUpdate, 0),
	}
}

// Start begins the countdown service
func (cs *CountdownService) Start(ctx context.Context) error {
	cs.mutex.Lock()
	defer cs.mutex.Unlock()

	if cs.isRunning {
		return fmt.Errorf("countdown service already running")
	}

	cs.isRunning = true
	cs.logger.Info("Starting countdown service")

	// Start the update ticker
	cs.updateTicker = time.NewTicker(cs.config.UpdateInterval)

	// Start the update loop
	go cs.updateLoop(ctx)

	return nil
}

// Stop halts the countdown service
func (cs *CountdownService) Stop() error {
	cs.mutex.Lock()
	defer cs.mutex.Unlock()

	if !cs.isRunning {
		return nil
	}

	cs.logger.Info("Stopping countdown service")
	cs.isRunning = false

	if cs.updateTicker != nil {
		cs.updateTicker.Stop()
	}

	close(cs.stopChan)
	return nil
}

// Subscribe adds a subscriber for countdown updates
func (cs *CountdownService) Subscribe() chan CountdownUpdate {
	cs.subMutex.Lock()
	defer cs.subMutex.Unlock()

	ch := make(chan CountdownUpdate, 10)
	cs.subscribers = append(cs.subscribers, ch)
	cs.logger.Debug("New countdown subscriber added, total: %d", len(cs.subscribers))

	return ch
}

// Unsubscribe removes a subscriber
func (cs *CountdownService) Unsubscribe(ch chan CountdownUpdate) {
	cs.subMutex.Lock()
	defer cs.subMutex.Unlock()

	for i, sub := range cs.subscribers {
		if sub == ch {
			close(ch)
			cs.subscribers = append(cs.subscribers[:i], cs.subscribers[i+1:]...)
			cs.logger.Debug("Countdown subscriber removed, total: %d", len(cs.subscribers))
			break
		}
	}
}

// GetActiveCountdowns returns current active countdown events
func (cs *CountdownService) GetActiveCountdowns() ([]EventCountdown, error) {
	events, err := cs.calendar.GetUpcomingEvents(time.Now(), cs.config.MaxFutureRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get upcoming events: %v", err)
	}

	// Also get recently completed events if configured
	if cs.config.ShowCompleted {
		completedEvents, err := cs.calendar.GetRecentEvents(time.Now(), cs.config.MaxCompletedAge)
		if err != nil {
			cs.logger.Warn("Failed to get recent events: %v", err)
		} else {
			events = append(events, completedEvents...)
		}
	}

	var countdowns []EventCountdown
	now := time.Now()

	for _, event := range events {
		countdown := cs.calculateCountdown(event, now)
		countdowns = append(countdowns, countdown)
	}

	return countdowns, nil
}

// AddEvent adds a new event to track
func (cs *CountdownService) AddEvent(event BaseballEvent) error {
	return cs.calendar.AddEvent(event)
}

// RemoveEvent removes an event from tracking
func (cs *CountdownService) RemoveEvent(eventID string) error {
	return cs.calendar.RemoveEvent(eventID)
}

// updateLoop is the main update loop for the countdown service
func (cs *CountdownService) updateLoop(ctx context.Context) {
	defer cs.logger.Info("Countdown service update loop stopped")

	// Send initial update
	cs.sendUpdate()

	for {
		select {
		case <-ctx.Done():
			return
		case <-cs.stopChan:
			return
		case <-cs.updateTicker.C:
			cs.sendUpdate()
		}
	}
}

// sendUpdate calculates and sends countdown updates to all subscribers
func (cs *CountdownService) sendUpdate() {
	countdowns, err := cs.GetActiveCountdowns()

	update := CountdownUpdate{
		Countdowns: countdowns,
		Timestamp:  time.Now(),
		Error:      err,
	}

	if err != nil {
		cs.logger.Error("Failed to get active countdowns: %v", err)
	} else {
		cs.logger.Debug("Sending countdown update with %d events", len(countdowns))
	}

	cs.notifySubscribers(update)
}

// notifySubscribers sends updates to all registered subscribers
func (cs *CountdownService) notifySubscribers(update CountdownUpdate) {
	cs.subMutex.RLock()
	defer cs.subMutex.RUnlock()

	for _, subscriber := range cs.subscribers {
		select {
		case subscriber <- update:
		default:
			cs.logger.Warn("Countdown subscriber channel full, dropping update")
		}
	}
}

// calculateCountdown calculates countdown information for a specific event
func (cs *CountdownService) calculateCountdown(event BaseballEvent, now time.Time) EventCountdown {
	timeRemaining := event.Date.Sub(now)
	isCompleted := timeRemaining <= 0

	// Convert to absolute values for completed events
	if isCompleted {
		timeRemaining = -timeRemaining
	}

	days := int(timeRemaining.Hours() / 24)
	hours := int(timeRemaining.Hours()) % 24
	minutes := int(timeRemaining.Minutes()) % 60

	countdown := EventCountdown{
		Event:         event,
		TimeRemaining: timeRemaining,
		DaysUntil:     days,
		HoursUntil:    hours,
		MinutesUntil:  minutes,
		IsCompleted:   isCompleted,
	}

	countdown.DisplayText = cs.formatDisplayText(countdown)

	return countdown
}

// formatDisplayText creates human-readable countdown text
func (cs *CountdownService) formatDisplayText(countdown EventCountdown) string {
	event := countdown.Event

	if countdown.IsCompleted {
		switch cs.config.DisplayFormat {
		case "full":
			return fmt.Sprintf("%s ended %dd %dh ago", event.Name, countdown.DaysUntil, countdown.HoursUntil)
		case "days_hours":
			if countdown.DaysUntil > 0 {
				return fmt.Sprintf("%s ended %dd %dh ago", event.Name, countdown.DaysUntil, countdown.HoursUntil)
			}
			return fmt.Sprintf("%s ended %dh ago", event.Name, countdown.HoursUntil)
		default: // "days"
			if countdown.DaysUntil > 0 {
				return fmt.Sprintf("%s ended %d days ago", event.Name, countdown.DaysUntil)
			}
			return fmt.Sprintf("%s ended today", event.Name)
		}
	}

	// Format future events
	switch cs.config.DisplayFormat {
	case "full":
		return fmt.Sprintf("%s in %dd %dh %dm", event.Name, countdown.DaysUntil, countdown.HoursUntil, countdown.MinutesUntil)
	case "days_hours":
		if countdown.DaysUntil > 0 {
			return fmt.Sprintf("%s in %dd %dh", event.Name, countdown.DaysUntil, countdown.HoursUntil)
		} else if countdown.HoursUntil > 0 {
			return fmt.Sprintf("%s in %dh %dm", event.Name, countdown.HoursUntil, countdown.MinutesUntil)
		}
		return fmt.Sprintf("%s in %dm", event.Name, countdown.MinutesUntil)
	default: // "days"
		if countdown.DaysUntil > 0 {
			return fmt.Sprintf("%s in %d days", event.Name, countdown.DaysUntil)
		} else if countdown.HoursUntil > 0 {
			return fmt.Sprintf("%s today", event.Name)
		}
		return fmt.Sprintf("%s starting soon", event.Name)
	}
}

// IsRunning returns whether the service is currently running
func (cs *CountdownService) IsRunning() bool {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()
	return cs.isRunning
}

// GetConfig returns the current service configuration
func (cs *CountdownService) GetConfig() CountdownConfig {
	return cs.config
}

// UpdateConfig updates the service configuration
func (cs *CountdownService) UpdateConfig(config CountdownConfig) {
	cs.config = config

	// Update ticker if running
	if cs.isRunning && cs.updateTicker != nil {
		cs.updateTicker.Stop()
		cs.updateTicker = time.NewTicker(config.UpdateInterval)
	}

	cs.logger.Info("Countdown service configuration updated")
}
