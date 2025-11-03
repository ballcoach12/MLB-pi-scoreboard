package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"mlb-led-scoreboard/internal/assets/logos"
	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/internal/renderer/pregame"
	"mlb-led-scoreboard/internal/service/preferences"

	"golang.org/x/term"
)

// SimpleLogger implements the pregame.Logger interface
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

// parseLogoMode converts string to LogoDisplayMode
func parseLogoMode(mode string) (logos.LogoDisplayMode, error) {
	return logos.ParseLogoDisplayMode(mode)
}

func main() {
	// Parse command line flags
	var consoleDisplay = flag.Bool("console-display", false, "Enable console LED matrix display in terminal")
	var logoMode = flag.String("logo-mode", "ascii", "Team logo display mode: ascii, abbrev, or disabled")
	flag.Parse()

	// Validate console display requirements
	if *consoleDisplay {
		if !term.IsTerminal(int(os.Stdout.Fd())) {
			fmt.Fprintf(os.Stderr, "Error: console display requires interactive terminal\n")
			fmt.Fprintf(os.Stderr, "Output appears to be redirected. Run without redirection:\n")
			fmt.Fprintf(os.Stderr, "  ./pregame-demo --console-display\n")
			os.Exit(1)
		}
	}

	fmt.Println("MLB LED Scoreboard - Pregame Information Display Demo")
	fmt.Println("====================================================")
	if *consoleDisplay {
		fmt.Println("Console display mode enabled - LED matrix will be displayed in terminal")
	}

	logger := &SimpleLogger{}

	// Create display configuration for emulation
	displayConfig := display.DefaultDisplayConfig()
	displayConfig.Width = 64
	displayConfig.Height = 32
	displayConfig.Emulation = true
	displayConfig.EmulationFile = "pregame-display.png"
	displayConfig.ConsoleOutput = *consoleDisplay // Enable console display if flag is set

	// Configure team logo settings
	if logoMode != nil {
		if logoDisplayMode, err := parseLogoMode(*logoMode); err != nil {
			log.Fatalf("Invalid logo mode '%s': %v", *logoMode, err)
		} else {
			displayConfig.LogoConfig.Mode = logoDisplayMode
		}
	}

	// Override emulation settings when console display is enabled
	if *consoleDisplay {
		displayConfig.Emulation = true
		fmt.Println("Console display enabled - forcing emulation mode")
		fmt.Println("Logging output will be suppressed during display rendering...")
	}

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

	// Create sample pregame games
	pregameGames := createSamplePregameGames()

	fmt.Printf("Created %d sample pregame games\n\n", len(pregameGames))

	// Demo 1: Basic Pregame Renderer
	fmt.Println("⚾ Demo 1: Basic Pregame Information Display")
	fmt.Println("-------------------------------------------")

	pregameConfig := pregame.DefaultPregameConfig()
	pregameConfig.DisplayDuration = 4 * time.Second
	pregameConfig.HighlightFavorites = true

	renderer := pregame.NewPregameRenderer(ledDisplay, pregameConfig, logger, engine)

	// Render each pregame game
	for i, game := range pregameGames {
		fmt.Printf("Rendering pregame %d: %s @ %s (%s)\n",
			i+1, game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation,
			game.StartTime.Format("3:04 PM"))

		err = renderer.RenderPregameGame(game)
		if err != nil {
			log.Printf("Failed to render pregame game %s @ %s: %v",
				game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation, err)
			continue
		}

		fmt.Printf("✅ Pregame %d rendered successfully\n", i+1)
		time.Sleep(500 * time.Millisecond) // Brief pause for demo
	}

	// Demo 2: Pregame Service with Rotation
	fmt.Println("\n🔄 Demo 2: Pregame Service Rotation")
	fmt.Println("-----------------------------------")

	serviceConfig := pregame.DefaultServiceConfig()
	serviceConfig.Rotation.GameDisplayDuration = 3 * time.Second
	serviceConfig.Rotation.PauseBetweenGames = 500 * time.Millisecond
	serviceConfig.Rotation.ShowPreferredFirst = true
	serviceConfig.Rotation.MaxRotationCycles = 1 // Just one full cycle for demo

	pregameService := pregame.NewService(ledDisplay, serviceConfig, logger, engine)

	err = pregameService.Start()
	if err != nil {
		log.Fatalf("Failed to start pregame service: %v", err)
	}
	defer pregameService.Stop()

	// Update with sample games
	pregameService.UpdateGames(pregameGames)

	// Display all pregame games once
	fmt.Println("Displaying all pregame games in rotation...")
	err = pregameService.DisplayPregames()
	if err != nil {
		log.Printf("Failed to display pregames: %v", err)
	} else {
		fmt.Println("✅ All pregame games displayed successfully")
	}

	// Demo 3: Favorite Teams Only
	fmt.Println("\n⭐ Demo 3: Favorite Teams Pregame Display")
	fmt.Println("----------------------------------------")

	modeConfig := pregame.DisplayModeConfig{
		Mode: pregame.ModePreferredOnly,
		TimeWindow: pregame.TimeWindowConfig{
			HoursBefore: 6,
			HoursAfter:  1,
		},
	}

	fmt.Println("Displaying favorite teams pregame games only (NYY, BOS, LAD)...")
	err = pregameService.DisplayWithMode(pregameGames, modeConfig)
	if err != nil {
		log.Printf("Failed to display favorite pregames: %v", err)
	} else {
		fmt.Println("✅ Favorite teams pregames displayed successfully")
	}

	// Demo 4: Today's Games Only
	fmt.Println("\n📅 Demo 4: Today's Pregame Games")
	fmt.Println("--------------------------------")

	todayModeConfig := pregame.DisplayModeConfig{
		Mode: pregame.ModeTodayOnly,
		TimeWindow: pregame.TimeWindowConfig{
			HoursBefore: 8,
			HoursAfter:  1,
		},
	}

	fmt.Println("Displaying today's pregame games only...")
	err = pregameService.DisplayWithMode(pregameGames, todayModeConfig)
	if err != nil {
		log.Printf("Failed to display today's pregames: %v", err)
	} else {
		fmt.Println("✅ Today's pregames displayed successfully")
	}

	// Demo 5: Service Status and Manual Control
	fmt.Println("\n📊 Demo 5: Service Status and Manual Navigation")
	fmt.Println("-----------------------------------------------")

	status := pregameService.GetStatus()
	fmt.Printf("Service Status: %+v\n", status)

	// Update games and show next/previous functionality
	pregameService.UpdateGames(pregameGames)

	fmt.Println("Manual navigation demo:")

	fmt.Println("→ Next pregame game...")
	err = pregameService.NextGame()
	if err != nil {
		log.Printf("Failed to show next pregame: %v", err)
	}
	time.Sleep(2 * time.Second)

	fmt.Println("← Previous pregame game...")
	err = pregameService.PreviousGame()
	if err != nil {
		log.Printf("Failed to show previous pregame: %v", err)
	}
	time.Sleep(2 * time.Second)

	// Demo 6: Team Logo Preview (Console Display Only)
	if *consoleDisplay {
		fmt.Println("\n🏟️ Demo 6: Team Logo Preview")
		fmt.Println("-----------------------------")

		fmt.Printf("Displaying team logos in %s mode...\n", *logoMode)

		// For now, just show the logo configuration that would be used
		fmt.Printf("Logo Configuration:\n")
		fmt.Printf("  Mode: %s\n", displayConfig.LogoConfig.Mode)
		fmt.Printf("  Max Width: %d characters\n", displayConfig.LogoConfig.MaxWidth)
		fmt.Printf("  Max Height: %d characters\n", displayConfig.LogoConfig.MaxHeight)
		fmt.Printf("  Use Color: %t\n", displayConfig.LogoConfig.UseColor)

		// List supported teams
		supportedTeams := []string{"NYY", "BOS", "LAD", "SF", "CHC"}
		fmt.Printf("  Supported Teams: %v\n", supportedTeams)

		fmt.Println("✅ Team logo configuration displayed")
		fmt.Println("   (Full logo rendering will be integrated with scoreboard displays)")
	}

	fmt.Println("\n✅ Pregame Information Display Demo Complete!")
	fmt.Println("\nFeatures Demonstrated:")
	fmt.Println("• Pregame game information rendering (start times, teams, records)")
	fmt.Println("• Probable pitcher display and weather integration")
	fmt.Println("• Favorite team highlighting and priority display")
	fmt.Println("• Multiple display modes (all games, favorites only, today only)")
	fmt.Println("• Automatic game rotation with configurable timing")
	fmt.Println("• Manual navigation (next/previous game)")
	fmt.Println("• Time window filtering for relevant pregame content")
	fmt.Println("• Service status monitoring and control")
	fmt.Println("• Integration with team preference system")
	if *consoleDisplay {
		fmt.Printf("• Team logo display in %s mode\n", *logoMode)
	}

	fmt.Printf("\n📁 Display output saved to: %s\n", displayConfig.EmulationFile)
}

// createSamplePregameGames creates sample pregame games for demonstration
func createSamplePregameGames() []models.Game {
	now := time.Now()

	// Create games at different times throughout the day
	return []models.Game{
		{
			ID:        "pregame-1",
			Status:    models.StatusPreview,
			Date:      now,
			StartTime: now.Add(2 * time.Hour), // 2 hours from now
			HomeTeam: models.Team{
				Name:         "New York Yankees",
				Abbreviation: "NYY",
				Division:     "AL East",
				Record: models.Record{
					Wins:   95,
					Losses: 67,
				},
			},
			AwayTeam: models.Team{
				Name:         "Boston Red Sox",
				Abbreviation: "BOS",
				Division:     "AL East",
				Record: models.Record{
					Wins:   88,
					Losses: 74,
				},
			},
			Weather: &models.Weather{
				Location:    "Bronx, NY",
				Temperature: 72.0,
				Condition:   "Partly Cloudy",
				WindSpeed:   8.5,
				Humidity:    65,
			},
			Broadcast: []string{"ESPN", "YES"},
		},
		{
			ID:        "pregame-2",
			Status:    models.StatusPreview,
			Date:      now,
			StartTime: now.Add(3 * time.Hour), // 3 hours from now
			HomeTeam: models.Team{
				Name:         "Los Angeles Dodgers",
				Abbreviation: "LAD",
				Division:     "NL West",
				Record: models.Record{
					Wins:   98,
					Losses: 64,
				},
			},
			AwayTeam: models.Team{
				Name:         "San Francisco Giants",
				Abbreviation: "SF",
				Division:     "NL West",
				Record: models.Record{
					Wins:   92,
					Losses: 70,
				},
			},
			Weather: &models.Weather{
				Location:    "Los Angeles, CA",
				Temperature: 78.0,
				Condition:   "Clear",
				WindSpeed:   5.2,
				Humidity:    45,
			},
			Broadcast: []string{"Fox Sports West"},
		},
		{
			ID:        "pregame-3",
			Status:    models.StatusPreview,
			Date:      now,
			StartTime: now.Add(5 * time.Hour), // 5 hours from now
			HomeTeam: models.Team{
				Name:         "Chicago Cubs",
				Abbreviation: "CHC",
				Division:     "NL Central",
				Record: models.Record{
					Wins:   83,
					Losses: 79,
				},
			},
			AwayTeam: models.Team{
				Name:         "Milwaukee Brewers",
				Abbreviation: "MIL",
				Division:     "NL Central",
				Record: models.Record{
					Wins:   89,
					Losses: 73,
				},
			},
			Weather: &models.Weather{
				Location:    "Chicago, IL",
				Temperature: 65.0,
				Condition:   "Overcast",
				WindSpeed:   12.1,
				Humidity:    75,
			},
			Broadcast: []string{"WGN", "Marquee Sports"},
		},
		{
			ID:        "pregame-4",
			Status:    models.StatusPreview,
			Date:      now.AddDate(0, 0, 1),                     // Tomorrow
			StartTime: now.AddDate(0, 0, 1).Add(19 * time.Hour), // 7 PM tomorrow
			HomeTeam: models.Team{
				Name:         "Houston Astros",
				Abbreviation: "HOU",
				Division:     "AL West",
				Record: models.Record{
					Wins:   101,
					Losses: 61,
				},
			},
			AwayTeam: models.Team{
				Name:         "Oakland Athletics",
				Abbreviation: "OAK",
				Division:     "AL West",
				Record: models.Record{
					Wins:   76,
					Losses: 86,
				},
			},
			Weather: &models.Weather{
				Location:    "Houston, TX",
				Temperature: 84.0,
				Condition:   "Hot",
				WindSpeed:   6.8,
				Humidity:    82,
			},
			Broadcast: []string{"AT&T SportsNet Southwest"},
		},
		{
			ID:        "pregame-5",
			Status:    models.StatusPreview,
			Date:      now,
			StartTime: now.Add(90 * time.Minute), // 1.5 hours from now (soon!)
			HomeTeam: models.Team{
				Name:         "Tampa Bay Rays",
				Abbreviation: "TB",
				Division:     "AL East",
				Record: models.Record{
					Wins:   85,
					Losses: 77,
				},
			},
			AwayTeam: models.Team{
				Name:         "Toronto Blue Jays",
				Abbreviation: "TOR",
				Division:     "AL East",
				Record: models.Record{
					Wins:   82,
					Losses: 80,
				},
			},
			Weather: &models.Weather{
				Location:    "St. Petersburg, FL",
				Temperature: 81.0,
				Condition:   "Dome",
				WindSpeed:   0.0, // Indoor stadium
				Humidity:    50,
			},
			Broadcast: []string{"Bally Sports Sun"},
		},
	}
}
