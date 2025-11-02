package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mlb-led-scoreboard/internal/api/mlb"
	"mlb-led-scoreboard/internal/api/rss"
	"mlb-led-scoreboard/internal/api/weather"
	"mlb-led-scoreboard/internal/config"
	"mlb-led-scoreboard/internal/logger"
	"mlb-led-scoreboard/internal/service/data"
)

func main() {
	// Initialize logger
	log := logger.New(logger.Config{
		Level:     "INFO",
		JSONMode:  false,
		Component: "main",
	})

	log.Info("MLB LED Scoreboard starting...")

	// Create context that will be cancelled on interrupt signals
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Set up signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start the application in a goroutine
	go func() {
		if err := run(ctx, log); err != nil {
			log.Error("Application error: %v", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal
	<-sigChan
	log.Info("Shutdown signal received, stopping gracefully...")
	cancel()
}

// run contains the main application logic
func run(ctx context.Context, log *logger.Logger) error {
	// Initialize configuration service
	configPath := "configs/config.json"
	if envPath := os.Getenv("MLB_CONFIG_PATH"); envPath != "" {
		configPath = envPath
	}

	configService := config.NewService(configPath, log.WithComponent("config"))
	defer configService.Close()

	// Load configuration
	if err := configService.Load(); err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	cfg := configService.Get()
	log.Info("Configuration loaded successfully")
	log.Debug("Hardware config: %dx%d matrix, emulation=%v",
		cfg.Hardware.MatrixWidth, cfg.Hardware.MatrixHeight, cfg.Hardware.Emulation)

	// Initialize API clients
	log.Info("Initializing API clients...")

	// MLB Stats API client
	mlbConfig := mlb.DefaultConfig()
	mlbClient := mlb.NewClient(mlbConfig, log.WithComponent("mlb-api"))

	// RSS client for news and fallback game data
	rssConfig := rss.DefaultConfig()
	rssClient := rss.NewClient(rssConfig, log.WithComponent("rss"))

	// Weather client (optional if API key is configured)
	var weatherClient *weather.Client
	if cfg.Weather.APIKey != "" {
		weatherConfig := weather.DefaultConfig()
		weatherConfig.APIKey = cfg.Weather.APIKey

		var err error
		weatherClient, err = weather.NewClient(weatherConfig, log.WithComponent("weather"))
		if err != nil {
			log.Error("Failed to initialize weather client: %v", err)
			log.Warn("Weather functionality will be disabled")
		} else {
			log.Info("Weather client initialized successfully")

			// Test API key
			if err := weatherClient.ValidateAPIKey(ctx); err != nil {
				log.Error("Weather API key validation failed: %v", err)
				weatherClient = nil
			}
		}
	} else {
		log.Info("Weather API key not configured - weather functionality disabled")
	}

	// Initialize data orchestration service
	dataConfig := data.DefaultConfig()
	// Configure favorite teams from config if available
	if len(cfg.Teams.Preferred) > 0 {
		dataConfig.FavoriteTeams = cfg.Teams.Preferred
	}

	dataService := data.NewService(mlbClient, rssClient, weatherClient, dataConfig, log.WithComponent("data"))
	log.Info("Data service initialized with MLB API, RSS feeds, and weather support")

	// Demonstrate functionality
	go demonstrateDataService(ctx, dataService, log)

	log.Info("MLB LED Scoreboard is running...")
	log.Info("Press Ctrl+C to exit")

	// Keep the application running until context is cancelled
	<-ctx.Done()

	// Cleanup
	dataService.ClearCache()
	log.Info("Application stopped.")
	return nil
}

// demonstrateDataService shows the capabilities of the data service
func demonstrateDataService(ctx context.Context, dataService *data.Service, log *logger.Logger) {
	// Wait a bit before starting demonstrations
	time.Sleep(2 * time.Second)

	log.Info("=== Demonstrating MLB LED Scoreboard Data Services ===")

	// Test 1: Get today's games
	log.Info("1. Fetching today's MLB games...")
	games, err := dataService.GetTodaysGames(ctx)
	if err != nil {
		log.Error("Failed to get today's games: %v", err)
	} else {
		log.Info("Found %d games scheduled for today", len(games))
		for i, game := range games {
			if i >= 3 { // Limit output to first 3 games
				if len(games) > 3 {
					log.Info("   ... and %d more games", len(games)-3)
				}
				break
			}
			log.Info("   %s @ %s - %s",
				game.AwayTeam.Name, game.HomeTeam.Name, game.Status)
		}
	}

	// Test 2: Get MLB news
	time.Sleep(1 * time.Second)
	log.Info("2. Fetching MLB news...")
	news, err := dataService.GetMLBNews(ctx, 5)
	if err != nil {
		log.Error("Failed to get MLB news: %v", err)
	} else {
		log.Info("Retrieved %d MLB news items:", len(news))
		for i, item := range news {
			if i >= 2 { // Limit output to first 2 items
				if len(news) > 2 {
					log.Info("   ... and %d more news items", len(news)-2)
				}
				break
			}
			log.Info("   %s", item.Title)
			log.Debug("     Source: %s, Category: %s", item.Source, item.Category)
		}
	}

	// Test 3: Get current weather (if available)
	time.Sleep(1 * time.Second)
	log.Info("3. Fetching weather data...")
	weather, err := dataService.GetCurrentWeather(ctx)
	if err != nil {
		log.Info("Weather data not available: %v", err)
	} else {
		log.Info("Current weather: %s, %.1f°F in %s",
			weather.Current.Condition,
			weather.Current.Temperature,
			weather.Location.City)
		log.Debug("   Humidity: %d%%, Wind: %.1f mph",
			weather.Current.Humidity, weather.Current.WindSpeed)
	}

	// Test 4: Get division standings
	time.Sleep(1 * time.Second)
	log.Info("4. Fetching division standings...")
	standings, err := dataService.GetStandings(ctx)
	if err != nil {
		log.Error("Failed to get standings: %v", err)
	} else {
		log.Info("Retrieved standings for %d divisions", len(standings))
		for i, division := range standings {
			if i >= 2 { // Show only first 2 divisions
				if len(standings) > 2 {
					log.Info("   ... and %d more divisions", len(standings)-2)
				}
				break
			}
			log.Info("   %s: %d teams", division.Name, len(division.Teams))
			if len(division.Teams) > 0 {
				leader := division.Teams[0]
				log.Info("     Leader: %s (%d-%d, %.3f)",
					leader.Team.Name,
					leader.Record.Wins,
					leader.Record.Losses,
					leader.Record.WinPct)
			}
		}
	}

	// Test 5: Show cache statistics
	time.Sleep(1 * time.Second)
	log.Info("5. Data service cache statistics:")
	stats := dataService.GetCacheStats()
	if games, ok := stats["games_cached"].(int); ok && games > 0 {
		log.Info("   Games cached: %d", games)
	}
	if news, ok := stats["news_items"].(int); ok && news > 0 {
		log.Info("   News items cached: %d", news)
	}
	if weather, ok := stats["weather_locations"].(int); ok && weather > 0 {
		log.Info("   Weather locations cached: %d", weather)
	}

	log.Info("=== Data service demonstration complete ===")
	log.Info("Application will continue running normally...")
	log.Info("In production, this would drive the LED matrix display")
}
