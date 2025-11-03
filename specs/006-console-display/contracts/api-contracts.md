# Console Display API Contracts

**Feature**: 006-console-display | **Date**: November 2, 2025
**Purpose**: API contracts and interfaces for console display with team logo support

## Core Interfaces

### LogoRenderer Interface

```go
// LogoRenderer handles team logo rendering in console display
type LogoRenderer interface {
    // RenderTeamLogo renders a specific team's logo at given position
    RenderTeamLogo(teamID string, x, y int, mode LogoDisplayMode) error
    
    // GetLogoSize returns dimensions of logo for given team and mode
    GetLogoSize(teamID string, mode LogoDisplayMode) (width, height int)
    
    // ValidateTeam checks if team ID is supported
    ValidateTeam(teamID string) bool
    
    // GetSupportedTeams returns list of all supported MLB team IDs
    GetSupportedTeams() []string
    
    // SetColorCapability configures color support for terminal
    SetColorCapability(capability ColorSupport)
}
```

### TeamLogoProvider Interface

```go
// TeamLogoProvider manages team logo assets and color schemes
type TeamLogoProvider interface {
    // GetTeamLogo retrieves logo data for specified team
    GetTeamLogo(teamID string) (TeamLogo, error)
    
    // GetTeamColors retrieves color scheme for specified team
    GetTeamColors(teamID string) (TeamColorScheme, error)
    
    // GetTeamAbbreviation returns short abbreviation for team
    GetTeamAbbreviation(teamID string) (string, error)
    
    // LoadLogos initializes all team logo assets
    LoadLogos() error
    
    // GetTeamList returns all available team identifiers
    GetTeamList() []string
}
```

### ConsoleRenderer Interface Extensions

```go
// ConsoleRenderer extended with logo support
type ConsoleRenderer interface {
    // Existing methods
    Initialize() error
    RenderFrame(pixels [][]color.Color) error
    Clear() error
    Close() error
    
    // New logo-specific methods
    RenderWithLogos(pixels [][]color.Color, logoPositions []LogoPosition) error
    SetLogoConfig(config LogoConfig) error
    GetLogoRenderer() LogoRenderer
}
```

## Data Contracts

### TeamLogo Struct

```go
type TeamLogo struct {
    TeamID        string         `json:"team_id" validate:"required,len=3"`
    Name          string         `json:"name" validate:"required,max=50"`
    Pattern       [8][12]rune    `json:"pattern" validate:"required"`
    ColorCodes    [8][12]string  `json:"color_codes" validate:"required"`
    PrimaryColor  color.RGBA     `json:"primary_color" validate:"required"`
    SecondaryColor color.RGBA    `json:"secondary_color" validate:"required"`
    Abbreviation  string         `json:"abbreviation" validate:"required,min=2,max=4"`
}

// Methods
func (tl TeamLogo) Validate() error
func (tl TeamLogo) GetANSIPattern(colorSupport ColorSupport) [][]string
func (tl TeamLogo) GetMonochromePattern() [][]rune
```

### LogoConfig Struct

```go
type LogoConfig struct {
    Mode      LogoDisplayMode `json:"mode" validate:"oneof=0 1 2"`
    MaxWidth  int            `json:"max_width" validate:"min=1,max=20"`
    MaxHeight int            `json:"max_height" validate:"min=1,max=10"`
    UseColor  bool           `json:"use_color"`
    ForceMode bool           `json:"force_mode"`
}

// Methods
func (lc LogoConfig) Validate() error
func (lc LogoConfig) IsCompatibleWith(caps TerminalCapabilities) bool
func (lc LogoConfig) GetEffectiveMode(caps TerminalCapabilities) LogoDisplayMode
```

### LogoPosition Struct

```go
type LogoPosition struct {
    TeamID string `json:"team_id" validate:"required,len=3"`
    X      int    `json:"x" validate:"min=0"`
    Y      int    `json:"y" validate:"min=0"`
    Mode   LogoDisplayMode `json:"mode" validate:"oneof=0 1 2"`
}

// Methods
func (lp LogoPosition) Validate(displayWidth, displayHeight int) error
func (lp LogoPosition) GetBounds(logoSize Dimensions) Rectangle
```

## Configuration Contracts

### Command Line Interface

```bash
# Logo display mode flags
--console-display              # Enable console display mode
--logo-mode=MODE              # Set logo display mode: ascii|abbrev|disabled
--logo-max-width=N            # Maximum logo width (1-20)
--logo-max-height=N           # Maximum logo height (1-10)
--logo-no-color              # Disable colors in logo display
--logo-force-mode            # Override terminal capability detection
```

### Configuration File Schema

```json
{
  "display": {
    "console_output": true,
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

## Error Contracts

### Error Types

```go
// Logo-specific errors
var (
    ErrTeamNotFound     = errors.New("team ID not found")
    ErrInvalidLogoMode  = errors.New("invalid logo display mode")
    ErrLogoTooLarge     = errors.New("logo exceeds terminal dimensions")
    ErrColorNotSupported = errors.New("color mode not supported by terminal")
    ErrPatternInvalid   = errors.New("logo pattern contains invalid characters")
)
```

### Error Response Format

```go
type LogoError struct {
    Type    string `json:"type"`
    Message string `json:"message"`
    TeamID  string `json:"team_id,omitempty"`
    Field   string `json:"field,omitempty"`
}

func (e LogoError) Error() string
```

## Performance Contracts

### Logo Rendering Performance

- Logo pattern compilation: < 10ms per team during initialization
- Logo rendering per frame: < 5ms for all visible logos
- Memory usage: < 50KB total for all team logo assets
- Cache hit rate: > 95% for color code generation

### Color Mapping Performance

- Team color lookup: O(1) constant time
- ANSI code generation: < 1ms per unique color
- Color cache size: Limited to 1000 entries max
- Fallback color mapping: < 100μs per color

## Integration Contracts

### With Existing Display System

```go
// EmulatedDisplay integration
type EmulatedDisplay interface {
    // Existing methods remain unchanged
    Show() error
    Clear() error
    // ...
    
    // Logo integration through existing pixel interface
    // Logos rendered as part of normal pixel data
    // No breaking changes to existing API
}
```

### With Configuration System

```go
// Configuration loading
func LoadDisplayConfig() DisplayConfig {
    // Loads existing config with logo extensions
    // Maintains backward compatibility
    // Logo config has sensible defaults
}
```

### With Terminal System

```go
// Terminal capability integration
func DetectTerminalCapabilities() TerminalCapabilities {
    // Existing capability detection
    // Enhanced with logo-specific features
    // Maintains existing terminal compatibility
}
```

## Backward Compatibility

### Existing API Preservation
- All existing display methods remain unchanged
- Logo functionality is additive, not replacement  
- Default behavior identical to pre-logo implementation
- Configuration file backward compatible (logo config optional)

### Migration Path
- Existing installations work without modification
- Logo features disabled by default
- Opt-in via configuration or command line flags
- Graceful degradation when logos not supported

## Testing Contracts

### Unit Testing Interface

```go
// TestableLogoRenderer for unit tests
type TestableLogoRenderer interface {
    LogoRenderer
    
    // Test-specific methods
    GetRenderedOutput() [][]ANSICell
    SetMockCapabilities(caps TerminalCapabilities)
    ResetCache()
}
```

### Integration Testing

- Terminal compatibility validation across platforms
- Logo rendering accuracy verification  
- Performance benchmark compliance
- Configuration loading and validation
- Command line flag processing