# Implementation Plan: 005 Web Configuration & LED Matrix Emulation Interface

**Branch**: `001-mlb-led-scoreboard` | **Date**: 2025-11-08 | **Spec**: `/specs/005-web-interface/spec.md`
**Input**: Feature specification from `/specs/005-web-interface/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Implement a secure, OAuth/local-auth protected web interface that provides: (1) authentication & session management, (2) pixel‑perfect real‑time LED matrix emulation (browser WASM + WebSocket transport) for monitoring and development, (3) configuration management (team preferences, modes, timing, API keys), (4) mode switching & control, (5) diagnostics & status, and (6) standalone developer emulation via `--emulate` / `--matrix-size` flags. Technical approach will leverage existing Go codebase, add a lightweight embedded HTTP/WebSocket server, a WASM build of display rendering using Ebitengine (subject to feasibility confirmation), and structured REST/JSON endpoints plus a static SPA (framework TBD) with responsive layout.

## Technical Context

**Language/Version**: Go 1.21+ (existing project)  
**Primary Dependencies**: 
- HTTP/Router: NEEDS CLARIFICATION (net/http only vs chi vs echo)  
- WebSocket: gorilla/websocket (de facto, but maintenance status check) OR x/net/websocket (NEEDS CLARIFICATION)  
- WASM Rendering: Ebitengine (as required by spec)  
- Auth (OAuth Google): NEEDS CLARIFICATION (golang.org/x/oauth2 vs dedicated lib)  
- Password auth: bcrypt (golang.org/x/crypto/bcrypt)  
**Storage**: Local JSON / existing config system for preferences; sessions in memory (initial), optional persistent token store NEEDS CLARIFICATION  
**Testing**: Go testing framework + added integration tests for WebSocket, auth flows, and config changes; headless WASM tests NEEDS CLARIFICATION  
**Target Platform**: Raspberry Pi (Linux ARM) + Browser (WASM)  
**Project Type**: Single monorepo with internal packages; add web subpackages  
**Performance Goals**: 
- Emulation frame latency < 200ms server→browser typical, < 3s worst-case sync (SC-002)  
- Support 10 concurrent browser sessions with negligible CPU impact (<15% additional load) NEEDS CLARIFICATION  
**Constraints**: Limited Pi resources (memory & CPU); minimize allocations in render path; avoid blocking game data pipelines  
**Scale/Scope**: Single device, low concurrency (<10 concurrent UI users); future remote access considerations (reverse proxy) NEEDS CLARIFICATION  

### Subsystems
1. Auth Layer (OAuth + local)  
2. Session Management & CSRF (if forms) NEEDS CLARIFICATION  
3. Emulation Frame Publisher (fan-out to WebSocket clients)  
4. WASM Frontend (canvas pixel renderer + connection status UI)  
5. Configuration API (CRUD-like semantics on existing config service)  
6. Mode Control API  
7. Diagnostics/Health API  
8. Backup/Restore API (config snapshot)  

### Open Questions / NEEDS CLARIFICATION
1. Router choice (net/http minimal vs third-party)  
2. OAuth credential provisioning & secret storage strategy  
3. Session storage persistence (in-memory only vs file-backed)  
4. CSRF protection requirement for non-GET endpoints  
5. Password policy (complexity, rotation?)  
6. Logging format for web layer (structured? existing logger integration details)  
7. Frame transport format (raw binary vs base64 PNG vs JSON array of RGB)  
8. Frame rate target (send only diffs vs full frames)  
9. Access control granularity (admin vs read-only roles)  
10. Backup file format (JSON schema versioning)  
11. Browser caching strategy for WASM & static assets  
12. Compression (enable gzip/br?)  
13. TLS termination approach (reverse proxy vs embedded self-signed)  
14. Automatic browser launch on headless Pi? (fallback behavior)  
15. Handling simultaneous physical LED + emulation timing conflicts  

### Assumptions (Until Resolved)
- Use `net/http` + small middleware set for simplicity.  
- Use gorilla/websocket unless maintenance risk is confirmed high.  
- Full frame JSON (array of ints or hex) initially; optimize diffing later.  
- Single admin role; add RBAC later if needed.  
- In-memory sessions acceptable for first release.  
- Config backup = versioned JSON file under `config/backup/`.  

### Risks
- Performance of JSON frame serialization (may need binary proto later).  
- WASM build size & load time on slower networks.  
- OAuth complexity (network unavailable) → fallback local auth path.  
- Reconnection storms if many clients drop simultaneously (need jitter).  

### Mitigations
- Abstract frame encoder interface.  
- Lazy-load heavy assets.  
- Backoff with jitter in reconnect logic.  
- Health endpoint consumed by diagnostics page & external probes.  

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

Constitution file is placeholder; no concrete principles enumerated. After Phase 1 design: All technical choices documented in `research.md`; no unresolved NEEDS CLARIFICATION remain that block implementation. Proceed with provisional PASS. Future amendment required when constitution gains concrete principles (security, test-first, observability) to retro-check compliance.

## Project Structure

### Documentation (this feature)

```text
specs/[###-feature]/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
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
internal/
  api/ (existing MLB/weather/rss)
  web/
    auth/
    ws/
    http/
    emulator/   (frame encoding, publisher)
    assets/     (static embedded WASM + JS)
    configapi/
    modeapi/
    diagapi/
    backup/
cmd/
  scoreboard/ (add flags --emulate, --matrix-size, --web-port)
  ...
specs/005-web-interface/
  plan.md
  research.md
  data-model.md
  contracts/
  quickstart.md
tests/
  integration/web/
  unit/web/
```

**Structure Decision**: Extend existing `internal/` with `web` domain folder grouping cohesive subpackages (auth, ws, emulator, api facets). Keeps monolithic simplicity while enforcing separation of concerns. Tests organized under existing test layout with web-specific directories.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| None (pending constitution finalization) | N/A | N/A |
