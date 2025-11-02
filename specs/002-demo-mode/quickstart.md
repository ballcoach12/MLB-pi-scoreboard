# Demo Mode Quick Start Guide

**Feature**: Demo Mode for Historical Game Replay  
**Date**: November 2, 2025  
**Status**: Phase 1 Developer Documentation Complete

## Overview

This guide provides developers with everything needed to understand, implement, and extend demo mode functionality for the MLB LED Scoreboard project. Demo mode enables offline development and testing by replaying historical MLB games with realistic timing and progression.

## Table of Contents

1. [Quick Setup](#quick-setup)
2. [Architecture Overview](#architecture-overview)
3. [API Usage Examples](#api-usage-examples)
4. [Configuration Guide](#configuration-guide)
5. [Development Workflow](#development-workflow)
6. [Testing Strategies](#testing-strategies)
7. [Troubleshooting](#troubleshooting)
8. [Extension Points](#extension-points)

## Quick Setup

### Prerequisites

- Go 1.21+ installed and configured
- MLB LED Scoreboard project cloned and building successfully
- Network access for MLB Stats API (or cached data available)
- At least 50MB available disk space for cache

### 5-Minute Demo Mode Setup

```bash
# 1. Build the project with demo mode support
cd /path/to/mlb-led-scoreboard
go build -tags demo ./cmd/scoreboard

# 2. Initialize demo mode configuration
./scoreboard demo init --interactive

# 3. Cache some sample games (optional but recommended)
./scoreboard demo cache --date="2024-07-04" --teams="BOS,NYY"

# 4. Create your first demo session
./scoreboard demo create --game-id="746725" --name="Yankees vs Red Sox July 4th"

# 5. Start the demo
./scoreboard demo start --session="demo-session-001" --speed=2.0
```

### Verify Installation

```bash
# Check demo mode status
./scoreboard demo status

# List available games
./scoreboard demo games --date="2024-07-04"

# Test display integration
./scoreboard demo test --session="demo-session-001" --virtual-display
```

## Architecture Overview

### Core Components

```
Demo Mode Architecture
├── DemoService (Orchestration)
│   ├── Session Management
│   ├── Game Progression Logic  
│   └── Integration Coordination
├── HistoricalDataService (Data Layer)
│   ├── MLB Stats API Client
│   ├── Intelligent Caching
│   └── Data Validation
├── DemoDisplayService (Presentation)
│   ├── Display Integration
│   ├── Virtual Display Support
│   └── Visual Testing Tools
└── Supporting Services
    ├── ConfigurationService
    ├── CacheService
    └── EventService
```

### Data Flow

```
[MLB API] ──────────┐
                    │
[Cache] ────────────┼──► [HistoricalDataService] ──► [DemoService] ──► [DisplayService] ──► [LED Display]
                    │                                      │                                  │
[Config Files] ─────┘                                      │                                  │
                                                          │                                  │
[Event System] ◄──────────────────────────────────────────┼──────────────────────────────────┘
                                                          │
[Session State] ◄─────────────────────────────────────────┘
```

### Key Design Patterns

- **Adapter Pattern**: Seamless integration with existing display systems
- **Repository Pattern**: Abstracted data access with multiple backends (API, cache, fallback)  
- **Observer Pattern**: Event-driven architecture for real-time updates
- **Strategy Pattern**: Configurable timing and progression strategies
- **Factory Pattern**: Service creation and dependency injection

## API Usage Examples

### Basic Demo Session Lifecycle

```go
package main

import (
    "context"
    "time"
    
    "github.com/your-org/mlb-led-scoreboard/internal/demo"
)

func main() {
    // Initialize demo service
    config := demo.LoadConfiguration("demo-config.json")
    service := demo.NewDemoService(config)
    
    ctx := context.Background()
    
    // Create a demo session
    session, err := service.CreateSession(ctx, demo.CreateSessionRequest{
        GameID: "746725",
        Name:   "Independence Day Classic",
        Config: &demo.DemoSessionConfig{
            InningDuration: 30 * time.Second,
            SpeedMultiplier: 2.0,
            PauseOnRuns: true,
        },
    })
    if err != nil {
        log.Fatal("Failed to create session:", err)
    }
    
    // Start the session
    if err := service.StartSession(ctx, session.ID); err != nil {
        log.Fatal("Failed to start session:", err)
    }
    
    // Monitor session progress
    events, err := service.WatchSession(ctx, session.ID)
    if err != nil {
        log.Fatal("Failed to watch session:", err)
    }
    
    for event := range events {
        switch event.Type {
        case demo.EventInningAdvanced:
            log.Printf("Inning advanced: %+v", event.Data)
        case demo.EventScoreUpdated:
            log.Printf("Score updated: %+v", event.Data)
        case demo.EventSessionCompleted:
            log.Printf("Session completed: %+v", event.Data)
            return
        }
    }
}
```

### Game Selection and Search

```go
// Find available games for a specific team
games, err := service.ListAvailableGames(ctx, demo.GameSelectionCriteria{
    Teams: []string{"BOS"},
    DateRange: &demo.DateRange{
        StartDate: time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC),
        EndDate:   time.Date(2024, 7, 31, 0, 0, 0, 0, time.UTC),
    },
    Preferences: &demo.GamePreferences{
        PreferCloseGames: true,
        IncludeExtraInnings: true,
    },
    Limit: 10,
})

// Search for specific games
searchResult, err := service.SearchGames(ctx, demo.GameSearchQuery{
    Query: "Yankees Red Sox rivalry",
    Teams: []string{"NYY", "BOS"},
    DateRange: &demo.DateRange{
        StartDate: time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
        EndDate:   time.Date(2024, 8, 31, 0, 0, 0, 0, time.UTC),
    },
    Fuzzy: true,
    Limit: 5,
})
```

### Advanced Session Control

```go
// Manual inning advancement
inningResult, err := service.AdvanceInning(ctx, sessionID)
if err != nil {
    log.Printf("Failed to advance inning: %v", err)
} else {
    log.Printf("Advanced to inning %d (%s)", 
        inningResult.CurrentInning.Number,
        getInningHalf(inningResult.CurrentInning.IsTop))
}

// Jump to specific inning
err = service.JumpToInning(ctx, sessionID, 7, false) // Bottom 7th
if err != nil {
    log.Printf("Failed to jump to inning: %v", err)
}

// Dynamic speed adjustment
err = service.SetPlaybackSpeed(ctx, sessionID, 0.5) // Half speed
if err != nil {
    log.Printf("Failed to set playback speed: %v", err)
}
```

### Display Integration

```go
// Configure demo display mode
displayService := demo.NewDemoDisplayService(config.Display)

err = displayService.SetDemoMode(ctx, true, &demo.DisplayDemoConfig{
    ShowDemoIndicator: true,
    IndicatorPosition: "corner",
    IndicatorText:     "DEMO MODE",
    HighlightDemo:     true,
    CustomColors: &demo.DemoColorScheme{
        DemoIndicator: "#FFD700", // Gold
        Background:    "#001122", // Dark blue
    },
})

// Create virtual display for testing
virtualDisplay, err := displayService.CreateVirtualDisplay(ctx, demo.VirtualDisplayConfig{
    Name:        "Test Display",
    Type:        "terminal",
    Resolution:  demo.Resolution{Width: 64, Height: 32},
    ColorDepth:  24,
    RefreshRate: 30.0,
})
```

## Configuration Guide

### Basic Configuration Structure

```json
{
  "demo_mode": {
    "enabled": true,
    "default_session": {
      "inning_duration": "30s",
      "speed_multiplier": 1.0,
      "pause_on_runs": true,
      "auto_advance": true,
      "show_highlights": true
    },
    "api": {
      "mlb_stats_api": {
        "base_url": "https://statsapi.mlb.com/api/v1",
        "timeout": "10s",
        "rate_limit": 100,
        "retry_attempts": 3
      },
      "fallback_rss": {
        "enabled": true,
        "sources": [
          "http://mlb.mlb.com/partnerxml/gen/news/rss/mlb.xml"
        ]
      }
    },
    "cache": {
      "enabled": true,
      "storage_path": "./cache/demo",
      "max_size_mb": 500,
      "cleanup_interval": "24h",
      "compression": true
    },
    "display": {
      "demo_indicator": true,
      "indicator_position": "top-right",
      "virtual_displays": {
        "enabled": true,
        "default_resolution": {
          "width": 64,
          "height": 32
        }
      }
    },
    "events": {
      "buffer_size": 1000,
      "persistence": true,
      "cleanup_after": "72h"
    }
  }
}
```

### Environment-Specific Configuration

```bash
# Development environment
export DEMO_MODE_ENV=development
export DEMO_MODE_CONFIG_PATH=./config/demo-dev.json
export DEMO_MODE_CACHE_PATH=./cache/dev
export DEMO_MODE_LOG_LEVEL=debug

# Production environment  
export DEMO_MODE_ENV=production
export DEMO_MODE_CONFIG_PATH=/etc/mlb-scoreboard/demo.json
export DEMO_MODE_CACHE_PATH=/var/cache/mlb-scoreboard/demo
export DEMO_MODE_LOG_LEVEL=info

# Testing environment
export DEMO_MODE_ENV=test
export DEMO_MODE_CONFIG_PATH=./testdata/demo-test.json
export DEMO_MODE_CACHE_PATH=/tmp/demo-cache-test
export DEMO_MODE_VIRTUAL_DISPLAYS_ONLY=true
```

### Configuration Validation

```go
// Validate configuration before use
validator := demo.NewConfigurationValidator()
result, err := validator.ValidateConfiguration(config)
if err != nil {
    log.Fatal("Configuration validation failed:", err)
}

if !result.IsValid {
    for _, error := range result.Errors {
        log.Printf("Config error: %s - %s", error.Field, error.Message)
    }
    os.Exit(1)
}

for _, warning := range result.Warnings {
    log.Printf("Config warning: %s - %s", warning.Field, warning.Message)
}
```

## Development Workflow

### Setting Up Development Environment

```bash
# 1. Create development workspace
mkdir demo-mode-dev
cd demo-mode-dev

# 2. Set up Go module for testing
go mod init demo-test
go mod edit -require github.com/your-org/mlb-led-scoreboard@latest

# 3. Create development configuration
cat > demo-dev.json << EOF
{
  "demo_mode": {
    "enabled": true,
    "cache": {
      "storage_path": "./dev-cache",
      "max_size_mb": 100
    },
    "api": {
      "mlb_stats_api": {
        "timeout": "5s",
        "rate_limit": 10
      }
    }
  }
}
EOF

# 4. Initialize cache with development data
mlb-scoreboard demo cache --config=demo-dev.json --date=2024-07-04 --limit=5
```

### Iterative Development Process

1. **Plan Feature**: Update specifications and data models
2. **Implement Service**: Create or modify service interfaces
3. **Write Tests**: Unit tests, integration tests, and mock scenarios
4. **Test Integration**: Validate with existing scoreboard functionality  
5. **Performance Test**: Verify timing, memory usage, and responsiveness
6. **Documentation**: Update API docs and user guides

### Development Tools and Scripts

```bash
# Generate test data
./scripts/generate-demo-data.sh --games=10 --season=2024

# Run comprehensive tests
go test ./internal/demo/... -v -race -cover

# Performance benchmarking
go test ./internal/demo/... -bench=. -benchmem

# Integration testing with virtual displays
./scripts/test-demo-integration.sh --virtual-only

# Cache validation and cleanup
./scripts/validate-demo-cache.sh --repair --verbose
```

## Testing Strategies

### Unit Testing

```go
func TestDemoSessionLifecycle(t *testing.T) {
    // Set up test environment
    config := demo.LoadTestConfiguration()
    service := demo.NewDemoServiceWithMocks(config)
    ctx := context.Background()
    
    // Test session creation
    session, err := service.CreateSession(ctx, demo.CreateSessionRequest{
        GameID: "test-game-001",
        Name:   "Test Session",
    })
    require.NoError(t, err)
    assert.Equal(t, demo.StatusCreated, session.Status)
    
    // Test session start
    err = service.StartSession(ctx, session.ID)
    require.NoError(t, err)
    
    // Verify session state
    updated, err := service.GetSession(ctx, session.ID)
    require.NoError(t, err)
    assert.Equal(t, demo.StatusRunning, updated.Status)
    
    // Test session stop
    err = service.StopSession(ctx, session.ID)
    require.NoError(t, err)
}
```

### Integration Testing

```go
func TestDemoModeIntegration(t *testing.T) {
    // Set up real services with test configuration
    config := demo.LoadIntegrationTestConfig()
    container := demo.NewServiceContainer(config)
    
    // Create demo session with real game data
    session, err := container.DemoService().CreateSession(ctx, 
        demo.CreateSessionRequest{
            GameID: "746725", // Real game ID
        })
    require.NoError(t, err)
    
    // Test display integration
    displayService := container.DisplayService()
    err = displayService.SetDemoMode(ctx, true, nil)
    require.NoError(t, err)
    
    // Start session and verify display updates
    err = container.DemoService().StartSession(ctx, session.ID)
    require.NoError(t, err)
    
    // Validate display state
    state, err := displayService.GetDisplayState(ctx)
    require.NoError(t, err)
    assert.True(t, state.IsDemoMode)
    assert.Equal(t, session.ID, *state.ActiveSession)
}
```

### Performance Testing

```go
func BenchmarkSessionCreation(b *testing.B) {
    service := demo.NewDemoServiceWithCache()
    ctx := context.Background()
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := service.CreateSession(ctx, demo.CreateSessionRequest{
            GameID: fmt.Sprintf("game-%d", i),
        })
        if err != nil {
            b.Fatal(err)
        }
    }
}

func TestMemoryUsage(t *testing.T) {
    var before runtime.MemStats
    runtime.ReadMemStats(&before)
    
    // Run demo sessions
    service := demo.NewDemoService()
    for i := 0; i < 10; i++ {
        session, _ := service.CreateSession(ctx, testRequest)
        service.StartSession(ctx, session.ID)
        time.Sleep(100 * time.Millisecond)
        service.StopSession(ctx, session.ID)
    }
    
    var after runtime.MemStats
    runtime.ReadMemStats(&after)
    
    // Verify memory usage within acceptable bounds
    memoryIncrease := after.Alloc - before.Alloc
    assert.Less(t, memoryIncrease, uint64(50*1024*1024)) // Less than 50MB
}
```

## Troubleshooting

### Common Issues and Solutions

#### Issue: Demo session fails to start

```bash
# Check service health
mlb-scoreboard demo health

# Verify game data availability  
mlb-scoreboard demo games --game-id=746725 --verbose

# Test API connectivity
mlb-scoreboard demo test-api --endpoint=schedule

# Check cache status
mlb-scoreboard demo cache status
```

#### Issue: Display not updating during demo

```bash
# Verify demo mode is enabled
mlb-scoreboard demo status --display

# Test display integration
mlb-scoreboard demo test-display --session=SESSION_ID

# Check virtual display configuration
mlb-scoreboard demo displays list

# Reset display state
mlb-scoreboard demo display reset
```

#### Issue: Poor performance or timeouts

```bash
# Check system resources
mlb-scoreboard demo metrics --system

# Optimize cache settings
mlb-scoreboard demo cache optimize

# Adjust session configuration
mlb-scoreboard demo config set session.speed_multiplier=0.5

# Enable performance monitoring
mlb-scoreboard demo monitor --duration=60s
```

### Debug Mode

```bash
# Enable detailed logging
export DEMO_MODE_LOG_LEVEL=debug
export DEMO_MODE_TRACE_REQUESTS=true

# Run with debug information
mlb-scoreboard demo start --session=SESSION_ID --debug --verbose

# Capture debug information
mlb-scoreboard demo debug-info --session=SESSION_ID --output=debug-report.json
```

### Log Analysis

```bash
# Filter demo mode logs
grep "demo" /var/log/mlb-scoreboard.log | tail -100

# Monitor real-time demo events
tail -f /var/log/mlb-scoreboard.log | grep "demo\|session\|inning"

# Analyze performance logs
cat /var/log/mlb-scoreboard.log | grep "duration\|latency" | sort
```

## Extension Points

### Custom Timing Strategies

```go
// Implement custom timing strategy
type CustomTimingStrategy struct {
    baseDelay time.Duration
}

func (c *CustomTimingStrategy) CalculateInningDelay(
    inning int, 
    gameState *demo.GameState
) time.Duration {
    // Custom logic for inning timing
    multiplier := 1.0
    if inning >= 7 { // Slower in late innings
        multiplier = 1.5
    }
    if gameState.IsCloseGame() { // Even slower for close games
        multiplier *= 1.2
    }
    
    return time.Duration(float64(c.baseDelay) * multiplier)
}

// Register custom strategy
demo.RegisterTimingStrategy("custom", &CustomTimingStrategy{
    baseDelay: 30 * time.Second,
})
```

### Custom Data Sources

```go
// Implement custom data provider
type CustomMLBDataProvider struct {
    apiKey string
    client *http.Client
}

func (c *CustomMLBDataProvider) GetHistoricalGame(
    ctx context.Context, 
    gameID string
) (*demo.HistoricalGame, error) {
    // Custom data retrieval logic
    // Could integrate with different APIs or data formats
}

// Register custom provider
demo.RegisterDataProvider("custom-api", &CustomMLBDataProvider{
    apiKey: "your-api-key",
    client: http.DefaultClient,
})
```

### Custom Display Modes

```go
// Implement custom display integration
type CustomDisplayMode struct {
    config *CustomDisplayConfig
}

func (c *CustomDisplayMode) UpdateDisplay(
    ctx context.Context, 
    gameState *demo.DemoGameState
) error {
    // Custom display logic
    // Could integrate with different hardware or software displays
}

// Register custom display mode
demo.RegisterDisplayMode("custom-led-matrix", &CustomDisplayMode{
    config: loadCustomDisplayConfig(),
})
```

### Event Handlers

```go
// Register custom event handlers
demo.RegisterEventHandler(demo.EventInningAdvanced, func(event demo.Event) error {
    // Custom logic when innings advance
    log.Printf("Inning advanced in session %s", event.SessionID)
    
    // Could trigger external integrations, notifications, etc.
    return nil
})

demo.RegisterEventHandler(demo.EventScoreUpdated, func(event demo.Event) error {
    // Custom logic for score changes
    scoreChange := event.Data.(demo.ScoreChange)
    if scoreChange.RunsScored > 0 {
        log.Printf("Runs scored! %s team scored %d runs", 
            scoreChange.ScoringTeam, scoreChange.RunsScored)
    }
    return nil
})
```

## Next Steps

### Phase 2: Implementation

1. **Core Services**: Implement DemoService and HistoricalDataService
2. **Data Layer**: Build MLB API client and caching system  
3. **Display Integration**: Integrate with existing LED matrix code
4. **Configuration**: Build configuration management and validation
5. **Testing**: Comprehensive unit and integration test suite

### Phase 3: Enhancement

1. **Performance Optimization**: Fine-tune caching and resource usage
2. **Advanced Features**: Multi-session support, recording/playback
3. **Monitoring**: Comprehensive metrics and health monitoring  
4. **Documentation**: Complete user guides and API documentation
5. **Integration**: CI/CD pipeline integration and deployment automation

### Getting Involved

- **Code Contributions**: See `/specs/002-demo-mode/plan.md` for task breakdown
- **Testing**: Help with testing on different hardware configurations
- **Documentation**: Improve guides and add usage examples  
- **Feature Requests**: Suggest enhancements in GitHub issues

## Resources

- **Feature Specification**: `/specs/002-demo-mode/spec.md`
- **Implementation Plan**: `/specs/002-demo-mode/plan.md`  
- **Data Models**: `/specs/002-demo-mode/data-model.md`
- **API Contracts**: `/specs/002-demo-mode/contracts/api-contracts.md`
- **Service Interfaces**: `/specs/002-demo-mode/contracts/service-interfaces.md`
- **MLB Stats API**: [https://github.com/toddrob99/MLB-StatsAPI](https://github.com/toddrob99/MLB-StatsAPI)

For questions or support, please create an issue in the GitHub repository or reach out to the development team.