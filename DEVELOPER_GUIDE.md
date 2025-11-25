# Developer Guide: MLB LED Scoreboard

This guide provides a comprehensive overview of the system architecture and instructions for setting up a local development environment.

## System Overview

The **MLB LED Scoreboard** is a real-time display system designed for Raspberry Pi and LED matrices. It fetches live game data from the MLB Stats API and renders it to a hardware display or a software emulator.

### High-Level Architecture

The system is built in **Go** (1.21+) and follows a modular service-oriented architecture:

1. **Core Application (`cmd/scoreboard`)**: The main entry point that initializes services, configuration, and the main event loop.
2. **Data Layer (`internal/api`)**: Handles communication with external data sources:
    * **MLB Stats API**: Fetches live scores, standings, and player stats.
    * **Weather API**: Fetches local weather conditions.
    * **RSS Feeds**: Fetches news headlines.
3. **Service Layer (`internal/services`)**: Contains business logic:
    * **Coordinator**: Manages the display lifecycle (Pre-game, Live, Post-game).
    * **Preferences**: Manages user team/division preferences.
4. **Display Layer (`internal/display`)**: Abstraction over the physical output:
    * **Hardware Display**: Uses `rpi-rgb-led-matrix` bindings to control physical panels.
    * **Emulated Display**: Renders to a virtual canvas (Console/PNG/Web) for development.
5. **Web Interface (Feature 005)**: A built-in web server for configuration and monitoring.
6. **WASM Renderer (Feature 006)**: *[In Progress]* A browser-based emulator using Ebitengine compiled to WebAssembly for pixel-perfect preview.

## Prerequisites

* **Go 1.21** or newer
* **Make**
* **Git**
* **Docker** (Optional, for containerized builds)
* **Air** (Optional, for hot-reload)
* **GolangCI-Lint** (Optional, for linting)

## Getting Started

1. **Clone the repository**:

    ```bash
    git clone https://github.com/ballcoach12/MLB-pi-scoreboard.git
    cd MLB-pi-scoreboard
    ```

2. **Install development tools**:

    ```bash
    make dev-setup
    ```

    This command installs necessary Go tools like `air` and `golangci-lint`.

3. **Configure the application**:
    Copy the example configuration:

    ```bash
    cp configs/example.json configs/config.json
    ```

    Edit `configs/config.json` to set your preferred teams and display settings.

## Running Locally (Emulation Mode)

You can run the entire system on your development machine without LED hardware using **Emulation Mode**.

### 1. Standard Run

```bash
make run-emulation
```

This builds the application and runs it with `EMULATION_MODE=true`. The output will be logged to the console, and the web interface will be available.

### 2. Hot-Reload (Recommended for Dev)

```bash
make run-dev
```

This uses `air` to watch for file changes and automatically rebuild/restart the application.

### 3. Accessing the Web Interface

Once running, open your browser to:

* **Dashboard**: `http://localhost:8080`
* **Emulator**: `http://localhost:8080/emulator` (or via the Dashboard)

## Running on Hardware (Raspberry Pi)

### 1. Cross-Compile

Build the binary for your specific Raspberry Pi model:

* **Raspberry Pi 4 / 5 (ARM64)**:

    ```bash
    make cross-compile-arm64
    ```

* **Raspberry Pi 3 (ARMv7)**:

    ```bash
    make cross-compile-armv7
    ```

### 2. Deploy

Transfer the binary to your Pi:

```bash
scp bin/mlb-scoreboard-linux-arm64 pi@<PI_IP>:/home/pi/mlb-scoreboard
```

### 3. Run on Pi

SSH into your Pi and run the binary (requires root for GPIO access):

```bash
sudo ./mlb-scoreboard
```

## Project Structure

```text
.
├── cmd/
│   └── scoreboard/         # Main application entry point
├── configs/                # Configuration files and schemas
├── docs/                   # Architecture documentation and summaries
├── internal/
│   ├── api/                # External API clients (MLB, Weather)
│   ├── config/             # Configuration loading and validation
│   ├── display/            # Hardware and Emulation display logic
│   ├── models/             # Shared data structures
│   ├── services/           # Business logic services
│   └── web/                # Web server and assets
├── scripts/                # Build and deployment scripts
├── specs/                  # Feature specifications (001-007)
└── Makefile                # Build automation
```

## Key Commands Reference

| Command | Description |
|---------|-------------|
| `make build` | Build the binary for the current OS |
| `make test` | Run unit tests |
| `make lint` | Run code linters |
| `make run-emulation` | Run locally with hardware emulation |
| `make cross-compile` | Build binaries for all ARM architectures |
| `make dev-setup` | Install development dependencies |

## Troubleshooting

* **"golangci-lint not found"**: Run `make dev-setup` to install it.
* **Web Interface not loading**: Ensure port 8080 is free. Check logs for startup errors.
* **Missing Assets**: Ensure you are running from the project root so the app can find `assets/` and `configs/`.

For detailed troubleshooting, refer to `docs/TROUBLESHOOTING.md` (if available) or the specific feature specs in `specs/`.
