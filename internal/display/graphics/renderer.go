package graphics

import (
	"fmt"
	"image"
	"image/color"

	"mlb-led-scoreboard/internal/display"
)

// Renderer provides advanced graphics rendering capabilities
type Renderer struct {
	canvas   display.Canvas
	fonts    map[string]display.Font
	colorMgr *ColorManager
}

// NewRenderer creates a new graphics renderer
func NewRenderer(canvas display.Canvas) *Renderer {
	return &Renderer{
		canvas:   canvas,
		fonts:    make(map[string]display.Font),
		colorMgr: NewColorManager(),
	}
}

// SetCanvas updates the rendering canvas
func (r *Renderer) SetCanvas(canvas display.Canvas) {
	r.canvas = canvas
}

// GetCanvas returns the current canvas
func (r *Renderer) GetCanvas() display.Canvas {
	return r.canvas
}

// AddFont registers a font for use in rendering
func (r *Renderer) AddFont(name string, font display.Font) {
	r.fonts[name] = font
}

// GetFont retrieves a registered font
func (r *Renderer) GetFont(name string) display.Font {
	if font, exists := r.fonts[name]; exists {
		return font
	}
	// Return default font if not found
	return display.DefaultFont()
}

// DrawTextWithTeamColors renders text using team-specific colors
func (r *Renderer) DrawTextWithTeamColors(text string, x, y int, teamID string, font display.Font) error {
	if r.canvas == nil {
		return fmt.Errorf("no canvas set")
	}

	// Get team colors
	colors, err := r.colorMgr.GetTeamColors(teamID)
	if err != nil {
		// Fall back to default white text
		return r.canvas.DrawText(text, x, y, display.ColorWhite, font)
	}

	return r.canvas.DrawText(text, x, y, colors.Primary, font)
}

// DrawScoreWithTeamColors renders score text with team colors
func (r *Renderer) DrawScoreWithTeamColors(homeScore, awayScore string, homeTeam, awayTeam string, x, y int, font display.Font) error {
	if r.canvas == nil {
		return fmt.Errorf("no canvas set")
	}

	// Get team colors
	awayColors, err := r.colorMgr.GetTeamColors(awayTeam)
	if err != nil {
		awayColors.Primary = display.ColorWhite
	}

	homeColors, err := r.colorMgr.GetTeamColors(homeTeam)
	if err != nil {
		homeColors.Primary = display.ColorWhite
	}

	// Draw away score
	err = r.canvas.DrawText(awayScore, x, y, awayColors.Primary, font)
	if err != nil {
		return err
	}

	// Measure away score to position separator
	awayWidth, _ := font.MeasureString(awayScore)

	// Draw separator
	sepX := x + awayWidth + 2
	err = r.canvas.DrawText("-", sepX, y, display.ColorWhite, font)
	if err != nil {
		return err
	}

	// Draw home score
	homeX := sepX + 8 // Separator width + spacing
	return r.canvas.DrawText(homeScore, homeX, y, homeColors.Primary, font)
}

// DrawTeamAbbreviation renders team abbreviation with team colors
func (r *Renderer) DrawTeamAbbreviation(teamID string, x, y int, font display.Font) error {
	if r.canvas == nil {
		return fmt.Errorf("no canvas set")
	}

	colors, err := r.colorMgr.GetTeamColors(teamID)
	if err != nil {
		colors.Primary = display.ColorWhite
	}

	return r.canvas.DrawText(teamID, x, y, colors.Primary, font)
}

// DrawInning renders inning information with proper formatting
func (r *Renderer) DrawInning(inning int, inningHalf string, x, y int, font display.Font) error {
	if r.canvas == nil {
		return fmt.Errorf("no canvas set")
	}

	var inningText string
	if inning > 0 {
		if inningHalf == "top" {
			inningText = fmt.Sprintf("T%d", inning)
		} else if inningHalf == "bottom" {
			inningText = fmt.Sprintf("B%d", inning)
		} else {
			inningText = fmt.Sprintf("%d", inning)
		}
	} else {
		inningText = "---"
	}

	return r.canvas.DrawText(inningText, x, y, display.ColorYellow, font)
}

// DrawStatusIndicator renders game status with appropriate colors
func (r *Renderer) DrawStatusIndicator(status string, x, y int, font display.Font) error {
	if r.canvas == nil {
		return fmt.Errorf("no canvas set")
	}

	var statusColor color.RGBA
	switch status {
	case "Live":
		statusColor = display.ColorGreen
	case "Final":
		statusColor = display.ColorYellow
	case "Preview":
		statusColor = display.ColorCyan
	case "Postponed", "Cancelled":
		statusColor = display.ColorRed
	default:
		statusColor = display.ColorWhite
	}

	return r.canvas.DrawText(status, x, y, statusColor, font)
}

// DrawProgressBar renders a progress bar (useful for game progress)
func (r *Renderer) DrawProgressBar(x, y, width int, progress float64, fillColor, bgColor color.RGBA) error {
	if r.canvas == nil {
		return fmt.Errorf("no canvas set")
	}

	// Clamp progress to 0-1 range
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}

	// Draw background
	r.canvas.FillRect(x, y, width, 2, bgColor)

	// Draw fill
	fillWidth := int(float64(width) * progress)
	if fillWidth > 0 {
		r.canvas.FillRect(x, y, fillWidth, 2, fillColor)
	}

	return nil
}

// DrawBorder renders a border around a rectangular area
func (r *Renderer) DrawBorder(x, y, width, height int, borderColor color.RGBA) error {
	if r.canvas == nil {
		return fmt.Errorf("no canvas set")
	}

	// Top and bottom borders
	r.canvas.DrawLine(x, y, x+width-1, y, borderColor)
	r.canvas.DrawLine(x, y+height-1, x+width-1, y+height-1, borderColor)

	// Left and right borders
	r.canvas.DrawLine(x, y, x, y+height-1, borderColor)
	r.canvas.DrawLine(x+width-1, y, x+width-1, y+height-1, borderColor)

	return nil
}

// DrawCenteredText renders text centered within a given width
func (r *Renderer) DrawCenteredText(text string, centerX, y, maxWidth int, textColor color.RGBA, font display.Font) error {
	if r.canvas == nil {
		return fmt.Errorf("no canvas set")
	}

	textWidth, _ := font.MeasureString(text)

	// Calculate starting X to center the text
	startX := centerX - (textWidth / 2)

	// Ensure text fits within bounds
	if startX < centerX-(maxWidth/2) {
		startX = centerX - (maxWidth / 2)
	}
	if startX+textWidth > centerX+(maxWidth/2) {
		startX = centerX + (maxWidth / 2) - textWidth
	}

	return r.canvas.DrawText(text, startX, y, textColor, font)
}

// CreateImage creates an image from the current canvas for export/save
func (r *Renderer) CreateImage() image.Image {
	if r.canvas == nil {
		return nil
	}

	bounds := r.canvas.Bounds()
	img := image.NewRGBA(bounds)

	// Copy canvas pixels to image
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			color := r.canvas.At(x, y)
			img.Set(x, y, color)
		}
	}

	return img
}

// LoadImageToCanvas loads an image onto the canvas
func (r *Renderer) LoadImageToCanvas(img image.Image, x, y int) error {
	if r.canvas == nil {
		return fmt.Errorf("no canvas set")
	}

	bounds := img.Bounds()
	canvasBounds := r.canvas.Bounds()

	// Copy image pixels to canvas
	for py := bounds.Min.Y; py < bounds.Max.Y; py++ {
		for px := bounds.Min.X; px < bounds.Max.X; px++ {
			canvasX := x + px - bounds.Min.X
			canvasY := y + py - bounds.Min.Y

			// Check bounds
			if canvasX >= canvasBounds.Min.X && canvasX < canvasBounds.Max.X &&
				canvasY >= canvasBounds.Min.Y && canvasY < canvasBounds.Max.Y {
				r.canvas.Set(canvasX, canvasY, img.At(px, py))
			}
		}
	}

	return nil
}

// Clear clears the canvas
func (r *Renderer) Clear() {
	if r.canvas != nil {
		r.canvas.Clear()
	}
}

// Bounds returns the canvas bounds
func (r *Renderer) Bounds() image.Rectangle {
	if r.canvas == nil {
		return image.Rectangle{}
	}
	return r.canvas.Bounds()
}
