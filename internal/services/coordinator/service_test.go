package coordinator

import (
	"context"
	"testing"
	"time"

	"mlb-led-scoreboard/test/mocks"
)

func TestNewService(t *testing.T) {
	logger := mocks.NewLogger()
	dataSvc := &mocks.DataServiceMock{}
	
	config := DefaultConfig()
	
	svc, err := NewService(dataSvc, config, logger)
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}
	
	if svc == nil {
		t.Fatal("NewService returned nil")
	}
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()
	
	if config.Intervals.LiveGames <= 0 {
		t.Error("Default live games interval should be positive")
	}
	
	if config.Retry.MaxRetries <= 0 {
		t.Error("Default max retries should be positive")
	}
	
	if config.Performance.MaxWorkers <= 0 {
		t.Error("Default max workers should be positive")
	}
}

func TestServiceLifecycle(t *testing.T) {
	logger := mocks.NewLogger()
	dataSvc := &mocks.DataServiceMock{}
	config := DefaultConfig()
	
	svc, err := NewService(dataSvc, config, logger)
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}
	
	ctx := context.Background()
	
	// Start service
	err = svc.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start service: %v", err)
	}
	
	if !svc.IsRunning() {
		t.Error("Service should be running after Start()")
	}
	
	// Wait briefly
	time.Sleep(100 * time.Millisecond)
	
	// Stop service
	err = svc.Stop(ctx)
	if err != nil {
		t.Fatalf("Failed to stop service: %v", err)
	}
	
	if svc.IsRunning() {
		t.Error("Service should not be running after Stop()")
	}
}

func TestPauseResume(t *testing.T) {
	logger := mocks.NewLogger()
	dataSvc := &mocks.DataServiceMock{}
	config := DefaultConfig()
	
	svc, err := NewService(dataSvc, config, logger)
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}
	
	ctx := context.Background()
	svc.Start(ctx)
	defer svc.Stop(ctx)
	
	// Pause
	svc.Pause()
	if !svc.IsPaused() {
		t.Error("Service should be paused after Pause()")
	}
	
	// Resume
	svc.Resume()
	if svc.IsPaused() {
		t.Error("Service should not be paused after Resume()")
	}
}

func TestUpdateStats(t *testing.T) {
	logger := mocks.NewLogger()
	dataSvc := &mocks.DataServiceMock{}
	config := DefaultConfig()
	
	svc, err := NewService(dataSvc, config, logger)
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}
	
	// Get stats (should not panic even when service not started)
	stats := svc.GetUpdateStats()
	if stats == nil {
		t.Fatal("GetUpdateStats returned nil")
	}
}

func TestUpdateIntervals(t *testing.T) {
	config := DefaultConfig()
	
	intervals := []struct {
		name     string
		duration time.Duration
	}{
		{"LiveGames", config.Intervals.LiveGames},
		{"Pregame", config.Intervals.Pregame},
		{"Standings", config.Intervals.Standings},
		{"News", config.Intervals.News},
		{"Weather", config.Intervals.Weather},
	}
	
	for _, interval := range intervals {
		if interval.duration <= 0 {
			t.Errorf("%s interval should be positive, got %v", interval.name, interval.duration)
		}
	}
}
