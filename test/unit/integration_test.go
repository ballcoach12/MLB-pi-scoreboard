package data_test

import (
	"context"
	"testing"
	"time"

	"mlb-led-scoreboard/internal/service/data"
	"mlb-led-scoreboard/test/fixtures"
	"mlb-led-scoreboard/test/mocks"
)

// TestDataServiceIntegration tests the integration between data service and its dependencies
func TestDataServiceIntegration(t *testing.T) {
	t.Run("FullWorkflow", testFullWorkflow)
	t.Run("CachingBehavior", testCachingBehavior)
	t.Run("ErrorRecovery", testErrorRecovery)
	t.Run("FallbackScenarios", testFallbackScenarios)
}

func testFullWorkflow(t *testing.T) {
	// Setup realistic scenario with all components
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()

	config := data.DefaultConfig()
	config.CacheGameData = true
	config.CacheNewsData = true
	config.CacheTTL = 1 * time.Minute

	// Add test data
	todayGame := fixtures.TestGames[0]
	todayGame.Date = time.Now()
	mlbClient.AddGame(todayGame)

	rssClient.AddNewsItem(fixtures.TestNews[0])

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	ctx := context.Background()

	// Test complete workflow
	t.Log("Testing complete MLB scoreboard workflow...")

	// 1. Get today's games
	games, err := service.GetTodaysGames(ctx)
	if err != nil {
		t.Fatalf("GetTodaysGames failed: %v", err)
	}
	t.Logf("Retrieved %d games", len(games))

	// 2. Get live game details
	if len(games) > 0 {
		gameID := games[0].ID
		liveGame, err := service.GetLiveGame(ctx, gameID)
		if err != nil {
			t.Fatalf("GetLiveGame failed: %v", err)
		}
		t.Logf("Retrieved live game: %s", liveGame.ID)
	}

	// 3. Get standings
	standings, err := service.GetStandings(ctx)
	if err != nil {
		t.Fatalf("GetStandings failed: %v", err)
	}
	t.Logf("Retrieved %d divisions", len(standings))

	// 4. Get news
	news, err := service.GetMLBNews(ctx, 5)
	if err != nil {
		t.Fatalf("GetMLBNews failed: %v", err)
	}
	t.Logf("Retrieved %d news items", len(news))

	// 5. Get team schedule
	if len(games) > 0 {
		teamName := games[0].HomeTeam.Name
		schedule, err := service.GetTeamSchedule(ctx, teamName, 7)
		if err != nil {
			t.Fatalf("GetTeamSchedule failed: %v", err)
		}
		t.Logf("Retrieved %d games for team %s", len(schedule), teamName)
	}

	// Verify all components were used
	if !mlbClient.WasCalled("GetSchedule") {
		t.Error("Expected MLB GetSchedule to be called")
	}

	if !mlbClient.WasCalled("GetStandings") {
		t.Error("Expected MLB GetStandings to be called")
	}

	if !rssClient.WasCalled("FetchNews") {
		t.Error("Expected RSS FetchNews to be called")
	}

	// Check logging
	if logger.CountLogs() == 0 {
		t.Error("Expected some log entries")
	}

	t.Log("Full workflow completed successfully")
}

func testCachingBehavior(t *testing.T) {
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()

	config := data.DefaultConfig()
	config.CacheGameData = true
	config.CacheNewsData = true
	config.CacheTTL = 100 * time.Millisecond // Short TTL for testing

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)
	ctx := context.Background()

	// First request - should hit APIs
	news1, err := service.GetMLBNews(ctx, 3)
	if err != nil {
		t.Fatalf("First GetMLBNews failed: %v", err)
	}

	firstRSSCalls := rssClient.GetCallCount("FetchNews")

	// Immediate second request - should use cache
	news2, err := service.GetMLBNews(ctx, 3)
	if err != nil {
		t.Fatalf("Second GetMLBNews failed: %v", err)
	}

	secondRSSCalls := rssClient.GetCallCount("FetchNews")

	if secondRSSCalls != firstRSSCalls {
		t.Error("Expected second request to use cache, but RSS was called again")
	}

	if len(news1) != len(news2) {
		t.Error("Cached and fresh data should be the same length")
	}

	// Wait for cache to expire
	time.Sleep(150 * time.Millisecond)

	// Third request - cache should be expired, should hit API again
	_, err = service.GetMLBNews(ctx, 3)
	if err != nil {
		t.Fatalf("Third GetMLBNews failed: %v", err)
	}

	thirdRSSCalls := rssClient.GetCallCount("FetchNews")

	if thirdRSSCalls <= secondRSSCalls {
		t.Error("Expected third request to hit RSS API after cache expiry")
	}

	// Test cache stats
	stats := service.GetCacheStats()
	if stats == nil {
		t.Error("Expected cache stats")
	}

	t.Logf("Cache stats: %+v", stats)
}

func testErrorRecovery(t *testing.T) {
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()

	config := data.DefaultConfig()
	config.CacheGameData = true
	config.EnableRSSFallback = false       // Disable to test pure cache behavior
	config.CacheTTL = 1 * time.Millisecond // Very short TTL to force API calls

	// Add some data to cache first
	testGame := fixtures.TestGames[0]
	testGame.Date = time.Now() // Set to today's date
	mlbClient.AddGame(testGame)

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)
	ctx := context.Background()

	// Get data to populate cache
	_, err := service.GetTodaysGames(ctx)
	if err != nil {
		t.Fatalf("Initial GetTodaysGames failed: %v", err)
	}

	// Wait for cache to expire so the next call will hit the API
	time.Sleep(5 * time.Millisecond)

	// Now simulate API failure
	mlbError := &mocks.MockError{Code: "API_DOWN", Message: "MLB API unavailable"}
	mlbClient.SetMethodError("GetSchedule", mlbError)

	// Should return cached data with warning
	games, err := service.GetTodaysGames(ctx)
	if err != nil {
		t.Errorf("Expected to recover from API failure using cache, got error: %v", err)
	}

	if len(games) == 0 {
		t.Error("Expected cached games during API failure")
	}

	// Check that warning was logged
	warningLogs := logger.GetLogsByLevel("WARN")
	if len(warningLogs) == 0 {
		t.Error("Expected warning log about API failure")
	}

	// Test error without cache
	service.ClearCache()

	// This should fail completely
	_, err = service.GetTodaysGames(ctx)
	if err == nil {
		t.Error("Expected error when API fails and no cache available")
	}

	// Check error logging
	errorLogs := logger.GetLogsByLevel("ERROR")
	if len(errorLogs) == 0 {
		t.Error("Expected error log about API failure")
	}
}

func testFallbackScenarios(t *testing.T) {
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()

	config := data.DefaultConfig()
	config.EnableRSSFallback = true

	// Add fallback data to RSS
	fallbackGame := fixtures.TestGames[1]
	rssClient.AddFeedGame(fallbackGame)

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)
	ctx := context.Background()

	// Simulate MLB API failure
	mlbError := &mocks.MockError{Code: "MLB_API_DOWN", Message: "MLB API unavailable"}
	mlbClient.SetMethodError("GetSchedule", mlbError)

	// Should fall back to RSS
	games, err := service.GetTodaysGames(ctx)
	if err != nil {
		t.Fatalf("Expected RSS fallback to work, got error: %v", err)
	}

	if len(games) == 0 {
		t.Error("Expected fallback to return games")
	}

	// Verify both MLB and RSS were called
	if !mlbClient.WasCalled("GetSchedule") {
		t.Error("Expected MLB API to be called first")
	}

	if !rssClient.WasCalled("ParseGameDataFromFeed") {
		t.Error("Expected RSS fallback to be called")
	}

	// Check fallback logging
	infoLogs := logger.GetLogsByLevel("INFO")
	fallbackLogged := false
	for _, log := range infoLogs {
		if log.Message == "Falling back to RSS feeds for game data" {
			fallbackLogged = true
			break
		}
	}

	if !fallbackLogged {
		t.Error("Expected fallback to be logged")
	}
}

// TestServiceComposition tests how different services work together
func TestServiceComposition(t *testing.T) {
	// Setup multiple mock services
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()

	config := data.DefaultConfig()
	config.FavoriteTeams = []string{"Boston Red Sox", "New York Yankees"}

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)
	ctx := context.Background()

	// Test team-specific operations
	teamNews, err := service.GetTeamNews(ctx, config.FavoriteTeams, 5)
	if err != nil {
		t.Fatalf("GetTeamNews failed: %v", err)
	}

	t.Logf("Retrieved %d team-specific news items", len(teamNews))

	// Verify team filtering works
	for _, item := range teamNews {
		if item.Team != "" {
			found := false
			for _, team := range config.FavoriteTeams {
				if item.Team == team {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("News item for team %s not in favorites list", item.Team)
			}
		}
	}

	// Test concurrent requests (basic thread safety)
	done := make(chan bool, 3)

	go func() {
		_, _ = service.GetTodaysGames(ctx)
		done <- true
	}()

	go func() {
		_, _ = service.GetMLBNews(ctx, 5)
		done <- true
	}()

	go func() {
		_, _ = service.GetStandings(ctx)
		done <- true
	}()

	// Wait for all goroutines
	for i := 0; i < 3; i++ {
		<-done
	}

	t.Log("Concurrent operations completed successfully")
}

// Benchmark integration scenarios
func BenchmarkIntegrationWorkflow(b *testing.B) {
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()

	config := data.DefaultConfig()
	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Simulate typical scoreboard update cycle
		_, _ = service.GetTodaysGames(ctx)
		_, _ = service.GetStandings(ctx)
		_, _ = service.GetMLBNews(ctx, 3)
	}
}
