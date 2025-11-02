# Implementation Plan: Demo Mode for Historical Game Replay

**Branch**: `002-demo-mode` | **Date**: November 2, 2025 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/002-demo-mode/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Add comprehensive demo mode enabling historical MLB game replay for development testing and demonstrations. System will simulate realistic game progression using MLB Stats API data with inning-by-inning scoring, player statistics, and configurable timing to support 8+ hour development sessions.

## Technical Context

**Language/Version**: Go 1.21+ (established project requirement)  
**Primary Dependencies**: go-rpi-rgb-led-matrix, net/http, encoding/json, time  
**Storage**: JSON file cache for offline capability, in-memory game state  
**Testing**: Go standard testing package, table-driven tests  
**Target Platform**: Raspberry Pi 4 (primary), Linux development environments  
**Project Type**: Single project (embedded systems application)  
**Performance Goals**: <2s statistical updates, <10s demo startup, 90-135min realistic game pace  
**Constraints**: <50MB memory footprint, offline-capable, 8+ hour continuous operation  
**Scale/Scope**: 1000+ historical games, 4 seasons minimum, configurable timing parameters

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

**Status**: ✅ PASS - No constitution gates defined, proceeding with established project patterns

## Project Structure

### Documentation (this feature)

```text
specs/002-demo-mode/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (extends existing structure)

```text
mlb-led-scoreboard/
├── cmd/
│   └── mlb-scoreboard/     # Main application entry point
├── internal/
│   ├── demo/               # NEW: Demo mode functionality
│   │   ├── session/       # Demo session management
│   │   ├── historical/    # Historical game data handling
│   │   ├── progression/   # Game progression simulation
│   │   └── config/        # Demo-specific configuration
│   ├── config/             # Configuration management (existing)
│   ├── data/               # Data sources (existing)
│   │   ├── mlb/           # MLB API client - extend for historical data
│   │   └── cache/         # NEW: Local caching for offline capability
│   └── display/            # LED matrix display logic (existing)
├── pkg/
│   └── mock/               # Mock data - extend with demo scenarios
├── config/
│   ├── demo.example.json   # NEW: Demo mode configuration template
│   └── historical-games/   # NEW: Cached historical game data
├── tests/
│   ├── demo/               # NEW: Demo mode specific tests
│   ├── contract/           # External API contract tests (existing)
│   ├── integration/        # Hardware and end-to-end tests (existing)
│   └── unit/               # Package unit tests (existing)
└── docs/                   # User documentation (existing)
```

**Structure Decision**: Demo mode extends the existing single Go project structure established in specs/001-mlb-led-scoreboard. New functionality is added under `internal/demo/` with supporting configuration and test directories. This maintains consistency with the established architecture while providing clear separation of demo-specific functionality.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

*No complexity violations identified - demo mode follows established project patterns and architecture.*

## Implementation Status

### Phase 1: Foundation & Planning ✅ COMPLETE

**Completion Date**: November 2, 2025

All Phase 1 deliverables have been completed and validated:

- ✅ **Technical Research** (`research.md`) - 8 major technical decisions documented and validated
- ✅ **Data Models** (`data-model.md`) - Complete Go struct definitions with validation rules and relationships
- ✅ **API Contracts** (`contracts/api-contracts.md`) - Comprehensive service interfaces and message contracts
- ✅ **Service Interfaces** (`contracts/service-interfaces.md`) - Detailed service abstractions and dependency injection patterns
- ✅ **Developer Documentation** (`quickstart.md`) - Complete setup guide, usage examples, and troubleshooting

### Technical Foundation Established

**MLB API Integration**: Validated complete data availability through testing of schedule, linescore, feed/live, and boxscore endpoints. Historical games from 2020+ confirmed available with complete statistical data.

**Architecture Decisions**: Clean service layer architecture with dependency injection, adapter pattern for display integration, repository pattern for data access, and comprehensive event-driven communication.

**Performance Framework**: Established realistic performance targets (<2s statistical updates, <10s startup, <50MB memory) with intelligent caching strategy and configurable timing systems.

**Integration Strategy**: Seamless integration with existing mlb-led-scoreboard architecture through adapter patterns, maintaining display compatibility while adding demo-specific functionality.

### Ready for Phase 2: Implementation

The comprehensive foundation documentation enables proceeding to detailed task breakdown and implementation planning using the `/speckit.tasks` command.

**Next Steps**:
1. Run `/speckit.tasks` to generate detailed implementation task breakdown
2. Begin Phase 2 core service implementation based on established contracts
3. Implement data layer with MLB API client and caching system
4. Integrate display services with existing LED matrix functionality
