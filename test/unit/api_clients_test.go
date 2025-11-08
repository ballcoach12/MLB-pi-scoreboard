package data_test

import (
	"context"
	"testing"
	"time"

	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/test/fixtures"
	"mlb-led-scoreboard/test/mocks"
)

// TestMLBClient tests the MLB API client mock implementation
func TestMLBClient(t *testing.T) {
	t.Run("GetSchedule", testMLBGetSchedule)
	t.Run("GetScheduleRange", testMLBGetScheduleRange)
	t.Run("GetLiveGame", testMLBGetLiveGame)
	t.Run("GetStandings", testMLBGetStandings)
	t.Run("GetTeam", testMLBGetTeam)
	t.Run("GetAllTeams", testMLBGetAllTeams)
	t.Run("ErrorHandling", testMLBErrorHandling)
	t.Run("CallTracking", testMLBCallTracking)
}

func testMLBGetSchedule(t *testing.T) {
	client := mocks.NewMockMLBClient()
	ctx := context.Background()
	date := time.Now()

	// Test successful schedule retrieval
	games, err := client.GetSchedule(ctx, date)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(games) == 0 {
		t.Fatal("Expected at least one game")
	}

	// Verify call tracking
	if !client.WasCalled("GetSchedule") {
		t.Error("Expected GetSchedule to be called")
	}

	callCount := client.GetCallCount("GetSchedule")
	if callCount != 1 {
		t.Errorf("Expected 1 call to GetSchedule, got %d", callCount)
	}
}

func testMLBGetScheduleRange(t *testing.T) {
	client := mocks.NewMockMLBClient()
	ctx := context.Background()
	startDate := time.Now()
	endDate := startDate.AddDate(0, 0, 7)

	games, err := client.GetScheduleRange(ctx, startDate, endDate)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(games) == 0 {
		t.Fatal("Expected at least one game")
	}

	// Verify call tracking
	if !client.WasCalled("GetScheduleRange") {
		t.Error("Expected GetScheduleRange to be called")
	}

	// Verify arguments
	args := client.GetLastCallArgs("GetScheduleRange")
	if len(args) != 3 { // ctx, startDate, endDate
		t.Errorf("Expected 3 arguments, got %d", len(args))
	}
}

func testMLBGetLiveGame(t *testing.T) {
	client := mocks.NewMockMLBClient()
	ctx := context.Background()

	// Add a test game first
	testGame := fixtures.TestGames[0]
	client.AddGame(testGame)

	// Test retrieving live game data
	var game models.Game
	err := client.GetLiveGame(ctx, testGame.ID, &game)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify game data was populated
	if game.ID != testGame.ID {
		t.Errorf("Expected game ID %s, got %s", testGame.ID, game.ID)
	}

	// Verify call tracking
	if !client.WasCalled("GetLiveGame") {
		t.Error("Expected GetLiveGame to be called")
	}
}

func testMLBGetStandings(t *testing.T) {
	client := mocks.NewMockMLBClient()
	ctx := context.Background()
	divisions := []string{"AL East", "NL East"}

	standings, err := client.GetStandings(ctx, divisions)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(standings) == 0 {
		t.Fatal("Expected at least one division")
	}

	// Verify call tracking
	if !client.WasCalled("GetStandings") {
		t.Error("Expected GetStandings to be called")
	}

	// Verify division filtering
	for _, division := range standings {
		found := false
		for _, requestedDiv := range divisions {
			if division.Name == requestedDiv {
				found = true
				break
			}
		}
		if !found && len(divisions) > 0 {
			t.Errorf("Division %s was not requested but was returned", division.Name)
		}
	}
}

func testMLBGetTeam(t *testing.T) {
	client := mocks.NewMockMLBClient()
	ctx := context.Background()

	// Test with a known team ID from fixtures
	teamID := 111 // Red Sox ID from fixtures

	team, err := client.GetTeam(ctx, teamID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if team == nil {
		t.Fatal("Expected team data, got nil")
	}

	if team.ID != teamID {
		t.Errorf("Expected team ID %d, got %d", teamID, team.ID)
	}

	// Verify call tracking
	if !client.WasCalled("GetTeam") {
		t.Error("Expected GetTeam to be called")
	}
}

func testMLBGetAllTeams(t *testing.T) {
	client := mocks.NewMockMLBClient()
	ctx := context.Background()

	teams, err := client.GetAllTeams(ctx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(teams) == 0 {
		t.Fatal("Expected at least one team")
	}

	// Verify call tracking
	if !client.WasCalled("GetAllTeams") {
		t.Error("Expected GetAllTeams to be called")
	}
}

func testMLBErrorHandling(t *testing.T) {
	client := mocks.NewMockMLBClient()
	ctx := context.Background()

	// Test global error
	expectedError := &mocks.MockError{Code: "API_ERROR", Message: "Test error"}
	client.SetError(expectedError)

	_, err := client.GetSchedule(ctx, time.Now())
	if err == nil {
		t.Error("Expected error, got nil")
	}

	if err.Error() != expectedError.Error() {
		t.Errorf("Expected error %v, got %v", expectedError, err)
	}

	// Clear global error and test method-specific error
	client.SetError(nil)
	client.SetMethodError("GetStandings", expectedError)

	// GetSchedule should work now
	_, err = client.GetSchedule(ctx, time.Now())
	if err != nil {
		t.Errorf("Expected no error after clearing global error, got %v", err)
	}

	// GetStandings should fail
	_, err = client.GetStandings(ctx, []string{"AL East"})
	if err == nil {
		t.Error("Expected method-specific error, got nil")
	}
}

func testMLBCallTracking(t *testing.T) {
	client := mocks.NewMockMLBClient()
	ctx := context.Background()

	// Make multiple calls
	client.GetSchedule(ctx, time.Now())
	client.GetSchedule(ctx, time.Now().AddDate(0, 0, 1))
	client.GetAllTeams(ctx)

	// Verify call counts
	scheduleCount := client.GetCallCount("GetSchedule")
	if scheduleCount != 2 {
		t.Errorf("Expected 2 GetSchedule calls, got %d", scheduleCount)
	}

	teamsCount := client.GetCallCount("GetAllTeams")
	if teamsCount != 1 {
		t.Errorf("Expected 1 GetAllTeams call, got %d", teamsCount)
	}

	// Test resetting call history
	client.Reset()

	scheduleCount = client.GetCallCount("GetSchedule")
	if scheduleCount != 0 {
		t.Errorf("Expected 0 GetSchedule calls after reset, got %d", scheduleCount)
	}
}

// TestWeatherClient tests the Weather API client mock implementation
func TestWeatherClient(t *testing.T) {
	t.Run("GetCurrentWeather", testWeatherGetCurrentWeather)
	t.Run("GetWeatherByCity", testWeatherGetWeatherByCity)
	t.Run("GetGameWeather", testWeatherGetGameWeather)
	t.Run("ErrorHandling", testWeatherErrorHandling)
}

func testWeatherGetCurrentWeather(t *testing.T) {
	client := mocks.NewMockWeatherClient()
	ctx := context.Background()

	lat, lon := 42.3601, -71.0589 // Boston coordinates

	weather, err := client.GetCurrentWeather(ctx, lat, lon)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if weather == nil {
		t.Fatal("Expected weather data, got nil")
	}

	if weather.Location.Latitude != lat {
		t.Errorf("Expected latitude %f, got %f", lat, weather.Location.Latitude)
	}

	if weather.Location.Longitude != lon {
		t.Errorf("Expected longitude %f, got %f", lon, weather.Location.Longitude)
	}

	// Verify call tracking
	if !client.WasCalled("GetCurrentWeather") {
		t.Error("Expected GetCurrentWeather to be called")
	}
}

func testWeatherGetWeatherByCity(t *testing.T) {
	client := mocks.NewMockWeatherClient()
	ctx := context.Background()

	city, state, country := "Boston", "MA", "US"

	weather, err := client.GetWeatherByCity(ctx, city, state, country)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if weather == nil {
		t.Fatal("Expected weather data, got nil")
	}

	if weather.Location.City != city {
		t.Errorf("Expected city %s, got %s", city, weather.Location.City)
	}

	// Verify call tracking
	if !client.WasCalled("GetWeatherByCity") {
		t.Error("Expected GetWeatherByCity to be called")
	}
}

func testWeatherGetGameWeather(t *testing.T) {
	client := mocks.NewMockWeatherClient()
	ctx := context.Background()

	// Use a test venue
	venue := models.Venue{
		ID:   1,
		Name: "Fenway Park",
		Location: models.Location{
			City:      "Boston",
			State:     "MA",
			Country:   "US",
			Latitude:  42.3467,
			Longitude: -71.0972,
		},
	}

	weather, err := client.GetGameWeather(ctx, venue)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if weather == nil {
		t.Fatal("Expected weather data, got nil")
	}

	// Verify call tracking
	if !client.WasCalled("GetGameWeather") {
		t.Error("Expected GetGameWeather to be called")
	}
}

func testWeatherErrorHandling(t *testing.T) {
	client := mocks.NewMockWeatherClient()
	ctx := context.Background()

	// Test method-specific error
	expectedError := &mocks.MockError{Code: "WEATHER_ERROR", Message: "Weather service unavailable"}
	client.SetMethodError("GetCurrentWeather", expectedError)

	_, err := client.GetCurrentWeather(ctx, 42.3601, -71.0589)
	if err == nil {
		t.Error("Expected error, got nil")
	}

	if err.Error() != expectedError.Error() {
		t.Errorf("Expected error %v, got %v", expectedError, err)
	}
}

// TestRSSClient tests the RSS client mock implementation
func TestRSSClient(t *testing.T) {
	t.Run("FetchNews", testRSSFetchNews)
	t.Run("FetchTeamNews", testRSSFetchTeamNews)
	t.Run("ParseGameDataFromFeed", testRSSParseGameData)
	t.Run("ErrorHandling", testRSSErrorHandling)
}

func testRSSFetchNews(t *testing.T) {
	client := mocks.NewMockRSSClient()
	ctx := context.Background()

	feedURLs := []string{"http://example.com/mlb.rss"}

	news, err := client.FetchNews(ctx, feedURLs)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(news) == 0 {
		t.Fatal("Expected at least one news item")
	}

	// Verify call tracking
	if !client.WasCalled("FetchNews") {
		t.Error("Expected FetchNews to be called")
	}
}

func testRSSFetchTeamNews(t *testing.T) {
	client := mocks.NewMockRSSClient()
	ctx := context.Background()

	teamNames := []string{"Boston Red Sox", "New York Yankees"}

	news, err := client.FetchTeamNews(ctx, teamNames)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify call tracking
	if !client.WasCalled("FetchTeamNews") {
		t.Error("Expected FetchTeamNews to be called")
	}

	// Verify team filtering
	for _, item := range news {
		found := false
		for _, teamName := range teamNames {
			if item.Team == teamName {
				found = true
				break
			}
		}
		if !found && item.Team != "" {
			t.Errorf("News item for team %s was not requested", item.Team)
		}
	}
}

func testRSSParseGameData(t *testing.T) {
	client := mocks.NewMockRSSClient()
	ctx := context.Background()

	feedURL := "http://example.com/games.rss"

	games, err := client.ParseGameDataFromFeed(ctx, feedURL)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify call tracking
	if !client.WasCalled("ParseGameDataFromFeed") {
		t.Error("Expected ParseGameDataFromFeed to be called")
	}

	// Games may be empty for some feeds, so just verify no error
	t.Logf("Parsed %d games from RSS feed", len(games))
}

func testRSSErrorHandling(t *testing.T) {
	client := mocks.NewMockRSSClient()
	ctx := context.Background()

	// Test method-specific error
	expectedError := &mocks.MockError{Code: "RSS_ERROR", Message: "Feed unavailable"}
	client.SetMethodError("FetchNews", expectedError)

	_, err := client.FetchNews(ctx, []string{"http://example.com/mlb.rss"})
	if err == nil {
		t.Error("Expected error, got nil")
	}

	if err.Error() != expectedError.Error() {
		t.Errorf("Expected error %v, got %v", expectedError, err)
	}
}

// Benchmark tests
func BenchmarkMLBGetSchedule(b *testing.B) {
	client := mocks.NewMockMLBClient()
	ctx := context.Background()
	date := time.Now()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = client.GetSchedule(ctx, date)
	}
}

func BenchmarkWeatherGetCurrentWeather(b *testing.B) {
	client := mocks.NewMockWeatherClient()
	ctx := context.Background()
	lat, lon := 42.3601, -71.0589

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = client.GetCurrentWeather(ctx, lat, lon)
	}
}
