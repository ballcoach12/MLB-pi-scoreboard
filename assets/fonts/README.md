# MLB LED Scoreboard Fonts

This directory contains font assets for the LED matrix display.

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