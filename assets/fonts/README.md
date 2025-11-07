# Fonts

This directory contains font assets for the MLB LED Scoreboard display system.

## Font Support

The display system supports two types of fonts:

### 1. Bitmap Fonts (Built-in)
- Default 6x8 pixel bitmap fonts included in the code
- Lightweight and optimized for LED matrices
- Always available, no external files required
- Used as fallback when TrueType fonts are unavailable

### 2. TrueType Fonts (Enhanced)
- High-quality TrueType font rendering using freetype-go
- Anti-aliased text rendering
- Multiple font sizes and styles
- Requires font files in this directory

## TrueType Font Files

To use TrueType fonts, place `.ttf` font files in this directory. The system will automatically discover and load them.

### Recommended Fonts
- **DejaVu Sans**: Open source, excellent LED matrix rendering
- **Liberation Sans**: Free alternative to Arial, good readability
- **Roboto**: Modern, clean design for sports displays

### Font Licensing
When adding font files:
1. Ensure you have proper licensing for the font
2. Include license information in `FONT_LICENSES.md`
3. Use only open-source or properly licensed fonts

### System Font Discovery
The system will automatically discover fonts from:
- This directory (`/assets/fonts/`)
- System font directories (Linux, macOS, Windows)
- Common open-source font locations

## Usage Examples

```go
// Load a TrueType font
fontLoader := graphics.NewFontLoader()
font, err := fontLoader.LoadFont("dejavu-sans", 12, 72) // 12pt at 72 DPI

// Use with graphics renderer
renderer := graphics.NewRenderer(canvas)
renderer.DrawTextWithTrueType(text, x, y, color, font)
```

## Font Selection Guidelines

### For LED Matrices (32x32, 64x32, etc.)
- Use bitmap fonts or small TrueType fonts (8-12pt)
- Choose fonts with good pixel-level clarity
- Avoid overly thin or decorative fonts

### For Larger Displays (128x64+)
- TrueType fonts provide better quality
- 12-16pt sizes work well
- Anti-aliasing improves readability

### For Console/Emulation Mode
- TrueType fonts recommended for best appearance
- Larger sizes (14-18pt) for better visibility
- Full font feature support available

## Available Fonts

### Built-in Bitmap Fonts

- **Default** (8px): Standard 6x8 bitmap font for general text
- **Small** (6px): Smaller version for compact displays  
- **Large** (12px): Larger font for emphasis and titles
- **Tiny** (4px): Minimal 3x4 font for space-constrained areas

### Font Usage

Fonts are managed through the graphics package's FontManager:

```go
fontMgr := graphics.NewFontManager()
font := fontMgr.GetFont("default")
```

### Adding Custom Fonts

To add custom fonts:

1. Implement the `display.Font` interface
2. Register with the FontManager using `AddFont()`
3. Store font data files in this directory if needed

### Font Characteristics

All fonts are designed for LED matrix displays with:
- Monospace character spacing
- High contrast for LED visibility
- Pixel-perfect rendering at matrix resolution
- Support for basic ASCII character set

## Future Enhancements

- TrueType font support via freetype-go
- Variable width fonts
- Special baseball symbol fonts
- Team-specific typography