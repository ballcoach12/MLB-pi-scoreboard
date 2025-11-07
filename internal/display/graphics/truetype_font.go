package graphics

import (
	"image"
	"image/color"
	"io/ioutil"
	"os"
	"sync"

	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"

	"mlb-led-scoreboard/internal/display"
)

// TrueTypeFont implements the Font interface using freetype-go
type TrueTypeFont struct {
	name    string
	size    float64
	font    *truetype.Font
	context *freetype.Context
	face    font.Face
	mutex   sync.RWMutex
	dpi     float64
	hinting font.Hinting
}

// NewTrueTypeFont creates a new TrueType font from font data
func NewTrueTypeFont(name string, fontData []byte, size float64, dpi float64) (*TrueTypeFont, error) {
	// Parse the TrueType font
	ttFont, err := freetype.ParseFont(fontData)
	if err != nil {
		return nil, err
	}

	// Create the font
	ttf := &TrueTypeFont{
		name:    name,
		size:    size,
		font:    ttFont,
		dpi:     dpi,
		hinting: font.HintingNone,
	}

	// Initialize freetype context
	ttf.context = freetype.NewContext()
	ttf.context.SetFont(ttFont)
	ttf.context.SetFontSize(size)
	ttf.context.SetDPI(dpi)
	ttf.context.SetHinting(ttf.hinting)

	// Create font face for measurements
	opts := &truetype.Options{
		Size:    size,
		DPI:     dpi,
		Hinting: ttf.hinting,
	}
	ttf.face = truetype.NewFace(ttFont, opts)

	return ttf, nil
}

// NewTrueTypeFontFromFile creates a new TrueType font from a file
func NewTrueTypeFontFromFile(name string, filename string, size float64, dpi float64) (*TrueTypeFont, error) {
	fontData, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return NewTrueTypeFont(name, fontData, size, dpi)
}

// Name returns the font name
func (f *TrueTypeFont) Name() string {
	return f.name
}

// Size returns the font size
func (f *TrueTypeFont) Size() int {
	return int(f.size)
}

// Height returns the font height in pixels
func (f *TrueTypeFont) Height() int {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	metrics := f.face.Metrics()
	return int((metrics.Height + 32) >> 6) // Convert from fixed.Int26_6 to pixels
}

// MeasureString measures the width and height of text
func (f *TrueTypeFont) MeasureString(text string) (width, height int) {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	// Measure width using font.Face
	advance := font.MeasureString(f.face, text)
	width = int((advance + 32) >> 6) // Convert from fixed.Int26_6 to pixels

	// Height is constant for the font
	metrics := f.face.Metrics()
	height = int((metrics.Height + 32) >> 6)

	return
}

// DrawChar renders a single character and returns its width
func (f *TrueTypeFont) DrawChar(canvas display.Canvas, char rune, x, y int, c color.Color) int {
	// For single character, convert to string and use DrawText
	text := string(char)

	// Create a small image to render the character
	bounds := canvas.Bounds()
	img := image.NewRGBA(bounds)

	// Set up freetype context for this character
	f.mutex.Lock()
	f.context.SetClip(bounds)
	f.context.SetDst(img)
	f.context.SetSrc(image.NewUniform(c))

	// Calculate baseline position
	baseline := y + int(f.context.PointToFixed(f.size)>>6)*3/4

	// Draw the character
	pt := freetype.Pt(x, baseline)
	_, err := f.context.DrawString(text, pt)
	f.mutex.Unlock()

	if err != nil {
		return 0
	}

	// Copy the rendered character to canvas
	charBounds := image.Rect(x, y, x+int(f.size), y+f.Height())
	for py := charBounds.Min.Y; py < charBounds.Max.Y; py++ {
		for px := charBounds.Min.X; px < charBounds.Max.X; px++ {
			if px >= bounds.Min.X && px < bounds.Max.X && py >= bounds.Min.Y && py < bounds.Max.Y {
				imgColor := img.At(px, py)
				if _, _, _, a := imgColor.RGBA(); a > 0 {
					// Only set pixels that are actually rendered (have alpha > 0)
					canvas.Set(px, py, c)
				}
			}
		}
	}

	return f.GetCharWidth(char)
}

// GetCharWidth returns the width of a character
func (f *TrueTypeFont) GetCharWidth(char rune) int {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	advance, ok := f.face.GlyphAdvance(char)
	if !ok {
		// Return average character width if glyph not found
		return int(f.size * 0.6)
	}
	return int((advance + 32) >> 6)
}

// DrawText renders text to canvas with better positioning and anti-aliasing
func (f *TrueTypeFont) DrawText(canvas display.Canvas, text string, x, y int, c color.Color) error {
	if text == "" {
		return nil
	}

	// Get canvas bounds
	bounds := canvas.Bounds()

	// Create image for text rendering
	img := image.NewRGBA(bounds)

	// Set up freetype context
	f.mutex.Lock()
	f.context.SetClip(bounds)
	f.context.SetDst(img)
	f.context.SetSrc(image.NewUniform(c))

	// Calculate baseline position (freetype uses baseline coordinates)
	baseline := y + int(f.context.PointToFixed(f.size)>>6)*3/4

	// Draw the text
	pt := freetype.Pt(x, baseline)
	_, err := f.context.DrawString(text, pt)
	f.mutex.Unlock()

	if err != nil {
		return err
	}

	// Copy rendered text to canvas with alpha blending
	textWidth, textHeight := f.MeasureString(text)
	textBounds := image.Rect(x, y, x+textWidth, y+textHeight)

	for py := textBounds.Min.Y; py < textBounds.Max.Y; py++ {
		for px := textBounds.Min.X; px < textBounds.Max.X; px++ {
			if px >= bounds.Min.X && px < bounds.Max.X && py >= bounds.Min.Y && py < bounds.Max.Y {
				imgColor := img.At(px, py)
				if _, _, _, a := imgColor.RGBA(); a > 0 {
					// Alpha blend the text color
					alpha := float64(a) / 65535.0
					if alpha > 0.1 { // Only render pixels with sufficient opacity
						blended := blendColor(canvas.At(px, py), c, alpha)
						canvas.Set(px, py, blended)
					}
				}
			}
		}
	}

	return nil
}

// SetHinting sets the font hinting mode
func (f *TrueTypeFont) SetHinting(hinting font.Hinting) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	f.hinting = hinting
	f.context.SetHinting(hinting)

	// Recreate font face with new hinting
	opts := &truetype.Options{
		Size:    f.size,
		DPI:     f.dpi,
		Hinting: hinting,
	}
	f.face = truetype.NewFace(f.font, opts)
}

// SetSize changes the font size
func (f *TrueTypeFont) SetSize(size float64) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	f.size = size
	f.context.SetFontSize(size)

	// Recreate font face with new size
	opts := &truetype.Options{
		Size:    size,
		DPI:     f.dpi,
		Hinting: f.hinting,
	}
	f.face = truetype.NewFace(f.font, opts)
}

// GetAscent returns the font ascent
func (f *TrueTypeFont) GetAscent() int {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	metrics := f.face.Metrics()
	return int((metrics.Ascent + 32) >> 6)
}

// GetDescent returns the font descent
func (f *TrueTypeFont) GetDescent() int {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	metrics := f.face.Metrics()
	return int((metrics.Descent + 32) >> 6)
}

// blendColor blends two colors with the given alpha
func blendColor(bg, fg color.Color, alpha float64) color.RGBA {
	bgR, bgG, bgB, _ := bg.RGBA()
	fgR, fgG, fgB, _ := fg.RGBA()

	// Convert to 8-bit
	bgR8, bgG8, bgB8 := uint8(bgR>>8), uint8(bgG>>8), uint8(bgB>>8)
	fgR8, fgG8, fgB8 := uint8(fgR>>8), uint8(fgG>>8), uint8(fgB>>8)

	// Alpha blend
	invAlpha := 1.0 - alpha

	return color.RGBA{
		R: uint8(float64(bgR8)*invAlpha + float64(fgR8)*alpha),
		G: uint8(float64(bgG8)*invAlpha + float64(fgG8)*alpha),
		B: uint8(float64(bgB8)*invAlpha + float64(fgB8)*alpha),
		A: 255,
	}
}

// FontLoader manages loading and caching of TrueType fonts
type FontLoader struct {
	fonts     map[string]*TrueTypeFont
	fontPaths map[string]string
	mutex     sync.RWMutex
}

// NewFontLoader creates a new font loader
func NewFontLoader() *FontLoader {
	return &FontLoader{
		fonts:     make(map[string]*TrueTypeFont),
		fontPaths: make(map[string]string),
	}
}

// RegisterFont registers a font file path with a name
func (fl *FontLoader) RegisterFont(name, path string) {
	fl.mutex.Lock()
	defer fl.mutex.Unlock()
	fl.fontPaths[name] = path
}

// LoadFont loads a font by name with specified size and DPI
func (fl *FontLoader) LoadFont(name string, size, dpi float64) (*TrueTypeFont, error) {
	fl.mutex.Lock()
	defer fl.mutex.Unlock()

	// Create cache key
	cacheKey := name + "_" + floatToString(size) + "_" + floatToString(dpi)

	// Check cache
	if font, exists := fl.fonts[cacheKey]; exists {
		return font, nil
	}

	// Get font path
	path, exists := fl.fontPaths[name]
	if !exists {
		return nil, os.ErrNotExist
	}

	// Load font
	font, err := NewTrueTypeFontFromFile(name, path, size, dpi)
	if err != nil {
		return nil, err
	}

	// Cache font
	fl.fonts[cacheKey] = font

	return font, nil
}

// LoadSystemFonts discovers and registers system fonts
func (fl *FontLoader) LoadSystemFonts() {
	// Common font paths on different systems
	fontPaths := []string{
		"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",         // Linux
		"/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",    // Linux
		"/usr/share/fonts/truetype/liberation/LiberationSans.ttf", // Linux
		"/System/Library/Fonts/Helvetica.ttc",                     // macOS
		"/System/Library/Fonts/Arial.ttf",                         // macOS/Windows
		"C:\\Windows\\Fonts\\arial.ttf",                           // Windows
		"C:\\Windows\\Fonts\\calibri.ttf",                         // Windows
	}

	fontNames := []string{
		"dejavu-sans", "dejavu-sans-bold", "liberation-sans",
		"helvetica", "arial", "arial-windows", "calibri",
	}

	for i, path := range fontPaths {
		if fileExists(path) {
			fl.RegisterFont(fontNames[i], path)
		}
	}
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

// floatToString converts float64 to string for cache keys
func floatToString(f float64) string {
	return string(rune(int(f * 100))) // Simple conversion for caching
}

// GetAvailableFonts returns list of available font names
func (fl *FontLoader) GetAvailableFonts() []string {
	fl.mutex.RLock()
	defer fl.mutex.RUnlock()

	fonts := make([]string, 0, len(fl.fontPaths))
	for name := range fl.fontPaths {
		fonts = append(fonts, name)
	}
	return fonts
}
