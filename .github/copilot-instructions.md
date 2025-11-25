# MLB-pi-scoreboard Development Guidelines

Auto-generated from all feature plans. Last updated: 2025-11-02

## Active Technologies
- Go 1.21+ (existing project) (001-mlb-led-scoreboard)
- Documentation and scripts (Markdown, Bash, Go templating) + Existing speckit toolchain, markdown processors, file system operations (007-phase-1-contracts)
- File system - markdown files in specs directories (007-phase-1-contracts)

- Go 1.21+ (001-mlb-led-scoreboard)
- LED Matrix Hardware (go-rpi-rgb-led-matrix bindings)
- MLB StatsAPI (custom Go client)
- Team Logo Assets (embedded ASCII art patterns)
- Console Display (golang.org/x/term)

## Project Structure

```text
cmd/                    # Application entry points
├── scoreboard/         # Main application
└── pregame-demo/       # Demo applications

internal/               # Core packages
├── api/               # External API clients (MLB, weather, RSS)
├── display/           # Display system with logo support
├── assets/            # Team logos and visual assets
├── models/            # Data models
├── config/            # Configuration management
└── service/           # Business logic

tests/                 # Test suites
├── unit/              # Unit tests including logo tests
└── integration/       # Integration tests
```

## Commands

```bash
# Run main scoreboard with console display and logo options
go run ./cmd/scoreboard --console-display --logo-mode=ascii

# Run pregame demo with team logos
go run ./cmd/pregame-demo --console-display

# Test team logo rendering
go test ./internal/assets/logos/...
```

## Code Style

Go 1.21+: Follow standard conventions
- Team logo patterns as embedded Go constants
- ASCII art stored as [8][12]rune arrays
- Team colors as color.RGBA structs
- Logo configuration via DisplayConfig.LogoConfig field

## Recent Changes
- 007-phase-1-contracts: Added Documentation and scripts (Markdown, Bash, Go templating) + Existing speckit toolchain, markdown processors, file system operations
- 001-mlb-led-scoreboard: Added Go 1.21+ (existing project)
- 001-mlb-led-scoreboard: Added team logo display system with ASCII art patterns, configurable display modes (ASCII/abbreviation/disabled), and integration across LED matrix and console display modes

<!-- MANUAL ADDITIONS START -->
<!-- MANUAL ADDITIONS END -->
