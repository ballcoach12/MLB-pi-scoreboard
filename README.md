# MLB LED Scoreboard

Real-time baseball game display system for LED matrices on Raspberry Pi. Displays live MLB game information including scores, innings, at-bat details, team standings, and weather information with sub-10 second update latency.

## Features

- **Live Game Display**: Real-time scores, innings, and at-bat information
- **Hardware Integration**: Support for 32x32, 64x32, 64x64, 128x32, and 128x64 LED matrices
- **Team Preferences**: Prioritize favorite teams and divisions
- **Weather Integration**: Display weather conditions for game locations
- **News and Information**: Baseball news headlines and important date countdowns
- **Customizable Display**: Configurable colors, fonts, timing, and layouts
- **Reliable Operation**: 24/7 operation with automatic failover and caching

## Hardware Requirements

- **Raspberry Pi**: 3B+ or newer (4B recommended)
- **LED Matrix**: Supported sizes with HUB75 interface
- **Power Supply**: Adequate for Pi and LED matrix (varies by matrix size)
- **microSD Card**: 16GB+ Class 10 recommended

## Quick Start

### 1. Clone and Build

```bash
git clone <repository-url>
cd mlb-led-scoreboard
make dev-setup    # Install development tools
make build        # Build the application
```

### 2. Configuration

```bash
cp configs/example.json configs/config.json
# Edit configs/config.json with your preferences
```

### 3. Run

```bash
# Hardware mode (on Raspberry Pi with LED matrix)
make run

# Emulation mode (development without hardware)
make run-emulation
```

## Development

### Prerequisites

- Go 1.21 or newer
- Make
- Git

### Development Setup

```bash
make dev-setup    # Install linting and development tools
make fmt          # Format code
make lint         # Run linters
make test         # Run tests
make run-dev      # Run with hot reload (requires air)
```

### Cross-Compilation for Raspberry Pi

```bash
# Build for Raspberry Pi 4+ (ARM64)
make cross-compile-arm64

# Build for Raspberry Pi 3 (ARMv7)
make cross-compile-armv7

# Build for all ARM architectures
make cross-compile
```

### Testing

```bash
make test              # Run all tests
make test-coverage     # Generate coverage report
make test-race         # Run with race detection
```

## Configuration

Configuration is managed through JSON files with schema validation. The application automatically restarts when configuration changes are detected.

### Basic Configuration

```json
{
  "teams": {
    "preferred": ["New York Yankees", "Boston Red Sox"],
    "divisions": ["AL East"]
  },
  "display": {
    "brightness": 80,
    "scroll_speed": 3
  },
  "hardware": {
    "matrix_width": 64,
    "matrix_height": 32,
    "emulation": false
  }
}
```

### Configuration Files

- `configs/config.json` - Main configuration file
- `configs/example.json` - Example configuration with all options
- `configs/schema.json` - JSON schema for validation

## Architecture

The system is built with a modular architecture:

- **Data Layer**: MLB Stats API client with RSS fallback
- **Display Layer**: Hardware abstraction with emulation support  
- **Service Layer**: Configuration, caching, scheduling, and coordination
- **API Layer**: Optional REST API for remote management

### Key Components

- `cmd/scoreboard/` - Main application entry point
- `internal/config/` - Configuration management
- `internal/api/` - Data source clients (MLB, weather, RSS)
- `internal/display/` - LED matrix hardware control and rendering
- `internal/services/` - Business logic and coordination

## Deployment

### Raspberry Pi Installation

```bash
# Cross-compile for your Pi architecture
make cross-compile-arm64  # or armv7 for older Pi

# Copy to Raspberry Pi
scp bin/mlb-scoreboard-linux-arm64 pi@your-pi-ip:/home/pi/

# SSH to Pi and install
ssh pi@your-pi-ip
sudo mv mlb-scoreboard-linux-arm64 /usr/local/bin/mlb-scoreboard
sudo chmod +x /usr/local/bin/mlb-scoreboard
```

### Systemd Service

Create `/etc/systemd/system/mlb-scoreboard.service`:

```ini
[Unit]
Description=MLB LED Scoreboard
After=network.target

[Service]
Type=simple
User=pi
ExecStart=/usr/local/bin/mlb-scoreboard
Restart=always
RestartSec=5
WorkingDirectory=/home/pi/mlb-scoreboard

[Install]
WantedBy=multi-user.target
```

Enable and start:

```bash
sudo systemctl enable mlb-scoreboard
sudo systemctl start mlb-scoreboard
```

## API Reference

The system exposes optional REST endpoints for remote management:

- `GET /health` - System health status
- `GET /config` - Current configuration
- `PUT /config` - Update configuration
- `GET /games` - Current game data
- `POST /display/brightness` - Adjust brightness

See `docs/api.md` for complete API documentation.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make changes following the coding standards
4. Run tests and linting: `make test lint`
5. Submit a pull request

### Code Standards

- Follow Go conventions and idioms
- Use `gofmt` for formatting
- Write tests for new functionality
- Document public APIs
- Update README for user-facing changes

## Troubleshooting

### Common Issues

**LED Matrix not displaying**: Check power supply, wiring, and GPIO configuration
**Network errors**: Verify internet connection and API accessibility  
**Configuration errors**: Validate JSON syntax and schema compliance
**Performance issues**: Check system resources and optimize configuration

See `docs/troubleshooting.md` for detailed troubleshooting guide.

## License

[License information to be added]

## Support

- **Issues**: [GitHub Issues](link-to-issues)
- **Discussions**: [GitHub Discussions](link-to-discussions)  
- **Documentation**: [Full Documentation](docs/)

---

**Status**: Development Phase - Core infrastructure implementation in progress

Built with ❤️ for baseball fans and LED matrix enthusiasts.