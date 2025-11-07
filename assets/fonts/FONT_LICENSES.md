# Font Licenses

This file documents the licensing information for fonts used in the MLB LED Scoreboard system.

## Built-in Bitmap Fonts

**License**: Public Domain / MIT License (part of this project)
**Description**: Custom 6x8 pixel bitmap fonts created specifically for LED matrix displays
**Files**: Embedded in `/internal/display/font.go`
**Usage**: Free for any purpose

## Recommended Open Source Fonts

The following fonts are recommended for use with this system and are available under open source licenses:

### DejaVu Sans
**License**: Bitstream Vera License / Public Domain
**Website**: https://dejavu-fonts.github.io/
**Description**: Excellent open source font family with great LED matrix rendering
**Files**: DejaVuSans.ttf, DejaVuSans-Bold.ttf
**Installation**: 
- Linux: `sudo apt-get install fonts-dejavu`
- Manual: Download from https://dejavu-fonts.github.io/

### Liberation Sans
**License**: SIL Open Font License 1.1
**Website**: https://github.com/liberationfonts/liberation-fonts
**Description**: Metric-compatible with Arial, good for sports displays
**Files**: LiberationSans-Regular.ttf, LiberationSans-Bold.ttf
**Installation**:
- Linux: `sudo apt-get install fonts-liberation`
- Manual: Download from GitHub releases

### Roboto
**License**: Apache License 2.0
**Website**: https://fonts.google.com/specimen/Roboto
**Description**: Modern Google font, excellent readability
**Files**: Roboto-Regular.ttf, Roboto-Bold.ttf
**Installation**:
- Download from Google Fonts
- Available in most system font packages

### Noto Sans
**License**: SIL Open Font License 1.1
**Website**: https://fonts.google.com/noto
**Description**: Comprehensive font family by Google
**Files**: NotoSans-Regular.ttf, NotoSans-Bold.ttf
**Installation**:
- Download from Google Fonts
- Available through package managers

## Font Installation Instructions

### Linux (Debian/Ubuntu)
```bash
# Install recommended fonts
sudo apt-get install fonts-dejavu fonts-liberation fonts-roboto fonts-noto

# Verify installation
fc-list | grep -i dejavu
```

### macOS
```bash
# Install via Homebrew
brew install font-dejavu
brew install font-liberation-sans
brew install font-roboto

# Or download manually from font websites
```

### Windows
1. Download font files from official websites
2. Right-click font files and select "Install"
3. Or copy to `C:\Windows\Fonts\`

## Custom Font Addition

To add your own fonts:

1. **Verify License**: Ensure you have rights to use the font
2. **Add Font File**: Copy `.ttf` files to `/assets/fonts/` directory
3. **Update This File**: Document the font license and source
4. **Test**: Verify the font loads correctly in the system

## License Compliance

When distributing this software:
- Include this license file
- Respect all font licenses
- Do not include proprietary fonts without permission
- Consider using only open source fonts for distribution

## Font Quality Guidelines

For best LED matrix display results:
- Choose fonts with clear pixel boundaries
- Avoid overly thin or decorative fonts
- Test at target display resolution
- Consider bitmap fonts for smallest displays (32x32)
- Use TrueType fonts for larger displays (64x64+)