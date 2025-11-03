# Implementation Plan: Console Display Mode

**Branch**: `006-console-display` | **Date**: November 2, 2025 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/006-console-display/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Add `--console-display` command line flag to enable real-time LED matrix emulation directly in terminal using Unicode block characters and ANSI color codes, with configurable team logo display options. This provides immediate visual feedback during development without requiring PNG file generation or external image viewers. Team logos can be displayed as ASCII art patterns (default), team abbreviations with color coding, or disabled entirely. The implementation must integrate seamlessly with existing display system, handle terminal capability detection, and support all current scoreboard modes while maintaining performance parity with PNG emulation.

## Technical Context

**Language/Version**: Go 1.21+  
**Primary Dependencies**: Existing display system, command line flag library (flag package), terminal capability detection (NEEDS CLARIFICATION)  
**Storage**: N/A (in-memory display buffer only)  
**Testing**: Go standard testing, existing display service test patterns  
**Target Platform**: Cross-platform terminals (Linux, macOS, Windows) with ANSI support  
**Project Type**: Single project - extension to existing MLB scoreboard system  
**Performance Goals**: <100ms display update latency, <1s startup time, frame skip capability for high-frequency updates  
**Constraints**: Must not break existing PNG emulation, must work with all current scoreboard modes, terminal size adaptability required  
**Scale/Scope**: Single developer tool feature, ~64x32 LED matrix typical size, supports standard terminal environments, 30 MLB teams with logo assets

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

**Initial Status**: ✅ PASS - Constitution template is not configured for this project.

**Post-Design Re-evaluation**: ✅ PASS - Design maintains project standards:
- Extends existing display system without breaking changes
- Uses standard Go libraries and established patterns  
- Maintains compatibility with all existing functionality
- Follows existing error handling and logging conventions
- No new external dependencies beyond `golang.org/x/term`

## Project Structure

### Documentation (this feature)

```text
specs/006-console-display/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output - Terminal capability detection research
├── data-model.md        # Phase 1 output - Console display entities and relationships
├── quickstart.md        # Phase 1 output - Developer usage guide
├── contracts/           # Phase 1 output - API contracts and interfaces  
│   └── console-display-api.md
├── checklists/          # From /speckit.specify - Specification quality validation
│   └── requirements.md
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)
<!--
  ACTION REQUIRED: Replace the placeholder tree below with the concrete layout
  for this feature. Delete unused options and expand the chosen structure with
  real paths (e.g., apps/admin, packages/something). The delivered plan must
  not include Option labels.
-->

```text
cmd/scoreboard/                    # Main application entry point
└── main.go                       # Add --console-display flag parsing

internal/display/                 # Existing display system
├── display.go                    # Extend DisplayConfig with ConsoleOutput and logo fields
├── emulated.go                   # Modify EmulatedDisplay.Show() for console mode
├── console.go                    # Console-specific rendering logic (existing)
└── terminal/                     # Terminal capability detection
    ├── capabilities.go           # Terminal feature detection (existing)
    ├── renderer.go              # ANSI code generation and Unicode character mapping (existing)
    ├── buffer.go                # Terminal-optimized display buffer management (existing)
    └── logos.go                 # NEW: Team logo rendering and ASCII art patterns

internal/assets/                  # NEW: Team logo assets
├── logos/                       # Team logo definitions
│   ├── ascii_patterns.go        # ASCII art patterns for all MLB teams
│   ├── team_colors.go           # Team color mappings for console display
│   └── logo_config.go           # Logo display configuration types
└── teams/                       # NEW: Team metadata
    └── metadata.go              # Team information (names, abbreviations, colors)

tests/
├── display/
│   ├── console_test.go          # Console display mode tests (existing)
│   ├── terminal_test.go         # Terminal capability tests (existing)
│   └── logos_test.go            # NEW: Team logo rendering tests
├── assets/
│   └── logos_test.go            # NEW: Logo asset validation tests
└── integration/
    ├── console_integration_test.go  # End-to-end console display tests (existing)
    └── team_logos_integration_test.go  # NEW: Logo display integration tests
```

**Structure Decision**: Extending existing display system rather than creating separate module. This ensures seamless integration with current EmulatedDisplay architecture while adding console-specific functionality in focused sub-package for terminal operations.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| [e.g., 4th project] | [current need] | [why 3 projects insufficient] |
| [e.g., Repository pattern] | [specific problem] | [why direct DB access insufficient] |
