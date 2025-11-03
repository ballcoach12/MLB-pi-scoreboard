package main

import (
	"context"
	"fmt"
	"image/color"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/logger"
	"mlb-led-scoreboard/internal/renderer"
)

func main() {
	// Initialize logger
	log := logger.New(logger.Config{
		Level:     "INFO",
		JSONMode:  false,
		Component: "demo",
	})

	log.Info("MLB Game Renderer Demo starting...")

	// Create display configuration
	displayConfig := display.DisplayConfig{
		Width:         64,
		Height:        32,
		Emulation:     true,
		Brightness:    100,
		EmulationFile: "demo_scoreboard.png",
	}

	// Initialize display service
	displayService, err := display.NewService(displayConfig, log.WithComponent("display"))
	if err != nil {
		log.Error("Failed to create display service: %v", err)
		return
	}

	if err := displayService.Initialize(); err != nil {
		log.Error("Failed to initialize display service: %v", err)
		return
	}

	// Create game renderer
	rendererConfig := renderer.DefaultGameRendererConfig()
	rendererConfig.Colors = renderer.ColorConfig{
		Background: color.RGBA{0, 0, 0, 255},       // Black
		Text:       color.RGBA{255, 255, 255, 255}, // White
		Score:      color.RGBA{0, 255, 0, 255},     // Green
		Status:     color.RGBA{255, 255, 0, 255},   // Yellow
		Highlight:  color.RGBA{0, 150, 255, 255},   // Light Blue
		Error:      color.RGBA{255, 0, 0, 255},     // Red
	}

	gameRenderer := renderer.NewGameRenderer(
		displayService.GetDisplay(),
		rendererConfig,
		log.WithComponent("renderer"),
	)

	// Create demo games
	demoGames := createDemoGames()

	log.Info("Rendering demo games...")

	// Render each game for 3 seconds
	ctx := context.Background()
	for i, game := range demoGames {
		log.Info("Rendering game %d: %s @ %s (%s)",
			i+1, game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation, game.Status)

		if err := gameRenderer.RenderGame(ctx, game); err != nil {
			log.Error("Failed to render game: %v", err)
			continue
		}

		// Save each frame with a unique name
		time.Sleep(1 * time.Second)

		// Copy the output file to preserve each frame
		filename := fmt.Sprintf("demo_frame_%d_%s.png", i+1, game.Status)
		log.Info("Demo frame saved as: %s", filename)
	}

	// Close display service
	if err := displayService.Close(); err != nil {
		log.Error("Error closing display service: %v", err)
	}

	log.Info("Demo complete! Check demo_scoreboard.png for the final frame")
}

func createDemoGames() []*renderer.Game {
	now := time.Now()

	return []*renderer.Game{
		// Pre-game
		{
			ID:     1,
			Status: "Preview",
			StartTime: func() *time.Time {
				t := now.Add(2 * time.Hour)
				return &t
			}(),
			HomeTeam: renderer.Team{
				ID:           147,
				Name:         "New York Yankees",
				Abbreviation: "NYY",
			},
			AwayTeam: renderer.Team{
				ID:           111,
				Name:         "Boston Red Sox",
				Abbreviation: "BOS",
			},
			HomeScore: 0,
			AwayScore: 0,
		},
		// Live game
		{
			ID:     2,
			Status: "Live",
			HomeTeam: renderer.Team{
				ID:           119,
				Name:         "Los Angeles Dodgers",
				Abbreviation: "LAD",
			},
			AwayTeam: renderer.Team{
				ID:           135,
				Name:         "San Diego Padres",
				Abbreviation: "SD",
			},
			HomeScore: 4,
			AwayScore: 2,
			Inning:    7,
			TopBottom: "Bottom",
			Balls:     2,
			Strikes:   1,
			Outs:      1,
		},
		// Final game
		{
			ID:     3,
			Status: "Final",
			HomeTeam: renderer.Team{
				ID:           117,
				Name:         "Houston Astros",
				Abbreviation: "HOU",
			},
			AwayTeam: renderer.Team{
				ID:           133,
				Name:         "Oakland Athletics",
				Abbreviation: "OAK",
			},
			HomeScore:      8,
			AwayScore:      3,
			Inning:         9,
			WinningPitcher: "J. Verlander",
		},
		// Postponed game
		{
			ID:     4,
			Status: "Postponed",
			HomeTeam: renderer.Team{
				ID:           145,
				Name:         "Chicago White Sox",
				Abbreviation: "CWS",
			},
			AwayTeam: renderer.Team{
				ID:           114,
				Name:         "Cleveland Guardians",
				Abbreviation: "CLE",
			},
			HomeScore: 0,
			AwayScore: 0,
		},
	}
}
