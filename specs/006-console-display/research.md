# Research: Console Display Mode

**Feature**: Console Display Mode  
**Date**: November 2, 2025  
**Phase**: 0 - Research & Discovery

## Research Tasks

Based on Technical Context analysis, the following areas require research to resolve "NEEDS CLARIFICATION" items:

### Task 1: Terminal Capability Detection in Go

**Question**: What is the best approach for detecting terminal capabilities (color support, size, ANSI support) in Go?

**Decision**: Use `golang.org/x/term` package combined with environment variable checks  
**Rationale**: 
- `golang.org/x/term` provides cross-platform terminal feature detection
- `IsTerminal()` function detects if output is connected to terminal vs redirected
- Environment variables like `COLORTERM`, `TERM` provide color capability hints
- Standard library approach ensures compatibility and minimal dependencies

**Alternatives considered**:
- Third-party libraries like `fatih/color` - adds dependency overhead
- Manual environment variable parsing only - less reliable across platforms  
- System calls directly - platform-specific complexity

**Implementation approach**:
```go
import (
    "golang.org/x/term"
    "os"
)

func detectTerminalCaps() TerminalCapabilities {
    return TerminalCapabilities{
        IsTerminal: term.IsTerminal(int(os.Stdout.Fd())),
        SupportsColor: os.Getenv("COLORTERM") != "" || strings.Contains(os.Getenv("TERM"), "color"),
        Width: getTerminalWidth(),
        Height: getTerminalHeight(),
    }
}
```

### Task 2: ANSI Color Code Generation Best Practices

**Question**: What is the most efficient way to generate ANSI color codes for RGB LED matrix colors?

**Decision**: Use direct ANSI escape sequence generation with 24-bit color support  
**Rationale**:
- 24-bit color (`\033[38;2;R;G;B`) provides exact RGB color matching
- Fallback to 256-color palette for older terminals
- Direct string building is more efficient than template systems for simple sequences
- Cache color codes for frequently used colors

**Alternatives considered**:
- 8-color basic ANSI only - insufficient color range for LED matrix
- 256-color palette mapping - good fallback but limited precision
- External color libraries - unnecessary complexity for this use case

**Implementation approach**:
```go
func rgbToANSI(r, g, b uint8, supports24bit bool) string {
    if supports24bit {
        return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
    }
    // Fallback to 256-color approximation
    return fmt.Sprintf("\033[38;5;%dm", rgb256ColorCode(r, g, b))
}
```

### Task 3: Unicode Block Characters for LED Matrix Representation

**Question**: Which Unicode characters provide the best visual representation of LED matrix pixels?

**Decision**: Use full block (█) as primary with half-blocks (▀▄) for potential future sub-pixel rendering  
**Rationale**:
- Full block (U+2588 █) provides solid appearance closest to LED pixel
- Available in virtually all terminal fonts
- Consistent width across different terminal environments
- Half-blocks enable potential 2:1 vertical compression for larger matrices

**Alternatives considered**:
- Shaded blocks (▓▒░) - better for monochrome fallback, will use for color differentiation
- Custom ASCII art - not scalable and inconsistent appearance
- Braille patterns - too fine-grained and poor visibility

**Character mapping**:
- Primary: `█` (U+2588) - solid block for normal pixels
- Monochrome fallback: `█▓▒░` for different color intensities
- Future enhancement: `▀▄` for vertical compression

### Task 4: Terminal Display Update Optimization

**Question**: How should rapid display updates be handled to prevent terminal lag and flickering?

**Decision**: Implement frame skipping with cursor positioning and selective updates  
**Rationale**:
- Use ANSI cursor positioning to avoid clearing entire screen
- Skip intermediate frames when updates come faster than ~30 FPS
- Only redraw changed portions of display (diff-based updates)
- Use double-buffering approach to compare previous vs current state

**Alternatives considered**:
- Full screen clear/redraw - causes flickering and poor performance
- Fixed frame rate throttling - may miss important updates
- Line-by-line updates - complex state management

**Implementation approach**:
```go
type FrameBuffer struct {
    current  [][]ANSICell
    previous [][]ANSICell
    lastUpdate time.Time
}

func (fb *FrameBuffer) Update() {
    if time.Since(fb.lastUpdate) < 33*time.Millisecond { // ~30 FPS
        return // Skip frame
    }
    
    // Generate diff and update only changed cells
    changes := fb.computeDiff()
    fb.applyChanges(changes)
    fb.lastUpdate = time.Now()
}
```

### Task 5: Command Line Flag Integration Patterns

**Question**: What is the best practice for integrating the console display flag with existing command line interface?

**Decision**: Extend existing flag parsing in main.go with boolean flag that overrides display configuration  
**Rationale**:
- Follows Go standard library flag package patterns already in use
- Boolean flag is simple and unambiguous
- Integration with existing DisplayConfig struct maintains consistency
- Flag precedence over config file is standard CLI behavior

**Alternatives considered**:
- Environment variable approach - less discoverable for developers
- Configuration file only - requires file modification for testing
- Separate binary/command - unnecessary complexity

**Implementation approach**:
```go
var consoleDisplay = flag.Bool("console-display", false, "Enable console LED matrix display")

func main() {
    flag.Parse()
    
    config := display.DefaultDisplayConfig()
    if *consoleDisplay {
        config.Emulation = true
        config.ConsoleOutput = true
    }
}
```

### Task 6: Team Logo ASCII Art Pattern Design

**Question**: How should MLB team logos be represented as ASCII art patterns in terminal display?

**Decision**: Create simplified 8x8 to 12x8 pixel patterns using team-distinctive elements and colors  
**Rationale**:
- Size constraints of typical scoreboard layouts require compact logos
- Focus on most recognizable team elements (colors, letter shapes, iconic symbols)
- Use Unicode block characters (█▓▒░) with team colors for visual impact
- Patterns must be readable at console display resolution

**Alternatives considered**:
- Full logo recreation - too complex for small terminal spaces
- Single character/symbol per team - not visually distinctive enough
- Text abbreviations only - defeats visual purpose of logos

**Implementation approach**:
```go
type TeamLogoPattern struct {
    Name     string
    Pattern  [8][12]rune    // 8 rows, up to 12 columns
    Colors   [8][12]string  // ANSI color codes for each character
    Primary  color.RGBA     // Team primary color
    Secondary color.RGBA    // Team secondary color
}

// Example: New York Yankees (simplified "NY" in team colors)
var YankeesLogo = TeamLogoPattern{
    Name: "Yankees",
    Pattern: [8][12]rune{
        {' ', '█', '█', ' ', ' ', '█', '█', '█', '█', '█', ' ', ' '},
        {' ', '█', '█', '█', ' ', '█', '█', ' ', ' ', '█', '█', ' '},
        {' ', '█', '█', '█', '█', '█', '█', ' ', ' ', '█', '█', ' '},
        // ... additional rows
    },
    Primary: color.RGBA{R: 19, G: 39, B: 79, A: 255}, // Navy blue
    Secondary: color.RGBA{R: 196, G: 206, B: 211, A: 255}, // Gray
}
```

### Task 7: Team Color Mapping Strategy

**Question**: How should MLB team colors be accurately represented in different terminal color modes?

**Decision**: Create hierarchical color mapping with terminal capability detection  
**Rationale**:
- True color (24-bit) for modern terminals provides exact team colors
- 256-color palette fallback for intermediate terminals
- 16-color basic ANSI fallback for older terminals  
- Monochrome patterns using intensity characters (█▓▒░) for black/white terminals

**Alternatives considered**:
- Single color mode only - limits terminal compatibility
- Approximate colors without fallbacks - poor experience on limited terminals
- No team-specific colors - reduces logo distinctiveness

**Implementation approach**:
```go
type TeamColorScheme struct {
    TeamID      string
    TrueColor   [2]color.RGBA  // Primary, secondary
    Color256    [2]uint8       // 256-color palette indices
    Color16     [2]uint8       // Basic ANSI color codes
    Monochrome  [2]rune        // Characters for mono terminals
}

func (tcs TeamColorScheme) GetANSI(colorMode ColorSupport) string {
    switch colorMode {
    case TrueColor:
        return fmt.Sprintf("\033[38;2;%d;%d;%dm", tcs.TrueColor[0].R, tcs.TrueColor[0].G, tcs.TrueColor[0].B)
    case Color256:
        return fmt.Sprintf("\033[38;5;%dm", tcs.Color256[0])
    case Color16:
        return fmt.Sprintf("\033[3%dm", tcs.Color16[0])
    default:
        return "" // Monochrome uses character patterns
    }
}
```

### Task 8: Logo Display Mode Configuration

**Question**: How should users configure logo display preferences (ASCII art, abbreviations, disabled)?

**Decision**: Extend DisplayConfig with LogoConfig struct and command-line flag support  
**Rationale**:
- Integrates with existing configuration system
- Supports runtime switching via flags
- Maintains per-mode configuration (game, pregame, news)
- Provides sensible defaults with user override capability

**Alternatives considered**:
- Separate configuration file - adds complexity
- Environment variables only - less discoverable
- Hardcoded modes - no user flexibility

**Implementation approach**:
```go
type LogoDisplayMode int

const (
    LogoASCII LogoDisplayMode = iota  // Default: ASCII art patterns
    LogoAbbrev                        // Team abbreviations with colors  
    LogoDisabled                      // No logos, team names only
)

type LogoConfig struct {
    Mode       LogoDisplayMode
    MaxWidth   int  // Maximum logo width in characters
    MaxHeight  int  // Maximum logo height in characters
    UseColor   bool // Enable team colors in logos
}

// Command line flag
var logoMode = flag.String("logo-mode", "ascii", "Logo display mode: ascii, abbrev, disabled")
```

## Technology Integration Summary

**Key Dependencies Added**:
- `golang.org/x/term` - Terminal capability detection
- Standard library `flag` package - Command line parsing (already in use)
- Standard library `fmt` package - ANSI sequence generation
- `image/color` package - Team color management

**Performance Considerations**:
- Frame skipping at ~30 FPS to prevent terminal lag
- Diff-based updates to minimize terminal writes  
- Color code caching for frequently used colors
- Pre-rendered logo patterns to avoid runtime generation
- Cursor positioning instead of screen clearing

**Cross-Platform Compatibility**:
- Works with Windows Terminal, Linux terminals, macOS Terminal
- Graceful degradation for terminals without color support
- Unicode character fallbacks for limited font support
- Team logo fallback chain: ASCII art → abbreviations → names

**Integration Points**:
- Extends existing DisplayConfig struct with LogoConfig
- Modifies EmulatedDisplay.Show() method for logo rendering
- Integrates with command line parsing in main.go
- Compatible with all existing scoreboard modes (game, pregame, news)
- Adds team logo assets and color mapping system