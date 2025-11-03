# Console Display Mode with Team Logos - Quick Start Guide

## Overview

Console Display Mode enables real-time LED matrix emulation directly in your terminal using Unicode block characters and ANSI colors, with configurable team logo display. This provides immediate visual feedback during development without needing to open PNG files, including visual team identification through ASCII art logos, colored abbreviations, or simple team names.

## Prerequisites

- Go 1.21+ development environment
- Terminal with ANSI color support (most modern terminals)
- Unicode-capable terminal font
- Interactive terminal (not redirected output)

## Basic Usage

### Enable Console Display

```bash
# Run scoreboard with console display (default: ASCII art logos)
cd /root/CODE/MLB-pi-scoreboard
go run ./cmd/scoreboard --console-display
```

### Team Logo Options

```bash
# ASCII art logos with team colors (default)
go run ./cmd/scoreboard --console-display --logo-mode=ascii

# Team abbreviations with team colors
go run ./cmd/scoreboard --console-display --logo-mode=abbrev

# No logos, team names only
go run ./cmd/scoreboard --console-display --logo-mode=disabled

# Disable colors in logos (monochrome pattern fallback)
go run ./cmd/scoreboard --console-display --logo-no-color
```

### Verify Terminal Compatibility

The system will automatically detect terminal capabilities. If your terminal doesn't support required features:

- **No color support**: Falls back to different Unicode characters (█▓▒░)
- **Terminal too small**: Clips display to show top-left portion
- **Output redirected**: Exits with error message

### Test with Demo Mode

```bash
# Best way to see console display in action
go run ./cmd/scoreboard --console-display --demo-mode
```

## Expected Output

When working correctly, you'll see output like this in your terminal:

```
MLB Scoreboard - Console Display Mode with Team Logos
Terminal: 120x30, Color: 24-bit, Unicode: Yes
Display: 64x32 → 64x30 (clipped to fit), Logos: ASCII mode

████████████████████████████████████████████████████████████████
██████████████████████▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓██████████████████████████
██████████████████████▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓██████████████████████████
███████ ██  ██ ███ ██████████████ ██████  ██  ██ ███ ██████████
███████ ██  ██ ███ ██████████████ ██████  ██  ██ ███ ██████████
[LED matrix content with team logos displayed as colored ASCII art]
```

### Team Logo Examples

**ASCII Art Mode (default)**:
```
Yankees (NYY):        Red Sox (BOS):
██  ██ ████           ████   ███ ███
███ ██ ████           ████   ███ ███  
████ █ ████           ████   ███ ███
██  ██ ████           ████   ███ ███
```

**Abbreviation Mode**:
```
[NYY] vs [BOS]    (with team colors)
```

**Disabled Mode**:
```
Yankees vs Red Sox
```

## Development Workflow

### 1. Start with Console Display

```bash
# Start development session with immediate feedback
go run ./cmd/scoreboard --console-display --verbose
```

### 2. Make Changes to Display Code

Edit files in `internal/display/` and see changes immediately in terminal.

### 3. Test Different Modes

```bash
# Test various scoreboard modes with console output
go run ./cmd/scoreboard --console-display --game-mode
go run ./cmd/scoreboard --console-display --off-season-mode  
go run ./cmd/scoreboard --console-display --demo-mode
```

## Troubleshooting

### "Error: console display requires interactive terminal"

**Problem**: Output is being redirected to file or pipe.

**Solution**: Run directly in terminal without redirection:
```bash
# ❌ Don't do this
./scoreboard --console-display > output.txt

# ✅ Do this instead  
./scoreboard --console-display
```

### "Error: terminal too small for display"

**Problem**: Terminal window is smaller than minimum requirements.

**Solution**: Resize terminal or use windowed mode:
```bash
# Check current terminal size
tput cols  # Should be ≥64
tput lines # Should be ≥32

# The system will automatically clip if needed
```

### Display appears garbled or no colors

**Problem**: Terminal doesn't support required features.

**Solution**: Upgrade terminal or check environment:
```bash
# Check color support
echo $COLORTERM
echo $TERM

# Test Unicode support
echo "█▓▒░"
```

### Updates too slow or laggy

**Problem**: Terminal can't keep up with update rate.

**Solution**: System automatically limits to ~30 FPS, but you can:
- Use smaller terminal window
- Check terminal performance settings
- Verify no other processes consuming terminal

## Configuration Options

### Default Behavior

- PNG file output remains default
- Console display only active when flag is used
- All existing scoreboard modes supported

### Config File Integration

```json
{
  "display": {
    "emulation": true,
    "console_output": false,
    "logo_config": {
      "mode": "ascii",
      "max_width": 12,
      "max_height": 8,
      "use_color": true,
      "force_mode": false
    }
  }
}
```

**Note**: Command line flags override config file settings.

### Logo Configuration Options

- `mode`: `"ascii"`, `"abbrev"`, or `"disabled"`
- `max_width`: Maximum logo width (1-20 characters)
- `max_height`: Maximum logo height (1-10 characters)  
- `use_color`: Enable team colors in logos
- `force_mode`: Override automatic capability detection

## Performance Tips

### Optimal Terminal Settings

- Use hardware-accelerated terminal (Windows Terminal, iTerm2, etc.)
- Enable GPU acceleration if available
- Use monospace fonts with good Unicode support (Fira Code, JetBrains Mono)

### Development Tips

- Resize terminal to exactly match LED matrix dimensions for best experience
- Use split screen with editor + terminal for live development
- Consider using tmux/screen for session persistence

## Integration with Existing Code

### No Breaking Changes

Console display mode integrates seamlessly with existing functionality:

- ✅ All existing PNG output continues working
- ✅ All scoreboard modes supported
- ✅ All configuration options preserved  
- ✅ All tests continue passing

### Extending Console Display

To add console display to new display components:

```go
// In your display implementation
func (d *YourDisplay) Show() error {
    if d.config.ConsoleOutput {
        return d.consoleRenderer.RenderFrame(d.getPixels())
    }
    return d.standardOutput()
}
```

## Team Logo Features

### Supported MLB Teams

All 30 MLB teams supported with custom ASCII art patterns:
- **American League**: NYY, BOS, TB, TOR, BAL, CWS, MIN, CLE, DET, KC, HOU, LAA, OAK, SEA, TEX
- **National League**: ATL, NYM, PHI, MIA, WSN, CHC, MIL, STL, CIN, PIT, LAD, SD, SF, COL, ARI

### Logo Customization

```bash
# Adjust logo size constraints  
go run ./cmd/scoreboard --console-display --logo-max-width=8 --logo-max-height=6

# Force specific mode (override terminal detection)
go run ./cmd/scoreboard --console-display --logo-force-mode --logo-mode=ascii
```

### Terminal Compatibility

**Logo Mode Fallback Chain**:
1. **True Color Terminal**: Full ASCII art with exact team colors
2. **256 Color Terminal**: ASCII art with approximate team colors  
3. **16 Color Terminal**: Simplified ASCII art with basic colors
4. **Monochrome Terminal**: Character intensity patterns (█▓▒░)
5. **Limited Terminal**: Falls back to abbreviation mode
6. **Incompatible Terminal**: Falls back to team names only

## Next Steps

1. **Try different logo modes**: Test `ascii`, `abbrev`, and `disabled` modes
2. **Experiment with team colors**: See how your terminal handles different color modes
3. **Test pregame display**: Run `go run ./cmd/pregame-demo --console-display` to see logos in pregame context
4. **Develop with it**: Use console display during development for immediate visual feedback
5. **Test different terminals**: Verify logo compatibility across your development environments
6. **Contribute**: Report team logo rendering issues or suggest logo pattern improvements

## Support

For console display issues:
1. Check terminal compatibility first
2. Verify command line usage
3. Test with demo mode to isolate issues
4. Check logs for specific error messages

The console display system is designed to fail gracefully and provide clear error messages for troubleshooting.