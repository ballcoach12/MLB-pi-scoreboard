package events

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// EventCalendar manages a calendar of important baseball events
type EventCalendar struct {
	events   map[string]BaseballEvent
	config   CalendarConfig
	logger   Logger
	mutex    sync.RWMutex
	filePath string
}

// CalendarConfig holds configuration for the event calendar
type CalendarConfig struct {
	CalendarFile    string        `json:"calendar_file"`    // Path to calendar JSON file
	AutoSave        bool          `json:"auto_save"`        // Automatically save changes
	LoadDefaults    bool          `json:"load_defaults"`    // Load default MLB events
	BackupEnabled   bool          `json:"backup_enabled"`   // Enable calendar backups
	BackupInterval  time.Duration `json:"backup_interval"`  // How often to backup
	BackupRetention int           `json:"backup_retention"` // Number of backups to keep
	ValidateEvents  bool          `json:"validate_events"`  // Validate event data
	TimeZone        string        `json:"timezone"`         // Default timezone for events
}

// CalendarData represents the structure of the calendar JSON file
type CalendarData struct {
	Version    string            `json:"version"`
	LastUpdate time.Time         `json:"last_update"`
	Events     []BaseballEvent   `json:"events"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// DefaultCalendarConfig returns default configuration for event calendar
func DefaultCalendarConfig() CalendarConfig {
	return CalendarConfig{
		CalendarFile:    "configs/baseball_calendar.json",
		AutoSave:        true,
		LoadDefaults:    true,
		BackupEnabled:   true,
		BackupInterval:  24 * time.Hour, // Daily backups
		BackupRetention: 7,              // Keep 7 backups
		ValidateEvents:  true,
		TimeZone:        "America/New_York", // MLB headquarters timezone
	}
}

// NewEventCalendar creates a new event calendar
func NewEventCalendar(config CalendarConfig, logger Logger) (*EventCalendar, error) {
	calendar := &EventCalendar{
		events:   make(map[string]BaseballEvent),
		config:   config,
		logger:   logger,
		filePath: config.CalendarFile,
	}

	// Load existing calendar or create default
	if err := calendar.load(); err != nil {
		logger.Warn("Failed to load calendar, creating new one: %v", err)
		if config.LoadDefaults {
			calendar.loadDefaultEvents()
		}
	}

	return calendar, nil
}

// AddEvent adds a new event to the calendar
func (ec *EventCalendar) AddEvent(event BaseballEvent) error {
	ec.mutex.Lock()
	defer ec.mutex.Unlock()

	// Validate event if enabled
	if ec.config.ValidateEvents {
		if err := ec.validateEvent(event); err != nil {
			return fmt.Errorf("event validation failed: %v", err)
		}
	}

	// Generate ID if not provided
	if event.ID == "" {
		event.ID = ec.generateEventID(event)
	}

	ec.events[event.ID] = event
	ec.logger.Debug("Added event: %s (%s)", event.Name, event.ID)

	// Auto-save if enabled
	if ec.config.AutoSave {
		return ec.save()
	}

	return nil
}

// RemoveEvent removes an event from the calendar
func (ec *EventCalendar) RemoveEvent(eventID string) error {
	ec.mutex.Lock()
	defer ec.mutex.Unlock()

	if _, exists := ec.events[eventID]; !exists {
		return fmt.Errorf("event not found: %s", eventID)
	}

	delete(ec.events, eventID)
	ec.logger.Debug("Removed event: %s", eventID)

	// Auto-save if enabled
	if ec.config.AutoSave {
		return ec.save()
	}

	return nil
}

// UpdateEvent updates an existing event
func (ec *EventCalendar) UpdateEvent(event BaseballEvent) error {
	ec.mutex.Lock()
	defer ec.mutex.Unlock()

	if _, exists := ec.events[event.ID]; !exists {
		return fmt.Errorf("event not found: %s", event.ID)
	}

	// Validate event if enabled
	if ec.config.ValidateEvents {
		if err := ec.validateEvent(event); err != nil {
			return fmt.Errorf("event validation failed: %v", err)
		}
	}

	ec.events[event.ID] = event
	ec.logger.Debug("Updated event: %s", event.ID)

	// Auto-save if enabled
	if ec.config.AutoSave {
		return ec.save()
	}

	return nil
}

// GetEvent retrieves a specific event by ID
func (ec *EventCalendar) GetEvent(eventID string) (BaseballEvent, error) {
	ec.mutex.RLock()
	defer ec.mutex.RUnlock()

	event, exists := ec.events[eventID]
	if !exists {
		return BaseballEvent{}, fmt.Errorf("event not found: %s", eventID)
	}

	return event, nil
}

// GetAllEvents returns all events in the calendar
func (ec *EventCalendar) GetAllEvents() []BaseballEvent {
	ec.mutex.RLock()
	defer ec.mutex.RUnlock()

	events := make([]BaseballEvent, 0, len(ec.events))
	for _, event := range ec.events {
		events = append(events, event)
	}

	// Sort by date
	sort.Slice(events, func(i, j int) bool {
		return events[i].Date.Before(events[j].Date)
	})

	return events
}

// GetUpcomingEvents returns events within the specified future time range
func (ec *EventCalendar) GetUpcomingEvents(from time.Time, duration time.Duration) ([]BaseballEvent, error) {
	ec.mutex.RLock()
	defer ec.mutex.RUnlock()

	to := from.Add(duration)
	var upcomingEvents []BaseballEvent

	for _, event := range ec.events {
		if event.Date.After(from) && event.Date.Before(to) {
			upcomingEvents = append(upcomingEvents, event)
		}
	}

	// Sort by date
	sort.Slice(upcomingEvents, func(i, j int) bool {
		return upcomingEvents[i].Date.Before(upcomingEvents[j].Date)
	})

	return upcomingEvents, nil
}

// GetRecentEvents returns events within the specified past time range
func (ec *EventCalendar) GetRecentEvents(from time.Time, duration time.Duration) ([]BaseballEvent, error) {
	ec.mutex.RLock()
	defer ec.mutex.RUnlock()

	to := from.Add(-duration)
	var recentEvents []BaseballEvent

	for _, event := range ec.events {
		if event.Date.Before(from) && event.Date.After(to) {
			recentEvents = append(recentEvents, event)
		}
	}

	// Sort by date (most recent first)
	sort.Slice(recentEvents, func(i, j int) bool {
		return recentEvents[i].Date.After(recentEvents[j].Date)
	})

	return recentEvents, nil
}

// GetEventsByType returns all events of a specific type
func (ec *EventCalendar) GetEventsByType(eventType EventType) []BaseballEvent {
	ec.mutex.RLock()
	defer ec.mutex.RUnlock()

	var events []BaseballEvent
	for _, event := range ec.events {
		if event.Type == eventType {
			events = append(events, event)
		}
	}

	// Sort by date
	sort.Slice(events, func(i, j int) bool {
		return events[i].Date.Before(events[j].Date)
	})

	return events
}

// GetEventsByCategory returns all events in a specific category
func (ec *EventCalendar) GetEventsByCategory(category EventCategory) []BaseballEvent {
	ec.mutex.RLock()
	defer ec.mutex.RUnlock()

	var events []BaseballEvent
	for _, event := range ec.events {
		if event.Category == category {
			events = append(events, event)
		}
	}

	// Sort by date
	sort.Slice(events, func(i, j int) bool {
		return events[i].Date.Before(events[j].Date)
	})

	return events
}

// Save saves the calendar to file
func (ec *EventCalendar) Save() error {
	ec.mutex.RLock()
	defer ec.mutex.RUnlock()

	return ec.save()
}

// Load reloads the calendar from file
func (ec *EventCalendar) Load() error {
	ec.mutex.Lock()
	defer ec.mutex.Unlock()

	return ec.load()
}

// save saves the calendar to file (internal, requires lock)
func (ec *EventCalendar) save() error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(ec.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %v", err)
	}

	// Create backup if enabled
	if ec.config.BackupEnabled {
		if err := ec.createBackup(); err != nil {
			ec.logger.Warn("Failed to create backup: %v", err)
		}
	}

	// Prepare calendar data
	events := make([]BaseballEvent, 0, len(ec.events))
	for _, event := range ec.events {
		events = append(events, event)
	}

	calendarData := CalendarData{
		Version:    "1.0",
		LastUpdate: time.Now(),
		Events:     events,
		Metadata: map[string]string{
			"created_by": "MLB LED Scoreboard",
			"timezone":   ec.config.TimeZone,
		},
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(calendarData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal calendar data: %v", err)
	}

	// Write to file
	if err := ioutil.WriteFile(ec.filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write calendar file: %v", err)
	}

	ec.logger.Debug("Calendar saved to %s with %d events", ec.filePath, len(events))
	return nil
}

// load loads the calendar from file (internal, requires lock)
func (ec *EventCalendar) load() error {
	// Check if file exists
	if _, err := os.Stat(ec.filePath); os.IsNotExist(err) {
		return fmt.Errorf("calendar file does not exist: %s", ec.filePath)
	}

	// Read file
	data, err := ioutil.ReadFile(ec.filePath)
	if err != nil {
		return fmt.Errorf("failed to read calendar file: %v", err)
	}

	// Unmarshal JSON
	var calendarData CalendarData
	if err := json.Unmarshal(data, &calendarData); err != nil {
		return fmt.Errorf("failed to unmarshal calendar data: %v", err)
	}

	// Load events into map
	ec.events = make(map[string]BaseballEvent)
	for _, event := range calendarData.Events {
		ec.events[event.ID] = event
	}

	ec.logger.Info("Calendar loaded from %s with %d events", ec.filePath, len(calendarData.Events))
	return nil
}

// createBackup creates a backup of the current calendar file
func (ec *EventCalendar) createBackup() error {
	if _, err := os.Stat(ec.filePath); os.IsNotExist(err) {
		return nil // Nothing to backup
	}

	timestamp := time.Now().Format("20060102-150405")
	backupPath := fmt.Sprintf("%s.backup.%s", ec.filePath, timestamp)

	// Copy current file to backup
	input, err := ioutil.ReadFile(ec.filePath)
	if err != nil {
		return fmt.Errorf("failed to read calendar file for backup: %v", err)
	}

	if err := ioutil.WriteFile(backupPath, input, 0644); err != nil {
		return fmt.Errorf("failed to write backup file: %v", err)
	}

	ec.logger.Debug("Calendar backup created: %s", backupPath)

	// Clean up old backups
	return ec.cleanupBackups()
}

// cleanupBackups removes old backup files
func (ec *EventCalendar) cleanupBackups() error {
	dir := filepath.Dir(ec.filePath)
	baseFile := filepath.Base(ec.filePath)

	entries, err := ioutil.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("failed to read directory: %v", err)
	}

	var backups []os.FileInfo
	backupPrefix := baseFile + ".backup."

	// Find all backup files
	for _, entry := range entries {
		if !entry.IsDir() && len(entry.Name()) > len(backupPrefix) && entry.Name()[:len(backupPrefix)] == backupPrefix {
			backups = append(backups, entry)
		}
	}

	// Sort by modification time (newest first)
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].ModTime().After(backups[j].ModTime())
	})

	// Remove excess backups
	if len(backups) > ec.config.BackupRetention {
		for i := ec.config.BackupRetention; i < len(backups); i++ {
			backupPath := filepath.Join(dir, backups[i].Name())
			if err := os.Remove(backupPath); err != nil {
				ec.logger.Warn("Failed to remove old backup %s: %v", backupPath, err)
			} else {
				ec.logger.Debug("Removed old backup: %s", backupPath)
			}
		}
	}

	return nil
}

// loadDefaultEvents loads a set of default MLB events
func (ec *EventCalendar) loadDefaultEvents() {
	now := time.Now()
	year := now.Year()

	// If we're past mid-season, look at next year's events too
	if now.Month() >= time.July {
		ec.loadYearEvents(year + 1)
	}
	ec.loadYearEvents(year)

	ec.logger.Info("Loaded default MLB events for %d", year)
}

// loadYearEvents loads events for a specific year
func (ec *EventCalendar) loadYearEvents(year int) {
	// Standard MLB season events (approximate dates - would be updated with real dates)
	events := []BaseballEvent{
		{
			ID:          fmt.Sprintf("spring_training_%d", year),
			Name:        fmt.Sprintf("%d Spring Training", year),
			Description: "MLB Spring Training begins",
			Date:        time.Date(year, time.February, 15, 0, 0, 0, 0, time.UTC),
			Type:        EventTypeSpringTraining,
			Priority:    PriorityMedium,
			Category:    CategorySeason,
		},
		{
			ID:          fmt.Sprintf("season_start_%d", year),
			Name:        fmt.Sprintf("%d MLB Season", year),
			Description: "Regular season begins",
			Date:        time.Date(year, time.March, 28, 0, 0, 0, 0, time.UTC), // Opening Day
			Type:        EventTypeSeasonStart,
			Priority:    PriorityHigh,
			Category:    CategorySeason,
		},
		{
			ID:          fmt.Sprintf("trade_deadline_%d", year),
			Name:        fmt.Sprintf("%d Trade Deadline", year),
			Description: "MLB Trade Deadline",
			Date:        time.Date(year, time.July, 30, 16, 0, 0, 0, time.UTC), // 4 PM ET
			Type:        EventTypeTradeDeadline,
			Priority:    PriorityHigh,
			Category:    CategoryTransaction,
		},
		{
			ID:          fmt.Sprintf("all_star_game_%d", year),
			Name:        fmt.Sprintf("%d All-Star Game", year),
			Description: "MLB All-Star Game",
			Date:        time.Date(year, time.July, 16, 20, 0, 0, 0, time.UTC), // Mid-July
			Type:        EventTypeAllStarGame,
			Priority:    PriorityHigh,
			Category:    CategorySeason,
		},
		{
			ID:          fmt.Sprintf("season_end_%d", year),
			Name:        fmt.Sprintf("%d Regular Season End", year),
			Description: "Regular season ends",
			Date:        time.Date(year, time.October, 1, 0, 0, 0, 0, time.UTC),
			Type:        EventTypeSeasonEnd,
			Priority:    PriorityMedium,
			Category:    CategorySeason,
		},
		{
			ID:          fmt.Sprintf("playoffs_start_%d", year),
			Name:        fmt.Sprintf("%d MLB Playoffs", year),
			Description: "MLB Playoffs begin",
			Date:        time.Date(year, time.October, 3, 0, 0, 0, 0, time.UTC),
			Type:        EventTypePlayoffsStart,
			Priority:    PriorityHigh,
			Category:    CategoryPostseason,
		},
		{
			ID:          fmt.Sprintf("world_series_%d", year),
			Name:        fmt.Sprintf("%d World Series", year),
			Description: "World Series begins",
			Date:        time.Date(year, time.October, 24, 20, 0, 0, 0, time.UTC), // Game 1
			Type:        EventTypeWorldSeries,
			Priority:    PriorityHigh,
			Category:    CategoryPostseason,
		},
		{
			ID:          fmt.Sprintf("hall_of_fame_%d", year),
			Name:        fmt.Sprintf("%d Hall of Fame Induction", year),
			Description: "Baseball Hall of Fame Induction Ceremony",
			Date:        time.Date(year, time.July, 21, 13, 30, 0, 0, time.UTC), // Late July
			Type:        EventTypeHallOfFame,
			Priority:    PriorityMedium,
			Category:    CategoryMilestone,
		},
	}

	for _, event := range events {
		ec.events[event.ID] = event
	}
}

// validateEvent validates an event's data
func (ec *EventCalendar) validateEvent(event BaseballEvent) error {
	if event.Name == "" {
		return fmt.Errorf("event name is required")
	}

	if event.Date.IsZero() {
		return fmt.Errorf("event date is required")
	}

	if event.Type == "" {
		return fmt.Errorf("event type is required")
	}

	if event.Category == "" {
		return fmt.Errorf("event category is required")
	}

	if event.Priority == "" {
		return fmt.Errorf("event priority is required")
	}

	return nil
}

// generateEventID generates a unique ID for an event
func (ec *EventCalendar) generateEventID(event BaseballEvent) string {
	// Simple ID generation based on name and date
	base := fmt.Sprintf("%s_%s",
		event.Type,
		event.Date.Format("2006_01_02"))

	// Ensure uniqueness
	id := base
	counter := 1
	for {
		if _, exists := ec.events[id]; !exists {
			break
		}
		id = fmt.Sprintf("%s_%d", base, counter)
		counter++
	}

	return id
}

// GetEventCount returns the total number of events in the calendar
func (ec *EventCalendar) GetEventCount() int {
	ec.mutex.RLock()
	defer ec.mutex.RUnlock()
	return len(ec.events)
}
