package data_test

import (
	"context"
	"testing"

	"mlb-led-scoreboard/internal/service/data"
	"mlb-led-scoreboard/test/mocks"
)

// TestServiceBasic tests basic service functionality without complex dependencies
func TestServiceBasic(t *testing.T) {
	// Setup minimal test
	mlbClient := mocks.NewMockMLBClient()
	rssClient := mocks.NewMockRSSClient()
	logger := mocks.NewMockLogger()
	config := data.DefaultConfig()

	// Disable weather enhancement for basic test
	var weatherClient data.WeatherClient = nil

	service := data.NewService(mlbClient, rssClient, weatherClient, config, logger)

	if service == nil {
		t.Fatal("Expected service to be created, got nil")
	}

	// Test basic functionality
	ctx := context.Background()

	// Test GetTodaysGames
	games, err := service.GetTodaysGames(ctx)
	if err != nil {
		t.Fatalf("GetTodaysGames failed: %v", err)
	}

	t.Logf("GetTodaysGames returned %d games", len(games))

	// Verify MLB client was called
	if !mlbClient.WasCalled("GetSchedule") {
		t.Error("Expected GetSchedule to be called on MLB client")
	}

	// Test GetStandings
	standings, err := service.GetStandings(ctx)
	if err != nil {
		t.Fatalf("GetStandings failed: %v", err)
	}

	t.Logf("GetStandings returned %d divisions", len(standings))

	// Verify MLB client was called
	if !mlbClient.WasCalled("GetStandings") {
		t.Error("Expected GetStandings to be called on MLB client")
	}

	// Test GetMLBNews
	news, err := service.GetMLBNews(ctx, 5)
	if err != nil {
		t.Fatalf("GetMLBNews failed: %v", err)
	}

	t.Logf("GetMLBNews returned %d news items", len(news))

	// Verify RSS client was called
	if !rssClient.WasCalled("FetchNews") {
		t.Error("Expected FetchNews to be called on RSS client")
	}
}
