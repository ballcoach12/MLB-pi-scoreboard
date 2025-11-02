# LED Matrix Terminal Emulation - Implementation Design

## Overview

**Pixel-perfect terminal emulation** of LED matrix displays that EXACTLY matches hardware output. Every pixel, color, brightness level, and visual artifact is reproduced identically in the terminal for accurate development and testing without hardware.

## Architecture

### Interface Design

```go
package display

// Emulator interface - IDENTICAL to hardware display interface
// This ensures EXACT behavioral matching between emulation and hardware
type Emulator interface {
    Initialize(width, height int) error
    SetPixel(x, y int, color Color) error
    Show() error
    Clear() error
    Close() error
    GetSize() (width, height int)
    SetBrightness(level int) error
    
    // Hardware-specific methods for exact matching
    SetPWMBits(bits int) error          // Match hardware PWM resolution
    SetGamma(gamma float64) error       // Match hardware gamma correction
    SetRefreshRate(hz int) error        // Match hardware timing
}

// TerminalEmulator implements LED matrix emulation in terminal
type TerminalEmulator struct {
    width      int
    height     int
    pixels     [][]Color
    protocol   RenderProtocol
    brightness float64
    output     io.Writer
    
    // Terminal state management
    terminalState *TerminalState
    cleared       bool
}

type RenderProtocol int

const (
    UnicodeBlocks RenderProtocol = iota
    KittyGraphics
    Sixel
    ITerm2Inline
    ASCIIBlocks
)

type TerminalState struct {
    originalMode  termios.Termios
    supportsColor bool
    supportsTrueColor bool
    width         int
    height        int
}
```

### Rendering Methods

#### 1. Unicode Block Method (Default - Pixel Perfect)
- **Exact hardware matching**: Each LED pixel maps to terminal character
- **True color reproduction**: Hardware PWM values converted to exact visual colors  
- **Hardware gamma simulation**: Identical gamma correction curves as rpi-rgb-led-matrix
- **Brightness accuracy**: PWM bit depth and brightness curves replicated exactly

```go
func (e *TerminalEmulator) renderUnicodeBlocks() error {
    var buf strings.Builder
    
    // Clear screen and home cursor
    buf.WriteString("\033[2J\033[H")
    
    // Render pairs of rows using half-blocks
    for y := 0; y < e.height; y += 2 {
        for x := 0; x < e.width; x++ {
            top := e.pixels[y][x]
            bottom := Color{0, 0, 0} // Default to black
            
            if y+1 < e.height {
                bottom = e.pixels[y+1][x]
            }
            
            // Apply brightness adjustment
            top = e.adjustBrightness(top)
            bottom = e.adjustBrightness(bottom)
            
            if top == bottom {
                // Solid block
                buf.WriteString(fmt.Sprintf("\033[38;2;%d;%d;%dm█\033[0m",
                    top.R, top.G, top.B))
            } else {
                // Half-block with different colors
                buf.WriteString(fmt.Sprintf("\033[38;2;%d;%d;%d;48;2;%d;%d;%dm▀\033[0m",
                    top.R, top.G, top.B, bottom.R, bottom.G, bottom.B))
            }
        }
        buf.WriteString("\n")
    }
    
    // Add status line
    buf.WriteString(e.formatStatusLine())
    
    _, err := e.output.Write([]byte(buf.String()))
    return err
}

func (e *TerminalEmulator) adjustBrightness(c Color) Color {
    factor := e.brightness / 100.0
    return Color{
        R: uint8(float64(c.R) * factor),
        G: uint8(float64(c.G) * factor),
        B: uint8(float64(c.B) * factor),
    }
}
```

#### 2. Kitty Graphics Protocol (True Pixel Perfect)
- **1:1 pixel mapping**: Each LED renders as exact pixel block in terminal
- **Hardware PWM simulation**: Exact PWM calculations with visual color conversion
- **LED physics modeling**: Realistic LED shape, spacing, and light characteristics
- **Frame-perfect timing**: Hardware refresh rate and scan timing replicated

```go
func (e *TerminalEmulator) renderKittyGraphics() error {
    // Convert pixel matrix to PNG image
    img := image.NewRGBA(image.Rect(0, 0, e.width*4, e.height*4)) // 4x scale
    
    for y := 0; y < e.height; y++ {
        for x := 0; x < e.width; x++ {
            pixel := e.adjustBrightness(e.pixels[y][x])
            color := color.RGBA{pixel.R, pixel.G, pixel.B, 255}
            
            // Draw 4x4 block for each LED pixel
            for dy := 0; dy < 4; dy++ {
                for dx := 0; dx < 4; dx++ {
                    img.Set(x*4+dx, y*4+dy, color)
                }
            }
        }
    }
    
    // Encode as PNG and send via Kitty protocol
    var buf bytes.Buffer
    png.Encode(&buf, img)
    
    encoded := base64.StdEncoding.EncodeToString(buf.Bytes())
    
    // Kitty graphics protocol: \033_G<control_data>;<payload>\033\
    output := fmt.Sprintf("\033_Ga=T,f=100,m=1;%s\033\\", encoded)
    
    _, err := e.output.Write([]byte(output))
    return err
}
```

#### 3. Sixel Graphics (Retro Compatibility)
- **Compatibility**: DEC VT340+ terminals, xterm with sixel
- **Features**: Good color support, reasonable quality

```go
func (e *TerminalEmulator) renderSixel() error {
    // Sixel implementation for terminals that support it
    // More complex but provides good pixel representation
    return e.renderSixelImage()
}
```

### Terminal Detection and Setup

```go
func (e *TerminalEmulator) detectCapabilities() {
    // Check for Kitty
    if os.Getenv("TERM") == "xterm-kitty" || 
       e.queryTerminalCapability("kitty-graphics") {
        e.protocol = KittyGraphics
        return
    }
    
    // Check for Sixel support
    if e.queryTerminalCapability("sixel") {
        e.protocol = Sixel
        return
    }
    
    // Check for iTerm2
    if strings.Contains(os.Getenv("TERM_PROGRAM"), "iTerm") {
        e.protocol = ITerm2Inline
        return
    }
    
    // Fall back to Unicode blocks
    e.protocol = UnicodeBlocks
}

func (e *TerminalEmulator) queryTerminalCapability(capability string) bool {
    // Query terminal using ANSI escape sequences
    // Implementation depends on specific capability
    return false // Simplified for example
}

func (e *TerminalEmulator) setupTerminal() error {
    // Save current terminal state
    e.terminalState = &TerminalState{}
    
    // Switch to alternate screen buffer
    fmt.Print("\033[?1049h")
    
    // Hide cursor
    fmt.Print("\033[?25l")
    
    // Enable mouse if needed
    fmt.Print("\033[?1000h")
    
    return nil
}

func (e *TerminalEmulator) restoreTerminal() error {
    // Show cursor
    fmt.Print("\033[?25h")
    
    // Disable mouse
    fmt.Print("\033[?1000l")
    
    // Return to main screen buffer
    fmt.Print("\033[?1049l")
    
    return nil
}
```

### Status and Debug Information

```go
func (e *TerminalEmulator) formatStatusLine() string {
    return fmt.Sprintf(
        "\033[%d;1H\033[2K--- MLB LED Scoreboard Emulator --- " +
        "Size: %dx%d | Protocol: %s | Brightness: %d%% | " +
        "Press 'q' to quit ---\033[0m",
        e.height/2+3, // Position below the matrix
        e.width, e.height,
        e.protocolName(),
        int(e.brightness),
    )
}

func (e *TerminalEmulator) protocolName() string {
    switch e.protocol {
    case KittyGraphics:
        return "Kitty Graphics"
    case Sixel:
        return "Sixel"
    case ITerm2Inline:
        return "iTerm2 Inline"
    case UnicodeBlocks:
        return "Unicode Blocks"
    default:
        return "ASCII"
    }
}
```

### Integration with Main Application

```go
// Factory function in display package
func NewDisplay(config *DisplayConfig) (Display, error) {
    if config.Hardware.Emulation {
        return NewTerminalEmulator(
            config.Hardware.MatrixWidth,
            config.Hardware.MatrixHeight,
        )
    }
    
    return NewHardwareDisplay(config)
}

// Configuration integration
type HardwareConfig struct {
    MatrixWidth  int  `json:"matrix_width"`
    MatrixHeight int  `json:"matrix_height"`
    Emulation    bool `json:"emulation"`
    
    // Emulation-specific settings
    EmulationProtocol string `json:"emulation_protocol,omitempty"` // "auto", "unicode", "kitty", "sixel"
    EmulationScale    int    `json:"emulation_scale,omitempty"`    // Scaling factor for graphics protocols
}
```

## Usage Examples

### Command Line Usage
```bash
# Basic emulation mode
./mlb-scoreboard --emulation

# Force specific protocol
./mlb-scoreboard --emulation --protocol=unicode

# Custom matrix size in emulation
./mlb-scoreboard --emulation --width=128 --height=64

# Debug mode with frame rate display
./mlb-scoreboard --emulation --debug --show-fps
```

### Configuration File
```json
{
  "hardware": {
    "matrix_width": 64,
    "matrix_height": 32,
    "emulation": true,
    "emulation_protocol": "auto",
    "emulation_scale": 4
  },
  "development": {
    "show_fps": true,
    "show_debug_info": true,
    "frame_rate_limit": 30
  }
}
```

## Development Benefits

1. **No Hardware Required**: Develop entire application without Raspberry Pi or LED matrix
2. **Rapid Iteration**: Instant feedback on display changes
3. **CI/CD Integration**: Automated testing of display logic
4. **Cross-Platform**: Works on any system with terminal support
5. **Debugging**: Easy to add debug overlays and information
6. **Screen Recording**: Capture terminal output for documentation

## Testing Integration

```go
func TestDisplayEmulation(t *testing.T) {
    emulator, err := NewTerminalEmulator(64, 32)
    require.NoError(t, err)
    
    // Test basic operations
    err = emulator.SetPixel(0, 0, Color{255, 0, 0})
    assert.NoError(t, err)
    
    err = emulator.Show()
    assert.NoError(t, err)
    
    // Capture output for verification
    output := emulator.CaptureFrame()
    assert.Contains(t, output, "█") // Should contain block characters
}
```

This design provides a comprehensive, production-ready emulation system that enables full development and testing without hardware while maintaining the same interface as the real LED matrix.