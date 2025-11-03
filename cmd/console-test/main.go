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
	var logoMode = flag.String("logo-mode", "ascii", "Team logo display mode: ascii, abbrev, or disabled")
	flag.Parse()

	// Validate console display requirements
	if *consoleDisplay {
		if !term.IsTerminal(int(os.Stdout.Fd())) {
			fmt.Fprintf(os.Stderr, "Error: console display requires interactive terminal\n")
			os.Exit(1)
		}
		fmt.Println("Console Display Test - Clean Rendering")
		fmt.Println("=====================================")
		fmt.Printf("Logo mode: %s\n", *logoMode)
		fmt.Println("Starting in 2 seconds...")
		time.Sleep(2 * time.Second)
	} else {
		fmt.Println("Console Display Test")
		fmt.Println("Use --console-display to test terminal rendering")
		return
	}

	logger := &SimpleLogger{}

	// Create display configuration for console
	displayConfig := display.DefaultDisplayConfig()
	displayConfig.Width = 64
	displayConfig.Height = 16 // Smaller height for test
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

	// Test 1: Simple animation
	fmt.Println("Test 1: Clean screen clearing and color animation")

	for frame := 0; frame < 10; frame++ {
		// Clear canvas
		canvas.Clear()

		// Create a simple moving pattern
		for y := 0; y < 16; y++ {
			for x := 0; x < 64; x++ {
				// Create a wave pattern that moves
				intensity := (int((x+frame*4)%16) * 255) / 16
				if intensity < 0 {
					intensity = 0
				}
				if intensity > 255 {
					intensity = 255
				}

				// Use different colors for different rows
				var c color.Color
				switch y % 4 {
				case 0:
					c = color.RGBA{R: uint8(intensity), G: 0, B: 0, A: 255} // Red
				case 1:
					c = color.RGBA{R: 0, G: uint8(intensity), B: 0, A: 255} // Green
				case 2:
					c = color.RGBA{R: 0, G: 0, B: uint8(intensity), A: 255} // Blue
				case 3:
					c = color.RGBA{R: uint8(intensity), G: uint8(intensity), B: 0, A: 255} // Yellow
				}

				canvas.Set(x, y, c)
			}
		}

		// Display the frame
		err = ledDisplay.Show()
		if err != nil {
			log.Printf("Failed to show frame %d: %v", frame, err)
		}

		// Wait between frames
		time.Sleep(200 * time.Millisecond)
	}

	// Test 2: Static pattern
	fmt.Println("Test 2: Static pattern display")

	canvas.Clear()

	// Draw a simple pattern
	for y := 0; y < 16; y++ {
		for x := 0; x < 64; x++ {
			if (x+y)%8 < 4 {
				canvas.Set(x, y, color.RGBA{R: 100, G: 150, B: 255, A: 255})
			} else {
				canvas.Set(x, y, color.RGBA{R: 255, G: 100, B: 100, A: 255})
			}
		}
	}

	err = ledDisplay.Show()
	if err != nil {
		log.Printf("Failed to show static pattern: %v", err)
	}

	time.Sleep(3 * time.Second)

	// Clear and exit
	canvas.Clear()
	ledDisplay.Show()

	fmt.Println("\nTest complete!")
	fmt.Println("Console display should have been clean with no logging interference.")
}
