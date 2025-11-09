# Research: 005 Web Configuration & LED Matrix Emulation

Date: 2025-11-08 | Branch: 001-mlb-led-scoreboard

## Unknowns Resolved (from Technical Context)

### 1) Router choice (net/http vs chi/echo)
- Decision: Use net/http + minimal middleware
- Rationale: Keep dependencies small on Raspberry Pi; existing code already uses stdlib patterns
- Alternatives: chi (lightweight, nice middlewares), echo (batteries included). Rejected to minimize footprint and ease WASM/hardening alignment

### 2) WebSocket library
- Decision: gorilla/websocket
- Rationale: Mature and widely used; straightforward drop-in; supports ping/pong and subprotocols
- Alternatives: x/net/websocket (lower-level), nhooyr.io/websocket (modern). Could revisit nhooyr if gorilla maintenance becomes concern

### 3) OAuth Google implementation
- Decision: golang.org/x/oauth2 with google endpoints
- Rationale: Official, well-documented; avoids heavy frameworks
- Alternatives: Third-party auth suites. Rejected for simplicity and control

### 4) Session storage & persistence
- Decision: In-memory session store with HMAC-signed secure cookies; optional file-backed secret for signing key
- Rationale: Single-device scope; low concurrency. Persistent datastore not required initially
- Alternatives: Redis/sqlite. Rejected initially; could add later for multi-device scale

### 5) CSRF protection
- Decision: Enable CSRF tokens for state-changing POST/PUT/DELETE in web UI; exempt pure API token flows
- Rationale: Defense-in-depth when hosting behind LAN or reverse proxy
- Alternatives: Skip CSRF (not recommended). Rejected for security baseline

### 6) Password policy (local auth)
- Decision: Minimum 12 chars; bcrypt cost 12; account lockout after 5 failed attempts; password reset via device console-only for MVP
- Rationale: Reasonable security defaults without external email infra
- Alternatives: Weaker policies. Rejected

### 7) Frame transport format (server→browser)
- Decision: JSON-encoded RGB bytes (array of uint8 triplets) per frame; include matrix width/height and timestamp; gzip on wire
- Rationale: Simplicity to implement in Go+JS; debuggable. Optimize to binary or diff later if needed
- Alternatives: PNG base64 (larger, extra encode step), custom binary (faster but more work). Plan future binary optimization behind interface

### 8) Frame cadence & diffing
- Decision: Event-driven push at content updates; throttle to 15fps max; no diffing initially
- Rationale: Keeps CPU low on Pi; respects SC-002 3s update while enabling smooth animations
- Alternatives: Full 60fps or diff-frames. Defer until profiling shows need

### 9) Access control granularity
- Decision: Two roles: admin (full) and viewer (read-only). Default admin on device setup; viewers can be added
- Rationale: Covers remote monitoring scenario safely
- Alternatives: Fine-grained RBAC. Defer

### 10) Backup file format
- Decision: JSON with schema version field {"version":"1","createdAt":"...","data":{...}}
- Rationale: Easy migration path and human-readable
- Alternatives: Binary. Rejected for now

### 11) Browser caching & compression
- Decision: Strong ETags + cache-control for static assets (WASM/JS/CSS); enable gzip/br if available
- Rationale: Faster loads, meets SC-007/SC-015

### 12) TLS termination
- Decision: Assume LAN with reverse proxy (nginx/traefik) terminating TLS; device serves HTTP locally
- Rationale: Simpler device setup; users can opt-in to TLS later
- Alternatives: Embedded TLS. Defer

### 13) Headless device behavior
- Decision: If no GUI detected, log URL instead of auto-opening browser
- Rationale: Avoid failing on headless Pi

### 14) Physical + emulation timing
- Decision: Emulation subscribes to the same render frames; no timing change to physical display; publisher fans out to WS clients
- Rationale: Zero interference with hardware mode

## Best Practices (Technology Choices)
- Secure cookies (HttpOnly, SameSite=Lax, Secure when behind TLS)
- Input validation for all config updates; explicit allow-list per setting
- Structured logging with correlation IDs for each web request and WS session
- Health and readiness endpoints for diagnostics page
- Backoff with jitter for reconnect (1s..30s)

## Alternatives Considered (Summary)
- JSON vs Binary frames → Start JSON for simplicity; interface allows future binary
- Router frameworks → Start stdlib; can migrate if complexity grows
- OAuth libraries → Use x/oauth2 for minimalism

## Open Items (tracked)
- Binary frame encoder POC after MVP
- Multi-user persistent session store if demand grows
- Optional local TLS enablement
