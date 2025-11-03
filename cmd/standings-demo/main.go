package main

import (
	"fmt"
	"log"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/internal/renderer/standings"
	"mlb-led-scoreboard/internal/service/preferences"
)

// SimpleLogger implements the standings.Logger interface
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
	fmt.Println("MLB LED Scoreboard - Standings Display Demo")
	fmt.Println("===========================================")

	logger := &SimpleLogger{}

	// Create display configuration for emulation
	displayConfig := display.DefaultDisplayConfig()
	displayConfig.Width = 64
	displayConfig.Height = 32
	displayConfig.Emulation = true
	displayConfig.EmulationFile = "standings-display.png"

	// Create display service
	displayService, err := display.NewService(displayConfig, logger)
	if err != nil {
		log.Fatalf("Failed to create display service: %v", err)
	}

	err = displayService.Initialize()
	if err != nil {
		log.Fatalf("Failed to initialize display service: %v", err)
	}
	defer displayService.Close()

	// Get the underlying display interface
	ledDisplay := displayService.GetDisplay()

	// Create preference engine for favorite teams
	preferenceConfig := preferences.PreferenceConfig{
		FavoriteTeams:       []string{"NYY", "BOS", "LAD"},
		FavoriteDivisions:   []string{"AL East", "NL West"},
		PreferredMultiplier: 2.0,
		LiveGamePriority:    50,
		PreferredPriority:   30,
		DivisionPriority:    15,
	}

	engine := preferences.NewEngine(preferenceConfig, logger)

	// Create sample divisions with standings
	divisions := createSampleDivisions()

	fmt.Printf("Created %d sample divisions\n\n", len(divisions))

	// Demo 1: Basic Standings Renderer
	fmt.Println("🏆 Demo 1: Basic Division Standings")
	fmt.Println("-----------------------------------")

	standingsConfig := standings.DefaultStandingsConfig()
	standingsConfig.HighlightFavorites = true
	standingsConfig.DisplayDuration = 3 * time.Second

	renderer := standings.NewStandingsRenderer(ledDisplay, standingsConfig, logger, engine)

	// Render each division
	for i, division := range divisions {
		fmt.Printf("Rendering %s (%d teams)\n", division.Name, len(division.Teams))

		err = renderer.RenderDivisionStandings(division)
		if err != nil {
			log.Printf("Failed to render division %s: %v", division.Name, err)
			continue
		}

		fmt.Printf("✅ Division %d rendered successfully\n", i+1)
		time.Sleep(1 * time.Second) // Brief pause for demo
	}

	// Demo 2: Division Rotation Service
	fmt.Println("\n🔄 Demo 2: Division Rotation Service")
	fmt.Println("------------------------------------")

	serviceConfig := standings.DefaultServiceConfig()
	serviceConfig.Rotation.DivisionDisplayDuration = 2 * time.Second
	serviceConfig.Rotation.PauseBetweenDivisions = 500 * time.Millisecond
	serviceConfig.Rotation.ShowPreferredFirst = true
	serviceConfig.Rotation.MaxRotationCycles = 1 // Just one full cycle for demo

	standingsService := standings.NewService(ledDisplay, serviceConfig, logger, engine)

	err = standingsService.Start()
	if err != nil {
		log.Fatalf("Failed to start standings service: %v", err)
	}
	defer standingsService.Stop()

	// Display all divisions once
	fmt.Println("Displaying all divisions in sequence...")
	err = standingsService.DisplayStandings()
	if err != nil {
		log.Printf("Failed to display standings: %v", err)
	} else {
		fmt.Println("✅ All divisions displayed successfully")
	}

	// Demo 3: Preferred Divisions Only
	fmt.Println("\n⭐ Demo 3: Preferred Divisions Display")
	fmt.Println("-------------------------------------")

	modeConfig := standings.DisplayModeConfig{
		Mode:       standings.ModePreferredOnly,
		Duration:   5 * time.Second,
		AutoReturn: false,
	}

	fmt.Println("Displaying preferred divisions only (AL East, NL West)...")
	err = standingsService.DisplayWithMode(divisions, modeConfig)
	if err != nil {
		log.Printf("Failed to display preferred divisions: %v", err)
	} else {
		fmt.Println("✅ Preferred divisions displayed successfully")
	}

	// Demo 4: Single Division Display
	fmt.Println("\n🎯 Demo 4: Single Division Display")
	fmt.Println("----------------------------------")

	singleModeConfig := standings.DisplayModeConfig{
		Mode:         standings.ModeSingleDivision,
		DivisionName: "AL East",
		Duration:     3 * time.Second,
		AutoReturn:   false,
	}

	fmt.Println("Displaying AL East division only...")
	err = standingsService.DisplayWithMode(divisions, singleModeConfig)
	if err != nil {
		log.Printf("Failed to display AL East: %v", err)
	} else {
		fmt.Println("✅ AL East displayed successfully")
	}

	// Demo 5: Service Status and Control
	fmt.Println("\n📊 Demo 5: Service Status and Manual Control")
	fmt.Println("--------------------------------------------")

	status := standingsService.GetStatus()
	fmt.Printf("Service Status: %+v\n", status)

	// Update divisions and show next/previous functionality
	standingsService.UpdateStandings(divisions)

	fmt.Println("Manual navigation demo:")

	fmt.Println("→ Next division...")
	err = standingsService.NextDivision()
	if err != nil {
		log.Printf("Failed to show next division: %v", err)
	}
	time.Sleep(1 * time.Second)

	fmt.Println("← Previous division...")
	err = standingsService.PreviousDivision()
	if err != nil {
		log.Printf("Failed to show previous division: %v", err)
	}

	fmt.Println("\n✅ Standings Display Demo Complete!")
	fmt.Println("\nFeatures Demonstrated:")
	fmt.Println("• Division standings rendering with team records")
	fmt.Println("• Games back calculation and display")
	fmt.Println("• Favorite team highlighting")
	fmt.Println("• Preference-based division filtering")
	fmt.Println("• Multiple display modes (all, preferred, single)")
	fmt.Println("• Division rotation service with timing control")
	fmt.Println("• Manual navigation (next/previous division)")
	fmt.Println("• Configurable display options and timing")
	fmt.Println("• Integration with team preference system")

	fmt.Printf("\n📁 Display output saved to: %s\n", displayConfig.EmulationFile)
}

// createSampleDivisions creates sample MLB division standings for demonstration
func createSampleDivisions() []models.Division {
	return []models.Division{
		{
			Name: "AL East",
			Teams: []models.TeamStanding{
				{
					Team: models.Team{
						Name:         "New York Yankees",
						Abbreviation: "NYY",
						Division:     "AL East",
					},
					Record: models.Record{Wins: 95, Losses: 67},
				},
				{
					Team: models.Team{
						Name:         "Boston Red Sox",
						Abbreviation: "BOS",
						Division:     "AL East",
					},
					Record: models.Record{Wins: 88, Losses: 74},
				},
				{
					Team: models.Team{
						Name:         "Tampa Bay Rays",
						Abbreviation: "TB",
						Division:     "AL East",
					},
					Record: models.Record{Wins: 85, Losses: 77},
				},
				{
					Team: models.Team{
						Name:         "Toronto Blue Jays",
						Abbreviation: "TOR",
						Division:     "AL East",
					},
					Record: models.Record{Wins: 82, Losses: 80},
				},
				{
					Team: models.Team{
						Name:         "Baltimore Orioles",
						Abbreviation: "BAL",
						Division:     "AL East",
					},
					Record: models.Record{Wins: 71, Losses: 91},
				},
			},
		},
		{
			Name: "NL West",
			Teams: []models.TeamStanding{
				{
					Team: models.Team{
						Name:         "Los Angeles Dodgers",
						Abbreviation: "LAD",
						Division:     "NL West",
					},
					Record: models.Record{Wins: 98, Losses: 64},
				},
				{
					Team: models.Team{
						Name:         "San Francisco Giants",
						Abbreviation: "SF",
						Division:     "NL West",
					},
					Record: models.Record{Wins: 92, Losses: 70},
				},
				{
					Team: models.Team{
						Name:         "San Diego Padres",
						Abbreviation: "SD",
						Division:     "NL West",
					},
					Record: models.Record{Wins: 89, Losses: 73},
				},
				{
					Team: models.Team{
						Name:         "Colorado Rockies",
						Abbreviation: "COL",
						Division:     "NL West",
					},
					Record: models.Record{Wins: 74, Losses: 88},
				},
				{
					Team: models.Team{
						Name:         "Arizona Diamondbacks",
						Abbreviation: "ARI",
						Division:     "NL West",
					},
					Record: models.Record{Wins: 68, Losses: 94},
				},
			},
		},
		{
			Name: "AL Central",
			Teams: []models.TeamStanding{
				{
					Team: models.Team{
						Name:         "Chicago White Sox",
						Abbreviation: "CWS",
						Division:     "AL Central",
					},
					Record: models.Record{Wins: 91, Losses: 71},
				},
				{
					Team: models.Team{
						Name:         "Cleveland Guardians",
						Abbreviation: "CLE",
						Division:     "AL Central",
					},
					Record: models.Record{Wins: 87, Losses: 75},
				},
				{
					Team: models.Team{
						Name:         "Detroit Tigers",
						Abbreviation: "DET",
						Division:     "AL Central",
					},
					Record: models.Record{Wins: 79, Losses: 83},
				},
				{
					Team: models.Team{
						Name:         "Minnesota Twins",
						Abbreviation: "MIN",
						Division:     "AL Central",
					},
					Record: models.Record{Wins: 77, Losses: 85},
				},
				{
					Team: models.Team{
						Name:         "Kansas City Royals",
						Abbreviation: "KC",
						Division:     "AL Central",
					},
					Record: models.Record{Wins: 72, Losses: 90},
				},
			},
		},
	}
}
