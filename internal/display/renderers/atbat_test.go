package renderers

import (
	"testing"

	"mlb-led-scoreboard/internal/models"
)

func TestNewAtBatRenderer(t *testing.T) {
	config := DefaultAtBatRenderConfig()
	logger := &mockLogger{}

	renderer := NewAtBatRenderer(config, logger)

	if renderer == nil {
		t.Fatal("NewAtBatRenderer returned nil")
	}

	if renderer.config.ShowBatter != config.ShowBatter {
		t.Error("Config not properly initialized")
	}
}

func TestDefaultAtBatRenderConfig(t *testing.T) {
	config := DefaultAtBatRenderConfig()

	// Verify defaults are set correctly
	if !config.ShowBatter {
		t.Error("Expected ShowBatter to be true by default")
	}

	if !config.ShowPitcher {
		t.Error("Expected ShowPitcher to be true by default")
	}

	if !config.ShowCount {
		t.Error("Expected ShowCount to be true by default")
	}

	if !config.ShowOuts {
		t.Error("Expected ShowOuts to be true by default")
	}

	if !config.ShowBases {
		t.Error("Expected ShowBases to be true by default")
	}

	if !config.CompactMode {
		t.Error("Expected CompactMode to be true by default")
	}

	// Verify colors are set
	if config.BatterColor == nil {
		t.Error("BatterColor should be set")
	}

	if config.CountColor == nil {
		t.Error("CountColor should be set")
	}

	if config.BaseOccupiedColor == nil {
		t.Error("BaseOccupiedColor should be set")
	}
}

func TestRenderAtBat_CompactMode(t *testing.T) {
	config := DefaultAtBatRenderConfig()
	config.CompactMode = true
	renderer := NewAtBatRenderer(config, &mockLogger{})

	canvas := newMockCanvas(64, 32)
	game := createTestGame()

	err := renderer.RenderAtBat(canvas, canvas.Bounds(), game, nil)
	if err != nil {
		t.Fatalf("RenderAtBat failed: %v", err)
	}

	// Verify rendering occurred
	if len(canvas.texts) == 0 {
		t.Error("Expected text to be rendered")
	}
}

func TestRenderAtBat_FullMode(t *testing.T) {
	config := DefaultAtBatRenderConfig()
	config.CompactMode = false
	renderer := NewAtBatRenderer(config, &mockLogger{})

	canvas := newMockCanvas(128, 64)
	game := createTestGame()

	err := renderer.RenderAtBat(canvas, canvas.Bounds(), game, nil)
	if err != nil {
		t.Fatalf("RenderAtBat in full mode failed: %v", err)
	}

	// Should render more details in full mode
	if len(canvas.texts) == 0 {
		t.Error("Expected text to be rendered in full mode")
	}
}

func TestRenderAtBat_NilGame(t *testing.T) {
	renderer := NewAtBatRenderer(DefaultAtBatRenderConfig(), &mockLogger{})
	canvas := newMockCanvas(64, 32)

	err := renderer.RenderAtBat(canvas, canvas.Bounds(), nil, nil)
	if err == nil {
		t.Error("Expected error when rendering nil game")
	}
}

func TestRenderAtBat_WithDifferentCounts(t *testing.T) {
	renderer := NewAtBatRenderer(DefaultAtBatRenderConfig(), &mockLogger{})

	tests := []struct {
		name    string
		balls   int
		strikes int
	}{
		{"No count", 0, 0},
		{"Ball", 1, 0},
		{"Strike", 0, 1},
		{"Full count", 3, 2},
		{"Three balls", 3, 0},
		{"Two strikes", 0, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			canvas := newMockCanvas(64, 32)
			game := createTestGame()
			game.AtBat.Count.Balls = tt.balls
			game.AtBat.Count.Strikes = tt.strikes

			err := renderer.RenderAtBat(canvas, canvas.Bounds(), game, nil)
			if err != nil {
				t.Errorf("RenderAtBat failed with count %d-%d: %v", tt.balls, tt.strikes, err)
			}

			// Should render count
			if len(canvas.texts) == 0 {
				t.Error("Expected count to be rendered")
			}
		})
	}
}

func TestRenderAtBat_WithDifferentOuts(t *testing.T) {
	renderer := NewAtBatRenderer(DefaultAtBatRenderConfig(), &mockLogger{})

	for outs := 0; outs <= 2; outs++ {
		t.Run(string(rune('0'+outs))+" outs", func(t *testing.T) {
			canvas := newMockCanvas(64, 32)
			game := createTestGame()
			game.AtBat.Outs = outs

			err := renderer.RenderAtBat(canvas, canvas.Bounds(), game, nil)
			if err != nil {
				t.Errorf("RenderAtBat failed with %d outs: %v", outs, err)
			}
		})
	}
}

func TestRenderAtBat_WithBasesConfiguration(t *testing.T) {
	renderer := NewAtBatRenderer(DefaultAtBatRenderConfig(), &mockLogger{})

	tests := []struct {
		name   string
		first  bool
		second bool
		third  bool
	}{
		{"Bases empty", false, false, false},
		{"Runner on first", true, false, false},
		{"Runner on second", false, true, false},
		{"Runner on third", false, false, true},
		{"Runners in scoring position", false, true, true},
		{"Bases loaded", true, true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			canvas := newMockCanvas(64, 32)
			game := createTestGame()
			game.AtBat.Bases.First = tt.first
			game.AtBat.Bases.Second = tt.second
			game.AtBat.Bases.Third = tt.third

			err := renderer.RenderAtBat(canvas, canvas.Bounds(), game, nil)
			if err != nil {
				t.Errorf("RenderAtBat failed: %v", err)
			}

			// Bases should be rendered
			if len(canvas.rects) == 0 {
				t.Error("Expected bases to be drawn as rectangles")
			}
		})
	}
}

func TestAtBatGetConfig(t *testing.T) {
	config := DefaultAtBatRenderConfig()
	config.ShowBatter = false
	config.ShowCount = false

	renderer := NewAtBatRenderer(config, &mockLogger{})
	retrievedConfig := renderer.GetConfig()

	if retrievedConfig.ShowBatter != false {
		t.Error("GetConfig() did not return correct ShowBatter")
	}

	if retrievedConfig.ShowCount != false {
		t.Error("GetConfig() did not return correct ShowCount")
	}
}

func TestAtBatUpdateConfig(t *testing.T) {
	renderer := NewAtBatRenderer(DefaultAtBatRenderConfig(), &mockLogger{})

	newConfig := DefaultAtBatRenderConfig()
	newConfig.ShowBatter = false
	newConfig.ShowPitcher = false
	newConfig.ShowStats = true

	renderer.UpdateConfig(newConfig)
	retrievedConfig := renderer.GetConfig()

	if retrievedConfig.ShowBatter {
		t.Error("UpdateConfig() did not update ShowBatter")
	}

	if retrievedConfig.ShowPitcher {
		t.Error("UpdateConfig() did not update ShowPitcher")
	}

	if !retrievedConfig.ShowStats {
		t.Error("UpdateConfig() did not update ShowStats")
	}
}

func TestRenderBases(t *testing.T) {
	config := DefaultAtBatRenderConfig()
	config.ShowBases = true
	renderer := NewAtBatRenderer(config, &mockLogger{})

	canvas := newMockCanvas(64, 32)
	bases := models.Bases{
		First:  true,
		Second: false,
		Third:  true,
	}

	// Test the renderBases method
	renderer.renderBases(canvas, canvas.Bounds(), bases, 10)

	// Should have drawn base diamonds (each base is a filled rect + border)
	if len(canvas.rects) == 0 {
		t.Error("Expected rectangles for bases")
	}

	// Count occupied vs empty bases (looking at filled rectangles only)
	occupiedCount := 0
	emptyCount := 0

	for _, rect := range canvas.rects {
		if rect.filled {
			if rect.c == renderer.config.BaseOccupiedColor {
				occupiedCount++
			} else if rect.c == renderer.config.BaseEmptyColor {
				emptyCount++
			}
		}
	}

	// First and third are occupied (2), second is empty (1), home plate is always empty (1)
	// Total: 2 occupied + 2 empty = 4 bases
	if occupiedCount != 2 {
		t.Errorf("Expected 2 occupied bases (1st and 3rd), got %d", occupiedCount)
	}

	if emptyCount != 2 {
		t.Errorf("Expected 2 empty bases (2nd and home), got %d", emptyCount)
	}
}

func TestRenderAtBat_ConfigFlags(t *testing.T) {
	tests := []struct {
		name       string
		configFunc func(*AtBatRenderConfig)
	}{
		{"Show batter disabled", func(c *AtBatRenderConfig) { c.ShowBatter = false }},
		{"Show pitcher disabled", func(c *AtBatRenderConfig) { c.ShowPitcher = false }},
		{"Show count disabled", func(c *AtBatRenderConfig) { c.ShowCount = false }},
		{"Show outs disabled", func(c *AtBatRenderConfig) { c.ShowOuts = false }},
		{"Show bases disabled", func(c *AtBatRenderConfig) { c.ShowBases = false }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := DefaultAtBatRenderConfig()
			tt.configFunc(&config)

			renderer := NewAtBatRenderer(config, &mockLogger{})
			canvas := newMockCanvas(64, 32)
			game := createTestGame()

			err := renderer.RenderAtBat(canvas, canvas.Bounds(), game, nil)
			if err != nil {
				t.Errorf("RenderAtBat failed with config %s: %v", tt.name, err)
			}

			// Should still render without error even with features disabled
		})
	}
}

func TestRenderAtBat_WithPlayerInfo(t *testing.T) {
	config := DefaultAtBatRenderConfig()
	config.ShowBatter = true
	config.ShowPitcher = true
	renderer := NewAtBatRenderer(config, &mockLogger{})

	canvas := newMockCanvas(128, 64)
	game := createTestGame()
	game.AtBat.Batter = models.Player{
		ID:         "1",
		Name:       "Judge",
		Number:     "99",
		Position:   "RF",
		BattingAvg: 0.291,
	}
	game.AtBat.Pitcher = models.Player{
		ID:       "2",
		Name:     "Sale",
		Number:   "41",
		Position: "P",
		ERA:      2.38,
	}

	err := renderer.RenderAtBat(canvas, canvas.Bounds(), game, nil)
	if err != nil {
		t.Fatalf("RenderAtBat with player info failed: %v", err)
	}

	// Should have rendered player information
	if len(canvas.texts) < 2 {
		t.Error("Expected player names/info to be rendered")
	}
}

func TestRenderAtBat_SmallCanvas(t *testing.T) {
	renderer := NewAtBatRenderer(DefaultAtBatRenderConfig(), &mockLogger{})
	canvas := newMockCanvas(32, 16) // Very small canvas
	game := createTestGame()

	err := renderer.RenderAtBat(canvas, canvas.Bounds(), game, nil)
	if err != nil {
		t.Fatalf("RenderAtBat failed on small canvas: %v", err)
	}

	// Should still render something
	if len(canvas.texts) == 0 && len(canvas.rects) == 0 {
		t.Error("Expected some rendering even on small canvas")
	}
}
