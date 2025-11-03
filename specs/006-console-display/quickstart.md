# Console Display Mode - Quick Start Guide

## Overview

Console Display Mode enables real-time LED matrix emulation directly in your terminal using Unicode block characters and ANSI colors. This provides immediate visual feedback during development without needing to open PNG files.

## Prerequisites

- Go 1.21+ development environment
- Terminal with ANSI color support (most modern terminals)
- Unicode-capable terminal font
- Interactive terminal (not redirected output)

## Basic Usage

### Enable Console Display

```bash
# Run scoreboard with console display
cd /root/CODE/MLB-pi-scoreboard
go run ./cmd/scoreboard --console-display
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
MLB Scoreboard - Console Display Mode
Terminal: 120x30, Color: 24-bit, Unicode: Yes
Display: 64x32 → 64x30 (clipped to fit)

████████████████████████████████████████████████████████████████
██████████████████████▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓██████████████████████████
██████████████████████▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓██████████████████████████
[LED matrix content displayed with colored blocks]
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
    "console_output": false
  }
}
```

**Note**: Command line `--console-display` flag overrides config file settings.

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

## Next Steps

1. **Try it out**: Run `go run ./cmd/scoreboard --console-display --demo-mode`
2. **Develop with it**: Use console display during development for immediate feedback
3. **Test different terminals**: Verify compatibility across your development environments
4. **Contribute**: Report any terminal compatibility issues or enhancement ideas

## Support

For console display issues:
1. Check terminal compatibility first
2. Verify command line usage
3. Test with demo mode to isolate issues
4. Check logs for specific error messages

The console display system is designed to fail gracefully and provide clear error messages for troubleshooting.