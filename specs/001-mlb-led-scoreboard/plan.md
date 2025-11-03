# Implementation Plan: MLB LED Scoreboard System with Team Logo Support

**Branch**: `001-mlb-led-scoreboard` | **Date**: November 2, 2025 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-mlb-led-scoreboard/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Real-time baseball game display system with hardware LED matrix integration, live MLB data feeds, and configurable team logo display. Primary requirement is continuous 24/7 operation displaying live game scores, pregame information, standings, and news with personalized team preferences. Technical approach uses Go with custom MLB StatsAPI client, LED matrix bindings, and multi-mode team logo rendering (ASCII art, abbreviations, or disabled) that works across both LED hardware and console display modes.

## Technical Context

**Language/Version**: Go 1.21+ (established project standard with mature ecosystem)  
**Primary Dependencies**: go-rpi-rgb-led-matrix (LED hardware), gofeed (RSS), openweathermap-go (weather), net/http (MLB API), freetype-go (fonts), imaging (graphics), golang.org/x/term (console display)  
**Storage**: JSON configuration files, embedded team logo assets, in-memory data caching  
**Testing**: Go standard testing, integration tests for hardware/API, visual validation for display output  
**Target Platform**: Raspberry Pi (hardware mode), Linux/macOS/Windows (emulation/console modes)  
**Project Type**: Single project - embedded system with multiple display modes  
**Performance Goals**: <10s live game updates, 30+ FPS LED refresh, <60s startup, 30+ day uptime  
**Constraints**: LED matrix pixel limitations, API rate limits, 24/7 reliability, network resilience  
**Scale/Scope**: Personal use device, 30 MLB teams, 162+ game season, multiple display formats (LED matrices 32x32 to 128x64, console terminal)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

**Initial Status**: ✅ PASS - Constitution template is not configured for this project.

**Post-Design Re-evaluation**: ✅ PASS - Design maintains project standards:
- Single project structure with clear module separation
- Uses established Go libraries and patterns
- Hardware abstraction allows testing without physical devices
- API integration follows standard HTTP client patterns
- Team logo system integrates cleanly without breaking changes
- Configuration-driven behavior with JSON validation

## Project Structure

### Documentation (this feature)

```text
specs/001-mlb-led-scoreboard/
├── plan.md              # This file - Main implementation plan with team logo integration
├── research.md          # Phase 0 output - Technology choices and team logo design patterns
├── data-model.md        # Phase 1 output - Entity models including team logos and assets
├── quickstart.md        # Phase 1 output - Setup guide with logo configuration
├── contracts/           # Phase 1 output - API interfaces including logo rendering
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
cmd/                                  # Application entry points
├── scoreboard/                       # Main scoreboard application
│   └── main.go                      # Extended with logo configuration flags
└── pregame-demo/                    # Pregame display demonstration (existing)
    └── main.go                      

internal/                            # Core application packages
├── api/                            # External API clients
│   ├── mlb/                        # MLB StatsAPI client (existing)
│   ├── rss/                        # RSS feed client (existing)
│   └── weather/                    # Weather API client (existing)
├── display/                        # Display system (existing + extended)
│   ├── display.go                  # Extended DisplayConfig with logo settings
│   ├── emulated.go                 # Software emulation (existing)
│   ├── console.go                  # Terminal console display (existing)
│   └── terminal/                   # Terminal rendering (existing)
│       ├── capabilities.go         
│       ├── renderer.go            
│       ├── buffer.go              
│       └── logos.go               # NEW: Team logo terminal rendering
├── models/                         # Data models (existing + extended)
│   └── team.go                     # Extended with logo fields
├── assets/                         # NEW: Team logo and visual assets
│   ├── logos/                      # Team logo definitions
│   │   ├── ascii_patterns.go       # ASCII art patterns for all 30 MLB teams
│   │   ├── team_colors.go          # Team color mappings and schemes  
│   │   └── logo_config.go          # Logo configuration types and validation
│   └── fonts/                      # Display fonts (existing)
├── config/                         # Configuration management (existing)
├── logger/                         # Logging system (existing)
└── service/                        # Business logic services (existing)
    ├── data/                       # Data orchestration (existing)
    └── preferences/                # Team preferences (existing)

tests/                              # Test suites
├── unit/                          # Unit tests
│   ├── display/
│   │   └── logos_test.go          # NEW: Logo rendering unit tests
│   └── assets/
│       └── team_logos_test.go     # NEW: Logo asset validation tests
└── integration/                   # Integration tests  
    ├── display_test.go            # Existing display tests
    └── logo_integration_test.go   # NEW: End-to-end logo display tests

configs/                           # Configuration files (existing)
├── config.json                    # Extended with logo settings
└── teams.json                     # NEW: Team metadata and preferences
```

**Structure Decision**: Single project structure extending existing MLB scoreboard system. Team logo functionality integrates as new assets package with extensions to existing display and configuration systems. Maintains backward compatibility while adding comprehensive logo support across all display modes (LED hardware, console terminal, PNG emulation).

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| [e.g., 4th project] | [current need] | [why 3 projects insufficient] |
| [e.g., Repository pattern] | [specific problem] | [why direct DB access insufficient] |
