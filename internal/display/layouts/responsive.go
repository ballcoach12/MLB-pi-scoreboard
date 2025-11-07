package layouts

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
)

// ResponsiveLayout represents a layout that adapts to different screen sizes
type ResponsiveLayout interface {
	// AdaptTo adapts the layout to specified dimensions
	AdaptTo(dimensions MatrixDimensions) Layout

	// GetBreakpoints returns the responsive breakpoints for this layout
	GetBreakpoints() []ResponsiveBreakpoint

	// SupportsCategory checks if layout supports a matrix category
	SupportsCategory(category MatrixCategory) bool
}

// ResponsiveBreakpoint defines responsive behavior at specific screen sizes
type ResponsiveBreakpoint struct {
	MinWidth    int               `json:"min_width"`
	MaxWidth    int               `json:"max_width"`
	MinHeight   int               `json:"min_height"`
	MaxHeight   int               `json:"max_height"`
	Category    MatrixCategory    `json:"category"`
	Adjustments LayoutAdjustments `json:"adjustments"`
}

// LayoutAdjustments defines how to adjust layout elements at different sizes
type LayoutAdjustments struct {
	ScaleFonts     bool                       `json:"scale_fonts"`     // Whether to scale font sizes
	FontScale      float64                    `json:"font_scale"`      // Font scaling factor
	HideElements   []string                   `json:"hide_elements"`   // Elements to hide at this size
	MoveElements   map[string]image.Rectangle `json:"move_elements"`   // Element position adjustments
	ResizeElements map[string]image.Rectangle `json:"resize_elements"` // Element size adjustments
	StyleChanges   map[string]ElementStyle    `json:"style_changes"`   // Style modifications per element
}

// ResponsiveGameLayout implements ResponsiveLayout for game displays
type ResponsiveGameLayout struct {
	baseLayout     *GameLayout
	breakpoints    []ResponsiveBreakpoint
	templateEngine *TemplateEngine
}

// NewResponsiveGameLayout creates a new responsive game layout
func NewResponsiveGameLayout(baseDimensions MatrixDimensions) *ResponsiveGameLayout {
	// Define responsive breakpoints for game layouts
	breakpoints := []ResponsiveBreakpoint{
		{
			MinWidth: 32, MaxWidth: 32, MinHeight: 32, MaxHeight: 32,
			Category: CategoryTiny,
			Adjustments: LayoutAdjustments{
				ScaleFonts:   true,
				FontScale:    0.75,
				HideElements: []string{"batter_name", "pitcher_name"},
				StyleChanges: map[string]ElementStyle{
					"count": {FontSize: 4, TextColor: color.RGBA{0, 255, 0, 255}},
				},
			},
		},
		{
			MinWidth: 64, MaxWidth: 64, MinHeight: 32, MaxHeight: 32,
			Category: CategorySmall,
			Adjustments: LayoutAdjustments{
				ScaleFonts:   true,
				FontScale:    1.0,
				HideElements: []string{"detailed_stats"},
				StyleChanges: map[string]ElementStyle{
					"teams": {FontSize: 6, FontName: "small"},
				},
			},
		},
		{
			MinWidth: 64, MaxWidth: 64, MinHeight: 64, MaxHeight: 64,
			Category: CategorySquare,
			Adjustments: LayoutAdjustments{
				ScaleFonts: true,
				FontScale:  1.2,
				StyleChanges: map[string]ElementStyle{
					"teams": {FontSize: 8, FontName: "default"},
				},
			},
		},
		{
			MinWidth: 128, MaxWidth: 128, MinHeight: 32, MaxHeight: 32,
			Category: CategoryWide,
			Adjustments: LayoutAdjustments{
				ScaleFonts: true,
				FontScale:  1.0,
				StyleChanges: map[string]ElementStyle{
					"teams": {FontSize: 6, FontName: "default"},
				},
			},
		},
		{
			MinWidth: 128, MaxWidth: 128, MinHeight: 64, MaxHeight: 64,
			Category: CategoryLarge,
			Adjustments: LayoutAdjustments{
				ScaleFonts: true,
				FontScale:  1.5,
				StyleChanges: map[string]ElementStyle{
					"teams": {FontSize: 12, FontName: "large"},
				},
			},
		},
	}

	return &ResponsiveGameLayout{
		breakpoints:    breakpoints,
		templateEngine: NewTemplateEngine(),
	}
}

// AdaptTo adapts the game layout to specified dimensions
func (rgl *ResponsiveGameLayout) AdaptTo(dimensions MatrixDimensions) Layout {
	// Find matching breakpoint
	breakpoint := rgl.findBreakpoint(dimensions)
	if breakpoint == nil {
		// Fallback to standard layout
		category := DetermineMatrixCategory(dimensions.Width, dimensions.Height)
		return rgl.createStandardLayout(dimensions, category)
	}

	// Apply responsive adjustments
	layout := rgl.createStandardLayout(dimensions, breakpoint.Category)
	return rgl.applyAdjustments(layout, breakpoint.Adjustments)
}

// findBreakpoint finds the appropriate breakpoint for dimensions
func (rgl *ResponsiveGameLayout) findBreakpoint(dimensions MatrixDimensions) *ResponsiveBreakpoint {
	for _, bp := range rgl.breakpoints {
		if dimensions.Width >= bp.MinWidth && dimensions.Width <= bp.MaxWidth &&
			dimensions.Height >= bp.MinHeight && dimensions.Height <= bp.MaxHeight {
			return &bp
		}
	}
	return nil
}

// createStandardLayout creates a standard layout for the category
func (rgl *ResponsiveGameLayout) createStandardLayout(dimensions MatrixDimensions, category MatrixCategory) Layout {
	switch category {
	case CategoryTiny:
		return NewCompactGameLayout(dimensions)
	case CategorySmall:
		return NewStandardGameLayout(dimensions)
	case CategorySquare:
		return NewSquareGameLayout(dimensions)
	case CategoryWide:
		return NewWideGameLayout(dimensions)
	case CategoryLarge:
		return NewLargeGameLayout(dimensions)
	default:
		return NewStandardGameLayout(dimensions)
	}
}

// applyAdjustments applies responsive adjustments to a layout
func (rgl *ResponsiveGameLayout) applyAdjustments(layout Layout, adjustments LayoutAdjustments) Layout {
	gameLayout, ok := layout.(*GameLayout)
	if !ok {
		return layout // Cannot adjust non-game layouts
	}

	// Create adjusted copy
	adjusted := &GameLayout{
		name:       gameLayout.name + "_responsive",
		category:   gameLayout.category,
		dimensions: gameLayout.dimensions,
		elements:   make([]LayoutElement, 0),
	}

	// Process each element with adjustments
	for _, element := range gameLayout.elements {
		// Skip hidden elements
		if rgl.shouldHideElement(element.ID, adjustments.HideElements) {
			continue
		}

		// Copy element
		newElement := element

		// Apply font scaling
		if adjustments.ScaleFonts && adjustments.FontScale != 0 {
			newElement.Style.FontSize = element.Style.FontSize * adjustments.FontScale
		}

		// Apply position adjustments
		if newBounds, exists := adjustments.MoveElements[element.ID]; exists {
			newElement.Bounds = newBounds
		}

		// Apply resize adjustments
		if newBounds, exists := adjustments.ResizeElements[element.ID]; exists {
			newElement.Bounds = newBounds
		}

		// Apply style changes
		if newStyle, exists := adjustments.StyleChanges[element.ID]; exists {
			rgl.mergeStyle(&newElement.Style, newStyle)
		}

		adjusted.elements = append(adjusted.elements, newElement)
	}

	return adjusted
}

// shouldHideElement checks if an element should be hidden
func (rgl *ResponsiveGameLayout) shouldHideElement(elementID string, hideList []string) bool {
	for _, hideID := range hideList {
		if elementID == hideID {
			return true
		}
	}
	return false
}

// mergeStyle merges new style properties into existing style
func (rgl *ResponsiveGameLayout) mergeStyle(existing *ElementStyle, new ElementStyle) {
	if new.FontName != "" {
		existing.FontName = new.FontName
	}
	if new.FontSize != 0 {
		existing.FontSize = new.FontSize
	}
	if new.TextColor.A != 0 { // Check alpha channel to see if color was set
		existing.TextColor = new.TextColor
	}
	if new.Alignment != AlignLeft { // Default alignment is AlignLeft
		existing.Alignment = new.Alignment
	}
}

// GetBreakpoints returns responsive breakpoints
func (rgl *ResponsiveGameLayout) GetBreakpoints() []ResponsiveBreakpoint {
	return rgl.breakpoints
}

// SupportsCategory checks if layout supports a category
func (rgl *ResponsiveGameLayout) SupportsCategory(category MatrixCategory) bool {
	for _, bp := range rgl.breakpoints {
		if bp.Category == category {
			return true
		}
	}
	return false
}

// TemplateEngine loads and processes layout templates
type TemplateEngine struct {
	templateCache map[string]*LayoutTemplate
	templateDir   string
}

// LayoutTemplate represents a JSON layout template
type LayoutTemplate struct {
	Name       string                 `json:"name"`
	Category   string                 `json:"category"`
	Dimensions MatrixDimensions       `json:"dimensions"`
	Elements   []TemplateElement      `json:"elements"`
	MaxTeams   int                    `json:"max_teams,omitempty"`
	MaxLines   int                    `json:"max_lines,omitempty"`
	Responsive []ResponsiveBreakpoint `json:"responsive,omitempty"`
}

// TemplateElement represents an element in a layout template
type TemplateElement struct {
	ID        string           `json:"id"`
	Type      string           `json:"type"`
	Bounds    TemplateBounds   `json:"bounds"`
	Style     TemplateStyle    `json:"style"`
	Priority  int              `json:"priority"`
	Scrolling *ScrollingConfig `json:"scrolling,omitempty"`
}

// TemplateBounds represents element bounds in template
type TemplateBounds struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// TemplateStyle represents element style in template
type TemplateStyle struct {
	FontName  string          `json:"font_name"`
	FontSize  int             `json:"font_size"`
	TextColor string          `json:"text_color"`
	Alignment string          `json:"alignment"`
	Padding   TemplatePadding `json:"padding"`
}

// TemplatePadding represents padding in template
type TemplatePadding struct {
	Top    int `json:"top"`
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
	Left   int `json:"left"`
}

// ScrollingConfig represents scrolling behavior
type ScrollingConfig struct {
	Speed     int    `json:"speed"`
	Direction string `json:"direction"`
	Wrap      bool   `json:"wrap"`
}

// NewTemplateEngine creates a new template engine
func NewTemplateEngine() *TemplateEngine {
	return &TemplateEngine{
		templateCache: make(map[string]*LayoutTemplate),
		templateDir:   "templates",
	}
}

// LoadTemplate loads a layout template from file
func (te *TemplateEngine) LoadTemplate(templatePath string) (*LayoutTemplate, error) {
	// Check cache first
	if template, exists := te.templateCache[templatePath]; exists {
		return template, nil
	}

	// Load from file
	fullPath := filepath.Join(te.templateDir, templatePath)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read template %s: %w", fullPath, err)
	}

	// Parse JSON
	var template LayoutTemplate
	if err := json.Unmarshal(data, &template); err != nil {
		return nil, fmt.Errorf("failed to parse template %s: %w", fullPath, err)
	}

	// Cache template
	te.templateCache[templatePath] = &template

	return &template, nil
}

// CreateLayoutFromTemplate creates a layout from a template
func (te *TemplateEngine) CreateLayoutFromTemplate(templatePath string) (Layout, error) {
	template, err := te.LoadTemplate(templatePath)
	if err != nil {
		return nil, err
	}

	// Convert template to layout based on type
	switch {
	case len(template.Elements) > 0 && template.Elements[0].Type == "team_score":
		return te.createGameLayoutFromTemplate(template)
	case len(template.Elements) > 0 && template.Elements[0].Type == "division_title":
		return te.createStandingsLayoutFromTemplate(template)
	default:
		return nil, fmt.Errorf("unsupported template type in %s", templatePath)
	}
}

// createGameLayoutFromTemplate creates a game layout from template
func (te *TemplateEngine) createGameLayoutFromTemplate(template *LayoutTemplate) (*GameLayout, error) {
	elements := make([]LayoutElement, len(template.Elements))

	for i, telem := range template.Elements {
		elements[i] = LayoutElement{
			ID:   telem.ID,
			Type: telem.Type,
			Bounds: image.Rect(
				telem.Bounds.X,
				telem.Bounds.Y,
				telem.Bounds.X+telem.Bounds.Width,
				telem.Bounds.Y+telem.Bounds.Height,
			),
			Style: ElementStyle{
				FontName:  telem.Style.FontName,
				FontSize:  float64(telem.Style.FontSize),
				FontDPI:   72,
				TextColor: te.parseColor(telem.Style.TextColor),
				Alignment: te.parseAlignment(telem.Style.Alignment),
				Padding: Padding{
					Top:    telem.Style.Padding.Top,
					Right:  telem.Style.Padding.Right,
					Bottom: telem.Style.Padding.Bottom,
					Left:   telem.Style.Padding.Left,
				},
			},
			Priority: telem.Priority,
		}
	}

	return &GameLayout{
		name:       template.Name,
		category:   te.parseCategory(template.Category),
		dimensions: template.Dimensions,
		elements:   elements,
	}, nil
}

// createStandingsLayoutFromTemplate creates a standings layout from template
func (te *TemplateEngine) createStandingsLayoutFromTemplate(template *LayoutTemplate) (*StandingsLayout, error) {
	elements := make([]LayoutElement, len(template.Elements))

	for i, telem := range template.Elements {
		elements[i] = LayoutElement{
			ID:   telem.ID,
			Type: telem.Type,
			Bounds: image.Rect(
				telem.Bounds.X,
				telem.Bounds.Y,
				telem.Bounds.X+telem.Bounds.Width,
				telem.Bounds.Y+telem.Bounds.Height,
			),
			Style: ElementStyle{
				FontName:  telem.Style.FontName,
				FontSize:  float64(telem.Style.FontSize),
				FontDPI:   72,
				TextColor: te.parseColor(telem.Style.TextColor),
				Alignment: te.parseAlignment(telem.Style.Alignment),
				Padding: Padding{
					Top:    telem.Style.Padding.Top,
					Right:  telem.Style.Padding.Right,
					Bottom: telem.Style.Padding.Bottom,
					Left:   telem.Style.Padding.Left,
				},
			},
			Priority: telem.Priority,
		}
	}

	maxTeams := template.MaxTeams
	if maxTeams == 0 {
		maxTeams = 5 // Default
	}

	return &StandingsLayout{
		name:       template.Name,
		category:   te.parseCategory(template.Category),
		dimensions: template.Dimensions,
		elements:   elements,
		maxTeams:   maxTeams,
	}, nil
}

// parseColor converts hex color string to color.RGBA
func (te *TemplateEngine) parseColor(colorStr string) color.RGBA {
	// Simple hex color parsing (#RRGGBB or #FFFFFF)
	if len(colorStr) != 7 || colorStr[0] != '#' {
		return color.RGBA{255, 255, 255, 255} // Default white
	}

	// This is a simplified parser - would use proper hex parsing in production
	switch colorStr {
	case "#FFFFFF":
		return color.RGBA{255, 255, 255, 255}
	case "#FFFF00":
		return color.RGBA{255, 255, 0, 255}
	case "#00FF00":
		return color.RGBA{0, 255, 0, 255}
	case "#C8C8C8":
		return color.RGBA{200, 200, 200, 255}
	default:
		return color.RGBA{255, 255, 255, 255}
	}
}

// parseAlignment converts string alignment to Alignment enum
func (te *TemplateEngine) parseAlignment(alignStr string) Alignment {
	switch alignStr {
	case "left":
		return AlignLeft
	case "center":
		return AlignCenter
	case "right":
		return AlignRight
	default:
		return AlignLeft
	}
}

// parseCategory converts string category to MatrixCategory
func (te *TemplateEngine) parseCategory(categoryStr string) MatrixCategory {
	switch categoryStr {
	case "tiny":
		return CategoryTiny
	case "small":
		return CategorySmall
	case "square":
		return CategorySquare
	case "wide":
		return CategoryWide
	case "large":
		return CategoryLarge
	default:
		return CategorySmall
	}
}

// GetAvailableTemplates returns list of available template files
func (te *TemplateEngine) GetAvailableTemplates() ([]string, error) {
	files, err := os.ReadDir(te.templateDir)
	if err != nil {
		return nil, err
	}

	var templates []string
	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".json" {
			templates = append(templates, file.Name())
		}
	}

	return templates, nil
}
