package main

import (
	"context"
	"fmt"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/display/renderers"
	"mlb-led-scoreboard/internal/logger"
	"mlb-led-scoreboard/internal/services/events"
)

func main() {
	fmt.Println("=== MLB Event Countdown System Test ===")

	// Initialize logger
	log := logger.New(logger.Config{
		Level:     "DEBUG",
		JSONMode:  false,
		Component: "countdown-test",
	})

	// Test event calendar
	log.Info("Testing event calendar...")

	calendarConfig := events.DefaultCalendarConfig()
	calendarConfig.CalendarFile = "test_calendar.json"
	calendarConfig.LoadDefaults = true

	calendar, err := events.NewEventCalendar(calendarConfig, log)
	if err != nil {
		log.Error("Failed to create event calendar: %v", err)
		return
	}

	// Add some test events
	now := time.Now()
	testEvents := []events.BaseballEvent{
		{
			ID:          "test_upcoming",
			Name:        "Test Upcoming Event",
			Description: "A test event happening soon",
			Date:        now.Add(3 * 24 * time.Hour), // 3 days from now
			Type:        events.EventTypeSeasonStart,
			Priority:    events.PriorityHigh,
			Category:    events.CategorySeason,
		},
		{
			ID:          "test_today",
			Name:        "Test Today Event",
			Description: "An event happening today",
			Date:        now.Add(4 * time.Hour), // 4 hours from now
			Type:        events.EventTypeGameStart,
			Priority:    events.PriorityMedium,
			Category:    events.CategoryGame,
		},
		{
			ID:          "test_recent",
			Name:        "Test Recent Event",
			Description: "An event that recently happened",
			Date:        now.Add(-2 * time.Hour), // 2 hours ago
			Type:        events.EventTypeWorldSeries,
			Priority:    events.PriorityHigh,
			Category:    events.CategoryPostseason,
		},
	}

	for _, event := range testEvents {
		if err := calendar.AddEvent(event); err != nil {
			log.Error("Failed to add test event %s: %v", event.ID, err)
		} else {
			log.Info("Added test event: %s", event.Name)
		}
	}

	log.Info("Calendar now has %d events", calendar.GetEventCount())

	// Test countdown service
	log.Info("Testing countdown service...")

	countdownConfig := events.DefaultCountdownConfig()
	countdownConfig.UpdateInterval = 5 * time.Second // Fast updates for testing
	countdownConfig.ShowCompleted = true

	countdownService := events.NewCountdownService(calendar, countdownConfig, log)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := countdownService.Start(ctx); err != nil {
		log.Error("Failed to start countdown service: %v", err)
		return
	}

	// Subscribe to countdown updates
	updateChan := countdownService.Subscribe()
	defer countdownService.Unsubscribe(updateChan)

	// Test display (in emulation mode)
	log.Info("Testing countdown display...")

	displayConfig := display.DisplayConfig{
		Width:         64,
		Height:        32,
		Emulation:     true,
		ConsoleOutput: true,
		Brightness:    100,
		EmulationFile: "countdown_test.png",
	}

	displayService, err := display.NewService(displayConfig, log)
	if err != nil {
		log.Error("Failed to create display service: %v", err)
		return
	}

	if err := displayService.Initialize(); err != nil {
		log.Error("Failed to initialize display service: %v", err)
		return
	}

	// Create countdown renderer
	rendererConfig := renderers.DefaultCountdownRenderConfig()
	rendererConfig.DisplayDuration = 3 * time.Second // Fast rotation for testing
	rendererConfig.CompactMode = true                // Use compact mode for small display

	countdownRenderer := renderers.NewCountdownRenderer(
		displayService.GetDisplay(),
		countdownService,
		rendererConfig,
		log,
	)

	if err := countdownRenderer.Start(ctx); err != nil {
		log.Error("Failed to start countdown renderer: %v", err)
		return
	}

	// Monitor countdown updates
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case update := <-updateChan:
				if update.Error != nil {
					log.Error("Countdown update error: %v", update.Error)
					continue
				}

				log.Info("Received countdown update with %d events:", len(update.Countdowns))
				for i, countdown := range update.Countdowns {
					if i >= 5 { // Limit output
						break
					}
					status := "upcoming"
					if countdown.IsCompleted {
						status = "completed"
					}
					log.Info("  %s: %s (%s)", countdown.Event.Name, countdown.DisplayText, status)
				}
			}
		}
	}()

	log.Info("Countdown system test running... (will run for 30 seconds)")
	log.Info("Check countdown_test.png for display output")

	// Let it run until context expires
	<-ctx.Done()

	// Cleanup
	if err := countdownRenderer.Stop(); err != nil {
		log.Error("Failed to stop countdown renderer: %v", err)
	}

	if err := countdownService.Stop(); err != nil {
		log.Error("Failed to stop countdown service: %v", err)
	}

	if err := displayService.Close(); err != nil {
		log.Error("Failed to close display service: %v", err)
	}

	log.Info("Countdown system test completed successfully!")
}
