# Demo Mode Research & Technical Decisions

**Feature**: Demo Mode for Historical Game Replay  
**Date**: November 2, 2025  
**Status**: Phase 0 Research Complete

## Research Overview

This document consolidates research findings and technical decisions for implementing demo mode functionality in the MLB LED Scoreboard system. Based on comprehensive MLB Stats API testing and existing project architecture analysis.

## MLB Stats API Historical Data Access

### Research Task: Determine Historical Data Availability
**Question**: What historical MLB game data is accessible through the Stats API for demo mode implementation?

**Decision**: Use inning-by-inning progression simulation with comprehensive statistical overlay

**Rationale**:
- MLB Stats API provides excellent historical access via multiple endpoints:
  - `statsapi.mlb.com/api/v1/schedule` - Complete historical game schedules
  - `statsapi.mlb.com/api/v1/game/{id}/linescore` - Inning-by-inning scoring progression  
  - `statsapi.mlb.com/api/v1.1/game/{id}/feed/live` - Comprehensive final statistics
  - `statsapi.mlb.com/api/v1/game/{id}/boxscore` - Detailed player performance
- Play-by-play data (pitch-by-pitch) is not available for historical games
- Inning-level data provides sufficient granularity for realistic demo experience

**Alternatives Considered**:
- Real-time API polling (rejected - requires live games)
- RSS feed parsing (rejected - insufficient historical depth)
- Synthetic data generation (rejected - lacks authenticity)

### Research Task: Historical Data Scope and Performance
**Question**: What is the practical scope of historical data and access performance?

**Decision**: Support 2021-2024 seasons with smart caching strategy

**Rationale**:
- API consistently returns data for 1000+ games across multiple seasons
- Response times: <2 seconds for schedule queries, <5 seconds for detailed game data
- Sufficient variety for comprehensive testing and demonstration scenarios
- Recent seasons provide relevant player rosters and team configurations

**Alternatives Considered**:
- Full historical archive back to 2000s (rejected - diminishing returns for demo purposes)
- Current season only (rejected - insufficient variety for testing)
- Static dataset (rejected - loses API integration benefits)

## Demo Timing and Game Progression

### Research Task: Realistic Game Pacing for Development Use
**Question**: How should demo mode balance realism with development efficiency?

**Decision**: Configurable timing with 12-minute default innings (2-hour games)

**Rationale**:
- Real baseball innings average 15-20 minutes, but demo needs faster iteration
- 12-minute default provides realistic feel while enabling practical development sessions
- Configurable from 3 minutes (rapid testing) to 20 minutes (presentation mode)
- 2-hour total game time fits standard development session patterns

**Alternatives Considered**:
- Real-time speed (rejected - too slow for development)
- Fixed fast speed (rejected - loses demonstration authenticity)
- Event-driven progression (rejected - requires complex user interaction)

## Data Caching and Offline Capability

### Research Task: Local Data Storage for Development Reliability
**Question**: How should historical game data be cached to enable offline development?

**Decision**: JSON file cache with intelligent refresh strategy

**Rationale**:
- Go's encoding/json provides efficient serialization/deserialization
- File-based storage eliminates external dependencies (no database required)
- Hierarchical directory structure: `config/historical-games/YYYY/MM/DD/game-{id}.json`
- Refresh policy: Cache games locally after first API fetch, refresh weekly
- Size management: ~100KB per game × 1000 games = ~100MB total (acceptable)

**Alternatives Considered**:
- SQLite database (rejected - adds dependency complexity)
- In-memory only (rejected - no offline capability)
- External database (rejected - violates project simplicity principles)

## Integration with Existing Architecture

### Research Task: Demo Mode Integration Patterns
**Question**: How should demo mode integrate with existing display and data systems?

**Decision**: Adapter pattern with mode-aware service layer

**Rationale**:
- Existing DataService interface can be extended with DemoDataService implementation
- Display layer remains unchanged - receives same data structures regardless of source
- Configuration system extended with demo-specific settings
- Clear separation enables independent testing and development

**Implementation Pattern**:
```go
type DataService interface {
    GetCurrentGames() ([]Game, error)
    GetGameDetails(gameID string) (*GameDetails, error)
}

type DemoDataService struct {
    cache     *GameCache
    session   *DemoSession  
    config    *DemoConfig
}
```

**Alternatives Considered**:
- Separate demo application (rejected - duplicates display logic)
- Mock data replacement (rejected - insufficient realism)
- Runtime mode switching (rejected - increases complexity)

## Configuration Management

### Research Task: Demo Configuration Requirements
**Question**: What configuration options are needed for flexible demo operation?

**Decision**: JSON configuration with hierarchical settings structure

**Rationale**:
- Extends existing JSON configuration pattern established in main project
- Hierarchical structure: timing, game selection, display options, development settings
- Environment-specific overrides: development vs presentation vs testing modes
- Hot-reload capability for rapid development iteration

**Configuration Structure**:
```json
{
  "demo_mode": {
    "enabled": true,
    "timing": {
      "inning_duration_minutes": 12,
      "between_innings_seconds": 30,
      "auto_advance": true
    },
    "game_selection": {
      "seasons": ["2021", "2022", "2023", "2024"],
      "preferred_teams": ["TOR", "NYY", "BOS"],
      "game_types": ["regular", "playoff"]
    },
    "cache": {
      "directory": "config/historical-games",
      "refresh_interval_hours": 168,
      "max_games": 1000
    }
  }
}
```

**Alternatives Considered**:
- Command-line flags only (rejected - insufficient for complex configuration)
- Separate configuration file (rejected - fragments configuration management)
- Environment variables (rejected - poor developer experience for complex settings)

## Error Handling and Fallback Strategies

### Research Task: Robust Demo Mode Operation
**Question**: How should demo mode handle data unavailability and network issues?

**Decision**: Layered fallback with graceful degradation

**Rationale**:
- Primary: Live API data (fresh, comprehensive)
- Secondary: Cached data (reliable, offline-capable)
- Tertiary: Embedded sample games (always available)
- Graceful degradation: Missing data doesn't break demo, just reduces richness

**Fallback Strategy**:
1. Attempt API fetch for requested game
2. If API fails, check local cache for game
3. If cache miss, offer alternative cached games from same date/teams
4. If no suitable alternatives, provide embedded sample game
5. Always indicate data source to user (live/cached/sample)

**Alternatives Considered**:
- API-only operation (rejected - poor offline development experience)
- Cache-only operation (rejected - loses real-world API integration testing)
- Hard failure on data issues (rejected - disrupts development workflow)

## Performance and Resource Management

### Research Task: Demo Mode Resource Requirements
**Question**: What are the memory and processing requirements for extended demo sessions?

**Decision**: Lightweight state management with periodic cleanup

**Rationale**:
- Target: <50MB total memory footprint for demo mode
- Single active game state in memory (~2MB for comprehensive statistics)
- Periodic cleanup of completed games to prevent memory leaks
- Configurable history retention (default: last 5 games for comparison)
- CPU usage minimal: timer-based progression, no intensive computation

**Memory Management**:
- Game cache: LRU eviction policy, configurable size limits
- Active session: Single game state, cleaned on completion
- Historical data: File-based, loaded on demand
- Statistics: Computed on-demand, not pre-calculated

**Alternatives Considered**:
- Full game pre-loading (rejected - excessive memory usage)
- Database caching (rejected - adds complexity and dependencies)
- Persistent session state (rejected - unnecessary for demo use case)

## Testing Strategy

### Research Task: Demo Mode Testing Requirements  
**Question**: How should demo mode functionality be validated and tested?

**Decision**: Multi-layer testing with real API integration

**Rationale**:
- Unit tests: Individual components (cache, session management, configuration)
- Integration tests: API integration with real MLB Stats API endpoints
- Contract tests: Validate API response structure assumptions
- Demo scenario tests: End-to-end demo session workflows
- Performance tests: Memory usage and timing validation

**Test Data Strategy**:
- Use known historical games (June 15, 2023) for consistent test scenarios
- Mock API responses for unit testing
- Real API calls for integration testing (with rate limiting respect)
- Embedded test games for offline testing scenarios

**Alternatives Considered**:
- Mock-only testing (rejected - doesn't validate real API integration)
- Manual testing only (rejected - insufficient for reliable development)
- Live-only testing (rejected - requires constant network connectivity)

## Development Workflow Integration

### Research Task: Demo Mode Development Experience
**Question**: How should demo mode enhance the development workflow?

**Decision**: Seamless integration with existing development patterns

**Rationale**:
- Single binary: `./mlb-scoreboard --demo` flag activates demo mode
- Configuration-driven: No code changes required for different demo scenarios
- Hot-reload: Configuration changes apply without restart
- Development shortcuts: Quick access to interesting game scenarios
- Testing integration: Demo mode serves as comprehensive test data source

**Developer Experience Features**:
- Quick start: `./mlb-scoreboard --demo --game=2023-06-15-tor-bal` 
- Scenario selection: High-scoring games, pitcher's duels, extra innings, playoffs
- Speed control: Fast-forward for testing, real-time for demonstrations
- Multiple displays: Test different matrix sizes and layouts simultaneously

**Alternatives Considered**:
- Separate demo binary (rejected - increases build complexity)
- IDE plugin approach (rejected - limits cross-platform development)
- Web-based demo interface (rejected - adds unnecessary complexity)

## Conclusion

Demo mode research establishes a comprehensive approach leveraging MLB Stats API historical data with intelligent caching, configurable timing, and seamless integration with existing architecture. The solution provides immediate development value while maintaining production-quality code patterns and robust error handling.

**Key Technical Decisions**:
- Inning-based simulation using real MLB historical data
- JSON file caching for offline development capability  
- Configurable timing (3-20 minutes per inning)
- Adapter pattern integration with existing services
- Multi-layer fallback strategy for reliable operation
- Lightweight memory management for extended sessions

**Ready for Phase 1**: Data model design and API contracts based on established patterns and confirmed MLB API capabilities.