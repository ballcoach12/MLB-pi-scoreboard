# MLB LED Scoreboard - Build and Deployment

This directory contains scripts and configurations for building and deploying the MLB LED Scoreboard to Raspberry Pi devices.

## Quick Start

### Building

Build for all Raspberry Pi platforms:
```bash
./scripts/build.sh all
```

Build for specific platform:
```bash
./scripts/build.sh arm64    # Raspberry Pi 4, 400, 5
./scripts/build.sh armv7    # Raspberry Pi 2, 3
./scripts/build.sh armv6    # Raspberry Pi Zero, 1
./scripts/build.sh native   # Current platform
```

Create release archives:
```bash
./scripts/build.sh release
```

### Deploying

Deploy to a Raspberry Pi over SSH:
```bash
REMOTE_HOST=raspberrypi.local ./scripts/deploy.sh deploy
```

With custom user and directory:
```bash
REMOTE_HOST=192.168.1.100 REMOTE_USER=pi REMOTE_DIR=/opt/mlb ./scripts/deploy.sh deploy
```

Other deployment commands:
```bash
REMOTE_HOST=raspberrypi.local ./scripts/deploy.sh status   # Check service status
REMOTE_HOST=raspberrypi.local ./scripts/deploy.sh logs     # View logs
REMOTE_HOST=raspberrypi.local ./scripts/deploy.sh restart  # Restart service
REMOTE_HOST=raspberrypi.local ./scripts/deploy.sh rollback # Rollback to previous version
```

## Build Scripts

### build.sh

Automated build script with cross-compilation support.

**Features:**
- Cross-compilation for ARM64, ARMv7, ARMv6
- Version injection from git tags
- Automated testing before build
- Release archive creation
- Multi-platform support

**Usage:**
```bash
./scripts/build.sh [target]

Targets:
  native        Build for current platform
  arm64         Build for ARM64 (Pi 4+)
  armv7         Build for ARMv7 (Pi 2/3)
  armv6         Build for ARMv6 (Pi Zero/1)
  all           Build all platforms (default)
  raspberry-pi  Same as 'all'
  release       Build all + create archives
```

**Environment Variables:**
- `VERSION`: Override version (default: git tag or "dev")
- `SKIP_TESTS`: Skip tests before building (default: false)

**Examples:**
```bash
# Build all platforms with tests
./scripts/build.sh all

# Build ARM64 only, skip tests
SKIP_TESTS=true ./scripts/build.sh arm64

# Build release with custom version
VERSION=1.2.3 ./scripts/build.sh release
```

### deploy.sh

Automated deployment to Raspberry Pi devices over SSH.

**Features:**
- Architecture auto-detection
- Systemd service creation
- Configuration deployment
- Automatic backups
- Rollback support
- Service management

**Usage:**
```bash
REMOTE_HOST=<host> ./scripts/deploy.sh [action]

Actions:
  deploy   Deploy to Raspberry Pi (default)
  rollback Rollback to previous version
  logs     Show recent logs
  status   Show service status
  restart  Restart the service
```

**Environment Variables:**
- `REMOTE_HOST`: Raspberry Pi hostname or IP (required)
- `REMOTE_USER`: SSH user (default: pi)
- `REMOTE_DIR`: Installation directory (default: /opt/mlb-scoreboard)

**Examples:**
```bash
# Deploy to Pi over SSH
REMOTE_HOST=raspberrypi.local ./scripts/deploy.sh deploy

# Deploy to specific IP with custom user
REMOTE_HOST=192.168.1.100 REMOTE_USER=myuser ./scripts/deploy.sh deploy

# Check deployment status
REMOTE_HOST=raspberrypi.local ./scripts/deploy.sh status

# View live logs
REMOTE_HOST=raspberrypi.local ./scripts/deploy.sh logs

# Rollback if something goes wrong
REMOTE_HOST=raspberrypi.local ./scripts/deploy.sh rollback
```

**What it does:**
1. Detects Raspberry Pi architecture
2. Stops existing service
3. Creates backup of current installation
4. Deploys binary and configuration
5. Creates/updates systemd service
6. Starts service and shows logs

## Docker Support

### Building Docker Image

```bash
cd docker
docker build -t mlb-scoreboard:latest -f Dockerfile ..
```

With build arguments:
```bash
docker build \
  --build-arg VERSION=1.0.0 \
  --build-arg COMMIT=$(git rev-parse --short HEAD) \
  --build-arg DATE=$(date -u +"%Y-%m-%dT%H:%M:%SZ") \
  -t mlb-scoreboard:1.0.0 \
  -f Dockerfile ..
```

### Running with Docker

Using docker-compose:
```bash
cd docker
docker-compose up -d
```

Manual run:
```bash
docker run -d \
  --name mlb-scoreboard \
  --restart unless-stopped \
  -v $(pwd)/configs:/app/config:ro \
  -v $(pwd)/logs:/app/logs \
  mlb-scoreboard:latest
```

### Docker Compose Configuration

Edit `docker/.env` (create if missing):
```bash
VERSION=1.0.0
LOG_LEVEL=info
TZ=America/New_York
```

Mount custom configuration:
```bash
# Create config directory
mkdir -p docker/config
cp configs/config.json docker/config/

# Start with docker-compose
cd docker && docker-compose up -d
```

## Raspberry Pi Image Creation

Create a custom Raspberry Pi OS image with MLB Scoreboard pre-installed.

**Prerequisites:**
- Root access (uses mount/losetup)
- 8GB+ free disk space
- Build completed (`./scripts/build.sh all`)

**Usage:**
```bash
sudo ./scripts/create-pi-image.sh
```

**Output:**
- Image: `images/mlb-scoreboard-pi-<version>.img.xz`
- Checksum: `images/mlb-scoreboard-pi-<version>.img.xz.sha256`

**Flash to SD card:**
```bash
# Using dd
sudo dd if=images/mlb-scoreboard-pi-1.0.0.img.xz of=/dev/sdX bs=4M status=progress

# Or use Raspberry Pi Imager with the .img.xz file
```

## Systemd Service

The deployment script automatically creates a systemd service. Manual setup:

```bash
# Copy service file
sudo cp scripts/mlb-scoreboard.service /etc/systemd/system/

# Reload systemd
sudo systemctl daemon-reload

# Enable service
sudo systemctl enable mlb-scoreboard

# Start service
sudo systemctl start mlb-scoreboard

# Check status
sudo systemctl status mlb-scoreboard

# View logs
sudo journalctl -u mlb-scoreboard -f
```

## Cross-Compilation Details

### Target Platforms

| Platform | GOARCH | GOARM | Devices |
|----------|--------|-------|---------|
| ARM64    | arm64  | -     | Pi 4, Pi 400, Pi 5 |
| ARMv7    | arm    | 7     | Pi 2, Pi 3 |
| ARMv6    | arm    | 6     | Pi Zero, Pi 1 |

### Build Flags

All builds include:
- Version from git tags
- Git commit hash
- Build timestamp
- Stripped symbols (-s -w)
- Static linking (no CGO)

### Binary Naming

- Native: `bin/mlb-scoreboard`
- ARM64: `bin/mlb-scoreboard-linux-arm64`
- ARMv7: `bin/mlb-scoreboard-linux-armv7`
- ARMv6: `bin/mlb-scoreboard-linux-armv6`

## Development Workflow

### 1. Local Development
```bash
# Run tests
make test

# Build native binary
./scripts/build.sh native

# Run locally
./bin/mlb-scoreboard --config configs/config.json
```

### 2. Build for Raspberry Pi
```bash
# Build all ARM platforms
./scripts/build.sh all
```

### 3. Deploy to Test Device
```bash
# Deploy to test Pi
REMOTE_HOST=test-pi.local ./scripts/deploy.sh deploy

# Check logs
REMOTE_HOST=test-pi.local ./scripts/deploy.sh logs
```

### 4. Create Release
```bash
# Tag release
git tag v1.0.0
git push --tags

# Build release
VERSION=1.0.0 ./scripts/build.sh release

# Archives created in bin/
ls -lh bin/*.tar.gz
```

### 5. Production Deployment
```bash
# Deploy to production Pi
REMOTE_HOST=prod-pi.local ./scripts/deploy.sh deploy

# Monitor
ssh pi@prod-pi.local 'sudo journalctl -u mlb-scoreboard -f'
```

## Troubleshooting

### Build Issues

**Go not found:**
```bash
# Install Go 1.21+
sudo apt-get update
sudo apt-get install golang-1.21
```

**Tests failing:**
```bash
# Skip tests temporarily
SKIP_TESTS=true ./scripts/build.sh all

# Or run tests separately
make test
```

### Deployment Issues

**SSH connection failed:**
```bash
# Test SSH connection
ssh pi@raspberrypi.local

# Check SSH keys
ssh-copy-id pi@raspberrypi.local
```

**Binary not found:**
```bash
# Ensure build completed
ls -lh bin/mlb-scoreboard-linux-*

# Build if missing
./scripts/build.sh all
```

**Service won't start:**
```bash
# Check service status
REMOTE_HOST=raspberrypi.local ./scripts/deploy.sh status

# View detailed logs
ssh pi@raspberrypi.local 'sudo journalctl -u mlb-scoreboard -n 50'

# Check configuration
ssh pi@raspberrypi.local 'cat /opt/mlb-scoreboard/config/config.json'
```

### Docker Issues

**Build fails:**
```bash
# Check Docker daemon
docker info

# Build with verbose output
docker build --progress=plain -f docker/Dockerfile .
```

**Container exits immediately:**
```bash
# Check logs
docker logs mlb-scoreboard

# Run interactively
docker run -it --rm mlb-scoreboard:latest /bin/sh
```

## Production Checklist

Before deploying to production:

- [ ] All tests passing (`make test`)
- [ ] Configuration validated
- [ ] Build successful for target platform
- [ ] Tested on test device
- [ ] Backup created automatically by deploy script
- [ ] Service starts successfully
- [ ] Logs show no errors
- [ ] Scoreboard displays correctly
- [ ] Service enabled for auto-start
- [ ] Monitoring configured

## Security Considerations

The deployment includes security hardening:
- Non-root user execution
- Systemd security features (NoNewPrivileges, PrivateTmp, ProtectSystem)
- Read-only configuration mounts
- Resource limits
- Automatic service restart

## Support

For issues with build/deployment:
1. Check logs: `sudo journalctl -u mlb-scoreboard`
2. Verify configuration: `cat /opt/mlb-scoreboard/config/config.json`
3. Check service: `sudo systemctl status mlb-scoreboard`
4. Open GitHub issue with logs and system info
