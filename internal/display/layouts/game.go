package layouts

import (
	"fmt"
	"image"
	"image/color"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/display/graphics"
	"mlb-led-scoreboard/internal/models"
)

// GameLayout represents a layout for displaying game information
type GameLayout struct {
	name       string
	category   MatrixCategory
	dimensions MatrixDimensions
	elements   []LayoutElement
	renderer   *graphics.Renderer
}

// GameData represents game data for layout rendering
type GameData struct {
	Game      *models.Game
	ShowLogo  bool
	Highlight bool
}

// NewCompactGameLayout creates a layout for 32x32 matrices
func NewCompactGameLayout(dimensions MatrixDimensions) *GameLayout {
	elements := []LayoutElement{
		{
			ID:     "away_team",
			Type:   "team_name",
			Bounds: image.Rect(1, 1, 16, 9),
			Style: ElementStyle{
				FontName:  "tiny",
				FontSize:  4,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 1,
		},
		{
			ID:     "home_team",
			Type:   "team_name",
			Bounds: image.Rect(1, 24, 16, 32),
			Style: ElementStyle{
				FontName:  "tiny",
				FontSize:  4,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 1,
		},
		{
			ID:     "away_score",
			Type:   "score",
			Bounds: image.Rect(17, 1, 31, 9),
			Style: ElementStyle{
				FontName:  "small",
				FontSize:  6,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignRight,
			},
			Priority: 2,
		},
		{
			ID:     "home_score",
			Type:   "score",
			Bounds: image.Rect(17, 24, 31, 32),
			Style: ElementStyle{
				FontName:  "small",
				FontSize:  6,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignRight,
			},
			Priority: 2,
		},
		{
			ID:     "inning",
			Type:   "inning",
			Bounds: image.Rect(8, 12, 24, 20),
			Style: ElementStyle{
				FontName:  "tiny",
				FontSize:  4,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 1,
		},
	}

	return &GameLayout{
		name:       "CompactGame",
		category:   CategoryTiny,
		dimensions: dimensions,
		elements:   elements,
	}
}

// NewStandardGameLayout creates a layout for 64x32 matrices
func NewStandardGameLayout(dimensions MatrixDimensions) *GameLayout {
	elements := []LayoutElement{
		{
			ID:     "away_team",
			Type:   "team_name",
			Bounds: image.Rect(2, 2, 30, 10),
			Style: ElementStyle{
				FontName:  "default",
				FontSize:  8,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 1,
		},
		{
			ID:     "home_team",
			Type:   "team_name",
			Bounds: image.Rect(2, 22, 30, 30),
			Style: ElementStyle{
				FontName:  "default",
				FontSize:  8,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 1,
		},
		{
			ID:     "away_score",
			Type:   "score",
			Bounds: image.Rect(32, 2, 50, 10),
			Style: ElementStyle{
				FontName:  "large",
				FontSize:  12,
				FontDPI:   72,
				TextColor: color.RGBA{0, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 2,
		},
		{
			ID:     "home_score",
			Type:   "score",
			Bounds: image.Rect(32, 22, 50, 30),
			Style: ElementStyle{
				FontName:  "large",
				FontSize:  12,
				FontDPI:   72,
				TextColor: color.RGBA{0, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 2,
		},
		{
			ID:     "inning",
			Type:   "inning",
			Bounds: image.Rect(52, 2, 62, 10),
			Style: ElementStyle{
				FontName:  "small",
				FontSize:  6,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 1,
		},
		{
			ID:     "status",
			Type:   "status",
			Bounds: image.Rect(20, 12, 44, 20),
			Style: ElementStyle{
				FontName:  "small",
				FontSize:  6,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignCenter,
			},
			Priority: 1,
		},
	}

	return &GameLayout{
		name:       "StandardGame",
		category:   CategorySmall,
		dimensions: dimensions,
		elements:   elements,
	}
}

// NewSquareGameLayout creates a layout for 64x64 matrices
func NewSquareGameLayout(dimensions MatrixDimensions) *GameLayout {
	elements := []LayoutElement{
		{
			ID:     "away_team",
			Type:   "team_name",
			Bounds: image.Rect(2, 5, 35, 15),
			Style: ElementStyle{
				FontName:  "large",
				FontSize:  12,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 1,
		},
		{
			ID:     "home_team",
			Type:   "team_name",
			Bounds: image.Rect(2, 49, 35, 59),
			Style: ElementStyle{
				FontName:  "large",
				FontSize:  12,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 1,
		},
		{
			ID:     "away_score",
			Type:   "score",
			Bounds: image.Rect(37, 2, 62, 15),
			Style: ElementStyle{
				FontName:  "large",
				FontSize:  16,
				FontDPI:   72,
				TextColor: color.RGBA{0, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 2,
		},
		{
			ID:     "home_score",
			Type:   "score",
			Bounds: image.Rect(37, 46, 62, 59),
			Style: ElementStyle{
				FontName:  "large",
				FontSize:  16,
				FontDPI:   72,
				TextColor: color.RGBA{0, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 2,
		},
		{
			ID:     "inning",
			Type:   "inning",
			Bounds: image.Rect(20, 20, 44, 28),
			Style: ElementStyle{
				FontName:  "default",
				FontSize:  8,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 1,
		},
		{
			ID:     "status",
			Type:   "status",
			Bounds: image.Rect(15, 32, 49, 40),
			Style: ElementStyle{
				FontName:  "default",
				FontSize:  8,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignCenter,
			},
			Priority: 1,
		},
		{
			ID:     "at_bat",
			Type:   "at_bat",
			Bounds: image.Rect(5, 17, 59, 25),
			Style: ElementStyle{
				FontName:  "small",
				FontSize:  6,
				FontDPI:   72,
				TextColor: color.RGBA{200, 200, 200, 255},
				Alignment: AlignCenter,
			},
			Priority: 1,
		},
	}

	return &GameLayout{
		name:       "SquareGame",
		category:   CategorySquare,
		dimensions: dimensions,
		elements:   elements,
	}
}

// NewWideGameLayout creates a layout for 128x32 matrices
func NewWideGameLayout(dimensions MatrixDimensions) *GameLayout {
	elements := []LayoutElement{
		{
			ID:     "away_team",
			Type:   "team_name",
			Bounds: image.Rect(2, 2, 40, 10),
			Style: ElementStyle{
				FontName:  "default",
				FontSize:  8,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 1,
		},
		{
			ID:     "home_team",
			Type:   "team_name",
			Bounds: image.Rect(2, 22, 40, 30),
			Style: ElementStyle{
				FontName:  "default",
				FontSize:  8,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 1,
		},
		{
			ID:     "away_score",
			Type:   "score",
			Bounds: image.Rect(42, 2, 65, 10),
			Style: ElementStyle{
				FontName:  "large",
				FontSize:  12,
				FontDPI:   72,
				TextColor: color.RGBA{0, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 2,
		},
		{
			ID:     "home_score",
			Type:   "score",
			Bounds: image.Rect(42, 22, 65, 30),
			Style: ElementStyle{
				FontName:  "large",
				FontSize:  12,
				FontDPI:   72,
				TextColor: color.RGBA{0, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 2,
		},
		{
			ID:     "inning_status",
			Type:   "inning_status",
			Bounds: image.Rect(67, 2, 95, 10),
			Style: ElementStyle{
				FontName:  "default",
				FontSize:  8,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 1,
		},
		{
			ID:     "game_info",
			Type:   "game_info",
			Bounds: image.Rect(67, 22, 126, 30),
			Style: ElementStyle{
				FontName:  "small",
				FontSize:  6,
				FontDPI:   72,
				TextColor: color.RGBA{200, 200, 200, 255},
				Alignment: AlignLeft,
			},
			Priority: 1,
		},
		{
			ID:     "at_bat_detail",
			Type:   "at_bat",
			Bounds: image.Rect(10, 12, 118, 20),
			Style: ElementStyle{
				FontName:  "small",
				FontSize:  6,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignCenter,
			},
			Priority: 1,
		},
	}

	return &GameLayout{
		name:       "WideGame",
		category:   CategoryWide,
		dimensions: dimensions,
		elements:   elements,
	}
}

// NewLargeGameLayout creates a layout for 128x64 matrices
func NewLargeGameLayout(dimensions MatrixDimensions) *GameLayout {
	elements := []LayoutElement{
		{
			ID:     "away_team",
			Type:   "team_name",
			Bounds: image.Rect(5, 5, 60, 18),
			Style: ElementStyle{
				FontName:  "large",
				FontSize:  16,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 1,
		},
		{
			ID:     "home_team",
			Type:   "team_name",
			Bounds: image.Rect(5, 46, 60, 59),
			Style: ElementStyle{
				FontName:  "large",
				FontSize:  16,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 1,
		},
		{
			ID:     "away_score",
			Type:   "score",
			Bounds: image.Rect(65, 2, 95, 18),
			Style: ElementStyle{
				FontName:  "large",
				FontSize:  20,
				FontDPI:   72,
				TextColor: color.RGBA{0, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 2,
		},
		{
			ID:     "home_score",
			Type:   "score",
			Bounds: image.Rect(65, 46, 95, 62),
			Style: ElementStyle{
				FontName:  "large",
				FontSize:  20,
				FontDPI:   72,
				TextColor: color.RGBA{0, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 2,
		},
		{
			ID:     "inning_detail",
			Type:   "inning",
			Bounds: image.Rect(100, 5, 125, 15),
			Style: ElementStyle{
				FontName:  "default",
				FontSize:  10,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 1,
		},
		{
			ID:     "game_status",
			Type:   "status",
			Bounds: image.Rect(100, 49, 125, 59),
			Style: ElementStyle{
				FontName:  "default",
				FontSize:  10,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignCenter,
			},
			Priority: 1,
		},
		{
			ID:     "at_bat_full",
			Type:   "at_bat",
			Bounds: image.Rect(5, 22, 123, 32),
			Style: ElementStyle{
				FontName:  "default",
				FontSize:  8,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignCenter,
			},
			Priority: 1,
		},
		{
			ID:     "game_details",
			Type:   "game_info",
			Bounds: image.Rect(5, 34, 123, 42),
			Style: ElementStyle{
				FontName:  "small",
				FontSize:  6,
				FontDPI:   72,
				TextColor: color.RGBA{200, 200, 200, 255},
				Alignment: AlignCenter,
			},
			Priority: 1,
		},
	}

	return &GameLayout{
		name:       "LargeGame",
		category:   CategoryLarge,
		dimensions: dimensions,
		elements:   elements,
	}
}

// Render renders the game layout with provided data
func (gl *GameLayout) Render(canvas display.Canvas, data interface{}) error {
	gameData, ok := data.(*GameData)
	if !ok {
		return fmt.Errorf("invalid data type for game layout, expected *GameData")
	}

	if gameData.Game == nil {
		return fmt.Errorf("game data is nil")
	}

	game := gameData.Game

	// Clear the canvas area
	bounds := canvas.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			canvas.Set(x, y, color.RGBA{0, 0, 0, 255}) // Black background
		}
	}

	// Render each element based on its type
	for _, element := range gl.elements {
		if err := gl.renderElement(canvas, element, game); err != nil {
			return fmt.Errorf("failed to render element %s: %w", element.ID, err)
		}
	}

	return nil
}

// renderElement renders a specific layout element
func (gl *GameLayout) renderElement(canvas display.Canvas, element LayoutElement, game *models.Game) error {
	switch element.Type {
	case "team_name":
		return gl.renderTeamName(canvas, element, game)
	case "score":
		return gl.renderScore(canvas, element, game)
	case "inning":
		return gl.renderInning(canvas, element, game)
	case "status":
		return gl.renderStatus(canvas, element, game)
	case "at_bat":
		return gl.renderAtBat(canvas, element, game)
	case "inning_status":
		return gl.renderInningStatus(canvas, element, game)
	case "game_info":
		return gl.renderGameInfo(canvas, element, game)
	default:
		return fmt.Errorf("unsupported element type: %s", element.Type)
	}
}

// renderTeamName renders team names
func (gl *GameLayout) renderTeamName(canvas display.Canvas, element LayoutElement, game *models.Game) error {
	var teamName string
	if element.ID == "away_team" {
		teamName = game.AwayTeam.Abbreviation
	} else {
		teamName = game.HomeTeam.Abbreviation
	}

	return gl.renderText(canvas, element, teamName)
}

// renderScore renders game scores
func (gl *GameLayout) renderScore(canvas display.Canvas, element LayoutElement, game *models.Game) error {
	var score string
	if element.ID == "away_score" {
		score = fmt.Sprintf("%d", game.Score.Away)
	} else {
		score = fmt.Sprintf("%d", game.Score.Home)
	}

	return gl.renderText(canvas, element, score)
}

// renderInning renders inning information
func (gl *GameLayout) renderInning(canvas display.Canvas, element LayoutElement, game *models.Game) error {
	var inningText string
	if game.Inning > 0 {
		if game.InningHalf == "top" {
			inningText = fmt.Sprintf("T%d", game.Inning)
		} else if game.InningHalf == "bottom" {
			inningText = fmt.Sprintf("B%d", game.Inning)
		} else {
			inningText = fmt.Sprintf("%d", game.Inning)
		}
	} else {
		inningText = "--"
	}

	return gl.renderText(canvas, element, inningText)
}

// renderStatus renders game status
func (gl *GameLayout) renderStatus(canvas display.Canvas, element LayoutElement, game *models.Game) error {
	return gl.renderText(canvas, element, string(game.Status))
}

// renderAtBat renders at-bat information
func (gl *GameLayout) renderAtBat(canvas display.Canvas, element LayoutElement, game *models.Game) error {
	if game.AtBat.Batter.Name == "" {
		return nil // No at-bat information available
	}

	atBatText := fmt.Sprintf("%s batting", game.AtBat.Batter.Name)
	return gl.renderText(canvas, element, atBatText)
}

// renderInningStatus renders combined inning and status
func (gl *GameLayout) renderInningStatus(canvas display.Canvas, element LayoutElement, game *models.Game) error {
	inningText := "--"
	if game.Inning > 0 {
		if game.InningHalf == "top" {
			inningText = fmt.Sprintf("T%d", game.Inning)
		} else if game.InningHalf == "bottom" {
			inningText = fmt.Sprintf("B%d", game.Inning)
		} else {
			inningText = fmt.Sprintf("%d", game.Inning)
		}
	}

	text := fmt.Sprintf("%s %s", inningText, string(game.Status))
	return gl.renderText(canvas, element, text)
}

// renderGameInfo renders additional game information
func (gl *GameLayout) renderGameInfo(canvas display.Canvas, element LayoutElement, game *models.Game) error {
	info := fmt.Sprintf("%s vs %s", game.AwayTeam.Name, game.HomeTeam.Name)
	return gl.renderText(canvas, element, info)
}

// renderText renders text within element bounds using element style
func (gl *GameLayout) renderText(canvas display.Canvas, element LayoutElement, text string) error {
	// Create a simple font for rendering (fallback to bitmap fonts for now)
	// In a real implementation, this would use the graphics renderer

	x := element.Bounds.Min.X + element.Style.Padding.Left
	y := element.Bounds.Min.Y + element.Style.Padding.Top

	// Simple character-by-character rendering for testing
	for i, char := range text {
		charX := x + i*6 // Assume 6-pixel wide characters
		if charX >= element.Bounds.Max.X {
			break // Text exceeds bounds
		}

		// Set pixels to simulate text rendering
		for py := 0; py < 8; py++ { // 8-pixel high characters
			for px := 0; px < 6; px++ {
				if charX+px < element.Bounds.Max.X && y+py < element.Bounds.Max.Y {
					// Simple pattern for demonstration
					if char != ' ' && (py == 0 || py == 7 || px == 0 || px == 5) {
						canvas.Set(charX+px, y+py, element.Style.TextColor)
					}
				}
			}
		}
	}

	return nil
}

// GetElements returns all layout elements
func (gl *GameLayout) GetElements() []LayoutElement {
	return gl.elements
}

// Validate checks if layout fits within dimensions
func (gl *GameLayout) Validate(dimensions MatrixDimensions) error {
	for _, element := range gl.elements {
		if element.Bounds.Max.X > dimensions.Width {
			return fmt.Errorf("element %s exceeds width: %d > %d", element.ID, element.Bounds.Max.X, dimensions.Width)
		}
		if element.Bounds.Max.Y > dimensions.Height {
			return fmt.Errorf("element %s exceeds height: %d > %d", element.ID, element.Bounds.Max.Y, dimensions.Height)
		}
	}
	return nil
}

// GetName returns the layout name
func (gl *GameLayout) GetName() string {
	return gl.name
}

// GetCategory returns the matrix category this layout is designed for
func (gl *GameLayout) GetCategory() MatrixCategory {
	return gl.category
}
