# Console Display API Contracts

## ConsoleRenderer Interface

```go
type ConsoleRenderer interface {
    // Initialize terminal detection and setup
    Initialize() error
    
    // Render LED matrix frame to terminal
    RenderFrame(pixels [][]color.Color) error
    
    // Update single pixel (for optimization)
    UpdatePixel(x, y int, color color.Color) error
    
    // Clear terminal display
    Clear() error
    
    // Get terminal capabilities
    GetCapabilities() TerminalCapabilities
    
    // Check if console output is available
    IsAvailable() bool
}
```

## TerminalCapabilities Structure

```go
type TerminalCapabilities struct {
    IsTerminal        bool `json:"is_terminal"`
    SupportsColor     bool `json:"supports_color"`  
    Supports24BitColor bool `json:"supports_24bit_color"`
    Width             int  `json:"width"`
    Height            int  `json:"height"`
    SupportsUnicode   bool `json:"supports_unicode"`
}
```

## ANSICell Structure  

```go
type ANSICell struct {
    Char    rune   `json:"char"`
    FgColor string `json:"fg_color"`
    BgColor string `json:"bg_color"`
    IsDirty bool   `json:"is_dirty"`
}
```

## FrameBuffer Interface

```go
type FrameBuffer interface {
    // Initialize buffer with dimensions
    Initialize(width, height int) error
    
    // Set pixel in current buffer
    SetPixel(x, y int, cell ANSICell) error
    
    // Get changed cells since last render
    GetDiff() []PositionedCell
    
    // Commit current buffer as previous (after successful render)
    Commit()
    
    // Check if update is needed (frame rate limiting)
    ShouldUpdate() bool
    
    // Resize buffers (when terminal size changes)  
    Resize(width, height int) error
}
```

## Command Line Flag Contract

```bash
# Primary usage
./scoreboard --console-display

# Error cases that should exit with error:
./scoreboard --console-display > output.txt    # Output redirection
./scoreboard --console-display | grep foo      # Pipe redirection

# Valid combinations with other flags:
./scoreboard --console-display --config custom.json
./scoreboard --console-display --demo-mode
./scoreboard --console-display --verbose
```

## Error Responses

```go
var (
    ErrOutputRedirected   = errors.New("console display requires interactive terminal")
    ErrTerminalTooSmall   = errors.New("terminal too small for display")
    ErrNoColorSupport     = errors.New("terminal does not support color")
    ErrNoUnicodeSupport   = errors.New("terminal does not support unicode blocks")
    ErrBufferSizeMismatch = errors.New("frame buffer size mismatch")
)
```

## Integration Points

### With EmulatedDisplay

```go
// Existing EmulatedDisplay.Show() method modification
func (d *EmulatedDisplay) Show() error {
    if d.config.ConsoleOutput {
        return d.consoleRenderer.RenderFrame(d.canvas.GetPixels())
    }
    // Existing PNG file output logic
    return d.saveToPNG()
}
```

### With DisplayConfig

```go
// Extension to existing DisplayConfig struct
type DisplayConfig struct {
    // ... existing fields ...
    ConsoleOutput bool `json:"console_output"`
}

// Modified factory function
func NewEmulatedDisplay(config DisplayConfig, logger Logger) (*EmulatedDisplay, error) {
    display := &EmulatedDisplay{config: config, logger: logger}
    
    if config.ConsoleOutput {
        renderer, err := NewConsoleRenderer(config, logger)
        if err != nil {
            return nil, fmt.Errorf("failed to create console renderer: %w", err)
        }
        display.consoleRenderer = renderer
    }
    
    return display, nil
}
```

### With Main Application

```go
// Command line flag integration
func main() {
    consoleDisplay := flag.Bool("console-display", false, "Enable terminal display output")
    flag.Parse()
    
    config := display.DefaultDisplayConfig()
    if *consoleDisplay {
        // Validate terminal availability
        if !term.IsTerminal(int(os.Stdout.Fd())) {
            log.Fatal("Error: console display requires interactive terminal")
        }
        
        config.Emulation = true
        config.ConsoleOutput = true
    }
    
    // ... existing initialization logic ...
}
```

## Performance Contracts

- **Frame Rate**: Updates limited to ≤30 FPS to prevent terminal lag
- **Startup**: Console mode initialization must complete within 1 second
- **Memory**: Color cache bounded to 1000 entries maximum
- **CPU**: Diff calculation should complete within 10ms for 64x32 matrix

## Compatibility Contracts

- **Terminals**: Must work with bash, zsh, PowerShell, Windows Terminal
- **Color Support**: Graceful degradation from 24-bit → 256-color → monochrome  
- **Size Adaptation**: Handle terminals smaller than LED matrix via clipping
- **Character Support**: Fall back to ASCII when Unicode blocks unavailable