package scheduler

import (
	"context"
	"testing"
	"time"

	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/test/fixtures"
	"mlb-led-scoreboard/test/mocks"
)

func TestNewService(t *testing.T) {
	logger := mocks.NewLogger()

	config := Config{
		UpdateInterval:      10 * time.Second,
		RotationDuration:    30 * time.Second,
		PreferredMultiplier: 2.0,
	}

	svc := NewService(config, logger)
	if svc == nil {
		t.Fatal("NewService returned nil")
	}

	if svc.config.UpdateInterval != config.UpdateInterval {
		t.Errorf("Expected update interval %v, got %v", config.UpdateInterval, svc.config.UpdateInterval)
	}
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config.UpdateInterval <= 0 {
		t.Error("Default update interval should be positive")
	}

	if config.RotationDuration <= 0 {
		t.Error("Default rotation duration should be positive")
	}

	if config.PreferredMultiplier <= 0 {
		t.Error("Default preferred multiplier should be positive")
	}

	if config.Mode == "" {
		t.Error("Default mode should not be empty")
	}
}

func TestServiceStartStop(t *testing.T) {
	logger := mocks.NewLogger()
	config := DefaultConfig()
	config.UpdateInterval = 100 * time.Millisecond

	svc := NewService(config, logger)

	ctx := context.Background()

	// Start service
	err := svc.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start service: %v", err)
	}

	// Service should be running
	if !svc.IsRunning() {
		t.Error("Service should be running after Start()")
	}

	// Stop service
	err = svc.Stop(ctx)
	if err != nil {
		t.Fatalf("Failed to stop service: %v", err)
	}

	// Service should not be running
	if svc.IsRunning() {
		t.Error("Service should not be running after Stop()")
	}
}

func TestGameRotation(t *testing.T) {
	logger := mocks.NewLogger()
	config := DefaultConfig()
	config.RotationDuration = 100 * time.Millisecond

	svc := NewService(config, logger)

	// Add some test games
	games := fixtures.SampleGames()
	for _, game := range games {
		svc.AddGame(game)
	}

	// Get first game
	game1 := svc.GetCurrentGame()
	if game1 == nil {
		t.Fatal("GetCurrentGame returned nil")
	}

	// Wait for rotation
	time.Sleep(150 * time.Millisecond)

	// Next should be called
	svc.Next()

	game2 := svc.GetCurrentGame()
	if game2 == nil {
		t.Fatal("GetCurrentGame returned nil after Next()")
	}

	// Games should be different (unless only one game)
	if len(games) > 1 && game1.ID == game2.ID {
		t.Error("Expected different game after Next(), got same game")
	}
}

func TestModeSwitch(t *testing.T) {
	logger := mocks.NewLogger()
	config := DefaultConfig()
	config.Mode = ModeAuto

	svc := NewService(config, logger)

	// Switch to games only mode
	svc.SetMode(ModeGamesOnly)
	if svc.GetMode() != ModeGamesOnly {
		t.Errorf("Expected mode %s, got %s", ModeGamesOnly, svc.GetMode())
	}

	// Switch to standings mode
	svc.SetMode(ModeStandingsOnly)
	if svc.GetMode() != ModeStandingsOnly {
		t.Errorf("Expected mode %s, got %s", ModeStandingsOnly, svc.GetMode())
	}
}

func TestPauseResume(t *testing.T) {
	logger := mocks.NewLogger()
	config := DefaultConfig()

	svc := NewService(config, logger)

	ctx := context.Background()
	svc.Start(ctx)
	defer svc.Stop(ctx)

	// Pause rotation
	svc.Pause()
	if !svc.IsPaused() {
		t.Error("Service should be paused after Pause()")
	}

	// Resume rotation
	svc.Resume()
	if svc.IsPaused() {
		t.Error("Service should not be paused after Resume()")
	}
}

func TestPreferredTeamPriority(t *testing.T) {
	logger := mocks.NewLogger()
	config := DefaultConfig()
	config.PreferredTeams = []string{"NYY", "BOS"}
	config.PreferredMultiplier = 2.0

	svc := NewService(config, logger)

	// Add games with preferred teams
	yankees := fixtures.SampleLiveGame()
	yankees.HomeTeam.Abbreviation = "NYY"

	otherGame := fixtures.SampleLiveGame()
	otherGame.ID = "other-game"
	otherGame.HomeTeam.Abbreviation = "LAD"
	otherGame.AwayTeam.Abbreviation = "SF"

	svc.AddGame(yankees)
	svc.AddGame(otherGame)

	// Get rotation duration for preferred team
	yankeesDuration := svc.GetDisplayDuration(yankees)
	otherDuration := svc.GetDisplayDuration(otherGame)

	// Preferred team should get longer display time
	if yankeesDuration <= otherDuration {
		t.Errorf("Preferred team duration (%v) should be > non-preferred (%v)",
			yankeesDuration, otherDuration)
	}
}

func TestUpdateSchedule(t *testing.T) {
	logger := mocks.NewLogger()
	config := DefaultConfig()

	svc := NewService(config, logger)

	// Get update schedule
	schedule := svc.GetUpdateSchedule()
	if schedule == nil {
		t.Fatal("GetUpdateSchedule returned nil")
	}

	// Should have entries for different update types
	expectedTypes := []string{"games", "standings", "news", "weather"}
	for _, updateType := range expectedTypes {
		if _, ok := schedule[updateType]; !ok {
			t.Errorf("Update schedule missing type: %s", updateType)
		}
	}
}

func TestGetCurrentDisplay(t *testing.T) {
	logger := mocks.NewLogger()
	config := DefaultConfig()
	config.Mode = ModeGamesOnly

	svc := NewService(config, logger)

	// Add a game
	game := fixtures.SampleLiveGame()
	svc.AddGame(game)

	// Get current display
	display := svc.GetCurrentDisplay()
	if display == nil {
		t.Fatal("GetCurrentDisplay returned nil")
	}

	// Should be a game in games-only mode
	if display.Type != "game" {
		t.Errorf("Expected display type 'game', got '%s'", display.Type)
	}
}

func TestNavigationControls(t *testing.T) {
	logger := mocks.NewLogger()
	config := DefaultConfig()

	svc := NewService(config, logger)

	// Add multiple games
	for _, game := range fixtures.SampleGames() {
		svc.AddGame(game)
	}

	// Get first game
	game1 := svc.GetCurrentGame()

	// Navigate to next
	svc.Next()
	game2 := svc.GetCurrentGame()

	if game1.ID == game2.ID {
		t.Error("Expected different game after Next()")
	}

	// Navigate to previous
	svc.Previous()
	game3 := svc.GetCurrentGame()

	if game1.ID != game3.ID {
		t.Error("Expected to return to first game after Previous()")
	}
}

func TestFilterGamesByPreference(t *testing.T) {
	logger := mocks.NewLogger()
	config := DefaultConfig()
	config.PreferredTeams = []string{"NYY"}

	svc := NewService(config, logger)

	// Add mixed games
	yankees := fixtures.SampleLiveGame()
	yankees.HomeTeam.Abbreviation = "NYY"

	other := fixtures.SampleLiveGame()
	other.ID = "other"
	other.HomeTeam.Abbreviation = "LAD"
	other.AwayTeam.Abbreviation = "SF"

	allGames := []*models.Game{yankees, other}

	// Filter should return preferred games first
	filtered := svc.filterGamesByPreference(allGames)

	if len(filtered) != 2 {
		t.Fatalf("Expected 2 games, got %d", len(filtered))
	}

	// First game should be preferred team
	if filtered[0].ID != yankees.ID {
		t.Error("Expected preferred team game to be first")
	}
}

func TestConcurrentAccess(t *testing.T) {
	logger := mocks.NewLogger()
	config := DefaultConfig()

	svc := NewService(config, logger)

	// Start service
	ctx := context.Background()
	svc.Start(ctx)
	defer svc.Stop(ctx)

	// Add games concurrently
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(id int) {
			game := fixtures.SampleLiveGame()
			game.ID = string(rune('0' + id))
			svc.AddGame(game)
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Service should still be functioning
	current := svc.GetCurrentGame()
	if current == nil {
		t.Error("GetCurrentGame returned nil after concurrent access")
	}
}

func TestEmptySchedule(t *testing.T) {
	logger := mocks.NewLogger()
	config := DefaultConfig()

	svc := NewService(config, logger)

	// Get current game with no games added
	game := svc.GetCurrentGame()
	if game != nil {
		t.Error("Expected nil game when schedule is empty")
	}

	// Next/Previous should not panic
	svc.Next()
	svc.Previous()
}
