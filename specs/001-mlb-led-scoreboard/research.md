# Research Findings: MLB LED Scoreboard System

**Date**: November 2, 2025  
**Phase**: 0 - Research & Architecture Decisions  

## Technical Stack Decisions

### 1. Go MLB REST API Client Implementation

**Decision**: Implement custom Go client for MLB Stats API with structured fallback to RSS feeds

**Rationale**: 
- MLB Stats API provides comprehensive real-time data (scores, innings, at-bat details, player stats)
- Custom client allows precise error handling and data structure control
- RSS fallback ensures resilience during API outages or rate limiting
- Go's strong HTTP client and JSON unmarshaling capabilities

**Alternatives Considered**:
- Third-party Go MLB libraries: Limited availability and maintenance
- Direct HTTP calls without structured client: Lacks error handling and retry logic
- Python library port: Architectural mismatch with Go patterns

**Implementation Pattern**:
```go
// Primary API with automatic fallback
type MLBClient interface {
    GetLiveGames(date time.Time) ([]Game, error)
    GetGameDetails(gameID string) (*GameDetail, error)
}

type APIClient struct {
    primary MLBStatsAPI
    fallback RSSFeedClient
}
```

### 2. LED Matrix Hardware Interface

**Decision**: Use go-rpi-rgb-led-matrix bindings to proven hzeller/rpi-rgb-led-matrix C library

**Rationale**:
- Mature, high-performance C library with extensive hardware support
- Go bindings provide memory safety while maintaining performance
- Supports all required matrix sizes (32x32 through 128x64)
- GPIO timing critical for LED control - C library handles hardware specifics

**Alternatives Considered**:
- Pure Go GPIO implementation: Complex timing requirements, reinventing proven code
- Generic GPIO libraries: Lack matrix-specific optimizations
- Python bindings port: Performance penalties, architectural mismatch

**Integration Strategy**:
- CGO bindings for C library interface
- Hardware abstraction layer for testing (software emulation)
- Configuration-driven matrix detection and validation

### 3. Concurrent Data Update Architecture

**Decision**: Goroutines with channels and context for coordinating data sources

**Rationale**:
- Go's native concurrency model ideal for multiple data streams
- Context package provides cancellation and timeout control
- Channels enable safe data passing between goroutines
- Matches <10 second update requirement with independent update rates

**Pattern Implementation**:
```go
// Concurrent update coordination
ctx, cancel := context.WithCancel(context.Background())
dataChan := make(chan DataUpdate)

// Independent data sources
go mlbUpdater.Run(ctx, dataChan)
go weatherUpdater.Run(ctx, dataChan)
go newsUpdater.Run(ctx, dataChan)

// Main display loop
for update := range dataChan {
    display.Render(update)
}
```

### 4. Configuration Management Strategy

**Decision**: JSON configuration with schema validation and restart-based updates

**Rationale**:
- JSON provides human-readable format with Go native support
- Schema validation prevents runtime errors from invalid configuration
- Application restart ensures consistent state across all components
- Matches existing MLB scoreboard configuration patterns

**Validation Approach**:
- JSON Schema for configuration structure validation
- Runtime validation for hardware-specific settings
- Automatic backup creation before configuration updates
- Migration support for configuration file updates

### 5. Error Handling and Resilience Patterns

**Decision**: Exponential backoff with cached data fallback and visual error indication

**Rationale**:
- Exponential backoff respects API rate limits and reduces load during outages
- Local caching enables continued operation during network issues
- Visual error indication maintains user awareness of system state
- 30-second recovery target achievable with proper retry timing

**Resilience Strategy**:
- Tiered fallback: Primary API → RSS → Cached data → Error display rotation
- Exponential backoff: 1s → 2s → 4s → 8s → 16s → 30s maximum
- Cache TTL based on data type: Games (5min), Weather (15min), News (1hr)

## Integration Research

### MLB Stats API Endpoints

**Primary Endpoints**:
- `/api/v1/schedule`: Daily game schedule and status
- `/api/v1/game/{gameId}/liveData`: Real-time game information
- `/api/v1/standings`: Division and wild card standings
- `/api/v1/teams`: Team information and metadata

**Data Fields Required**:
- Game: ID, status, inning, score, balls/strikes/outs, base runners
- Teams: Name, abbreviation, record, colors
- Players: Pitcher stats, current batter information
- Weather: Game location conditions (when available)

### Hardware Requirements Validation

**LED Matrix Support Matrix**:
| Size | Resolution | Chains | Performance |
|------|------------|--------|-------------|
| 32x32 | 1024px | 1 | 60+ FPS |
| 64x32 | 2048px | 1-2 | 45+ FPS |
| 64x64 | 4096px | 2 | 30+ FPS |
| 128x32 | 4096px | 2-4 | 30+ FPS |
| 128x64 | 8192px | 4 | 20+ FPS |

**GPIO Requirements**:
- Root privileges for hardware access
- GPIO pins 2-27 available for matrix control
- Hardware PWM for brightness control
- Parallel chain support for larger displays

### Font and Graphics Rendering

**BDF Font Support**: 
- Freetype-go handles BDF (Bitmap Distribution Format) fonts
- Multiple font sizes required for different matrix resolutions
- Font fallback chain for missing characters

**Image Processing**:
- Team logos and weather icons in small pixel formats
- Imaging library for resize, color conversion, format support
- Startup logo display capability

## Performance and Optimization Research

### Memory Usage Optimization

**Target**: <100MB total memory usage for Raspberry Pi compatibility

**Strategies**:
- Efficient Go struct packing for game data
- Limited concurrent goroutines (5-10 total)
- Bounded channel sizes to prevent memory leaks
- Regular garbage collection tuning for embedded environment

### Network Optimization

**Bandwidth Efficiency**:
- Gzip compression for HTTP requests (Accept-Encoding header)
- Conditional requests using If-Modified-Since headers
- Connection pooling for HTTP clients
- Request rate limiting to respect API guidelines

### Update Rate Optimization

**Dynamic Update Intervals**:
- Live games: 5-10 second intervals
- Pregame: 30 second intervals  
- Final games: 60 second intervals
- Off-day content: 5 minute intervals

## Security and Privacy Considerations

### API Key Management

**Weather API**: OpenWeatherMap API key stored in configuration
**MLB API**: Public API, no authentication required
**RSS Feeds**: Public feeds, no authentication required

**Security Measures**:
- Configuration file permissions (600 - owner read/write only)
- No network services listening (display-only application)
- Input validation for all external data sources
- Safe HTML parsing for RSS feed content

### Privacy Compliance

**Data Collection**: No personal data collected or transmitted
**Analytics**: No usage analytics or telemetry
**Storage**: Only configuration and temporary cache files locally

## Deployment and Installation Research

### Installation Requirements

**System Dependencies**:
- Go 1.21+ compiler for building
- rpi-rgb-led-matrix C library and headers
- Git for source code management
- Make for build automation

**Runtime Requirements**:
- Linux ARM (Raspberry Pi OS recommended)
- Root privileges for GPIO access
- 512MB+ RAM, 1GB+ storage
- Network connectivity for data sources

### Build and Deployment Strategy

**Cross-Compilation**: Build on x86 development machines for ARM target
**Static Binary**: Single executable with embedded assets
**Service Integration**: Systemd service for automatic startup
**Update Mechanism**: Git pull with graceful restart

## Testing Strategy Research

### Unit Testing Approach

**Package Testing**:
- Mock HTTP clients for API testing
- Interface-based dependency injection
- Table-driven tests for data parsing
- Benchmark tests for performance validation

### Integration Testing

**Hardware Testing**:
- Emulation mode for CI/CD pipelines
- Hardware-in-the-loop testing on actual Raspberry Pi
- Matrix size validation across supported dimensions

### Contract Testing

**External API Contracts**:
- MLB API response format validation
- Weather API response structure tests
- RSS feed parsing compatibility tests

## Risk Mitigation

### Technical Risks

1. **Hardware Failure**: Emulation mode fallback, clear error messages
2. **API Changes**: Versioned API calls, fallback to RSS feeds
3. **Network Issues**: Local caching, offline resilience
4. **Performance**: Profiling tools, resource monitoring

### Operational Risks

1. **Configuration Errors**: Schema validation, example configurations
2. **Update Failures**: Automatic backups, rollback procedures  
3. **Dependencies**: Vendor dependency management, minimal external deps
4. **Maintenance**: Clear logging, diagnostic tools, documentation

## Conclusion

The technical architecture is well-defined with proven Go libraries and patterns. The implementation approach balances performance requirements with reliability needs through proper concurrent design, error handling, and fallback strategies. All major technical decisions have been researched and validated against the functional requirements.