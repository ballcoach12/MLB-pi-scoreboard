package main

import (
	"context"
	"flag"
	"fmt"
	"image/color"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mlb-led-scoreboard/internal/api/mlb"
	"mlb-led-scoreboard/internal/api/rss"
	"mlb-led-scoreboard/internal/api/weather"
	"mlb-led-scoreboard/internal/config"
	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/logger"
	"mlb-led-scoreboard/internal/renderer"
	"mlb-led-scoreboard/internal/service/data"
	webConfig "mlb-led-scoreboard/internal/web/config"
	"mlb-led-scoreboard/internal/web/emulator"
	"mlb-led-scoreboard/internal/web/http"

	"golang.org/x/term"
)

func main() {
	// Parse command line flags
	var consoleDisplay = flag.Bool("console-display", false, "Enable console LED matrix display in terminal")
	// Web/Emulation feature flags (005-web-interface)
	var emulate = flag.Bool("emulate", false, "Start web-based LED matrix emulation server")
	var matrixSize = flag.String("matrix-size", "64x32", "Matrix size for emulation (32x32, 64x32, 64x64)")
	var webPort = flag.Int("web-port", 8080, "Web server port for web interface/emulation")
	var demoMode = flag.Bool("demo", false, "Use mock game data for demonstration (useful in off-season)")
	flag.Parse()

	// Validate console display requirements
	if *consoleDisplay {
		if !term.IsTerminal(int(os.Stdout.Fd())) {
			fmt.Fprintf(os.Stderr, "Error: console display requires interactive terminal\n")
			fmt.Fprintf(os.Stderr, "Output appears to be redirected. Run without redirection:\n")
			fmt.Fprintf(os.Stderr, "  ./scoreboard --console-display\n")
			os.Exit(1)
		}
	}

	// Initialize logger
	log := logger.New(logger.Config{
		Level:     "INFO",
		JSONMode:  false,
		Component: "main",
	})

	log.Info("MLB LED Scoreboard starting...")
	if *consoleDisplay {
		log.Info("Console display mode enabled - LED matrix will be displayed in terminal")
	}
	if *emulate {
		log.Info("Emulation mode requested via flag --emulate (web port=%d, matrix-size=%s)", *webPort, *matrixSize)
	}

	// Create context that will be cancelled on interrupt signals
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Set up signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start the application in a goroutine
	go func() {
		if err := run(ctx, log, *consoleDisplay, *emulate, *webPort, *matrixSize, *demoMode); err != nil {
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
func run(ctx context.Context, log *logger.Logger, consoleDisplay, emulate bool, webPort int, matrixSize string, demoMode bool) error {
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

	// MLB Stats API client (or mock client if demo mode enabled)
	var mlbClient data.MLBClient
	if demoMode {
		log.Info("Demo mode enabled - using mock game data")
		mlbClient = mlb.NewMockMLBClient()
	} else {
		mlbConfig := mlb.DefaultConfig()
		mlbClient = mlb.NewClient(mlbConfig, log.WithComponent("mlb-api"))
	}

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

	// Initialize display service
	log.Info("Initializing display system...")

	// Determine matrix dimensions (prioritize --matrix-size flag when --emulate is set)
	matrixWidth := cfg.Hardware.MatrixWidth
	matrixHeight := cfg.Hardware.MatrixHeight
	if emulate {
		parsedSize, err := emulator.ParseMatrixSize(matrixSize)
		if err != nil {
			return fmt.Errorf("invalid matrix size: %w", err)
		}
		matrixWidth = parsedSize.Width
		matrixHeight = parsedSize.Height
		// Only log if different from config or if explicitly provided
		if matrixWidth != cfg.Hardware.MatrixWidth || matrixHeight != cfg.Hardware.MatrixHeight {
			log.Info(fmt.Sprintf("Using matrix size from --matrix-size flag: %dx%d", matrixWidth, matrixHeight))
		}
	}

	displayConfig := display.DisplayConfig{
		Width:         matrixWidth,
		Height:        matrixHeight,
		Emulation:     cfg.Hardware.Emulation,
		Brightness:    100,                  // Default brightness
		EmulationFile: "display_output.png", // For emulation mode
		ConsoleOutput: consoleDisplay,       // Enable console display if flag is set
		PWMBits:       cfg.Hardware.PWMBits,
		Chains:        cfg.Hardware.Chains,
		GPIOMapping:   cfg.Hardware.GPIOMapping,
	}

	// Override emulation settings when console display is enabled
	if consoleDisplay {
		displayConfig.Emulation = true
		log.Info("Console display enabled - forcing emulation mode")
	}

	displayService, err := display.NewService(displayConfig, log.WithComponent("display"))
	if err != nil {
		return fmt.Errorf("failed to create display service: %w", err)
	}

	if err := displayService.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize display service: %w", err)
	}

	if cfg.Hardware.Emulation {
		log.Info("Display service initialized in emulation mode - output to PNG files")
	} else {
		log.Info("Display service initialized for hardware LED matrix")
	}

	// Initialize web emulation if --emulate flag is set
	if emulate {
		log.Info("Initializing web-based LED matrix emulation...")

		// Initialize session manager and mode indicator
		emulator.InitSessionManager(matrixWidth, matrixHeight, log.WithComponent("emulator"))
		modeIndicator := emulator.NewModeIndicator(true, !cfg.Hardware.Emulation, log.WithComponent("emulator"))

		emulator.InitHub(log.WithComponent("emulator"))
		emulator.InitIntegrator(log.WithComponent("emulator"))

		// Register frame capture callback
		displayService.SetFrameHandler(emulator.CaptureFrame)
		emulator.EnableFramePublishing()

		// Initialize configuration service for web API
		webConfigService, err := webConfig.NewService(configPath, log)
		if err != nil {
			log.Warn("Failed to initialize config service: %v", err)
			webConfigService = nil // Continue without config API
		}

		// Start web server with config service
		webServer := http.NewServer(webPort, log.WithComponent("web"), webConfigService)
		if err := webServer.Start(); err != nil {
			return fmt.Errorf("failed to start web server: %w", err)
		}

		// Register cleanup on context cancellation
		sessionMgr := emulator.GetSessionManager()
		go func() {
			<-ctx.Done()
			log.Info("Shutting down emulation session...")
			sessionMgr.Terminate()
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			webServer.Shutdown(shutdownCtx)
		}()

		// Display startup information with nice formatting
		currentMatrixSize := emulator.MatrixSize{Width: matrixWidth, Height: matrixHeight}
		emulator.LogStartupInfo(log, webPort, currentMatrixSize)

		// Log mode indicator status
		log.Info("Mode: %s", modeIndicator.FormatStatusLine())

		// Auto-launch browser (non-blocking, log error if it fails)
		emulatorURL := emulator.GetEmulatorURL(webPort)
		if err := emulator.LaunchBrowser(emulatorURL, log); err != nil {
			log.Warn("Could not auto-launch browser: %v", err)
			log.Info("Please manually open: %s", emulatorURL)
		}
	}

	// Initialize data orchestration service
	dataConfig := data.DefaultConfig()
	// Configure favorite teams from config if available
	if len(cfg.Teams.Preferred) > 0 {
		dataConfig.FavoriteTeams = cfg.Teams.Preferred
	}

	// Pass nil interface explicitly if weatherClient is nil to avoid typed-nil interface issue
	var weatherClientInterface data.WeatherClient
	if weatherClient != nil {
		weatherClientInterface = weatherClient
	}

	dataService := data.NewService(mlbClient, rssClient, weatherClientInterface, dataConfig, log.WithComponent("data"))
	log.Info("Data service initialized with MLB API, RSS feeds, and weather support")

	// Initialize renderer service
	log.Info("Initializing game renderer service...")

	rendererConfig := renderer.DefaultServiceConfig()
	// Configure favorite teams from config if available
	if len(cfg.Teams.Preferred) > 0 {
		rendererConfig.Rotation.FavoriteTeams = cfg.Teams.Preferred
	}

	rendererService, err := renderer.NewService(
		displayService,
		dataService,
		rendererConfig,
		log.WithComponent("renderer"),
	)
	if err != nil {
		return fmt.Errorf("failed to create renderer service: %w", err)
	}

	// Start the renderer service
	if err := rendererService.Start(); err != nil {
		return fmt.Errorf("failed to start renderer service: %w", err)
	}

	log.Info("Game renderer service started - displaying MLB scoreboard data")

	// Demonstrate functionality with renderer
	go demonstrateServicesWithRenderer(ctx, dataService, displayService, rendererService, log)

	log.Info("MLB LED Scoreboard is running...")
	log.Info("Press Ctrl+C to exit")

	// Keep the application running until context is cancelled
	<-ctx.Done()

	// Cleanup
	if rendererService != nil && rendererService.IsRunning() {
		if err := rendererService.Stop(); err != nil {
			log.Error("Error stopping renderer service: %v", err)
		}
	}
	dataService.ClearCache()
	if err := displayService.Close(); err != nil {
		log.Error("Error closing display service: %v", err)
	}
	log.Info("Application stopped.")
	return nil
}

// demonstrateServices shows the capabilities of the data and display services
func demonstrateServices(ctx context.Context, dataService *data.Service, displayService *display.Service, log *logger.Logger) {
	// Wait a bit before starting demonstrations
	time.Sleep(2 * time.Second)

	log.Info("=== Demonstrating MLB LED Scoreboard Services ===")

	// Test display first
	log.Info("Testing display system...")
	if err := testDisplay(displayService, log); err != nil {
		log.Error("Display test failed: %v", err)
	}

	// Then test data services
	demonstrateDataService(ctx, dataService, log)
}

// demonstrateServicesWithRenderer shows the full scoreboard in action
func demonstrateServicesWithRenderer(ctx context.Context, dataService *data.Service, displayService *display.Service, rendererService *renderer.Service, log *logger.Logger) {
	// Wait a bit for services to initialize
	time.Sleep(3 * time.Second)

	log.Info("=== MLB LED Scoreboard with Game Renderer Active ===")

	// Show renderer status
	status := rendererService.GetStatus()
	log.Info("Renderer service status: %+v", status)

	// Let it run for a demo period
	log.Info("Game renderer is now active - displaying live MLB scoreboard data")
	log.Info("The LED matrix will rotate through today's games automatically")
	log.Info("Check display_output.png to see the scoreboard rendering")

	// Show periodic updates
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			status := rendererService.GetStatus()
			if rotationStatus, ok := status["rotation"].(map[string]interface{}); ok {
				if totalGames, ok := rotationStatus["total_games"].(int); ok {
					log.Info("Renderer status: %d games in rotation", totalGames)
				}
			}
		}
	}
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

// testDisplay demonstrates display functionality
func testDisplay(displayService *display.Service, log *logger.Logger) error {
	log.Info("Initializing display...")

	// Get the display and canvas
	disp := displayService.GetDisplay()
	canvas := disp.GetCanvas()

	// Clear the display
	disp.Clear()
	canvas.Clear()

	// Test basic drawing
	log.Info("Drawing test pattern...")

	// Draw a border
	red := color.RGBA{255, 0, 0, 255}
	green := color.RGBA{0, 255, 0, 255}
	blue := color.RGBA{0, 0, 255, 255}
	white := color.RGBA{255, 255, 255, 255}

	width := disp.Width()
	height := disp.Height()

	// Draw border lines
	for x := 0; x < width; x++ {
		canvas.Set(x, 0, red)        // Top border
		canvas.Set(x, height-1, red) // Bottom border
	}
	for y := 0; y < height; y++ {
		canvas.Set(0, y, red)       // Left border
		canvas.Set(width-1, y, red) // Right border
	}

	// Draw some test text
	font := display.DefaultFont()
	if width >= 64 { // Only if display is wide enough
		canvas.DrawText("MLB", 8, 8, white, font)
		canvas.DrawText("LED", 8, 18, green, font)
	} else {
		canvas.DrawText("MLB", 2, 2, white, font)
		canvas.DrawText("LED", 2, 12, green, font)
	}

	// Draw some colored pixels
	for i := 0; i < 5; i++ {
		canvas.Set(5+i, height/2, blue)
		canvas.Set(5+i, height/2+1, green)
	}

	// Update the display
	if err := disp.Show(); err != nil {
		return fmt.Errorf("failed to show display: %w", err)
	}

	log.Info("Display test pattern rendered successfully")
	log.Info("Display size: %dx%d pixels", width, height)

	return nil
}
