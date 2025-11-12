# Deployment Quick Reference

## Build

```bash
# All platforms
make build-all

# Specific platform
make build-arm64    # Pi 4, 400, 5
make build-armv7    # Pi 2, 3
make build-armv6    # Pi Zero, 1

# Release packages
make build-release
```

## Deploy

```bash
# Deploy to Raspberry Pi
REMOTE_HOST=raspberrypi.local make deploy

# Check status
REMOTE_HOST=raspberrypi.local make deploy-status

# View logs
REMOTE_HOST=raspberrypi.local make deploy-logs
```

## Docker

```bash
# Build image
make docker-build

# Run with docker-compose
make docker-compose-up

# Stop
make docker-compose-down
```

## Manual Scripts

```bash
# Build
./scripts/build.sh [native|arm64|armv7|armv6|all|release]

# Deploy
REMOTE_HOST=<host> ./scripts/deploy.sh [deploy|rollback|logs|status|restart]

# Create Pi Image
sudo ./scripts/create-pi-image.sh
```

## Environment Variables

- `REMOTE_HOST`: Target Raspberry Pi (required for deploy)
- `REMOTE_USER`: SSH user (default: pi)
- `REMOTE_DIR`: Install directory (default: /opt/mlb-scoreboard)
- `VERSION`: Override version (default: git tag or "dev")
- `SKIP_TESTS`: Skip tests during build (default: false)

## Service Management (on Pi)

```bash
# Status
sudo systemctl status mlb-scoreboard

# Logs
sudo journalctl -u mlb-scoreboard -f

# Restart
sudo systemctl restart mlb-scoreboard

# Stop
sudo systemctl stop mlb-scoreboard

# Disable auto-start
sudo systemctl disable mlb-scoreboard
```

## Configuration (on Pi)

```bash
# Edit config
sudo nano /opt/mlb-scoreboard/config/config.json

# Restart to apply
sudo systemctl restart mlb-scoreboard
```

## Troubleshooting

```bash
# Check binary
ls -lh bin/mlb-scoreboard-*

# Test SSH
ssh pi@raspberrypi.local

# View service logs
REMOTE_HOST=raspberrypi.local make deploy-logs

# Rollback
REMOTE_HOST=raspberrypi.local ./scripts/deploy.sh rollback
```
