package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"mlb-led-scoreboard/internal/assets/logos"
	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/display/terminal"

	"golang.org/x/term"
)

// SimpleLogger implements the display.Logger interface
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
	var consoleDisplay = flag.Bool("console-display", false, "Enable console LED matrix display in terminal")
	var logoMode = flag.String("logo-mode", "ascii", "Team logo display mode: ascii, abbrev, or disabled")
	flag.Parse()

	// Validate console display requirements
	if *consoleDisplay {
		if !term.IsTerminal(int(os.Stdout.Fd())) {
			fmt.Fprintf(os.Stderr, "Error: console display requires interactive terminal\n")
			os.Exit(1)
		}
		fmt.Println("Team Logo Console Display Test")
		fmt.Println("==============================")
		fmt.Printf("Logo mode: %s\n", *logoMode)
		fmt.Println("Starting in 2 seconds...")
		time.Sleep(2 * time.Second)
	} else {
		fmt.Println("Team Logo Console Display Test")
		fmt.Println("Use --console-display to test terminal logo rendering")
		return
	}

	logger := &SimpleLogger{}

	// Parse logo mode
	logoDisplayMode, err := logos.ParseLogoDisplayMode(*logoMode)
	if err != nil {
		log.Fatalf("Invalid logo mode '%s': %v", *logoMode, err)
	}

	// Create display configuration for console
	displayConfig := display.DefaultDisplayConfig()
	displayConfig.Width = 64
	displayConfig.Height = 32
	displayConfig.Emulation = true
	displayConfig.ConsoleOutput = *consoleDisplay
	displayConfig.LogoConfig.Mode = logoDisplayMode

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

	// Get display and canvas
	ledDisplay := displayService.GetDisplay()
	canvas := ledDisplay.GetCanvas()

	// Test team logo rendering
	fmt.Println("Testing team logo rendering...")

	// Get supported teams
	supportedTeams := logos.GetSupportedTeams()
	fmt.Printf("Found %d supported teams: %v\n", len(supportedTeams), supportedTeams)

	// Create terminal capabilities for logo rendering
	caps, err := terminal.DetectTerminalCapabilities()
	if err != nil {
		log.Fatalf("Failed to detect terminal capabilities: %v", err)
	}

	// Create color renderer and logo renderer
	colorRenderer := terminal.NewColorRenderer(caps)
	logoRenderer := terminal.NewLogoRenderer(colorRenderer, displayConfig.LogoConfig, caps)

	// Test each team logo
	for _, teamCode := range supportedTeams {
		fmt.Printf("Displaying logo for team: %s\n", teamCode)

		// Clear canvas
		canvas.Clear()

		// Get logo dimensions
		width, height, err := logoRenderer.GetLogoDimensions(teamCode)
		if err != nil {
			log.Printf("Failed to get logo dimensions for %s: %v", teamCode, err)
			continue
		}

		fmt.Printf("Logo dimensions: %dx%d\n", width, height)

		// Calculate position (center the logo)
		startX := (64 - width) / 2
		startY := (32 - height) / 2

		// Render logo
		cells, err := logoRenderer.RenderTeamLogo(teamCode, startX, startY)
		if err != nil {
			log.Printf("Failed to render logo for %s: %v", teamCode, err)
			continue
		}

		fmt.Printf("Rendered %d logo cells\n", len(cells))

		// Set pixels on canvas based on logo cells
		for _, cell := range cells {
			if cell.X >= 0 && cell.X < 64 && cell.Y >= 0 && cell.Y < 32 {
				// Convert terminal cell color to canvas color
				// For simplicity, use team primary colors
				teamColors, err := logos.GetTeamColors(teamCode)
				if err == nil {
					canvas.Set(cell.X, cell.Y, teamColors.Primary)
				}
			}
		}

		// Display the logo
		err = ledDisplay.Show()
		if err != nil {
			log.Printf("Failed to show logo for %s: %v", teamCode, err)
		}

		// Show each logo for 3 seconds
		time.Sleep(3 * time.Second)
	}

	// Test logo preview function
	fmt.Println("Testing logo preview function...")

	// Clear screen and show logo preview
	canvas.Clear()
	ledDisplay.Show()

	// Get logo preview text
	preview, err := logoRenderer.RenderLogoPreview()
	if err != nil {
		log.Printf("Failed to generate logo preview: %v", err)
	} else {
		// Clear terminal and show preview
		fmt.Print(terminal.ClearScreen())
		fmt.Print(preview)
		time.Sleep(5 * time.Second)
	}

	// Clear and exit
	canvas.Clear()
	ledDisplay.Show()

	fmt.Println("\nTeam logo test complete!")
	fmt.Printf("Tested %d teams in %s mode\n", len(supportedTeams), *logoMode)
}
