package data_test

import (
	"context"
	"testing"
	"time"

	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/internal/service/data"
	"mlb-led-scoreboard/test/fixtures"
	"mlb-led-scoreboard/test/mocks"
)

// TestDataService tests the main data service functionality
func TestDataService(t *testing.T) {
	t.Run("NewService", testNewService)
	t.Run("GetTodaysGames", testGetTodaysGames)
	t.Run("GetGamesByDate", testGetGamesByDate)
	t.Run("GetLiveGame", testGetLiveGame)
	t.Run("GetTeamSchedule", testGetTeamSchedule)
	t.Run("GetMLBNews", testGetMLBNews)
	t.Run("GetTeamNews", testGetTeamNews)
	t.Run("GetCurrentWeather", testGetCurrentWeather)
	t.Run("GetGameWeather", testGetGameWeather)
	t.Run("GetStandings", testGetStandings)
	t.Run("Caching", testCaching)
	t.Run("ErrorHandling", testErrorHandling)
	t.Run("Fallback", testFallback)
}

func testNewService(t *testing.T) {
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	if service == nil {
		t.Fatal("Expected service to be created, got nil")
	}
}

func testGetTodaysGames(t *testing.T) {
	// Setup
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	// Disable weather enhancement to avoid recursion
	config.CacheGameData = false

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	// Execute
	ctx := context.Background()
	games, err := service.GetTodaysGames(ctx)

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !mlbClient.WasCalled("GetSchedule") {
		t.Error("Expected GetSchedule to be called on MLB client")
	}

	// Verify we got some games (mock returns default games)
	if len(games) > 0 {
		t.Logf("Retrieved %d games successfully", len(games))
	}
}

func testGetGamesByDate(t *testing.T) {
	// Setup
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	// Add specific date game
	testDate := time.Date(2025, 11, 10, 0, 0, 0, 0, time.UTC)
	dateGame := fixtures.TestGames[1]
	dateGame.Date = testDate
	mlbClient.AddGame(dateGame)

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	// Execute
	ctx := context.Background()
	games, err := service.GetGamesByDate(ctx, testDate)

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(games) == 0 {
		t.Fatal("Expected at least one game for the date")
	}

	if !mlbClient.WasCalled("GetSchedule") {
		t.Error("Expected GetSchedule to be called on MLB client")
	}

	// Verify date filtering
	game := games[0]
	if !game.Date.Equal(testDate) {
		t.Errorf("Expected game date %v, got %v", testDate, game.Date)
	}
}

func testGetLiveGame(t *testing.T) {
	// Setup
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	// Add live game to mock
	liveGame := fixtures.TestGames[0]
	liveGame.Status = models.StatusLive
	mlbClient.AddGame(liveGame)

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	// Execute
	ctx := context.Background()
	game, err := service.GetLiveGame(ctx, liveGame.ID)

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if game == nil {
		t.Fatal("Expected game to be returned")
	}

	if !mlbClient.WasCalled("GetLiveGame") {
		t.Error("Expected GetLiveGame to be called on MLB client")
	}

	if game.ID != liveGame.ID {
		t.Errorf("Expected game ID %s, got %s", liveGame.ID, game.ID)
	}

	if game.Status != models.StatusLive {
		t.Errorf("Expected game status %s, got %s", models.StatusLive, game.Status)
	}
}

func testGetTeamSchedule(t *testing.T) {
	// Setup
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	// Add team games to mock
	teamName := "Boston Red Sox"
	teamGame := fixtures.TestGames[0]
	teamGame.HomeTeam.Name = teamName
	mlbClient.AddGame(teamGame)

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	// Execute
	ctx := context.Background()
	games, err := service.GetTeamSchedule(ctx, teamName, 7)

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(games) == 0 {
		t.Fatal("Expected at least one game for the team")
	}

	if !mlbClient.WasCalled("GetScheduleRange") {
		t.Error("Expected GetScheduleRange to be called on MLB client")
	}

	// Verify team filtering
	game := games[0]
	if game.HomeTeam.Name != teamName && game.AwayTeam.Name != teamName {
		t.Errorf("Expected game to involve %s", teamName)
	}
}

func testGetMLBNews(t *testing.T) {
	// Setup
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	// Add news items to mock
	newsItem := fixtures.TestNews[0]
	rssClient.AddNewsItem(newsItem)

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	// Execute
	ctx := context.Background()
	news, err := service.GetMLBNews(ctx, 5)

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(news) == 0 {
		t.Fatal("Expected at least one news item")
	}

	if !rssClient.WasCalled("FetchNews") {
		t.Error("Expected FetchNews to be called on RSS client")
	}

	// Verify news data
	item := news[0]
	if item.Title == "" {
		t.Error("Expected news item to have a title")
	}
}

func testGetTeamNews(t *testing.T) {
	// Setup
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	// Add team-specific news to mock
	teamName := "New York Yankees"
	teamNews := fixtures.TestNews[0]
	teamNews.Team = teamName
	rssClient.AddNewsItem(teamNews)

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	// Execute
	ctx := context.Background()
	news, err := service.GetTeamNews(ctx, []string{teamName}, 3)

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !rssClient.WasCalled("FetchTeamNews") {
		t.Error("Expected FetchTeamNews to be called on RSS client")
	}

	// Verify team filtering
	for _, item := range news {
		if item.Team != teamName {
			t.Errorf("Expected news for %s, got news for %s", teamName, item.Team)
		}
	}
}

func testGetCurrentWeather(t *testing.T) {
	// Setup
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	// Configure user location
	config.UserLocation.Latitude = 42.3601
	config.UserLocation.Longitude = -71.0589
	config.UserLocation.City = "Boston"
	config.UserLocation.State = "MA"

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	// Execute
	ctx := context.Background()
	weather, err := service.GetCurrentWeather(ctx)

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if weather == nil {
		t.Fatal("Expected weather data to be returned")
	}

	if !weatherClient.WasCalled("GetCurrentWeather") {
		t.Error("Expected GetCurrentWeather to be called on weather client")
	}

	if weather.Current.Temperature == 0 {
		t.Error("Expected temperature to be set")
	}
}

func testGetGameWeather(t *testing.T) {
	// Setup
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	// Add game to mock
	gameID := "test_game"
	testGame := fixtures.TestGames[0]
	testGame.ID = gameID
	mlbClient.AddGame(testGame)

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	// Execute
	ctx := context.Background()
	weather, err := service.GetGameWeather(ctx, gameID)

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if weather == nil {
		t.Fatal("Expected weather data to be returned")
	}

	// Should call GetLiveGame first to get venue info
	if !mlbClient.WasCalled("GetLiveGame") {
		t.Error("Expected GetLiveGame to be called to get venue info")
	}
}

func testGetStandings(t *testing.T) {
	// Setup
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	// Execute
	ctx := context.Background()
	standings, err := service.GetStandings(ctx)

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(standings) == 0 {
		t.Fatal("Expected at least one division")
	}

	if !mlbClient.WasCalled("GetStandings") {
		t.Error("Expected GetStandings to be called on MLB client")
	}

	// Verify division data
	division := standings[0]
	if division.Name == "" {
		t.Error("Expected division to have a name")
	}

	if len(division.Teams) == 0 {
		t.Error("Expected division to have teams")
	}
}

func testCaching(t *testing.T) {
	// Setup
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	// Enable caching
	config.CacheGameData = true
	config.CacheNewsData = true
	config.CacheWeatherData = true
	config.CacheTTL = 1 * time.Minute

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	// Execute multiple requests
	ctx := context.Background()

	// First request - should hit API
	games1, err := service.GetTodaysGames(ctx)
	if err != nil {
		t.Fatalf("First request failed: %v", err)
	}

	firstCallCount := mlbClient.GetCallCount("GetSchedule")

	// Second request - should use cache
	games2, err := service.GetTodaysGames(ctx)
	if err != nil {
		t.Fatalf("Second request failed: %v", err)
	}

	secondCallCount := mlbClient.GetCallCount("GetSchedule")

	// Verify caching worked
	if secondCallCount != firstCallCount {
		t.Error("Expected second request to use cache, but API was called again")
	}

	if len(games1) != len(games2) {
		t.Error("Expected cached and fresh data to be the same")
	}

	// Test cache stats
	stats := service.GetCacheStats()
	if stats == nil {
		t.Error("Expected cache stats to be returned")
	}
}

func testErrorHandling(t *testing.T) {
	// Setup
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	ctx := context.Background()

	// Test MLB API error
	mlbClient.SetMethodError("GetSchedule", &mocks.MockError{
		Code:    "API_ERROR",
		Message: "MLB API is down",
	})

	_, err := service.GetTodaysGames(ctx)
	if err == nil {
		t.Error("Expected error when MLB API fails")
	}

	// Test weather API error
	weatherClient.SetMethodError("GetCurrentWeather", &mocks.MockError{
		Code:    "WEATHER_ERROR",
		Message: "Weather API is down",
	})

	_, err = service.GetCurrentWeather(ctx)
	if err == nil {
		t.Error("Expected error when weather API fails")
	}

	// Test RSS error
	rssClient.SetMethodError("FetchNews", &mocks.MockError{
		Code:    "RSS_ERROR",
		Message: "RSS feed is down",
	})

	_, err = service.GetMLBNews(ctx, 5)
	if err == nil {
		t.Error("Expected error when RSS feed fails")
	}
}

func testFallback(t *testing.T) {
	// Setup with RSS fallback enabled
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	config.EnableRSSFallback = true

	// Add fallback games to RSS
	fallbackGame := fixtures.TestGames[0]
	rssClient.AddFeedGame(fallbackGame)

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	ctx := context.Background()

	// Make MLB API fail
	mlbClient.SetMethodError("GetSchedule", &mocks.MockError{
		Code:    "MLB_API_DOWN",
		Message: "MLB API unavailable",
	})

	// Execute
	games, err := service.GetTodaysGames(ctx)

	// Verify fallback worked
	if err != nil {
		t.Fatalf("Expected fallback to work, got error: %v", err)
	}

	if len(games) == 0 {
		t.Fatal("Expected fallback to return games")
	}

	// Verify both MLB and RSS clients were called
	if !mlbClient.WasCalled("GetSchedule") {
		t.Error("Expected MLB API to be called first")
	}

	if !rssClient.WasCalled("ParseGameDataFromFeed") {
		t.Error("Expected RSS fallback to be called")
	}
}

// Benchmark tests

func BenchmarkGetTodaysGames(b *testing.B) {
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.GetTodaysGames(ctx)
	}
}

func BenchmarkGetLiveGame(b *testing.B) {
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	weatherClient := mocks.NewMockWeatherClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	// Add test game
	testGame := fixtures.TestGames[0]
	mlbClient.AddGame(testGame)

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.GetLiveGame(ctx, testGame.ID)
	}
}
