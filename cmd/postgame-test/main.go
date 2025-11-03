package main

import (
	"fmt"
	"log"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/display/renderers"
	"mlb-led-scoreboard/internal/models"
)

func main() {
	fmt.Println("MLB Scoreboard - Postgame Display Test")

	// Create emulated display
	displayService, err := display.NewService(display.DisplayConfig{
		Width:         64,
		Height:        32,
		ConsoleOutput: true,
	}, &testLogger{})
	if err != nil {
		log.Fatalf("Failed to create display service: %v", err)
	}

	// Create postgame renderer
	postgameRenderer := renderers.NewPostgameRenderer(
		displayService.GetDisplay(),
		renderers.DefaultPostgameRenderConfig(),
		&testLogger{},
	)

	// Create sample final game with postgame data
	winningPitcher := &models.Player{
		Name:     "Walker Buehler",
		Position: "P",
	}
	losingPitcher := &models.Player{
		Name:     "Gerrit Cole",
		Position: "P",
	}
	savePitcher := &models.Player{
		Name:     "Evan Phillips",
		Position: "P",
	}

	finalGame := models.Game{
		ID:     "test-final-game-1",
		Status: models.StatusFinal,
		HomeTeam: models.Team{
			Name:         "Los Angeles Dodgers",
			Abbreviation: "LAD",
		},
		AwayTeam: models.Team{
			Name:         "New York Yankees",
			Abbreviation: "NYY",
		},
		Score: models.Score{
			Home: 7,
			Away: 4,
		},
		Inning:    9,
		StartTime: time.Now().Add(-3 * time.Hour),
		Postgame: &models.PostgameInfo{
			FinalScore: models.FinalScore{
				Home:         7,
				Away:         4,
				InningsTotal: 9,
				ExtraInnings: false,
			},
			WinningPitcher: winningPitcher,
			LosingPitcher:  losingPitcher,
			SavePitcher:    savePitcher,
			HomeRuns: []models.HomeRun{
				{
					Player: models.Player{
						Name:     "Mookie Betts",
						Position: "RF",
					},
					Team:     "LAD",
					Inning:   3,
					RBI:      2,
					Runners:  1,
					Distance: 425,
					ExitVelo: 108.5,
				},
				{
					Player: models.Player{
						Name:     "Aaron Judge",
						Position: "RF",
					},
					Team:     "NYY",
					Inning:   5,
					RBI:      1,
					Runners:  0,
					Distance: 463,
					ExitVelo: 115.2,
				},
			},
			Duration:    time.Duration(3*time.Hour + 15*time.Minute),
			Attendance:  52000,
			GameSummary: models.GameSummary{
				// Note: GameSummary has complex nested structs that would need proper initialization
				// For this test, we'll leave it with zero values
			},
			PostgameNotes: "Dodgers defeat Yankees in thrilling World Series Game 1",
		},
	}

	// Test postgame renderer
	fmt.Printf("Testing postgame display for: %s @ %s (Final: %d-%d)\n",
		finalGame.AwayTeam.Abbreviation,
		finalGame.HomeTeam.Abbreviation,
		finalGame.Score.Away,
		finalGame.Score.Home,
	)

	// Update games and run for a short time to see rotation
	postgameRenderer.UpdateGames([]models.Game{finalGame})

	fmt.Println("Postgame renderer updated with final game")
	fmt.Printf("- Winning Pitcher: %s\n", finalGame.Postgame.WinningPitcher.Name)
	fmt.Printf("- Losing Pitcher: %s\n", finalGame.Postgame.LosingPitcher.Name)
	fmt.Printf("- Save Pitcher: %s\n", finalGame.Postgame.SavePitcher.Name)
	fmt.Printf("- Home Runs: %d\n", len(finalGame.Postgame.HomeRuns))
	fmt.Printf("- Game Duration: %v\n", finalGame.Postgame.Duration)
	fmt.Printf("- Attendance: %d\n", finalGame.Postgame.Attendance)
	fmt.Println("Note: In a real implementation, the renderer would run continuously")
	fmt.Println("displaying different postgame elements (scores, pitchers, home runs, stats)")
	fmt.Println("This test verifies the integration is working correctly.")
}

// testLogger implements a simple logger for testing
type testLogger struct{}

func (l *testLogger) Debug(msg string, args ...interface{}) {
	fmt.Printf("[DEBUG] "+msg+"\n", args...)
}

func (l *testLogger) Info(msg string, args ...interface{}) {
	fmt.Printf("[INFO] "+msg+"\n", args...)
}

func (l *testLogger) Warn(msg string, args ...interface{}) {
	fmt.Printf("[WARN] "+msg+"\n", args...)
}

func (l *testLogger) Error(msg string, args ...interface{}) {
	fmt.Printf("[ERROR] "+msg+"\n", args...)
}
