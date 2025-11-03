package terminal

import (
	"fmt"
	"image/color"
	"strings"
)

// ANSICell represents a single terminal character cell with color information
type ANSICell struct {
	Char    rune   `json:"char"`
	FgColor string `json:"fg_color"`
	BgColor string `json:"bg_color"`
	IsDirty bool   `json:"is_dirty"`
}

// ColorIntensity represents different color intensity levels for monochrome fallback
type ColorIntensity int

const (
	IntensityBlack ColorIntensity = iota
	IntensityDark
	IntensityMedium
	IntensityBright
	IntensityWhite
)

// ColorRenderer handles ANSI color code generation and character mapping
type ColorRenderer struct {
	capabilities TerminalCapabilities
	colorCache   map[string]string
	charMap      map[ColorIntensity]rune
}

// NewColorRenderer creates a new color renderer with terminal capabilities
func NewColorRenderer(caps TerminalCapabilities) *ColorRenderer {
	renderer := &ColorRenderer{
		capabilities: caps,
		colorCache:   make(map[string]string),
		charMap: map[ColorIntensity]rune{
			IntensityBlack:  ' ', // Space for black/off
			IntensityDark:   '░', // Light shade
			IntensityMedium: '▒', // Medium shade
			IntensityBright: '▓', // Dark shade
			IntensityWhite:  '█', // Full block
		},
	}

	return renderer
}

// ConvertPixelToCell converts an RGB color to terminal cell representation
func (r *ColorRenderer) ConvertPixelToCell(c color.Color) ANSICell {
	rgba := color.RGBAModel.Convert(c).(color.RGBA)

	// Handle transparent/black pixels
	if rgba.A == 0 || (rgba.R == 0 && rgba.G == 0 && rgba.B == 0) {
		return ANSICell{
			Char:    ' ',
			FgColor: "",
			BgColor: "",
			IsDirty: true,
		}
	}

	if r.capabilities.SupportsColor {
		// Use colored block character
		ansiColor := r.rgbToANSI(rgba.R, rgba.G, rgba.B)
		char := '█'

		// For non-Unicode terminals, use fallback characters
		if !r.capabilities.SupportsUnicode {
			char = '#'
		}

		return ANSICell{
			Char:    char,
			FgColor: ansiColor,
			BgColor: "",
			IsDirty: true,
		}
	} else {
		// Monochrome fallback - convert to intensity and use different characters
		intensity := r.rgbToIntensity(rgba.R, rgba.G, rgba.B)
		char := r.charMap[intensity]

		// For non-Unicode terminals, use ASCII alternatives
		if !r.capabilities.SupportsUnicode {
			char = r.intensityToASCII(intensity)
		}

		return ANSICell{
			Char:    char,
			FgColor: "",
			BgColor: "",
			IsDirty: true,
		}
	}
}

// rgbToANSI converts RGB values to ANSI color escape sequence
func (r *ColorRenderer) rgbToANSI(red, green, blue uint8) string {
	// Create cache key
	key := fmt.Sprintf("%d,%d,%d", red, green, blue)

	// Check cache first
	if cached, exists := r.colorCache[key]; exists {
		return cached
	}

	var ansiCode string

	if r.capabilities.Supports24BitColor {
		// 24-bit true color
		ansiCode = fmt.Sprintf("\033[38;2;%d;%d;%dm", red, green, blue)
	} else {
		// Fallback to 256-color palette
		colorCode := r.rgbTo256Color(red, green, blue)
		ansiCode = fmt.Sprintf("\033[38;5;%dm", colorCode)
	}

	// Cache the result (limit cache size to prevent memory leaks)
	if len(r.colorCache) < 1000 {
		r.colorCache[key] = ansiCode
	}

	return ansiCode
}

// rgbTo256Color converts RGB to closest 256-color palette index
func (r *ColorRenderer) rgbTo256Color(red, green, blue uint8) int {
	// Convert to 6x6x6 color cube (colors 16-231)
	r6 := int(red) * 5 / 255
	g6 := int(green) * 5 / 255
	b6 := int(blue) * 5 / 255

	return 16 + (36 * r6) + (6 * g6) + b6
}

// rgbToIntensity converts RGB to intensity level for monochrome display
func (r *ColorRenderer) rgbToIntensity(red, green, blue uint8) ColorIntensity {
	// Calculate luminance (perceived brightness)
	luminance := 0.299*float64(red) + 0.587*float64(green) + 0.114*float64(blue)

	switch {
	case luminance < 32:
		return IntensityBlack
	case luminance < 96:
		return IntensityDark
	case luminance < 160:
		return IntensityMedium
	case luminance < 224:
		return IntensityBright
	default:
		return IntensityWhite
	}
}

// intensityToASCII converts intensity to ASCII character for non-Unicode terminals
func (r *ColorRenderer) intensityToASCII(intensity ColorIntensity) rune {
	switch intensity {
	case IntensityBlack:
		return ' '
	case IntensityDark:
		return '.'
	case IntensityMedium:
		return ':'
	case IntensityBright:
		return '#'
	case IntensityWhite:
		return '@'
	default:
		return ' '
	}
}

// RenderCell formats an ANSICell as a terminal-ready string
func (r *ColorRenderer) RenderCell(cell ANSICell) string {
	if cell.FgColor == "" && cell.BgColor == "" {
		// No color codes needed
		return string(cell.Char)
	}

	var parts []string

	if cell.FgColor != "" {
		parts = append(parts, cell.FgColor)
	}

	if cell.BgColor != "" {
		parts = append(parts, cell.BgColor)
	}

	// Add character and reset code
	return strings.Join(parts, "") + string(cell.Char) + "\033[0m"
}

// ClearScreen returns ANSI sequence to clear the entire screen
func ClearScreen() string {
	return "\033[2J\033[H"
}

// MoveCursor returns ANSI sequence to move cursor to specific position (1-based)
func MoveCursor(row, col int) string {
	return fmt.Sprintf("\033[%d;%dH", row, col)
}

// HideCursor returns ANSI sequence to hide cursor
func HideCursor() string {
	return "\033[?25l"
}

// ShowCursor returns ANSI sequence to show cursor
func ShowCursor() string {
	return "\033[?25h"
}

// ResetTerminal returns ANSI sequence to reset terminal to normal state
func ResetTerminal() string {
	return "\033[0m" + ShowCursor()
}

// PositionedCell represents a cell with its position for diff updates
type PositionedCell struct {
	X    int
	Y    int
	Cell ANSICell
}

// CreatePositionedCell creates a positioned cell for diff tracking
func CreatePositionedCell(x, y int, cell ANSICell) PositionedCell {
	return PositionedCell{
		X:    x,
		Y:    y,
		Cell: cell,
	}
}
