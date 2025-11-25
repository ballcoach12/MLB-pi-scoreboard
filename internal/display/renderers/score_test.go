package renderers

import (
	"image"
	"image/color"
	"testing"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
)

// mockLogger implements Logger for testing
type mockLogger struct{}

func (m *mockLogger) Info(msg string, args ...interface{})  {}
func (m *mockLogger) Error(msg string, args ...interface{}) {}
func (m *mockLogger) Debug(msg string, args ...interface{}) {}
func (m *mockLogger) Warn(msg string, args ...interface{})  {}

// mockCanvas implements display.Canvas for testing
type mockCanvas struct {
	width  int
	height int
	pixels map[image.Point]color.Color
	texts  []textDraw
	lines  []lineDraw
	rects  []rectDraw
}

type textDraw struct {
	text string
	x, y int
	c    color.Color
}

type lineDraw struct {
	x1, y1, x2, y2 int
	c              color.Color
}

type rectDraw struct {
	x, y, w, h int
	c          color.Color
	filled     bool
}

func newMockCanvas(width, height int) *mockCanvas {
	return &mockCanvas{
		width:  width,
		height: height,
		pixels: make(map[image.Point]color.Color),
		texts:  []textDraw{},
		lines:  []lineDraw{},
		rects:  []rectDraw{},
	}
}

func (m *mockCanvas) Set(x, y int, c color.Color) {
	m.pixels[image.Point{x, y}] = c
}

func (m *mockCanvas) At(x, y int) color.Color {
	if c, ok := m.pixels[image.Point{x, y}]; ok {
		return c
	}
	return color.RGBA{0, 0, 0, 255}
}

func (m *mockCanvas) Clear() {
	m.pixels = make(map[image.Point]color.Color)
	m.texts = []textDraw{}
	m.lines = []lineDraw{}
	m.rects = []rectDraw{}
}

func (m *mockCanvas) DrawText(text string, x, y int, c color.Color, font display.Font) error {
	m.texts = append(m.texts, textDraw{text, x, y, c})
	// Also set pixels for basic coverage
	for i := range text {
		m.Set(x+i*6, y, c)
	}
	return nil
}

func (m *mockCanvas) DrawLine(x1, y1, x2, y2 int, c color.Color) {
	m.lines = append(m.lines, lineDraw{x1, y1, x2, y2, c})
	for x := x1; x <= x2; x++ {
		m.Set(x, y1, c)
	}
}

func (m *mockCanvas) DrawRect(x, y, width, height int, c color.Color) {
	m.rects = append(m.rects, rectDraw{x, y, width, height, c, false})
}

func (m *mockCanvas) FillRect(x, y, width, height int, c color.Color) {
	m.rects = append(m.rects, rectDraw{x, y, width, height, c, true})
	for i := 0; i < width; i++ {
		for j := 0; j < height; j++ {
			m.Set(x+i, y+j, c)
		}
	}
}

func (m *mockCanvas) DrawCircle(x, y, radius int, c color.Color) {
	m.Set(x, y, c)
}

func (m *mockCanvas) FillCircle(x, y, radius int, c color.Color) {
	for i := -radius; i <= radius; i++ {
		for j := -radius; j <= radius; j++ {
			if i*i+j*j <= radius*radius {
				m.Set(x+i, y+j, c)
			}
		}
	}
}

func (m *mockCanvas) Bounds() image.Rectangle {
	return image.Rectangle{
		Min: image.Point{0, 0},
		Max: image.Point{m.width, m.height},
	}
}

func (m *mockCanvas) ColorModel() color.Model {
	return color.RGBAModel
}

// Helper to create test game
func createTestGame() *models.Game {
	gameDate, _ := time.Parse(time.RFC3339, "2025-11-11T19:10:00Z")
	return &models.Game{
		ID:     "12345",
		Status: models.StatusLive,
		Date:   gameDate,
		HomeTeam: models.Team{
			ID:           111,
			Name:         "Boston Red Sox",
			Abbreviation: "BOS",
		},
		AwayTeam: models.Team{
			ID:           147,
			Name:         "New York Yankees",
			Abbreviation: "NYY",
		},
		Score: models.Score{
			Home: 4,
			Away: 3,
			Inning: []models.InningScore{
				{Inning: 1, Away: 0, Home: 1},
				{Inning: 2, Away: 2, Home: 0},
				{Inning: 3, Away: 0, Home: 1},
				{Inning: 4, Away: 1, Home: 0},
				{Inning: 5, Away: 0, Home: 2},
			},
			Hits:   models.Hits{Home: 8, Away: 6},
			Errors: models.Errors{Home: 0, Away: 1},
		},
		Inning:     7,
		InningHalf: "Top",
		AtBat: models.AtBat{
			Bases: models.Bases{
				First:  true,
				Second: false,
				Third:  true,
			},
			Count: models.Count{
				Balls:   2,
				Strikes: 1,
			},
			Outs: 1,
		},
	}
}

func TestNewScoreRenderer(t *testing.T) {
	config := DefaultScoreRenderConfig()
	logger := &mockLogger{}

	renderer := NewScoreRenderer(config, logger)

	if renderer == nil {
		t.Fatal("NewScoreRenderer returned nil")
	}

	if renderer.config.ShowInningByInning != config.ShowInningByInning {
		t.Error("Config not properly initialized")
	}
}

func TestDefaultScoreRenderConfig(t *testing.T) {
	config := DefaultScoreRenderConfig()

	// Verify defaults
	if !config.ShowInningByInning {
		t.Error("Expected ShowInningByInning to be true by default")
	}

	if !config.ShowHits {
		t.Error("Expected ShowHits to be true by default")
	}

	if !config.ShowErrors {
		t.Error("Expected ShowErrors to be true by default")
	}

	if config.CompactMode {
		t.Error("Expected CompactMode to be false by default")
	}

	// Verify colors are set
	if config.BackgroundColor == nil {
		t.Error("BackgroundColor should be set")
	}

	if config.ScoreColor == nil {
		t.Error("ScoreColor should be set")
	}
}

func TestFormatInningDisplay(t *testing.T) {
	renderer := NewScoreRenderer(DefaultScoreRenderConfig(), &mockLogger{})

	tests := []struct {
		name     string
		inning   int
		half     string
		expected string
	}{
		{"Top of 1st", 1, "Top", "▲ 1"},
		{"Bottom of 1st", 1, "Bottom", "▼ 1"},
		{"Top of 7th", 7, "Top", "▲ 7"},
		{"Bottom of 9th", 9, "Bottom", "▼ 9"},
		{"Extra innings top", 12, "Top", "▲ 12"},
		{"Extra innings bottom", 15, "Bottom", "▼ 15"},
		{"Middle (defaults to top)", 5, "Middle", "▲ 5"},
		{"Unknown (defaults to top)", 3, "unknown", "▲ 3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := renderer.formatInningDisplay(tt.inning, tt.half)
			if result != tt.expected {
				t.Errorf("formatInningDisplay(%d, %q) = %q, want %q",
					tt.inning, tt.half, result, tt.expected)
			}
		})
	}
}

func TestGetScoreText(t *testing.T) {
	renderer := NewScoreRenderer(DefaultScoreRenderConfig(), &mockLogger{})
	game := createTestGame()

	tests := []struct {
		name           string
		includeInning  bool
		expectedFormat string
	}{
		{
			name:           "With inning",
			includeInning:  true,
			expectedFormat: "NYY 3 - BOS 4 (▲ 7)",
		},
		{
			name:           "Without inning",
			includeInning:  false,
			expectedFormat: "NYY 3 - BOS 4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := renderer.GetScoreText(game, tt.includeInning)
			if result != tt.expectedFormat {
				t.Errorf("GetScoreText(game, %v) = %q, want %q",
					tt.includeInning, result, tt.expectedFormat)
			}
		})
	}
}

func TestGetScoreText_DifferentScores(t *testing.T) {
	renderer := NewScoreRenderer(DefaultScoreRenderConfig(), &mockLogger{})

	tests := []struct {
		name     string
		home     int
		away     int
		expected string
	}{
		{"Tie game", 0, 0, "NYY 0 - BOS 0"},
		{"Low score", 1, 2, "NYY 2 - BOS 1"},
		{"High score", 12, 8, "NYY 8 - BOS 12"},
		{"Shutout", 0, 5, "NYY 5 - BOS 0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := createTestGame()
			game.Score.Home = tt.home
			game.Score.Away = tt.away

			result := renderer.GetScoreText(game, false)
			if result != tt.expected {
				t.Errorf("GetScoreText() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestRenderScore_NilGame(t *testing.T) {
	renderer := NewScoreRenderer(DefaultScoreRenderConfig(), &mockLogger{})
	canvas := newMockCanvas(64, 32)

	err := renderer.RenderScore(canvas, canvas.Bounds(), nil, nil)
	if err == nil {
		t.Error("Expected error when rendering nil game")
	}

	if err.Error() != "game is nil" {
		t.Errorf("Expected 'game is nil' error, got: %v", err)
	}
}

func TestRenderScore_CompactMode(t *testing.T) {
	config := DefaultScoreRenderConfig()
	config.CompactMode = true
	renderer := NewScoreRenderer(config, &mockLogger{})

	canvas := newMockCanvas(64, 32)
	game := createTestGame()

	err := renderer.RenderScore(canvas, canvas.Bounds(), game, nil)
	if err != nil {
		t.Fatalf("RenderScore failed: %v", err)
	}

	// Verify canvas was cleared
	if len(canvas.pixels) == 0 {
		t.Error("Expected pixels to be set during rendering")
	}

	// Verify text was drawn (team names, scores)
	if len(canvas.texts) < 2 {
		t.Errorf("Expected at least 2 text draws (teams), got %d", len(canvas.texts))
	}
}

func TestRenderScore_FullMode(t *testing.T) {
	config := DefaultScoreRenderConfig()
	config.CompactMode = false
	renderer := NewScoreRenderer(config, &mockLogger{})

	canvas := newMockCanvas(128, 64)
	game := createTestGame()

	err := renderer.RenderScore(canvas, canvas.Bounds(), game, nil)
	if err != nil {
		t.Fatalf("RenderScore failed: %v", err)
	}

	// Verify rendering occurred
	if len(canvas.texts) == 0 {
		t.Error("Expected text to be drawn in full mode")
	}
}

func TestRenderScore_SmallCanvas(t *testing.T) {
	config := DefaultScoreRenderConfig()
	config.CompactMode = false // Not compact, but small canvas should trigger compact
	renderer := NewScoreRenderer(config, &mockLogger{})

	canvas := newMockCanvas(64, 32) // Small canvas
	game := createTestGame()

	err := renderer.RenderScore(canvas, canvas.Bounds(), game, nil)
	if err != nil {
		t.Fatalf("RenderScore failed: %v", err)
	}

	// Should still render without error
	if len(canvas.pixels) == 0 {
		t.Error("Expected rendering to occur even on small canvas")
	}
}

func TestRenderScoreUpdate_NoChange(t *testing.T) {
	renderer := NewScoreRenderer(DefaultScoreRenderConfig(), &mockLogger{})
	canvas := newMockCanvas(64, 32)

	oldGame := createTestGame()
	newGame := createTestGame()

	err := renderer.RenderScoreUpdate(canvas, canvas.Bounds(), oldGame, newGame, nil)
	if err != nil {
		t.Fatalf("RenderScoreUpdate failed: %v", err)
	}

	// Should render normally without highlights
	if len(canvas.texts) == 0 {
		t.Error("Expected text to be drawn")
	}
}

func TestRenderScoreUpdate_AwayScoreChanged(t *testing.T) {
	renderer := NewScoreRenderer(DefaultScoreRenderConfig(), &mockLogger{})
	canvas := newMockCanvas(64, 32)

	oldGame := createTestGame()
	newGame := createTestGame()
	newGame.Score.Away = 5 // Changed from 3

	err := renderer.RenderScoreUpdate(canvas, canvas.Bounds(), oldGame, newGame, nil)
	if err != nil {
		t.Fatalf("RenderScoreUpdate failed: %v", err)
	}

	// Should render with highlighting
	if len(canvas.texts) == 0 {
		t.Error("Expected text to be drawn")
	}
}

func TestRenderScoreUpdate_HomeScoreChanged(t *testing.T) {
	renderer := NewScoreRenderer(DefaultScoreRenderConfig(), &mockLogger{})
	canvas := newMockCanvas(64, 32)

	oldGame := createTestGame()
	newGame := createTestGame()
	newGame.Score.Home = 7 // Changed from 4

	err := renderer.RenderScoreUpdate(canvas, canvas.Bounds(), oldGame, newGame, nil)
	if err != nil {
		t.Fatalf("RenderScoreUpdate failed: %v", err)
	}

	// Should render with highlighting
	if len(canvas.texts) == 0 {
		t.Error("Expected text to be drawn")
	}
}

func TestRenderScoreUpdate_BothScoresChanged(t *testing.T) {
	renderer := NewScoreRenderer(DefaultScoreRenderConfig(), &mockLogger{})
	canvas := newMockCanvas(64, 32)

	oldGame := createTestGame()
	newGame := createTestGame()
	newGame.Score.Away = 5
	newGame.Score.Home = 7

	err := renderer.RenderScoreUpdate(canvas, canvas.Bounds(), oldGame, newGame, nil)
	if err != nil {
		t.Fatalf("RenderScoreUpdate failed: %v", err)
	}

	if len(canvas.texts) == 0 {
		t.Error("Expected text to be drawn")
	}
}

func TestRenderScoreUpdate_NilOldGame(t *testing.T) {
	renderer := NewScoreRenderer(DefaultScoreRenderConfig(), &mockLogger{})
	canvas := newMockCanvas(64, 32)

	newGame := createTestGame()

	// Should fall back to regular render
	err := renderer.RenderScoreUpdate(canvas, canvas.Bounds(), nil, newGame, nil)
	if err != nil {
		t.Fatalf("RenderScoreUpdate failed: %v", err)
	}

	if len(canvas.texts) == 0 {
		t.Error("Expected text to be drawn")
	}
}

func TestCalculateScoreboardHeight(t *testing.T) {
	renderer := NewScoreRenderer(DefaultScoreRenderConfig(), &mockLogger{})
	game := createTestGame()

	tests := []struct {
		name          string
		includeHeader bool
		minHeight     int
	}{
		{"With header", true, 20},
		{"Without header", false, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			height := renderer.CalculateScoreboardHeight(game, tt.includeHeader)
			if height < tt.minHeight {
				t.Errorf("CalculateScoreboardHeight() = %d, want at least %d",
					height, tt.minHeight)
			}
		})
	}
}

func TestGetConfig(t *testing.T) {
	config := DefaultScoreRenderConfig()
	config.CompactMode = true
	config.ShowHits = false

	renderer := NewScoreRenderer(config, &mockLogger{})

	retrievedConfig := renderer.GetConfig()

	if retrievedConfig.CompactMode != true {
		t.Error("GetConfig() did not return correct CompactMode")
	}

	if retrievedConfig.ShowHits != false {
		t.Error("GetConfig() did not return correct ShowHits")
	}
}

func TestUpdateConfig(t *testing.T) {
	renderer := NewScoreRenderer(DefaultScoreRenderConfig(), &mockLogger{})

	newConfig := DefaultScoreRenderConfig()
	newConfig.CompactMode = true
	newConfig.ShowErrors = false

	renderer.UpdateConfig(newConfig)

	retrievedConfig := renderer.GetConfig()

	if !retrievedConfig.CompactMode {
		t.Error("UpdateConfig() did not update CompactMode")
	}

	if retrievedConfig.ShowErrors {
		t.Error("UpdateConfig() did not update ShowErrors")
	}
}

func TestRenderScore_WithInningScores(t *testing.T) {
	config := DefaultScoreRenderConfig()
	config.ShowInningByInning = true
	renderer := NewScoreRenderer(config, &mockLogger{})

	canvas := newMockCanvas(128, 64)
	game := createTestGame()

	err := renderer.RenderScore(canvas, canvas.Bounds(), game, nil)
	if err != nil {
		t.Fatalf("RenderScore failed: %v", err)
	}

	// Verify inning scores were rendered
	foundInningNumbers := false
	for _, text := range canvas.texts {
		// Look for inning numbers (1, 2, 3, etc.)
		if text.text == "1" || text.text == "2" || text.text == "3" {
			foundInningNumbers = true
			break
		}
	}

	if !foundInningNumbers {
		t.Error("Expected inning numbers to be rendered when ShowInningByInning is true")
	}
}

func TestRenderScore_TeamAbbreviations(t *testing.T) {
	config := DefaultScoreRenderConfig()
	config.CompactMode = false // Use full mode to get abbreviations rendered
	config.ShowInningByInning = true
	renderer := NewScoreRenderer(config, &mockLogger{})
	canvas := newMockCanvas(128, 64) // Larger canvas for full mode
	game := createTestGame()

	err := renderer.RenderScore(canvas, canvas.Bounds(), game, nil)
	if err != nil {
		t.Fatalf("RenderScore failed: %v", err)
	}

	// Check for team abbreviations in drawn text
	foundNYY := false
	foundBOS := false

	for _, text := range canvas.texts {
		if text.text == "NYY" {
			foundNYY = true
		}
		if text.text == "BOS" {
			foundBOS = true
		}
	}

	if !foundNYY {
		t.Error("Expected NYY team abbreviation to be rendered")
	}

	if !foundBOS {
		t.Error("Expected BOS team abbreviation to be rendered")
	}
}

func TestRenderScore_NoInningScores(t *testing.T) {
	config := DefaultScoreRenderConfig()
	config.ShowInningByInning = false
	renderer := NewScoreRenderer(config, &mockLogger{})

	canvas := newMockCanvas(64, 32)
	game := createTestGame()

	err := renderer.RenderScore(canvas, canvas.Bounds(), game, nil)
	if err != nil {
		t.Fatalf("RenderScore failed: %v", err)
	}

	// Should still render team names and final scores
	if len(canvas.texts) < 2 {
		t.Error("Expected at least team names to be rendered")
	}
}

func TestRenderScore_ZeroInnings(t *testing.T) {
	renderer := NewScoreRenderer(DefaultScoreRenderConfig(), &mockLogger{})
	canvas := newMockCanvas(64, 32)

	game := createTestGame()
	game.Score.Inning = []models.InningScore{} // No innings

	err := renderer.RenderScore(canvas, canvas.Bounds(), game, nil)
	if err != nil {
		t.Fatalf("RenderScore failed with zero innings: %v", err)
	}

	// Should still render without error
	if len(canvas.texts) == 0 {
		t.Error("Expected some text to be rendered even with no innings")
	}
}
