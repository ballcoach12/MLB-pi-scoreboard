package layouts

import (
	"fmt"
	"image"
	"image/color"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/display/graphics"
)

// LayoutEngine provides adaptive layout management for different matrix dimensions
type LayoutEngine struct {
	renderer    *graphics.Renderer
	dimensions  MatrixDimensions
	layoutCache map[string]Layout
}

// MatrixDimensions represents LED matrix size categories
type MatrixDimensions struct {
	Width    int
	Height   int
	Category MatrixCategory
}

// MatrixCategory defines different display size categories
type MatrixCategory string

const (
	CategoryTiny   MatrixCategory = "tiny"   // 32x32
	CategorySmall  MatrixCategory = "small"  // 64x32
	CategorySquare MatrixCategory = "square" // 64x64
	CategoryWide   MatrixCategory = "wide"   // 128x32
	CategoryLarge  MatrixCategory = "large"  // 128x64
)

// Layout represents a display layout with positioned elements
type Layout interface {
	// Render draws the layout to the canvas
	Render(canvas display.Canvas, data interface{}) error

	// GetElements returns all layout elements
	GetElements() []LayoutElement

	// Validate checks if layout fits within dimensions
	Validate(dimensions MatrixDimensions) error

	// GetName returns the layout name
	GetName() string

	// GetCategory returns the matrix category this layout is designed for
	GetCategory() MatrixCategory
}

// LayoutElement represents a positioned element within a layout
type LayoutElement struct {
	ID       string          // Unique element identifier
	Type     string          // Element type (text, score, logo, etc.)
	Bounds   image.Rectangle // Position and size
	Style    ElementStyle    // Styling information
	Priority int             // Render priority (higher = rendered later/on top)
}

// ElementStyle defines styling for layout elements
type ElementStyle struct {
	FontName    string     // Font to use
	FontSize    float64    // Font size
	FontDPI     float64    // Font DPI
	TextColor   color.RGBA // Text color
	BackColor   color.RGBA // Background color (optional)
	BorderColor color.RGBA // Border color (optional)
	BorderWidth int        // Border width in pixels
	Padding     Padding    // Element padding
	Alignment   Alignment  // Text alignment
	TextWrap    bool       // Enable text wrapping
	MaxLines    int        // Maximum lines for wrapped text
}

// Padding defines element padding
type Padding struct {
	Top    int
	Right  int
	Bottom int
	Left   int
}

// Alignment defines text alignment options
type Alignment string

const (
	AlignLeft   Alignment = "left"
	AlignCenter Alignment = "center"
	AlignRight  Alignment = "right"
)

// NewLayoutEngine creates a new layout engine
func NewLayoutEngine(renderer *graphics.Renderer, width, height int) *LayoutEngine {
	dimensions := MatrixDimensions{
		Width:    width,
		Height:   height,
		Category: DetermineMatrixCategory(width, height),
	}

	return &LayoutEngine{
		renderer:    renderer,
		dimensions:  dimensions,
		layoutCache: make(map[string]Layout),
	}
}

// DetermineMatrixCategory determines the matrix category based on dimensions
func DetermineMatrixCategory(width, height int) MatrixCategory {
	switch {
	case width == 32 && height == 32:
		return CategoryTiny
	case width == 64 && height == 32:
		return CategorySmall
	case width == 64 && height == 64:
		return CategorySquare
	case width == 128 && height == 32:
		return CategoryWide
	case width == 128 && height == 64:
		return CategoryLarge
	default:
		// Default to small for unknown sizes
		return CategorySmall
	}
}

// GetDimensions returns the current matrix dimensions
func (le *LayoutEngine) GetDimensions() MatrixDimensions {
	return le.dimensions
}

// SetDimensions updates the matrix dimensions
func (le *LayoutEngine) SetDimensions(width, height int) {
	le.dimensions = MatrixDimensions{
		Width:    width,
		Height:   height,
		Category: DetermineMatrixCategory(width, height),
	}
	// Clear cache when dimensions change
	le.layoutCache = make(map[string]Layout)
}

// GetLayout retrieves or creates a layout for the specified content type
func (le *LayoutEngine) GetLayout(contentType string) (Layout, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("%s_%s", contentType, le.dimensions.Category)
	if layout, exists := le.layoutCache[cacheKey]; exists {
		return layout, nil
	}

	// Create new layout based on content type and matrix category
	var layout Layout
	var err error

	switch contentType {
	case "game":
		layout, err = le.createGameLayout()
	case "standings":
		layout, err = le.createStandingsLayout()
	case "news":
		layout, err = le.createNewsLayout()
	case "weather":
		layout, err = le.createWeatherLayout()
	case "pregame":
		layout, err = le.createPregameLayout()
	case "postgame":
		layout, err = le.createPostgameLayout()
	default:
		return nil, fmt.Errorf("unsupported content type: %s", contentType)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create %s layout: %w", contentType, err)
	}

	// Validate layout fits within current dimensions
	if err := layout.Validate(le.dimensions); err != nil {
		return nil, fmt.Errorf("layout validation failed: %w", err)
	}

	// Cache the layout
	le.layoutCache[cacheKey] = layout
	return layout, nil
}

// RenderContent renders content using appropriate layout
func (le *LayoutEngine) RenderContent(canvas display.Canvas, contentType string, data interface{}) error {
	layout, err := le.GetLayout(contentType)
	if err != nil {
		return fmt.Errorf("failed to get layout for %s: %w", contentType, err)
	}

	return layout.Render(canvas, data)
}

// GetSupportedContentTypes returns list of supported content types
func (le *LayoutEngine) GetSupportedContentTypes() []string {
	return []string{"game", "standings", "news", "weather", "pregame", "postgame"}
}

// createGameLayout creates a game display layout for current dimensions
func (le *LayoutEngine) createGameLayout() (Layout, error) {
	switch le.dimensions.Category {
	case CategoryTiny:
		return NewCompactGameLayout(le.dimensions), nil
	case CategorySmall:
		return NewStandardGameLayout(le.dimensions), nil
	case CategorySquare:
		return NewSquareGameLayout(le.dimensions), nil
	case CategoryWide:
		return NewWideGameLayout(le.dimensions), nil
	case CategoryLarge:
		return NewLargeGameLayout(le.dimensions), nil
	default:
		return NewStandardGameLayout(le.dimensions), nil
	}
}

// createStandingsLayout creates a standings display layout
func (le *LayoutEngine) createStandingsLayout() (Layout, error) {
	switch le.dimensions.Category {
	case CategoryTiny:
		return NewCompactStandingsLayout(le.dimensions), nil
	case CategorySmall:
		return NewStandardStandingsLayout(le.dimensions), nil
	case CategorySquare:
		return NewSquareStandingsLayout(le.dimensions), nil
	case CategoryWide:
		return NewWideStandingsLayout(le.dimensions), nil
	case CategoryLarge:
		return NewLargeStandingsLayout(le.dimensions), nil
	default:
		return NewStandardStandingsLayout(le.dimensions), nil
	}
}

// createNewsLayout creates a news display layout
func (le *LayoutEngine) createNewsLayout() (Layout, error) {
	switch le.dimensions.Category {
	case CategoryTiny:
		return NewScrollingNewsLayout(le.dimensions, 1), nil // Single line for tiny
	case CategorySmall:
		return NewScrollingNewsLayout(le.dimensions, 2), nil // Two lines for small
	case CategorySquare:
		return NewScrollingNewsLayout(le.dimensions, 3), nil // Three lines for square
	case CategoryWide:
		return NewScrollingNewsLayout(le.dimensions, 2), nil // Two lines for wide
	case CategoryLarge:
		return NewScrollingNewsLayout(le.dimensions, 4), nil // Four lines for large
	default:
		return NewScrollingNewsLayout(le.dimensions, 2), nil
	}
}

// createWeatherLayout creates a weather display layout
func (le *LayoutEngine) createWeatherLayout() (Layout, error) {
	switch le.dimensions.Category {
	case CategoryTiny:
		return NewCompactWeatherLayout(le.dimensions), nil
	case CategorySmall:
		return NewStandardWeatherLayout(le.dimensions), nil
	case CategorySquare:
		return NewDetailedWeatherLayout(le.dimensions), nil
	case CategoryWide:
		return NewWideWeatherLayout(le.dimensions), nil
	case CategoryLarge:
		return NewFullWeatherLayout(le.dimensions), nil
	default:
		return NewStandardWeatherLayout(le.dimensions), nil
	}
}

// createPregameLayout creates a pregame information layout
func (le *LayoutEngine) createPregameLayout() (Layout, error) {
	return le.createGameLayout() // Reuse game layout logic for pregame
}

// createPostgameLayout creates a postgame information layout
func (le *LayoutEngine) createPostgameLayout() (Layout, error) {
	return le.createGameLayout() // Reuse game layout logic for postgame
}

// ClearCache clears the layout cache
func (le *LayoutEngine) ClearCache() {
	le.layoutCache = make(map[string]Layout)
}

// GetCachedLayouts returns list of cached layout keys
func (le *LayoutEngine) GetCachedLayouts() []string {
	keys := make([]string, 0, len(le.layoutCache))
	for k := range le.layoutCache {
		keys = append(keys, k)
	}
	return keys
}

// CreateGameLayout creates a game layout for testing
func (le *LayoutEngine) CreateGameLayout(dimensions MatrixDimensions) Layout {
	le.SetDimensions(dimensions.Width, dimensions.Height)
	layout, _ := le.createGameLayout()
	return layout
}

// CreateStandingsLayout creates a standings layout for testing
func (le *LayoutEngine) CreateStandingsLayout(dimensions MatrixDimensions) Layout {
	le.SetDimensions(dimensions.Width, dimensions.Height)
	layout, _ := le.createStandingsLayout()
	return layout
}

// LayoutAdapter provides adaptive layout selection based on content and dimensions
type LayoutAdapter struct {
	engine *LayoutEngine
}

// NewLayoutAdapter creates a new layout adapter
func NewLayoutAdapter(engine *LayoutEngine) *LayoutAdapter {
	return &LayoutAdapter{engine: engine}
}

// AdaptLayout selects the best layout for given content and constraints
func (la *LayoutAdapter) AdaptLayout(contentType string, data interface{}, constraints LayoutConstraints) (Layout, error) {
	// Apply constraints to modify layout selection
	originalCategory := la.engine.dimensions.Category

	// Adjust category based on constraints
	if constraints.ForceCompact {
		la.engine.dimensions.Category = CategoryTiny
	} else if constraints.PreferWide && la.engine.dimensions.Width >= 128 {
		if la.engine.dimensions.Height >= 64 {
			la.engine.dimensions.Category = CategoryLarge
		} else {
			la.engine.dimensions.Category = CategoryWide
		}
	}

	layout, err := la.engine.GetLayout(contentType)

	// Restore original category
	la.engine.dimensions.Category = originalCategory

	return layout, err
}

// LayoutConstraints defines constraints for adaptive layout selection
type LayoutConstraints struct {
	ForceCompact     bool     // Force compact layout regardless of size
	PreferWide       bool     // Prefer wide layouts when available
	MaxLines         int      // Maximum number of lines to use
	RequiredElements []string // Required elements that must be visible
}

// DefaultLayoutConstraints returns default layout constraints
func DefaultLayoutConstraints() LayoutConstraints {
	return LayoutConstraints{
		ForceCompact:     false,
		PreferWide:       false,
		MaxLines:         0, // No limit
		RequiredElements: []string{},
	}
}
