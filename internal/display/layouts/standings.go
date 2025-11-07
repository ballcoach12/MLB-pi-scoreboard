package layouts

import (
	"fmt"
	"image"
	"image/color"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
)

// StandingsLayout represents a layout for displaying team standings
type StandingsLayout struct {
	name       string
	category   MatrixCategory
	dimensions MatrixDimensions
	elements   []LayoutElement
	maxTeams   int // Maximum number of teams to display
}

// StandingsData represents standings data for layout rendering
type StandingsData struct {
	Teams         []models.TeamStanding
	Division      string
	Title         string
	HighlightTeam string // Team abbreviation to highlight
}

// NewCompactStandingsLayout creates a standings layout for 32x32 matrices
func NewCompactStandingsLayout(dimensions MatrixDimensions) *StandingsLayout {
	elements := []LayoutElement{
		{
			ID:     "title",
			Type:   "division_title",
			Bounds: image.Rect(1, 1, 31, 8),
			Style: ElementStyle{
				FontName:  "tiny",
				FontSize:  4,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 1,
		},
		{
			ID:     "team_list",
			Type:   "team_standings",
			Bounds: image.Rect(1, 9, 31, 31),
			Style: ElementStyle{
				FontName:  "tiny",
				FontSize:  4,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 2,
		},
	}

	return &StandingsLayout{
		name:       "CompactStandings",
		category:   CategoryTiny,
		dimensions: dimensions,
		elements:   elements,
		maxTeams:   3, // Only show top 3 teams in tiny display
	}
}

// NewStandardStandingsLayout creates a standings layout for 64x32 matrices
func NewStandardStandingsLayout(dimensions MatrixDimensions) *StandingsLayout {
	elements := []LayoutElement{
		{
			ID:     "title",
			Type:   "division_title",
			Bounds: image.Rect(2, 2, 62, 10),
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
			ID:     "headers",
			Type:   "column_headers",
			Bounds: image.Rect(2, 12, 62, 18),
			Style: ElementStyle{
				FontName:  "tiny",
				FontSize:  4,
				FontDPI:   72,
				TextColor: color.RGBA{200, 200, 200, 255},
				Alignment: AlignLeft,
			},
			Priority: 1,
		},
		{
			ID:     "team_list",
			Type:   "team_standings",
			Bounds: image.Rect(2, 19, 62, 30),
			Style: ElementStyle{
				FontName:  "tiny",
				FontSize:  4,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 2,
		},
	}

	return &StandingsLayout{
		name:       "StandardStandings",
		category:   CategorySmall,
		dimensions: dimensions,
		elements:   elements,
		maxTeams:   4, // Show top 4 teams
	}
}

// NewSquareStandingsLayout creates a standings layout for 64x64 matrices
func NewSquareStandingsLayout(dimensions MatrixDimensions) *StandingsLayout {
	elements := []LayoutElement{
		{
			ID:     "title",
			Type:   "division_title",
			Bounds: image.Rect(2, 2, 62, 12),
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
			ID:     "headers",
			Type:   "column_headers",
			Bounds: image.Rect(2, 14, 62, 22),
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
			ID:     "team_list",
			Type:   "team_standings",
			Bounds: image.Rect(2, 24, 62, 62),
			Style: ElementStyle{
				FontName:  "small",
				FontSize:  6,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 2,
		},
	}

	return &StandingsLayout{
		name:       "SquareStandings",
		category:   CategorySquare,
		dimensions: dimensions,
		elements:   elements,
		maxTeams:   5, // Show all 5 teams in division
	}
}

// NewWideStandingsLayout creates a standings layout for 128x32 matrices
func NewWideStandingsLayout(dimensions MatrixDimensions) *StandingsLayout {
	elements := []LayoutElement{
		{
			ID:     "title",
			Type:   "division_title",
			Bounds: image.Rect(2, 2, 126, 10),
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
			ID:     "headers",
			Type:   "column_headers",
			Bounds: image.Rect(2, 12, 126, 18),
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
			ID:     "team_list",
			Type:   "team_standings",
			Bounds: image.Rect(2, 20, 126, 30),
			Style: ElementStyle{
				FontName:  "small",
				FontSize:  6,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 2,
		},
	}

	return &StandingsLayout{
		name:       "WideStandings",
		category:   CategoryWide,
		dimensions: dimensions,
		elements:   elements,
		maxTeams:   5, // Show all 5 teams with more detail
	}
}

// NewLargeStandingsLayout creates a standings layout for 128x64 matrices
func NewLargeStandingsLayout(dimensions MatrixDimensions) *StandingsLayout {
	elements := []LayoutElement{
		{
			ID:     "title",
			Type:   "division_title",
			Bounds: image.Rect(2, 2, 126, 14),
			Style: ElementStyle{
				FontName:  "large",
				FontSize:  12,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 0, 255},
				Alignment: AlignCenter,
			},
			Priority: 1,
		},
		{
			ID:     "headers",
			Type:   "column_headers",
			Bounds: image.Rect(2, 16, 126, 24),
			Style: ElementStyle{
				FontName:  "default",
				FontSize:  8,
				FontDPI:   72,
				TextColor: color.RGBA{200, 200, 200, 255},
				Alignment: AlignLeft,
			},
			Priority: 1,
		},
		{
			ID:     "team_list",
			Type:   "team_standings",
			Bounds: image.Rect(2, 26, 126, 62),
			Style: ElementStyle{
				FontName:  "default",
				FontSize:  8,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 2,
		},
	}

	return &StandingsLayout{
		name:       "LargeStandings",
		category:   CategoryLarge,
		dimensions: dimensions,
		elements:   elements,
		maxTeams:   5, // Show all teams with full details
	}
}

// Render renders the standings layout with provided data
func (sl *StandingsLayout) Render(canvas display.Canvas, data interface{}) error {
	standingsData, ok := data.(*StandingsData)
	if !ok {
		return fmt.Errorf("invalid data type for standings layout, expected *StandingsData")
	}

	// Clear the canvas area
	bounds := canvas.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			canvas.Set(x, y, color.RGBA{0, 0, 0, 255}) // Black background
		}
	}

	// Render each element based on its type
	for _, element := range sl.elements {
		if err := sl.renderElement(canvas, element, standingsData); err != nil {
			return fmt.Errorf("failed to render element %s: %w", element.ID, err)
		}
	}

	return nil
}

// renderElement renders a specific standings layout element
func (sl *StandingsLayout) renderElement(canvas display.Canvas, element LayoutElement, data *StandingsData) error {
	switch element.Type {
	case "division_title":
		return sl.renderDivisionTitle(canvas, element, data)
	case "column_headers":
		return sl.renderColumnHeaders(canvas, element, data)
	case "team_standings":
		return sl.renderTeamStandings(canvas, element, data)
	default:
		return fmt.Errorf("unsupported element type: %s", element.Type)
	}
}

// renderDivisionTitle renders the division title
func (sl *StandingsLayout) renderDivisionTitle(canvas display.Canvas, element LayoutElement, data *StandingsData) error {
	title := data.Division
	if data.Title != "" {
		title = data.Title
	}
	return sl.renderText(canvas, element, title)
}

// renderColumnHeaders renders column headers for standings
func (sl *StandingsLayout) renderColumnHeaders(canvas display.Canvas, element LayoutElement, data *StandingsData) error {
	var headers string
	switch sl.category {
	case CategoryTiny:
		headers = "TEAM W-L"
	case CategorySmall:
		headers = "TEAM   W  L  GB"
	case CategorySquare, CategoryWide, CategoryLarge:
		headers = "TEAM     W   L   PCT   GB"
	default:
		headers = "TEAM   W  L  GB"
	}

	return sl.renderText(canvas, element, headers)
}

// renderTeamStandings renders the team standings list
func (sl *StandingsLayout) renderTeamStandings(canvas display.Canvas, element LayoutElement, data *StandingsData) error {
	maxTeams := sl.maxTeams
	if len(data.Teams) < maxTeams {
		maxTeams = len(data.Teams)
	}

	lineHeight := 6 // Pixels between lines
	if sl.category == CategoryTiny {
		lineHeight = 4
	} else if sl.category >= CategorySquare {
		lineHeight = 7
	}

	for i := 0; i < maxTeams; i++ {
		teamStanding := data.Teams[i]
		y := element.Bounds.Min.Y + i*lineHeight

		if y+lineHeight > element.Bounds.Max.Y {
			break // No more room
		}

		// Format team line based on display size
		var teamLine string
		switch sl.category {
		case CategoryTiny:
			teamLine = fmt.Sprintf("%s %d-%d", teamStanding.Team.Abbreviation, teamStanding.Record.Wins, teamStanding.Record.Losses)
		case CategorySmall:
			gb := "0"
			if teamStanding.Record.GamesBack > 0 {
				gb = fmt.Sprintf("%.1f", teamStanding.Record.GamesBack)
			}
			teamLine = fmt.Sprintf("%-5s %2d %2d %s", teamStanding.Team.Abbreviation, teamStanding.Record.Wins, teamStanding.Record.Losses, gb)
		case CategorySquare, CategoryWide, CategoryLarge:
			gb := "0.0"
			if teamStanding.Record.GamesBack > 0 {
				gb = fmt.Sprintf("%.1f", teamStanding.Record.GamesBack)
			}
			pct := float64(teamStanding.Record.Wins) / float64(teamStanding.Record.Wins+teamStanding.Record.Losses)
			teamLine = fmt.Sprintf("%-6s %3d %3d %.3f %s", teamStanding.Team.Abbreviation, teamStanding.Record.Wins, teamStanding.Record.Losses, pct, gb)
		}

		// Highlight team if specified
		textColor := element.Style.TextColor
		if teamStanding.Team.Abbreviation == data.HighlightTeam {
			textColor = color.RGBA{255, 255, 0, 255} // Yellow highlight
		}

		// Create modified element for this line
		lineElement := element
		lineElement.Bounds = image.Rect(
			element.Bounds.Min.X,
			y,
			element.Bounds.Max.X,
			y+lineHeight,
		)
		lineElement.Style.TextColor = textColor

		if err := sl.renderText(canvas, lineElement, teamLine); err != nil {
			return fmt.Errorf("failed to render team line %d: %w", i, err)
		}
	}

	return nil
}

// renderText renders text within element bounds using element style
func (sl *StandingsLayout) renderText(canvas display.Canvas, element LayoutElement, text string) error {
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
func (sl *StandingsLayout) GetElements() []LayoutElement {
	return sl.elements
}

// Validate checks if layout fits within dimensions
func (sl *StandingsLayout) Validate(dimensions MatrixDimensions) error {
	for _, element := range sl.elements {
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
func (sl *StandingsLayout) GetName() string {
	return sl.name
}

// GetCategory returns the matrix category this layout is designed for
func (sl *StandingsLayout) GetCategory() MatrixCategory {
	return sl.category
}

// ScrollingNewsLayout represents a layout for scrolling news display
type ScrollingNewsLayout struct {
	name       string
	category   MatrixCategory
	dimensions MatrixDimensions
	elements   []LayoutElement
	maxLines   int
}

// NewsData represents news data for layout rendering
type NewsData struct {
	Headlines      []string
	TeamFilter     string
	ScrollPosition int
}

// NewScrollingNewsLayout creates a news layout with specified line count
func NewScrollingNewsLayout(dimensions MatrixDimensions, maxLines int) *ScrollingNewsLayout {
	elements := []LayoutElement{
		{
			ID:     "news_area",
			Type:   "scrolling_text",
			Bounds: image.Rect(1, 1, dimensions.Width-1, dimensions.Height-1),
			Style: ElementStyle{
				FontName:  "small",
				FontSize:  6,
				FontDPI:   72,
				TextColor: color.RGBA{255, 255, 255, 255},
				Alignment: AlignLeft,
			},
			Priority: 1,
		},
	}

	return &ScrollingNewsLayout{
		name:       fmt.Sprintf("ScrollingNews_%dLines", maxLines),
		category:   DetermineMatrixCategory(dimensions.Width, dimensions.Height),
		dimensions: dimensions,
		elements:   elements,
		maxLines:   maxLines,
	}
}

// Render renders the news layout with scrolling text
func (snl *ScrollingNewsLayout) Render(canvas display.Canvas, data interface{}) error {
	newsData, ok := data.(*NewsData)
	if !ok {
		return fmt.Errorf("invalid data type for news layout, expected *NewsData")
	}

	// Clear canvas
	bounds := canvas.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			canvas.Set(x, y, color.RGBA{0, 0, 0, 255})
		}
	}

	// Render scrolling headlines
	lineHeight := 8
	for i, headline := range newsData.Headlines {
		if i >= snl.maxLines {
			break
		}

		y := snl.elements[0].Bounds.Min.Y + i*lineHeight
		if y+lineHeight > snl.elements[0].Bounds.Max.Y {
			break
		}

		// Simple scrolling effect by truncating headline with position
		scrolledText := headline
		if len(headline) > 20 && newsData.ScrollPosition > 0 {
			pos := newsData.ScrollPosition % len(headline)
			scrolledText = headline[pos:] + " " + headline[:pos]
		}

		element := snl.elements[0]
		element.Bounds = image.Rect(
			element.Bounds.Min.X,
			y,
			element.Bounds.Max.X,
			y+lineHeight,
		)

		if err := snl.renderText(canvas, element, scrolledText); err != nil {
			return err
		}
	}

	return nil
}

// renderText for news layout (simple implementation)
func (snl *ScrollingNewsLayout) renderText(canvas display.Canvas, element LayoutElement, text string) error {
	x := element.Bounds.Min.X
	y := element.Bounds.Min.Y

	for i, char := range text {
		charX := x + i*6
		if charX >= element.Bounds.Max.X {
			break
		}

		for py := 0; py < 8; py++ {
			for px := 0; px < 6; px++ {
				if charX+px < element.Bounds.Max.X && y+py < element.Bounds.Max.Y {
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
func (snl *ScrollingNewsLayout) GetElements() []LayoutElement {
	return snl.elements
}

// Validate checks if layout fits within dimensions
func (snl *ScrollingNewsLayout) Validate(dimensions MatrixDimensions) error {
	for _, element := range snl.elements {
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
func (snl *ScrollingNewsLayout) GetName() string {
	return snl.name
}

// GetCategory returns the matrix category
func (snl *ScrollingNewsLayout) GetCategory() MatrixCategory {
	return snl.category
}

// Weather layout stubs for completeness (similar pattern)
type WeatherLayout struct {
	name       string
	category   MatrixCategory
	dimensions MatrixDimensions
	elements   []LayoutElement
}

// Stub implementations for weather layouts
func NewCompactWeatherLayout(dimensions MatrixDimensions) *WeatherLayout {
	return &WeatherLayout{name: "CompactWeather", category: CategoryTiny, dimensions: dimensions}
}

func NewStandardWeatherLayout(dimensions MatrixDimensions) *WeatherLayout {
	return &WeatherLayout{name: "StandardWeather", category: CategorySmall, dimensions: dimensions}
}

func NewDetailedWeatherLayout(dimensions MatrixDimensions) *WeatherLayout {
	return &WeatherLayout{name: "DetailedWeather", category: CategorySquare, dimensions: dimensions}
}

func NewWideWeatherLayout(dimensions MatrixDimensions) *WeatherLayout {
	return &WeatherLayout{name: "WideWeather", category: CategoryWide, dimensions: dimensions}
}

func NewFullWeatherLayout(dimensions MatrixDimensions) *WeatherLayout {
	return &WeatherLayout{name: "FullWeather", category: CategoryLarge, dimensions: dimensions}
}

func (wl *WeatherLayout) Render(canvas display.Canvas, data interface{}) error {
	// Simple weather display implementation
	return nil
}

func (wl *WeatherLayout) GetElements() []LayoutElement {
	return wl.elements
}

func (wl *WeatherLayout) Validate(dimensions MatrixDimensions) error {
	return nil
}

func (wl *WeatherLayout) GetName() string {
	return wl.name
}

func (wl *WeatherLayout) GetCategory() MatrixCategory {
	return wl.category
}
