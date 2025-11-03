# Data Model: Console Display Mode

**Feature**: Console Display Mode  
**Date**: November 2, 2025  
**Phase**: 1 - Design & Contracts

## Core Entities

### TerminalCapabilities

Represents detected terminal features and limitations.

**Purpose**: Encapsulates terminal feature detection results to enable appropriate rendering strategy selection.

**Fields**:
- `IsTerminal` (bool) - Whether output is connected to interactive terminal vs redirected
- `SupportsColor` (bool) - Whether terminal supports ANSI color codes  
- `Supports24BitColor` (bool) - Whether terminal supports 24-bit RGB color codes
- `Width` (int) - Terminal width in characters
- `Height` (int) - Terminal height in characters  
- `SupportsUnicode` (bool) - Whether terminal font supports Unicode block characters

**Validation Rules**:
- Width and Height must be > 0 when IsTerminal is true
- SupportsColor implies basic ANSI support
- Supports24BitColor implies SupportsColor is true

**State Transitions**: Immutable after detection - capabilities don't change during runtime

### ANSICell

Represents a single terminal character cell with color information.

**Purpose**: Atomic unit of terminal display containing character and color data.

**Fields**:
- `Char` (rune) - Unicode character to display (█, ▓, ▒, ░, etc.)
- `FgColor` (string) - ANSI foreground color code
- `BgColor` (string) - ANSI background color code (typically empty for LED matrix)
- `IsDirty` (bool) - Whether cell has changed since last render

**Validation Rules**:
- Char must be valid Unicode character
- FgColor and BgColor must be valid ANSI escape sequences or empty
- Color codes should match terminal capabilities

**Relationships**: ANSICell arrays compose FrameBuffer for full display representation

### FrameBuffer

Manages terminal display state with double-buffering and change tracking.

**Purpose**: Optimizes terminal rendering through diff-based updates and frame skipping.

**Fields**:
- `Current` ([][]ANSICell) - Current display state
- `Previous` ([][]ANSICell) - Previous frame for diff calculation
- `Width` (int) - Buffer width matching terminal dimensions
- `Height` (int) - Buffer height matching terminal dimensions
- `LastUpdate` (time.Time) - Timestamp of last successful render
- `UpdateThreshold` (time.Duration) - Minimum time between updates (frame rate limiting)

**Validation Rules**:
- Current and Previous must have identical dimensions
- Width and Height must match terminal capabilities
- UpdateThreshold must be > 0 (prevents infinite update loops)

**State Transitions**:
1. **Initialize** → Empty buffers allocated
2. **Update** → Current buffer modified with new LED matrix data  
3. **Render** → Diff computed, changes applied to terminal, Previous = Current
4. **Resize** → Buffers reallocated on terminal size change

### ConsoleRenderer

Converts LED matrix pixel data to terminal-compatible output.

**Purpose**: Handles the transformation from RGB LED matrix to ANSI terminal representation.

**Fields**:
- `Capabilities` (TerminalCapabilities) - Terminal feature set
- `ColorCache` (map[RGB]string) - Cached ANSI color codes for performance
- `CharMap` (map[ColorIntensity]rune) - Character mapping for monochrome fallback
- `Buffer` (FrameBuffer) - Display state management

**Methods** (behavior contracts):
- `RenderFrame(pixels [][]RGB)` - Convert LED matrix to terminal display
- `DetectCapabilities()` - Analyze terminal features
- `ClearDisplay()` - Reset terminal to clean state
- `UpdatePixel(x, y int, color RGB)` - Single pixel update

**Validation Rules**:
- Capabilities must be initialized before rendering
- ColorCache size should be bounded to prevent memory leaks
- Buffer dimensions must match or be smaller than terminal size

## Entity Relationships

```text
ConsoleRenderer
├── Contains: TerminalCapabilities (1:1)
├── Contains: FrameBuffer (1:1)
└── Uses: ColorCache (1:many ANSICell generation)

FrameBuffer  
├── Contains: Current [][]ANSICell (1:many)
├── Contains: Previous [][]ANSICell (1:many)
└── Manages: Change detection and updates

ANSICell
└── Represents: Single terminal position with character and color
```

## Integration with Existing System

### DisplayConfig Extensions

**New Fields Added**:
```go
type DisplayConfig struct {
    // ... existing fields ...
    ConsoleOutput bool `json:"console_output"`
}
```

### EmulatedDisplay Extensions  

**Modified Behavior**:
- `Show()` method checks ConsoleOutput flag
- When true, delegates to ConsoleRenderer instead of PNG file generation
- Maintains existing PNG behavior as default

**New Dependencies**:
- ConsoleRenderer instance
- Terminal capability detection on initialization

## Data Flow

1. **Command Line** → DisplayConfig.ConsoleOutput = true
2. **EmulatedDisplay.Show()** → Checks ConsoleOutput flag  
3. **ConsoleRenderer.RenderFrame()** → Converts LED pixels to ANSICell array
4. **FrameBuffer.Update()** → Applies diff-based terminal updates
5. **Terminal Output** → ANSI escape sequences with Unicode characters

## Validation & Error Handling

**Terminal Detection Failures**:
- Fallback to monochrome mode when color detection fails
- Clip display when terminal size detection fails
- Exit with error when output redirection detected

**Performance Safeguards**:
- Frame rate limiting prevents terminal overflow
- Color cache prevents excessive ANSI code generation
- Change tracking minimizes terminal write operations

**Compatibility Handling**:
- Unicode fallback for terminals without block character support
- Color fallback hierarchy: 24-bit → 256-color → 8-color → monochrome
- Size adaptation when terminal smaller than LED matrix