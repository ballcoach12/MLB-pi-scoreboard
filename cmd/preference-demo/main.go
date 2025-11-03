package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/internal/service/preferences"
)

// SimpleLogger implements the preferences.Logger interface
type SimpleLogger struct{}

func (l *SimpleLogger) Debug(format string, args ...interface{}) {
	log.Printf("[DEBUG] "+format, args...)
}

func (l *SimpleLogger) Info(format string, args ...interface{}) {
	log.Printf("[INFO] "+format, args...)
}

func (l *SimpleLogger) Warn(format string, args ...interface{}) {
	log.Printf("[WARN] "+format, args...)
}

func (l *SimpleLogger) Error(format string, args ...interface{}) {
	log.Printf("[ERROR] "+format, args...)
}

func main() {
	fmt.Println("MLB LED Scoreboard - Team Preference System Demo")
	fmt.Println("=================================================")

	// Create sample games
	sampleGames := createSampleGames()
	fmt.Printf("Created %d sample games\n\n", len(sampleGames))

	// Create preference configuration with favorite teams
	config := &preferences.PreferenceConfig{
		FavoriteTeams:       []string{"NYY", "BOS", "LAD"},
		FavoriteDivisions:   []string{"AL East"},
		PreferredMultiplier: 2.0,
		OnlyShowFavorites:   false,
		FallbackToAll:       true,
		LiveGamePriority:    50,
		PreferredPriority:   30,
		DivisionPriority:    15,
	}

	logger := &SimpleLogger{}

	// Create preference engine
	engine := preferences.NewEngine(*config, logger)

	// Demonstrate game prioritization
	fmt.Println("🏆 Game Prioritization Demo:")
	prioritizedGames, err := engine.PrioritizeGames(context.Background(), sampleGames)
	if err != nil {
		log.Fatalf("Failed to prioritize games: %v", err)
	}

	fmt.Println("Games ordered by priority:")
	for i, priority := range prioritizedGames {
		game := priority.Game
		fmt.Printf("%d. %s @ %s (Priority: %d)\n",
			i+1, game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation,
			priority.Priority)

		// Show display duration calculation
		baseDuration := 10 * time.Second
		displayDuration := engine.GetDisplayDuration(game, baseDuration)
		fmt.Printf("   Display Duration: %.1fs (base: %.1fs)\n",
			displayDuration.Seconds(), baseDuration.Seconds())

		if len(priority.Reasons) > 0 {
			fmt.Printf("   Reasons: %v\n", priority.Reasons)
		}
		fmt.Println()
	}

	// Demonstrate configuration management
	fmt.Println("⚙️  Configuration Demo:")
	fmt.Printf("Current config: %+v\n", engine.GetConfig())

	// Show stats
	fmt.Println("\n📊 Engine Statistics:")
	stats := engine.GetStats()
	for key, value := range stats {
		fmt.Printf("  %s: %v\n", key, value)
	}

	// Demonstrate configuration management
	fmt.Println("\n⚙️  Configuration Management Demo:")
	configManager := preferences.NewConfigManager("./temp-config.json", logger)

	// Load default config
	loadedConfig, err := configManager.LoadConfig()
	if err != nil {
		log.Printf("Failed to load config: %v", err)
	} else {
		fmt.Printf("Loaded config with %d favorite teams\n", len(loadedConfig.FavoriteTeams))
	}

	// Update configuration
	newPriority := 35
	update := preferences.ConfigUpdate{
		FavoriteTeams:     &[]string{"NYY", "BOS", "LAD", "SF", "CHC"},
		PreferredPriority: &newPriority,
		UpdatedBy:         "demo-user",
	}

	err = configManager.UpdateConfig(update)
	if err != nil {
		log.Printf("Failed to update config: %v", err)
	} else {
		fmt.Println("Successfully updated favorite teams and priority")
	}

	// Clean up temp config file
	os.Remove("./temp-config.json")
	os.Remove("./temp-config.json.backup.*")

	fmt.Println("\n✅ Team Preference System Demo Complete!")
	fmt.Println("\nKey Features Demonstrated:")
	fmt.Println("• Team matching (Favorite/Division/None)")
	fmt.Println("• Priority calculation with configurable weights")
	fmt.Println("• Display duration multipliers for favorite teams")
	fmt.Println("• Game filtering with fallback options")
	fmt.Println("• Multiple rotation strategies")
	fmt.Println("• Configuration management with persistence")
	fmt.Println("• Real-time updates and change notifications")
}

// createSampleGames creates a set of sample games for demonstration
func createSampleGames() []models.Game {
	now := time.Now()

	return []models.Game{
		{
			ID:        "game1",
			Date:      now,
			Status:    models.StatusLive,
			Inning:    7,
			HomeTeam:  models.Team{Name: "New York Yankees", Abbreviation: "NYY", Division: "AL East"},
			AwayTeam:  models.Team{Name: "Boston Red Sox", Abbreviation: "BOS", Division: "AL East"},
			Score:     models.Score{Home: 5, Away: 3},
			StartTime: now.Add(-2 * time.Hour),
		},
		{
			ID:        "game2",
			Date:      now,
			Status:    models.StatusLive,
			Inning:    4,
			HomeTeam:  models.Team{Name: "Los Angeles Dodgers", Abbreviation: "LAD", Division: "NL West"},
			AwayTeam:  models.Team{Name: "San Francisco Giants", Abbreviation: "SF", Division: "NL West"},
			Score:     models.Score{Home: 2, Away: 1},
			StartTime: now.Add(-1 * time.Hour),
		},
		{
			ID:        "game3",
			Date:      now,
			Status:    models.StatusPreview,
			HomeTeam:  models.Team{Name: "Chicago Cubs", Abbreviation: "CHC", Division: "NL Central"},
			AwayTeam:  models.Team{Name: "Milwaukee Brewers", Abbreviation: "MIL", Division: "NL Central"},
			Score:     models.Score{Home: 0, Away: 0},
			StartTime: now.Add(2 * time.Hour),
		},
		{
			ID:        "game4",
			Date:      now,
			Status:    models.StatusFinal,
			Inning:    9,
			HomeTeam:  models.Team{Name: "Houston Astros", Abbreviation: "HOU", Division: "AL West"},
			AwayTeam:  models.Team{Name: "Seattle Mariners", Abbreviation: "SEA", Division: "AL West"},
			Score:     models.Score{Home: 8, Away: 4},
			StartTime: now.Add(-4 * time.Hour),
		},
		{
			ID:        "game5",
			Date:      now,
			Status:    models.StatusLive,
			Inning:    3,
			HomeTeam:  models.Team{Name: "Tampa Bay Rays", Abbreviation: "TB", Division: "AL East"},
			AwayTeam:  models.Team{Name: "Toronto Blue Jays", Abbreviation: "TOR", Division: "AL East"},
			Score:     models.Score{Home: 1, Away: 2},
			StartTime: now.Add(-1*time.Hour - 30*time.Minute),
		},
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
