package mlb

import (
	"context"
	"testing"
	"time"

	"mlb-led-scoreboard/internal/logger"
)

// mockLogger implements the Logger interface for testing
type mockLogger struct{}

func (m *mockLogger) Info(msg string, args ...interface{})  {}
func (m *mockLogger) Error(msg string, args ...interface{}) {}
func (m *mockLogger) Debug(msg string, args ...interface{}) {}
func (m *mockLogger) Warn(msg string, args ...interface{})  {}

func TestNewClient(t *testing.T) {
	config := DefaultConfig()
	log := &mockLogger{}

	client := NewClient(config, log)
	if client == nil {
		t.Fatal("NewClient returned nil")
	}

	if client.httpClient == nil {
		t.Error("Client has nil HTTP client")
	}

	if client.endpoints == nil {
		t.Error("Client has nil endpoints builder")
	}

	if client.parser == nil {
		t.Error("Client has nil parser")
	}

	if client.rateLimiter == nil {
		t.Error("Client has nil rate limiter")
	}
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config.Timeout <= 0 {
		t.Error("Default timeout should be positive")
	}

	if config.MaxRetries <= 0 {
		t.Error("Default max retries should be positive")
	}

	if config.RequestsPerMinute <= 0 {
		t.Error("Default requests per minute should be positive")
	}

	if config.UserAgent == "" {
		t.Error("Default user agent should not be empty")
	}
}

func TestGetSchedule(t *testing.T) {
	// Integration test - requires actual API
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	config := DefaultConfig()
	logConfig := logger.Config{
		Level:     "info",
		Component: "test",
	}
	log := logger.New(logConfig)
	client := NewClient(config, log)

	ctx := context.Background()
	date := time.Now()

	games, err := client.GetSchedule(ctx, date)
	if err != nil {
		t.Logf("GetSchedule returned error (may be expected if no games): %v", err)
	}

	// During off-season, we might get zero games
	t.Logf("Retrieved %d games for %s", len(games), date.Format("2006-01-02"))
}

func TestContextCancellation(t *testing.T) {
	config := DefaultConfig()
	config.Timeout = 100 * time.Millisecond
	log := &mockLogger{}

	client := NewClient(config, log)

	// Create context that's immediately cancelled
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	date := time.Now()
	_, err := client.GetSchedule(ctx, date)
	if err == nil {
		t.Error("Expected error from cancelled context, got nil")
	}
}

func TestRateLimiter(t *testing.T) {
	limiter := NewRateLimiter(60) // 60 requests per minute

	if limiter == nil {
		t.Fatal("NewRateLimiter returned nil")
	}

	ctx := context.Background()

	// Test that Wait doesn't error on first call
	err := limiter.Wait(ctx)
	if err != nil {
		t.Fatalf("Wait failed: %v", err)
	}

	// Test that multiple calls work
	for i := 0; i < 5; i++ {
		err := limiter.Wait(ctx)
		if err != nil {
			t.Fatalf("Wait call %d failed: %v", i+1, err)
		}
	}
}

func TestEndpointBuilder(t *testing.T) {
	builder := NewEndpointBuilder()

	date := time.Date(2025, 11, 11, 0, 0, 0, 0, time.UTC)

	// Test schedule URL
	url := builder.ScheduleURL(date, MLBSportID)
	if url == "" {
		t.Error("ScheduleURL returned empty string")
	}

	if !containsStr(url, "2025-11-11") {
		t.Errorf("Schedule URL doesn't contain date: %s", url)
	}

	// Test team URL
	teamID := 144 // Braves
	teamURL := builder.TeamsURL(&teamID)
	if teamURL == "" {
		t.Error("TeamsURL returned empty string")
	}

	if !containsStr(teamURL, "144") {
		t.Errorf("Team URL doesn't contain team ID: %s", teamURL)
	}

	// Test standings URL
	season := GetCurrentSeason()
	standingsURL := builder.StandingsURL(GetAllLeagueIDs(), season, []string{RegularSeasonStandings})
	if standingsURL == "" {
		t.Error("StandingsURL returned empty string")
	}
}

func TestParser(t *testing.T) {
	parser := NewParser()
	if parser == nil {
		t.Fatal("NewParser returned nil")
	}

	// Test parsing empty schedule
	emptyResponse := &ScheduleResponse{
		Dates: []DateSchedule{},
	}

	games, err := parser.ParseSchedule(emptyResponse)
	if err != nil {
		t.Errorf("ParseSchedule failed on empty response: %v", err)
	}

	if len(games) != 0 {
		t.Errorf("Expected 0 games from empty schedule, got %d", len(games))
	}
}

// Helper function
func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsSubstr(s, substr)))
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
