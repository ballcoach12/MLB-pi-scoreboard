# MLB LED Scoreboard - Quick Start Guide

This guide will help you get the MLB LED Scoreboard up and running on your Raspberry Pi or development machine.

## Prerequisites

### Hardware Requirements
- **Raspberry Pi 3B+ or newer** (recommended: Raspberry Pi 4B)
- **RGB LED Matrix Panel** (32x32, 64x32, or 64x64 pixels)
- **Matrix HAT or Bonnet** (Adafruit RGB Matrix HAT/Bonnet recommended)
- **5V Power Supply** (at least 4A for larger matrices)
- **MicroSD Card** (16GB minimum, Class 10)

### Software Requirements
- **Go 1.21 or later**
- **Git**
- **C compiler** (gcc)
- **Development headers** for RGB matrix library

## Quick Installation

### 1. Install System Dependencies

#### On Raspberry Pi OS:
```bash
sudo apt update
sudo apt install -y git build-essential golang-1.21 libgraphics-magick1-dev
```

#### On Ubuntu/Debian:
```bash
sudo apt update
sudo apt install -y git build-essential golang libgraphics-magick1-dev
```

### 2. Clone the Repository
```bash
git clone https://github.com/MLB-LED-Scoreboard/mlb-led-scoreboard.git
cd mlb-led-scoreboard
```

### 3. Install RGB Matrix Library
```bash
# Clone and build the rpi-rgb-led-matrix library
git clone https://github.com/hzeller/rpi-rgb-led-matrix.git
cd rpi-rgb-led-matrix
make build-python PYTHON=$(which python3)
sudo make install-python PYTHON=$(which python3)
cd ..
```

### 4. Build the Application
```bash
# Initialize Go module
go mod tidy

# Build the application
make build

# Or build with specific target
make build-pi  # For Raspberry Pi
make build-dev # For development/emulation
```

### 5. Configure the Application

#### Copy Default Configuration:
```bash
cp config/config.example.json config/config.json
```

#### Edit Configuration:
```bash
nano config/config.json
```

#### Minimum Configuration:
```json
{
  "teams": {
    "preferred": ["LAD", "SF"],
    "divisions": ["NL West"]
  },
  "display": {
    "brightness": 75,
    "scroll_speed": 4
  },
  "hardware": {
    "matrix_width": 64,
    "matrix_height": 32,
    "emulation": false
  },
  "weather": {
    "location": "Los Angeles,CA,US"
  }
}
```

### 6. Get API Keys (Optional but Recommended)

#### OpenWeatherMap API Key:
1. Sign up at [OpenWeatherMap](https://openweathermap.org/api)
2. Get your free API key
3. Add to configuration:
```json
{
  "weather": {
    "api_key": "your_api_key_here",
    "location": "Your City,State,Country"
  }
}
```

## Running the Application

### 1. Test Configuration
```bash
# Validate configuration file
./mlb-scoreboard --validate-config

# Test hardware connection (requires sudo on Pi)
sudo ./mlb-scoreboard --test-display
```

### 2. Run in Development Mode (Emulation)
```bash
# Enable emulation in config.json
./mlb-scoreboard --emulation

# Or override hardware settings
./mlb-scoreboard --width=64 --height=32 --emulation
```

### 3. Run on Raspberry Pi Hardware
```bash
# Run with hardware LED matrix (requires sudo)
sudo ./mlb-scoreboard

# Run in background
sudo ./mlb-scoreboard --daemon

# Run with systemd (see Installation section)
sudo systemctl start mlb-scoreboard
```

## Development Setup

### 1. Enable Development Mode
```bash
# Build with debug information
make build-debug

# Enable verbose logging
export MLB_LOG_LEVEL=debug

# Run with hot reload (restarts on config changes)
./mlb-scoreboard --watch-config
```

### 2. API Development Mode
```bash
# Enable REST API server
./mlb-scoreboard --api-server --port=8080

# Test API endpoints
curl http://localhost:8080/api/v1/games
curl http://localhost:8080/api/v1/health
```

### 3. Mock Data for Development
```bash
# Use mock data instead of live APIs
./mlb-scoreboard --mock-data

# Or set in config.json
{
  "development": {
    "mock_data": true,
    "api_server": true,
    "port": 8080
  }
}
```

## Project Structure

```
mlb-led-scoreboard/
├── cmd/
│   └── mlb-scoreboard/     # Main application entry point
├── internal/
│   ├── api/                # REST API handlers
│   ├── config/             # Configuration management
│   ├── data/               # Data sources (MLB API, weather, etc.)
│   ├── display/            # LED matrix display logic
│   └── scheduler/          # Task scheduling
├── pkg/
│   ├── fonts/              # Font files and rendering
│   ├── images/             # Team logos and icons
│   └── mock/               # Mock data for development
├── config/
│   ├── config.example.json # Example configuration
│   └── schema.json         # Configuration validation schema
├── scripts/
│   ├── install.sh          # Installation script
│   └── setup-pi.sh         # Raspberry Pi specific setup
├── docs/                   # Documentation
├── Makefile                # Build automation
├── go.mod                  # Go module definition
└── README.md
```

## Common Commands

### Building
```bash
make build          # Build for current platform
make build-pi       # Cross-compile for Raspberry Pi
make build-dev      # Build with development flags
make clean          # Clean build artifacts
```

### Testing
```bash
make test           # Run unit tests
make test-coverage  # Run tests with coverage
make lint           # Run code linting
make validate       # Validate configuration files
```

### Installation
```bash
make install        # Install to system (requires sudo)
make install-dev    # Install development version
make uninstall      # Remove from system
```

### Systemd Service
```bash
# Install as system service
sudo make install-service

# Control service
sudo systemctl start mlb-scoreboard
sudo systemctl stop mlb-scoreboard
sudo systemctl status mlb-scoreboard
sudo systemctl enable mlb-scoreboard  # Start on boot

# View logs
sudo journalctl -u mlb-scoreboard -f
```

## Configuration Options

### Team Selection
```json
{
  "teams": {
    "preferred": ["LAD", "SF", "OAK"],     # Show these teams first
    "divisions": ["NL West", "AL West"],    # Show these divisions
    "priority": 3                           # Minutes to show preferred games
  }
}
```

### Display Settings
```json
{
  "display": {
    "brightness": 75,                       # 1-100
    "scroll_speed": 4,                      # 1-7 (slower to faster)
    "full_names": false,                    # Show full team names
    "time_format": "12h"                    # "12h" or "24h"
  }
}
```

### Rotation Timing
```json
{
  "rotation": {
    "enabled": true,
    "live_rate": 15.0,                      # Seconds for live games
    "pregame_rate": 30.0,                   # Seconds for pregame
    "final_rate": 60.0,                     # Seconds for final games
    "only_preferred": false,                # Only show preferred teams
    "only_live": false                      # Only show live games
  }
}
```

### Hardware Configuration
```json
{
  "hardware": {
    "matrix_width": 64,                     # 32, 64, or 128
    "matrix_height": 32,                    # 32 or 64
    "chains": 1,                           # Number of chained panels
    "gpio_mapping": "adafruit-hat",        # GPIO mapping type
    "pwm_bits": 11,                        # PWM precision (1-11)
    "emulation": false                     # Enable software emulation
  }
}
```

## Troubleshooting

### Common Issues

#### Permission Denied on Raspberry Pi
```bash
# LED matrix requires root privileges
sudo ./mlb-scoreboard

# Or add user to gpio group
sudo usermod -a -G gpio $USER
# Then log out and back in
```

#### No Games Displayed
```bash
# Check MLB API connectivity
./mlb-scoreboard --test-api

# Check configuration
./mlb-scoreboard --validate-config

# Enable debug logging
export MLB_LOG_LEVEL=debug
./mlb-scoreboard
```

#### Display Issues
```bash
# Test hardware connection
sudo ./mlb-scoreboard --test-display

# Check hardware configuration
./mlb-scoreboard --show-config

# Try emulation mode for testing
./mlb-scoreboard --emulation
```

#### Configuration Errors
```bash
# Validate configuration syntax
./mlb-scoreboard --validate-config

# Show current configuration
./mlb-scoreboard --show-config

# Reset to defaults
cp config/config.example.json config/config.json
```

### Log Files
```bash
# Application logs
tail -f /var/log/mlb-scoreboard.log

# System service logs
sudo journalctl -u mlb-scoreboard -f

# Debug logs (when MLB_LOG_LEVEL=debug)
tail -f /tmp/mlb-scoreboard-debug.log
```

### Performance Issues
```bash
# Check system resources
htop
free -h
df -h

# Monitor application performance
./mlb-scoreboard --profile

# Reduce update frequency
# Edit config.json rotation rates
```

## Next Steps

1. **Customize Team Preferences**: Edit `config/config.json` to show your favorite teams
2. **Set Up Weather**: Get an OpenWeatherMap API key for weather display
3. **Install as Service**: Use `make install-service` for automatic startup
4. **Explore API**: Enable API mode to integrate with other applications
5. **Check Documentation**: See `docs/` directory for advanced configuration

## Getting Help

- **Issues**: [GitHub Issues](https://github.com/MLB-LED-Scoreboard/mlb-led-scoreboard/issues)
- **Discussions**: [GitHub Discussions](https://github.com/MLB-LED-Scoreboard/mlb-led-scoreboard/discussions)
- **Documentation**: [Full Documentation](https://github.com/MLB-LED-Scoreboard/mlb-led-scoreboard/wiki)
- **Reddit**: [r/MLBLEDScoreboard](https://reddit.com/r/MLBLEDScoreboard)

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/amazing-feature`
3. Make your changes
4. Add tests: `make test`
5. Commit: `git commit -m 'Add amazing feature'`
6. Push: `git push origin feature/amazing-feature`
7. Open a Pull Request

---

**Happy Baseball! ⚾**