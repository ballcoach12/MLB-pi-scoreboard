# Data Model: MLB LED Scoreboard System

**Date**: November 2, 2025  
**Phase**: 1 - Data Model Design  

## Core Entities

### Game Entity

Represents a scheduled, live, or completed MLB game.

```go
type Game struct {
    ID           string    `json:"id"`           // MLB game ID
    Date         time.Time `json:"date"`         // Game date
    Status       GameStatus `json:"status"`      // Current game status
    Inning       int       `json:"inning"`       // Current inning (1-9+)
    InningHalf   string    `json:"inning_half"`  // "top" or "bottom"
    HomeTeam     Team      `json:"home_team"`    // Home team information
    AwayTeam     Team      `json:"away_team"`    // Away team information
    Score        Score     `json:"score"`        // Current score
    AtBat        AtBat     `json:"at_bat"`       // Current at-bat information
    Weather      *Weather  `json:"weather,omitempty"` // Weather conditions
    Broadcast    []string  `json:"broadcast"`    // TV/radio broadcast info
    StartTime    time.Time `json:"start_time"`   // Scheduled start time
    LastUpdated  time.Time `json:"last_updated"` // Last data update time
}

type GameStatus string

const (
    StatusPreview    GameStatus = "Preview"     // Before game starts
    StatusLive       GameStatus = "Live"        // Game in progress
    StatusFinal      GameStatus = "Final"       // Game completed
    StatusPostponed  GameStatus = "Postponed"   // Game postponed
    StatusCancelled  GameStatus = "Cancelled"   // Game cancelled
    StatusSuspended  GameStatus = "Suspended"   // Game temporarily suspended
)
```

**Validation Rules**:
- ID must be non-empty and match MLB format
- Inning must be positive integer
- InningHalf must be "top", "bottom", or empty (pregame/final)
- StartTime must be valid future/past time
- LastUpdated tracks data freshness for cache management

**State Transitions**:
- Preview → Live (game starts)
- Live → Final (game ends normally)  
- Live → Suspended → Live (weather delay, etc.)
- Any → Postponed/Cancelled (external factors)

### Team Entity

Represents an MLB team with current season information.

```go
type Team struct {
    ID           int       `json:"id"`           // MLB team ID
    Name         string    `json:"name"`         // Full team name
    Abbreviation string    `json:"abbreviation"` // 2-3 letter abbreviation
    Division     string    `json:"division"`     // Division name
    League       string    `json:"league"`       // AL or NL
    Record       Record    `json:"record"`       // Win-loss record
    Colors       TeamColors `json:"colors"`      // Display colors
    Logo         string    `json:"logo"`         // Logo file path
    Location     string    `json:"location"`     // City, state
}

type Record struct {
    Wins         int     `json:"wins"`          // Season wins
    Losses       int     `json:"losses"`        // Season losses
    WinPct       float64 `json:"win_percentage"` // Calculated win %
    GamesBack    float64 `json:"games_back"`    // Games behind division leader
    Streak       string  `json:"streak"`        // Current streak (W3, L2, etc.)
}

type TeamColors struct {
    Primary      string `json:"primary"`       // Primary color hex
    Secondary    string `json:"secondary"`     // Secondary color hex
    Text         string `json:"text"`          // Text color hex
    Background   string `json:"background"`    // Background color hex
}
```

**Validation Rules**:
- ID must be valid MLB team ID (108-158 range typically)
- Abbreviation must be 2-3 uppercase letters
- Division must be valid MLB division name
- League must be "AL" or "NL"
- Colors must be valid hex color codes (#RRGGBB format)
- Win percentage calculated as wins/(wins+losses)

### Score Entity

Current game scoring information.

```go
type Score struct {
    Home         int      `json:"home"`          // Home team score
    Away         int      `json:"away"`          // Away team score
    Inning       []InningScore `json:"innings"`  // Score by inning
    Hits         Hits     `json:"hits"`          // Hit totals
    Errors       Errors   `json:"errors"`        // Error totals
}

type InningScore struct {
    Inning       int `json:"inning"`            // Inning number
    Home         int `json:"home"`              // Home team runs this inning
    Away         int `json:"away"`              // Away team runs this inning
}

type Hits struct {
    Home         int `json:"home"`              // Home team hits
    Away         int `json:"away"`              // Away team hits
}

type Errors struct {
    Home         int `json:"home"`              // Home team errors
    Away         int `json:"away"`              // Away team errors
}
```

**Validation Rules**:
- All scores must be non-negative integers
- Inning scores must sum to total scores
- Hit and error counts must be non-negative
- Inning array length should match current inning for live games

### AtBat Entity

Current at-bat situation and count information.

```go
type AtBat struct {
    Batter       Player   `json:"batter"`        // Current batter
    Pitcher      Player   `json:"pitcher"`       // Current pitcher
    Count        Count    `json:"count"`         // Balls and strikes
    Outs         int      `json:"outs"`          // Current outs (0-2)
    Bases        Bases    `json:"bases"`         // Base runner status
    LastPitch    *Pitch   `json:"last_pitch,omitempty"` // Most recent pitch
    LastPlay     *Play    `json:"last_play,omitempty"`  // Most recent play result
    PitchCount   int      `json:"pitch_count"`   // Total pitches this at-bat
}

type Player struct {
    ID           string `json:"id"`              // Player ID
    Name         string `json:"name"`            // Full name
    Number       string `json:"number"`          // Jersey number
    Position     string `json:"position"`        // Field position
    BattingAvg   float64 `json:"batting_avg"`    // Season batting average
    ERA          float64 `json:"era,omitempty"`  // Pitcher ERA (if pitcher)
}

type Count struct {
    Balls        int `json:"balls"`             // Current ball count (0-3)
    Strikes      int `json:"strikes"`           // Current strike count (0-2)
}

type Bases struct {
    First        bool `json:"first"`            // Runner on first base
    Second       bool `json:"second"`           // Runner on second base
    Third        bool `json:"third"`            // Runner on third base
}

type Pitch struct {
    Type         string  `json:"type"`           // Pitch type (FB, CB, SL, etc.)
    Speed        float64 `json:"speed"`          // Pitch speed in MPH
    Result       string  `json:"result"`         // Ball, strike, hit, etc.
    Description  string  `json:"description"`    // Detailed description
}

type Play struct {
    Description  string `json:"description"`     // Play description
    Result       string `json:"result"`          // Outcome (single, out, etc.)
    RBI          int    `json:"rbi"`             // Runs batted in
    RunsScored   int    `json:"runs_scored"`     // Runs scored on play
}
```

**Validation Rules**:
- Count: balls 0-3, strikes 0-2
- Outs: 0-2 (3 outs ends half-inning)
- Pitch speed must be positive (typically 70-105 MPH)
- Player numbers must be valid MLB uniform numbers
- Batting averages 0.000-1.000, ERA typically 0.00-20.00

### Display Configuration Entity

User preferences and display settings.

```go
type DisplayConfig struct {
    Teams        TeamPrefs    `json:"teams"`         // Team preferences
    Display      DisplayPrefs `json:"display"`       // Display settings
    Rotation     RotationPrefs `json:"rotation"`     // Rotation timing
    Weather      WeatherPrefs `json:"weather"`       // Weather settings
    News         NewsPrefs    `json:"news"`          // News feed settings
    Hardware     HardwareConfig `json:"hardware"`    // Hardware configuration
    UpdatedAt    time.Time    `json:"updated_at"`    // Last configuration update
}

type TeamPrefs struct {
    Preferred    []string `json:"preferred"`        // Preferred team names
    Divisions    []string `json:"divisions"`        // Preferred divisions
    Priority     int      `json:"priority"`         // Preferred team priority multiplier
}

type DisplayPrefs struct {
    Brightness   int      `json:"brightness"`       // Display brightness (1-100)
    ScrollSpeed  int      `json:"scroll_speed"`     // Text scroll speed (1-7)
    Colors       ColorScheme `json:"colors"`        // Color customization
    FullNames    bool     `json:"full_names"`       // Show full vs abbreviated names
    TimeFormat   string   `json:"time_format"`      // "12h" or "24h"
}

type RotationPrefs struct {
    Enabled      bool     `json:"enabled"`          // Enable game rotation
    LiveRate     float64  `json:"live_rate"`        // Seconds between live games
    PregameRate  float64  `json:"pregame_rate"`     // Seconds between pregame
    FinalRate    float64  `json:"final_rate"`       // Seconds between final games
    OnlyPreferred bool    `json:"only_preferred"`   // Rotate only preferred teams
    OnlyLive     bool     `json:"only_live"`        // Rotate only live games
}

type WeatherPrefs struct {
    APIKey       string `json:"api_key"`            // OpenWeatherMap API key
    Location     string `json:"location"`           // "City,State,Country"
    Units        string `json:"units"`              // "imperial" or "metric"
    ShowPregame  bool   `json:"show_pregame"`       // Show weather in pregame
}

type NewsPrefs struct {
    Enabled      bool     `json:"enabled"`          // Enable news ticker
    Sources      []string `json:"sources"`          // News source URLs
    TeamNews     bool     `json:"team_news"`        // Include team-specific news
    MLBNews      bool     `json:"mlb_news"`         // Include general MLB news
    Countdowns   bool     `json:"countdowns"`       // Include event countdowns
}

type HardwareConfig struct {
    MatrixWidth  int    `json:"matrix_width"`       // LED matrix width
    MatrixHeight int    `json:"matrix_height"`      // LED matrix height
    Chains       int    `json:"chains"`             // Number of chained panels
    GPIOMapping  string `json:"gpio_mapping"`       // GPIO pin mapping
    PWMBits      int    `json:"pwm_bits"`           // PWM bit depth
    Emulation    bool   `json:"emulation"`          // Software emulation mode
}
```

**Validation Rules**:
- Brightness: 1-100 range
- Scroll speed: 1-7 range (maps to speed values)
- Matrix dimensions: Must match supported sizes (32x32, 64x32, etc.)
- API keys: Non-empty strings when features enabled
- Rotation rates: Minimum 2 seconds, maximum 300 seconds
- Location: City,State,Country format for weather

### Weather Entity

Weather information for display and game conditions.

```go
type Weather struct {
    Location     string    `json:"location"`       // Location name
    Temperature  float64   `json:"temperature"`    // Temperature in configured units
    Condition    string    `json:"condition"`      // Weather condition text
    Icon         string    `json:"icon"`           // Weather icon identifier
    WindSpeed    float64   `json:"wind_speed"`     // Wind speed
    WindDir      int       `json:"wind_direction"` // Wind direction in degrees
    Humidity     int       `json:"humidity"`       // Humidity percentage
    LastUpdated  time.Time `json:"last_updated"`   // Last weather update
}
```

**Validation Rules**:
- Temperature: Reasonable range (-50°F to 150°F)
- Humidity: 0-100 percentage
- Wind direction: 0-360 degrees
- Wind speed: Non-negative, typically 0-200 MPH
- Condition and icon: Non-empty strings

### News Item Entity

News headlines and article information.

```go
type NewsItem struct {
    Title        string    `json:"title"`          // Headline text
    Summary      string    `json:"summary"`        // Brief summary
    Source       string    `json:"source"`         // News source name
    URL          string    `json:"url"`            // Article URL
    Team         string    `json:"team,omitempty"` // Associated team (if any)
    PublishedAt  time.Time `json:"published_at"`   // Publication timestamp
    Category     string    `json:"category"`       // News category
}
```

**Validation Rules**:
- Title: Non-empty, max 200 characters for display
- URL: Valid HTTP/HTTPS URL format
- PublishedAt: Valid timestamp for sorting
- Team: Must match valid team name if specified
- Category: Predefined categories (trade, injury, game, etc.)

### LED Matrix Entity

Hardware display configuration and state.

```go
type LEDMatrix struct {
    Width        int       `json:"width"`          // Matrix width in pixels
    Height       int       `json:"height"`         // Matrix height in pixels
    Chains       int       `json:"chains"`         // Number of chained panels
    GPIOMapping  string    `json:"gpio_mapping"`   // GPIO pin mapping type
    Brightness   int       `json:"brightness"`     // Current brightness (1-100)
    PWMBits      int       `json:"pwm_bits"`       // PWM bit depth
    RefreshRate  int       `json:"refresh_rate"`   // Display refresh rate
    Connected    bool      `json:"connected"`      // Hardware connection status
    LastTest     time.Time `json:"last_test"`      // Last hardware test time
    EmulationMode bool     `json:"emulation_mode"` // Software emulation active
}
```

**Validation Rules**:
- Width/Height: Must be supported dimensions
- Chains: 1-8 typical range
- Brightness: 1-100 range
- PWM bits: 1-11 typical range
- Refresh rate: Positive integer, typically 60-120 Hz
- GPIO mapping: Predefined valid types

## Data Relationships

### Entity Relationships

```text
Game
├── HomeTeam (Team)
├── AwayTeam (Team)  
├── Score (embedded)
├── AtBat (embedded)
│   ├── Batter (Player)
│   ├── Pitcher (Player)
│   ├── Count (embedded)
│   ├── Bases (embedded)
│   ├── LastPitch (Pitch, optional)
│   └── LastPlay (Play, optional)
└── Weather (optional)

DisplayConfig
├── TeamPrefs (embedded)
├── DisplayPrefs (embedded)
│   └── ColorScheme (embedded)
├── RotationPrefs (embedded)
├── WeatherPrefs (embedded)
├── NewsPrefs (embedded)
└── HardwareConfig (embedded)

NewsItem
└── Team (string reference)

LEDMatrix
└── DisplayConfig (configuration source)
```

### Data Dependencies

1. **Games depend on Teams**: Each game references home and away teams
2. **AtBat depends on Players**: Current batter and pitcher information
3. **Weather is optional**: Games may or may not have weather data
4. **Configuration drives behavior**: All display logic uses DisplayConfig
5. **News items may reference teams**: Team-specific filtering capability

### Cache Relationships

```text
Primary Data (High Update Frequency):
- Live Games: 5-10 second updates
- AtBat Info: Real-time during live games

Secondary Data (Medium Update Frequency):
- Standings: 15-minute updates
- Weather: 10-minute updates
- Team Records: Hourly updates

Tertiary Data (Low Update Frequency):
- News Items: 30-minute updates
- Configuration: Manual updates only
- Team/Player Info: Daily updates
```

## Data Validation Schema

### Configuration Validation

JSON Schema validation rules for configuration files:

```json
{
  "type": "object",
  "required": ["teams", "display", "rotation", "hardware"],
  "properties": {
    "teams": {
      "type": "object",
      "properties": {
        "preferred": {
          "type": "array",
          "items": {"type": "string", "minLength": 1},
          "maxItems": 10
        }
      }
    },
    "display": {
      "type": "object",
      "properties": {
        "brightness": {"type": "integer", "minimum": 1, "maximum": 100}
      }
    }
  }
}
```

### Data Integrity Rules

1. **Referential Integrity**: Team references must exist in team database
2. **Temporal Consistency**: Game times must be logical (start < current < end)
3. **Numerical Bounds**: Scores, counts, and measurements within realistic ranges
4. **Status Consistency**: Game status must match associated data (live games have at-bat info)
5. **Configuration Validity**: Hardware settings must match available options

## Error Handling Strategy

### Data Validation Errors

```go
type ValidationError struct {
    Field   string `json:"field"`
    Value   interface{} `json:"value"`
    Rule    string `json:"rule"`
    Message string `json:"message"`
}

type ValidationResult struct {
    Valid   bool              `json:"valid"`
    Errors  []ValidationError `json:"errors,omitempty"`
}
```

### Data Source Failures

```go
type DataSourceError struct {
    Source    string    `json:"source"`     // "mlb-api", "weather", "news"
    Operation string    `json:"operation"`  // "fetch", "parse", "validate"
    Error     error     `json:"error"`      // Underlying error
    Timestamp time.Time `json:"timestamp"`  // When error occurred
    Retryable bool      `json:"retryable"`  // Can operation be retried
}
```

### Cache Management

```go
type CacheEntry struct {
    Key       string    `json:"key"`        // Cache key
    Data      interface{} `json:"data"`     // Cached data
    ExpiresAt time.Time `json:"expires_at"` // Expiration time
    Source    string    `json:"source"`     // Data source
    Version   int       `json:"version"`    // Data version
}
```

## Conclusion

The data model provides comprehensive coverage of all MLB scoreboard requirements with proper validation, relationships, and error handling. Entity design supports both real-time updates and resilient caching, enabling the system to meet performance and reliability goals.