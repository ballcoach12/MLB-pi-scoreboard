package main

import (
	"flag"
	"fmt"
	"image/color"
	"log"
	"os"
	"time"

	"mlb-led-scoreboard/internal/display"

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
	flag.Parse()

	if *consoleDisplay {
		if !term.IsTerminal(int(os.Stdout.Fd())) {
			fmt.Fprintf(os.Stderr, "Error: console display requires interactive terminal\n")
			os.Exit(1)
		}
		fmt.Println("Simple Scoreboard Display Test")
		fmt.Println("==============================")
		fmt.Println("Starting in 2 seconds...")
		time.Sleep(2 * time.Second)
	} else {
		fmt.Println("Simple Scoreboard Display Test")
		fmt.Println("Use --console-display to test terminal rendering")
		return
	}

	logger := &SimpleLogger{}

	// Create display configuration for console
	displayConfig := display.DefaultDisplayConfig()
	displayConfig.Width = 64
	displayConfig.Height = 32
	displayConfig.Emulation = true
	displayConfig.ConsoleOutput = *consoleDisplay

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

	// Test 1: Simple text-like pattern
	fmt.Println("Test 1: Simple text-like scoreboard pattern")

	canvas.Clear()

	// Draw "SCOREBOARD" in a simple block pattern
	// S
	canvas.FillRect(2, 2, 6, 2, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	canvas.FillRect(2, 4, 2, 4, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	canvas.FillRect(2, 8, 6, 2, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	canvas.FillRect(6, 10, 2, 4, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	canvas.FillRect(2, 14, 6, 2, color.RGBA{R: 255, G: 255, B: 255, A: 255})

	// Add some colored elements to represent teams
	canvas.FillRect(12, 5, 8, 4, color.RGBA{R: 255, G: 0, B: 0, A: 255})  // Red team
	canvas.FillRect(12, 12, 8, 4, color.RGBA{R: 0, G: 0, B: 255, A: 255}) // Blue team

	// Add score-like elements
	canvas.FillRect(25, 6, 4, 6, color.RGBA{R: 255, G: 255, B: 0, A: 255}) // Score 1
	canvas.FillRect(32, 6, 4, 6, color.RGBA{R: 255, G: 255, B: 0, A: 255}) // Score 2

	// Show the display
	err = ledDisplay.Show()
	if err != nil {
		log.Printf("Failed to show test pattern: %v", err)
	}

	time.Sleep(5 * time.Second)

	// Test 2: Team logo simulation
	fmt.Println("Test 2: Team logo simulation")

	canvas.Clear()

	// Create a simple team logo pattern (like "NY" for Yankees)
	// N
	canvas.FillRect(20, 10, 2, 12, color.RGBA{R: 19, G: 39, B: 79, A: 255}) // Left line
	canvas.FillRect(26, 10, 2, 12, color.RGBA{R: 19, G: 39, B: 79, A: 255}) // Right line
	canvas.FillRect(22, 16, 4, 2, color.RGBA{R: 19, G: 39, B: 79, A: 255})  // Diagonal

	// Y
	canvas.FillRect(32, 10, 2, 4, color.RGBA{R: 19, G: 39, B: 79, A: 255}) // Left top
	canvas.FillRect(38, 10, 2, 4, color.RGBA{R: 19, G: 39, B: 79, A: 255}) // Right top
	canvas.FillRect(34, 14, 4, 2, color.RGBA{R: 19, G: 39, B: 79, A: 255}) // Middle
	canvas.FillRect(35, 16, 2, 6, color.RGBA{R: 19, G: 39, B: 79, A: 255}) // Bottom

	err = ledDisplay.Show()
	if err != nil {
		log.Printf("Failed to show logo pattern: %v", err)
	}

	time.Sleep(5 * time.Second)

	// Clear and exit
	canvas.Clear()
	ledDisplay.Show()

	fmt.Println("\nScoreboard test complete!")
}
