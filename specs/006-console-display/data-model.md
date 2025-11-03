# Data Model: Console Display Mode

**Feature**: Console Display Mode  
**Date**: November 2, 2025  
**Phase**: 1 - Design & Contracts

## Core Entities

### TeamLogo

Represents ASCII art pattern and colors for a specific MLB team.

**Purpose**: Encapsulates team logo visual representation optimized for terminal display.

**Fields**:
- `TeamID` (string) - Official 3-character MLB team code (e.g., "NYY", "BOS")
- `Name` (string) - Full team name for display
- `Pattern` ([8][12]rune) - 8x12 Unicode character grid for logo display
- `ColorCodes` ([8][12]string) - ANSI color codes corresponding to each pattern character
- `PrimaryColor` (color.RGBA) - Team primary color for terminal rendering
- `SecondaryColor` (color.RGBA) - Team secondary color for accents
- `Abbreviation` (string) - 2-4 character short code for abbreviation mode

**Validation Rules**:
- TeamID must be valid MLB team code (30 total teams)
- Pattern dimensions fixed at 8 rows × 12 columns maximum
- All pattern positions must have corresponding color codes
- Colors must be valid RGBA values (0-255 per channel)
- Abbreviation must be 2-4 characters, unique across teams

**State Transitions**: Immutable after loading - embedded at compile time

### LogoConfig

User configuration for team logo display preferences.

**Purpose**: Controls how team logos are rendered in console display mode.

**Fields**:
- `Mode` (LogoDisplayMode) - How logos should be displayed (ASCII, ABBREV, DISABLED)
- `MaxWidth` (int) - Maximum logo width in characters (default: 12)
- `MaxHeight` (int) - Maximum logo height in characters (default: 8)  
- `UseColor` (bool) - Enable team colors in logo display (default: true)
- `ForceMode` (bool) - Override automatic capability detection (default: false)

**Validation Rules**:
- MaxWidth must be 1-20 characters
- MaxHeight must be 1-10 characters
- Mode must be valid LogoDisplayMode value
- UseColor ignored when terminal doesn't support colors

**State Transitions**: Mutable - can be changed via config file or CLI flags

### TeamColorScheme

Multi-mode color representation for terminal compatibility.

**Purpose**: Provides team color mappings across different terminal color capabilities.

**Fields**:
- `TeamID` (string) - Team identifier matching TeamLogo.TeamID
- `TrueColor` ([2]color.RGBA) - Primary and secondary colors in full RGB
- `Color256` ([2]uint8) - 256-color palette indices (0-255)
- `Color16` ([2]uint8) - Basic ANSI color codes (0-15)  
- `MonochromePattern` ([2]rune) - Character patterns for monochrome terminals

**Validation Rules**:
- TeamID must match existing TeamLogo entry
- Color256 values must be 0-255 (valid 256-color indices)
- Color16 values must be 0-15 (valid ANSI basic colors)
- MonochromePattern characters must be Unicode block variants

**Relationships**: One-to-one mapping with TeamLogo entities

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
- `IsLogo` (bool) - True if cell is part of team logo display
- `LogoTeamID` (string) - Team identifier for logo cells (optional)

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
├── Contains: LogoConfig (1:1)
├── Uses: ColorCache (1:many ANSICell generation)
└── Uses: TeamLogos (1:many for rendering)

TeamLogo
├── Contains: TeamColorScheme (1:1)
└── Referenced by: ANSICell.LogoTeamID (many:1)

FrameBuffer  
├── Contains: Current [][]ANSICell (1:many)
├── Contains: Previous [][]ANSICell (1:many)
└── Manages: Change detection and updates

ANSICell
├── Represents: Single terminal position with character and color
└── May reference: TeamLogo via LogoTeamID (optional many:1)

LogoConfig
└── Controls: Logo display behavior across all team logos
```

## Integration with Existing System

### DisplayConfig Extensions

**New Fields Added**:
```go
type DisplayConfig struct {
    // ... existing fields ...
    ConsoleOutput bool `json:"console_output"`
    LogoConfig    LogoConfig `json:"logo_config"`
}
```

### LogoDisplayMode Enum

**Purpose**: Defines available logo display modes

**Values**:
- `LogoASCII` (0) - Full ASCII art patterns with team colors (default)
- `LogoAbbrev` (1) - Team abbreviations with color coding  
- `LogoDisabled` (2) - No logos, show team names only

### ColorSupport Enum  

**Purpose**: Categorizes terminal color capabilities for logo rendering

**Values**:
- `Monochrome` (0) - No color support, use character intensity patterns
- `Color16` (1) - Basic 16 ANSI colors
- `Color256` (2) - Extended 256-color palette  
- `TrueColor` (3) - Full 24-bit RGB color support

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