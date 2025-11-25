# Quickstart: Web Configuration & LED Matrix Emulation (005)

This guide shows how to run the secured web interface and the pixel‑perfect browser emulation, and how to use standalone developer emulation.

## Prerequisites
- Go 1.21+
- Network access to the device (LAN)
- (Optional) Google OAuth Client ID/Secret if enabling OAuth

## Run: Full Web Interface
1. Build or run scoreboard with web interface enabled (served by the main process)
2. Browse to http://<device-ip>:8080
3. Authenticate via Google OAuth or local credentials (admin user initially created)

Notes:
- Sessions use secure cookies; logout via the UI
- Diagnostics page shows system health and emulation client count

## Run: Standalone Developer Emulation
Start with flags:
- `--emulate` to enable emulation publisher & serve the emulator UI
- `--matrix-size=64x32` (supported: 32x32, 64x32, 64x64; default 64x32)
- `--web-port=8080` (override as needed)

Behavior:
- On systems with GUI, the default browser auto-opens pointing to the emulator URL
- On headless systems, URL is logged and no browser launch occurs

## Browser Emulation
- Connects via WebSocket to `/frames/stream`
- Shows connection state: connected / reconnecting / offline
- Reconnect with exponential backoff and jitter (1s..30s)
- Scales canvas while preserving pixel boundaries

## Configuration via API
- GET/PUT `/config` for reading and updating settings
- POST `/mode` to switch between live/offseason/stats/demo
- Backup/restore using `/backups` endpoints

## Security
- Google OAuth via `golang.org/x/oauth2` (configure client ID/secret)
- Local auth with bcrypt hashed passwords (admin + viewer roles)
- CSRF tokens for state-changing requests

## Troubleshooting
- If frames do not appear, verify WebSocket is reachable and auth session is valid
- On slow networks, WASM may take a few seconds to load; refresh after first load
- Check device logs for errors in OAuth callback or frame publisher
