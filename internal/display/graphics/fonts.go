package graphics

import (
	"fmt"
	"image/color"

	"mlb-led-scoreboard/internal/display"
)

// FontManager handles font loading and management
type FontManager struct {
	fonts    map[string]display.Font
	ttLoader *FontLoader
	preferTT bool
}

// NewFontManager creates a new font manager
func NewFontManager() *FontManager {
	ttLoader := NewFontLoader()
	ttLoader.LoadSystemFonts()

	fm := &FontManager{
		fonts:    make(map[string]display.Font),
		ttLoader: ttLoader,
		preferTT: true, // Prefer TrueType fonts when available
	}

	// Load default fonts
	fm.LoadDefaultFonts()
	return fm
}

// SetPreferTrueType sets whether to prefer TrueType fonts over bitmap fonts
func (fm *FontManager) SetPreferTrueType(prefer bool) {
	fm.preferTT = prefer
}

// LoadDefaultFonts loads the built-in bitmap fonts
func (fm *FontManager) LoadDefaultFonts() {
	// Register default bitmap fonts
	fm.fonts["default"] = display.DefaultFont()
	fm.fonts["small"] = display.SmallFont()

	// Create additional sizes
	fm.fonts["large"] = NewLargeBitmapFont()
	fm.fonts["tiny"] = NewTinyBitmapFont()
}

// GetFont retrieves a font by name
func (fm *FontManager) GetFont(name string) display.Font {
	if font, exists := fm.fonts[name]; exists {
		return font
	}
	// Return default font if not found
	return fm.fonts["default"]
}

// AddFont registers a new font
func (fm *FontManager) AddFont(name string, font display.Font) {
	fm.fonts[name] = font
}

// ListFonts returns available font names
func (fm *FontManager) ListFonts() []string {
	names := make([]string, 0, len(fm.fonts))
	for name := range fm.fonts {
		names = append(names, name)
	}
	return names
}

// ListTrueTypeFonts returns available TrueType font names
func (fm *FontManager) ListTrueTypeFonts() []string {
	if fm.ttLoader == nil {
		return []string{}
	}
	return fm.ttLoader.GetAvailableFonts()
}

// GetTrueTypeFont loads a TrueType font with specified parameters
func (fm *FontManager) GetTrueTypeFont(name string, size, dpi float64) (*TrueTypeFont, error) {
	if fm.ttLoader == nil {
		return nil, fmt.Errorf("TrueType font loader not available")
	}
	return fm.ttLoader.LoadFont(name, size, dpi)
}

// GetBestFitFont returns the best font for the given space constraints
func (fm *FontManager) GetBestFitFont(text string, maxWidth, maxHeight int) display.Font {
	// Try fonts from smallest to largest
	candidates := []string{"tiny", "small", "default", "large"}

	for _, fontName := range candidates {
		font := fm.GetFont(fontName)
		width, height := font.MeasureString(text)

		if width <= maxWidth && height <= maxHeight {
			return font
		}
	}

	// If nothing fits, return smallest font
	return fm.GetFont("tiny")
}

// LargeBitmapFont implements a larger bitmap font
type LargeBitmapFont struct {
	*display.BitmapFont
}

// NewLargeBitmapFont creates a large bitmap font (12px)
func NewLargeBitmapFont() *LargeBitmapFont {
	base := display.NewBitmapFont("Large", 12)
	return &LargeBitmapFont{BitmapFont: base}
}

// Height returns the font height
func (f *LargeBitmapFont) Height() int {
	return 12
}

// MeasureString measures text dimensions for large font
func (f *LargeBitmapFont) MeasureString(text string) (width, height int) {
	width = len(text) * 8 // Larger character width
	height = 12
	return
}

// GetCharWidth returns character width for large font
func (f *LargeBitmapFont) GetCharWidth(char rune) int {
	return 8
}

// TinyBitmapFont implements a smaller bitmap font
type TinyBitmapFont struct {
	*display.BitmapFont
}

// NewTinyBitmapFont creates a tiny bitmap font (4px)
func NewTinyBitmapFont() *TinyBitmapFont {
	base := display.NewBitmapFont("Tiny", 4)
	return &TinyBitmapFont{BitmapFont: base}
}

// Height returns the font height
func (f *TinyBitmapFont) Height() int {
	return 4
}

// MeasureString measures text dimensions for tiny font
func (f *TinyBitmapFont) MeasureString(text string) (width, height int) {
	width = len(text) * 3 // Smaller character width
	height = 4
	return
}

// GetCharWidth returns character width for tiny font
func (f *TinyBitmapFont) GetCharWidth(char rune) int {
	return 3
}

// DrawChar renders a character for tiny font
func (f *TinyBitmapFont) DrawChar(canvas display.Canvas, char rune, x, y int, c color.Color) int {
	// Simple 3x4 character rendering for tiny font
	charData := getTinyFontData(char)

	for row := 0; row < 4; row++ {
		if row < len(charData) {
			bits := charData[row]
			for col := 0; col < 3; col++ {
				if bits&(1<<uint(2-col)) != 0 {
					canvas.Set(x+col, y+row, c)
				}
			}
		}
	}

	return 3
}

// getTinyFontData returns minimal 3x4 bitmap patterns
func getTinyFontData(char rune) []byte {
	switch char {
	case ' ':
		return []byte{0x0, 0x0, 0x0, 0x0}
	case '0':
		return []byte{0x6, 0x5, 0x5, 0x6} // 011, 101, 101, 110
	case '1':
		return []byte{0x2, 0x2, 0x2, 0x2} // 010, 010, 010, 010
	case '2':
		return []byte{0x6, 0x1, 0x2, 0x7} // 110, 001, 010, 111
	case '3':
		return []byte{0x6, 0x2, 0x1, 0x6} // 110, 010, 001, 110
	case '4':
		return []byte{0x5, 0x7, 0x1, 0x1} // 101, 111, 001, 001
	case '5':
		return []byte{0x7, 0x6, 0x1, 0x6} // 111, 110, 001, 110
	case '6':
		return []byte{0x4, 0x6, 0x5, 0x6} // 100, 110, 101, 110
	case '7':
		return []byte{0x7, 0x1, 0x2, 0x2} // 111, 001, 010, 010
	case '8':
		return []byte{0x6, 0x6, 0x5, 0x6} // 110, 110, 101, 110
	case '9':
		return []byte{0x6, 0x5, 0x3, 0x1} // 110, 101, 011, 001
	case 'A':
		return []byte{0x6, 0x5, 0x7, 0x5} // 110, 101, 111, 101
	case 'B':
		return []byte{0x6, 0x6, 0x5, 0x6} // 110, 110, 101, 110
	case 'C':
		return []byte{0x6, 0x4, 0x4, 0x6} // 110, 100, 100, 110
	case 'D':
		return []byte{0x6, 0x5, 0x5, 0x6} // 110, 101, 101, 110
	case 'E':
		return []byte{0x7, 0x6, 0x4, 0x7} // 111, 110, 100, 111
	case 'F':
		return []byte{0x7, 0x6, 0x4, 0x4} // 111, 110, 100, 100
	case 'L':
		return []byte{0x4, 0x4, 0x4, 0x7} // 100, 100, 100, 111
	case 'T':
		return []byte{0x7, 0x2, 0x2, 0x2} // 111, 010, 010, 010
	case '-':
		return []byte{0x0, 0x7, 0x0, 0x0} // 000, 111, 000, 000
	case ':':
		return []byte{0x0, 0x2, 0x0, 0x2} // 000, 010, 000, 010
	default:
		return []byte{0x0, 0x0, 0x0, 0x0} // Blank for unknown chars
	}
}

// FontStyle represents different font styling options
type FontStyle struct {
	Bold      bool
	Italic    bool
	Underline bool
}

// StyledText represents text with styling information
type StyledText struct {
	Text  string
	Style FontStyle
	Color color.RGBA
}

// RenderStyledText renders text with styling (basic implementation)
func (fm *FontManager) RenderStyledText(canvas display.Canvas, styled StyledText, x, y int, fontName string) error {
	font := fm.GetFont(fontName)

	// For now, just render normally - could be extended for actual styling
	return canvas.DrawText(styled.Text, x, y, styled.Color, font)
}

// MeasureStyledText measures styled text dimensions
func (fm *FontManager) MeasureStyledText(styled StyledText, fontName string) (width, height int) {
	font := fm.GetFont(fontName)
	return font.MeasureString(styled.Text)
}

// TextMetrics provides detailed text measurement information
type TextMetrics struct {
	Width       int
	Height      int
	Baseline    int
	Ascent      int
	Descent     int
	LineSpacing int
}

// GetTextMetrics returns detailed metrics for text rendering
func (fm *FontManager) GetTextMetrics(text string, fontName string) TextMetrics {
	font := fm.GetFont(fontName)
	width, height := font.MeasureString(text)

	return TextMetrics{
		Width:       width,
		Height:      height,
		Baseline:    height - 2, // Approximate baseline
		Ascent:      height - 2,
		Descent:     2,
		LineSpacing: height + 1,
	}
}
