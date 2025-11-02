# API Contracts: MLB LED Scoreboard System

**Date**: November 2, 2025  
**Phase**: 1 - API Contract Design  

This document defines the external API contracts and internal service interfaces for the MLB LED Scoreboard system.

## External API Contracts

### 1. MLB Stats API Contract

Primary data source for live game information.

#### Base URL
```
https://statsapi.mlb.com/api/v1/
```

#### Authentication
- No authentication required (public API)
- Rate limiting applies (specific limits not documented)
- User-Agent header recommended: "MLB-LED-Scoreboard/1.0"

#### Endpoints

##### Get Daily Schedule
```http
GET /schedule?sportId=1&date={YYYY-MM-DD}
```

**Response Schema**:
```json
{
  "dates": [
    {
      "date": "2025-11-02",
      "games": [
        {
          "gamePk": 123456,
          "gameDate": "2025-11-02T19:05:00Z",
          "status": {
            "abstractGameState": "Live",
            "detailedState": "In Progress"
          },
          "teams": {
            "home": {
              "team": {
                "id": 147,
                "name": "New York Yankees"
              },
              "score": 5
            },
            "away": {
              "team": {
                "id": 111, 
                "name": "Boston Red Sox"
              },
              "score": 3
            }
          }
        }
      ]
    }
  ]
}
```

##### Get Live Game Data
```http
GET /game/{gameId}/liveData
```

**Response Schema**:
```json
{
  "liveData": {
    "plays": {
      "currentPlay": {
        "result": {
          "eventType": "single",
          "description": "Mike Trout singles to left field"
        },
        "count": {
          "balls": 2,
          "strikes": 1,
          "outs": 1
        },
        "pitchData": [
          {
            "startSpeed": 94.5,
            "pitchType": "FF",
            "description": "Fastball"
          }
        ]
      }
    },
    "linescore": {
      "currentInning": 7,
      "inningState": "Bottom",
      "innings": [
        {
          "num": 1,
          "home": {"runs": 0},
          "away": {"runs": 1}
        }
      ]
    }
  }
}
```

##### Get Team Information
```http
GET /teams/{teamId}
```

**Response Schema**:
```json
{
  "teams": [
    {
      "id": 147,
      "name": "New York Yankees",
      "abbreviation": "NYY",
      "teamName": "Yankees",
      "locationName": "New York",
      "division": {
        "id": 201,
        "name": "American League East"
      },
      "league": {
        "id": 103,
        "name": "American League"
      }
    }
  ]
}
```

##### Get Standings
```http
GET /standings?leagueId=103,104&season=2025&standingsTypes=regularSeason
```

**Response Schema**:
```json
{
  "records": [
    {
      "division": {
        "id": 201,
        "name": "American League East"
      },
      "teamRecords": [
        {
          "team": {
            "id": 147,
            "name": "New York Yankees"
          },
          "wins": 95,
          "losses": 67,
          "winningPercentage": ".586",
          "gamesBack": "0.0"
        }
      ]
    }
  ]
}
```

#### Error Responses
```json
{
  "messageNumber": 10,
  "message": "Game not found",
  "timestamp": "2025-11-02T20:30:00.000Z"
}
```

### 2. OpenWeatherMap API Contract

Weather data for game locations and user location.

#### Base URL
```
https://api.openweathermap.org/data/2.5/
```

#### Authentication
- API Key required: `?appid={API_KEY}`
- Rate limiting: 1000 calls/day (free tier), 60 calls/minute

#### Current Weather Endpoint
```http
GET /weather?q={city,state,country}&appid={API_KEY}&units=imperial
```

**Response Schema**:
```json
{
  "weather": [
    {
      "id": 800,
      "main": "Clear",
      "description": "clear sky",
      "icon": "01d"
    }
  ],
  "main": {
    "temp": 72.5,
    "feels_like": 75.2,
    "humidity": 65
  },
  "wind": {
    "speed": 8.5,
    "deg": 230
  },
  "name": "Boston",
  "cod": 200
}
```

#### Error Responses
```json
{
  "cod": "404",
  "message": "city not found"
}
```

### 3. RSS News Feed Contract

Fallback MLB data and news headlines from various sources.

#### MLB Official RSS
```
https://www.mlb.com/feeds/news/rss.xml
```

#### Team-Specific RSS (Example: Yankees)
```
https://www.mlb.com/yankees/feeds/news/rss.xml
```

**Response Schema** (RSS 2.0):
```xml
<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>MLB News</title>
    <description>Latest MLB news and updates</description>
    <item>
      <title>Yankees Win World Series Game 4</title>
      <description>The New York Yankees defeated the Los Angeles Dodgers 5-3...</description>
      <link>https://www.mlb.com/news/yankees-win-game-4</link>
      <pubDate>Sat, 02 Nov 2025 21:30:00 EST</pubDate>
      <guid>https://www.mlb.com/news/yankees-win-game-4</guid>
    </item>
  </channel>
</rss>
```

## Internal Service Interfaces

### 1. Data Service Interface

Core interface for data retrieval and management.

```go
// DataService manages all external data sources
type DataService interface {
    // Game data operations
    GetSchedule(ctx context.Context, date time.Time) ([]Game, error)
    GetLiveGame(ctx context.Context, gameID string) (*Game, error)
    GetStandings(ctx context.Context, divisions []string) ([]Division, error)
    
    // Team information
    GetTeam(ctx context.Context, teamID int) (*Team, error)
    GetAllTeams(ctx context.Context) ([]Team, error)
    
    // Weather operations  
    GetWeather(ctx context.Context, location string) (*Weather, error)
    
    // News operations
    GetNews(ctx context.Context, sources []string) ([]NewsItem, error)
    GetTeamNews(ctx context.Context, teamNames []string) ([]NewsItem, error)
}
```

### 2. Display Service Interface

Hardware LED matrix control and rendering.

```go
// DisplayService manages LED matrix hardware
type DisplayService interface {
    // Hardware control
    Initialize(ctx context.Context, config HardwareConfig) error
    SetBrightness(brightness int) error
    Clear() error
    Close() error
    
    // Content rendering
    RenderGame(game *Game, layout Layout) error
    RenderStandings(standings []Division, layout Layout) error
    RenderNews(items []NewsItem, layout Layout) error
    RenderWeather(weather *Weather, layout Layout) error
    
    // Display management
    GetCapabilities() DisplayCapabilities
    TestHardware() error
    SetEmulationMode(enabled bool) error
}

type DisplayCapabilities struct {
    Width       int    `json:"width"`
    Height      int    `json:"height"`
    ColorDepth  int    `json:"color_depth"`
    MaxRefresh  int    `json:"max_refresh"`
    Features    []string `json:"features"`
}
```

### 3. Configuration Service Interface

Configuration management and validation.

```go
// ConfigService manages application configuration
type ConfigService interface {
    // Configuration lifecycle
    Load(configPath string) (*DisplayConfig, error)
    Save(config *DisplayConfig, configPath string) error
    Validate(config *DisplayConfig) ValidationResult
    
    // Configuration monitoring
    Watch(ctx context.Context, configPath string) (<-chan DisplayConfig, error)
    Backup(configPath string) (string, error)
    Restore(backupPath string, configPath string) error
    
    // Migration support
    Migrate(config *DisplayConfig, targetVersion string) (*DisplayConfig, error)
    GetVersion(config *DisplayConfig) string
}
```

### 4. Cache Service Interface

Data caching and offline resilience.

```go
// CacheService provides data caching capabilities
type CacheService interface {
    // Basic cache operations
    Get(ctx context.Context, key string, dest interface{}) error
    Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
    Delete(ctx context.Context, key string) error
    
    // Cache management
    Expire(ctx context.Context, pattern string) error
    GetStats() CacheStats
    Clear() error
    
    // Offline support
    GetOfflineData(dataType string) (interface{}, error)
    SetOfflineData(dataType string, data interface{}) error
}

type CacheStats struct {
    HitRate     float64 `json:"hit_rate"`
    Size        int64   `json:"size_bytes"`
    EntryCount  int     `json:"entry_count"`
    LastCleaned time.Time `json:"last_cleaned"`
}
```

### 5. Scheduler Service Interface

Game rotation and update timing management.

```go
// SchedulerService manages display rotation and updates
type SchedulerService interface {
    // Rotation control
    Start(ctx context.Context, config RotationPrefs) error
    Stop() error
    Pause() error
    Resume() error
    
    // Game management
    SetGames(games []Game) error
    GetCurrentGame() *Game
    NextGame() *Game
    PreviousGame() *Game
    
    // Update coordination
    RegisterUpdateHandler(handler UpdateHandler) error
    SetUpdateInterval(dataType string, interval time.Duration) error
    TriggerUpdate(dataType string) error
}

type UpdateHandler interface {
    HandleUpdate(ctx context.Context, updateType string, data interface{}) error
}
```

## Message Contracts

### 1. Data Update Messages

Internal messages for coordinating data updates between services.

```go
type DataUpdate struct {
    Type      string      `json:"type"`       // "game", "weather", "news", "standings"
    Source    string      `json:"source"`     // "mlb-api", "rss", "cache"
    Data      interface{} `json:"data"`       // Actual data payload
    Timestamp time.Time   `json:"timestamp"`  // Update timestamp
    GameID    string      `json:"game_id,omitempty"` // Associated game ID
    Fresh     bool        `json:"fresh"`      // True if from live source
}
```

### 2. Display Render Messages

Messages for coordinating display rendering.

```go
type RenderRequest struct {
    Type     string      `json:"type"`        // "game", "standings", "news", "weather"
    Content  interface{} `json:"content"`     // Content to render
    Layout   string      `json:"layout"`      // Layout name/ID
    Duration int         `json:"duration"`    // Display duration in seconds
    Priority int         `json:"priority"`    // Render priority (1-10)
}

type RenderResponse struct {
    Success   bool        `json:"success"`     // Render success status
    Error     string      `json:"error,omitempty"` // Error message if failed
    Duration  time.Duration `json:"duration"`  // Actual render time
    Timestamp time.Time   `json:"timestamp"`   // Render completion time
}
```

### 3. Configuration Change Messages

Messages for configuration updates and validation.

```go
type ConfigChange struct {
    Path     string      `json:"path"`        // Configuration file path
    Old      DisplayConfig `json:"old"`       // Previous configuration
    New      DisplayConfig `json:"new"`       // New configuration
    Valid    bool         `json:"valid"`      // Validation result
    Errors   []ValidationError `json:"errors,omitempty"` // Validation errors
    RequiresRestart bool  `json:"requires_restart"` // Needs application restart
}
```

## Error Contract Standards

### Standard Error Response Format

All services use consistent error response format:

```go
type ServiceError struct {
    Code      string    `json:"code"`         // Error code (e.g., "DATA_FETCH_FAILED")
    Message   string    `json:"message"`      // Human-readable message
    Details   string    `json:"details,omitempty"` // Additional error details
    Timestamp time.Time `json:"timestamp"`    // Error occurrence time
    Source    string    `json:"source"`       // Service that generated error
    Retryable bool      `json:"retryable"`    // Whether operation can be retried
    Context   map[string]interface{} `json:"context,omitempty"` // Additional context
}
```

### Error Codes

Standardized error codes across services:

```go
const (
    // Data service errors
    ErrMLBAPIUnavailable    = "MLB_API_UNAVAILABLE"
    ErrWeatherAPIFailed     = "WEATHER_API_FAILED" 
    ErrNewsSourceFailed     = "NEWS_SOURCE_FAILED"
    ErrDataParseFailed      = "DATA_PARSE_FAILED"
    ErrRateLimitExceeded    = "RATE_LIMIT_EXCEEDED"
    
    // Display service errors
    ErrHardwareNotFound     = "HARDWARE_NOT_FOUND"
    ErrDisplayInitFailed    = "DISPLAY_INIT_FAILED"
    ErrRenderFailed         = "RENDER_FAILED"
    ErrBrightnessInvalid    = "BRIGHTNESS_INVALID"
    
    // Configuration service errors
    ErrConfigNotFound       = "CONFIG_NOT_FOUND"
    ErrConfigInvalid        = "CONFIG_INVALID"
    ErrConfigParseFailed    = "CONFIG_PARSE_FAILED"
    ErrConfigSaveFailed     = "CONFIG_SAVE_FAILED"
    
    // Cache service errors
    ErrCacheKeyNotFound     = "CACHE_KEY_NOT_FOUND"
    ErrCacheConnectionFailed = "CACHE_CONNECTION_FAILED"
    ErrCacheSerializeFailed  = "CACHE_SERIALIZE_FAILED"
    
    // Network errors
    ErrNetworkTimeout       = "NETWORK_TIMEOUT"
    ErrNetworkUnavailable   = "NETWORK_UNAVAILABLE"
    ErrDNSResolutionFailed  = "DNS_RESOLUTION_FAILED"
)
```

## Contract Versioning

### API Version Headers

External API calls include version information:

```http
User-Agent: MLB-LED-Scoreboard/1.0 Go/1.21
Accept: application/json
Content-Type: application/json
X-API-Version: v1
```

### Internal Service Versioning

Internal service interfaces use semantic versioning:

```go
type ServiceInfo struct {
    Name     string `json:"name"`
    Version  string `json:"version"`  // Semantic version (e.g., "1.2.3")
    APILevel int    `json:"api_level"` // API compatibility level
}
```

### Compatibility Requirements

- **Backward Compatibility**: Services must support previous API level
- **Deprecation Period**: 6 months notice before removing old API versions  
- **Version Negotiation**: Clients specify minimum required API level
- **Graceful Degradation**: Fallback behavior when newer features unavailable

## Testing Contracts

### Mock Service Interfaces

Test doubles for external dependencies:

```go
// MockMLBAPI implements DataService for testing
type MockMLBAPI struct {
    Games     []Game
    Teams     []Team
    Weather   *Weather
    Error     error
    CallCount int
}

// MockDisplay implements DisplayService for testing  
type MockDisplay struct {
    Rendered  []RenderRequest
    Error     error
    Capabilities DisplayCapabilities
}
```

### Contract Test Framework

Verify external API compatibility:

```go
type ContractTest struct {
    Name        string
    Endpoint    string
    Method      string
    Request     interface{}
    Response    interface{}
    Validator   func(response interface{}) error
}
```

## Conclusion

These API contracts provide clear boundaries between external data sources and internal services, enabling robust testing, error handling, and future extensibility. The standardized error handling and versioning approaches ensure maintainable integrations as the system evolves.