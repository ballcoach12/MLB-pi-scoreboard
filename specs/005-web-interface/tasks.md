# Tasks: 005 Web Configuration & LED Matrix Emulation Interface

## Dependency Graph (User Story Order)

1. US1 Secure Access (P1)
2. US2 Pixel-Perfect Emulation (P1) (depends on auth for protected view)
3. US3 Standalone Dev Emulation Mode (P2) (can largely parallel US2 after frame publisher core)
4. US4 Configuration Management (P2)
5. US5 Mode Switching & Control (P2) (depends on configuration base)
6. US6 System Status & Diagnostics (P3) (consumes sessions, emulation, config, mode)

## Parallel Execution Examples

- Auth local password hashing + OAuth callback handler ([P])
- Emulation frame struct + WebSocket hub ([P])
- Configuration REST handlers + backup/restore handlers ([P])
- Diagnostics collector + status endpoint ([P])

## Phase 1: Setup

- [x] T001 Create `internal/web` directory skeleton (auth/, ws/, http/, emulator/, configapi/, modeapi/, diagapi/, backup/) paths
- [x] T002 Add `--emulate`, `--matrix-size`, `--web-port` flags parsing in `cmd/scoreboard/main.go`
- [x] T003 Introduce `internal/web/http/server.go` with basic net/http mux and graceful shutdown hooks
- [x] T004 Add placeholder logger integration in `internal/web/http/middleware.go`
- [x] T005 Initialize static asset embed structure `internal/web/assets/embed.go` (WASM placeholder)

## Phase 2: Foundational

- [x] T006 Implement `internal/web/auth/password.go` (bcrypt hash/verify helpers)
- [x] T007 Implement `internal/web/auth/session_store.go` (in-memory sessions map + expiry logic)
- [x] T008 Implement `internal/web/auth/csrf.go` CSRF token generator/validator
- [x] T009 Implement `internal/web/emulator/frame.go` (DisplayFrame struct + encoder JSON)
- [x] T010 Implement `internal/web/emulator/publisher.go` (fan-out hub interface)
- [x] T011 Implement `internal/web/ws/upgrade.go` (WebSocket upgrade + ping/pong)
- [ ] T012 Implement `internal/web/backup/format.go` (BackupSnapshot serialization + checksum)
- [ ] T013 Implement `internal/web/diag/collector.go` system metrics collector
- [ ] T014 Implement `internal/web/mode/state.go` (ModeState struct + transitions)
- [x] T015 Implement `internal/web/config/model.go` (ConfigurationSet struct + validation helpers)

## Phase 3: User Story 1 - Secure Access to Web Interface (P1)

Goal: Authenticated access via local creds or Google OAuth.
Independent Test: Start server; unauthenticated access denied; perform local login; perform OAuth login simulation; confirm session cookie issued.

- [ ] T016 [US1] Implement local login handler `internal/web/auth/handlers_login.go`
- [ ] T017 [US1] Implement logout handler `internal/web/auth/handlers_logout.go`
- [ ] T018 [US1] Implement session info endpoint `internal/web/auth/handlers_session_me.go`
- [ ] T019 [US1] Implement OAuth start handler `internal/web/auth/handlers_oauth_start.go`
- [ ] T020 [US1] Implement OAuth callback handler `internal/web/auth/handlers_oauth_callback.go`
- [ ] T021 [US1] Add auth middleware `internal/web/auth/middleware.go` (session validation, attach user)
- [ ] T022 [US1] Add audit logging for login attempts `internal/web/auth/audit.go`
- [ ] T023 [US1] Add rate limit logic for failed attempts `internal/web/auth/rate_limit.go`

## Phase 4: User Story 2 - Pixel-Perfect LED Matrix Emulation (P1)

Goal: Authenticated users view pixel-perfect real-time emulation.
Independent Test: After login, open emulation page; frames update <3s; connection status changes when network interrupted.

- [x] T024 [US2] Implement frame subscription hub wiring `internal/web/emulator/hub.go`
- [x] T025 [US2] Implement WebSocket frame stream endpoint `internal/web/ws/handlers_frames_stream.go`
- [x] T026 [US2] Implement frame publisher integration with existing render loop `internal/web/emulator/integration.go`
- [ ] T027 [US2] Implement connection status indicator protocol (ping/pong + status messages) `internal/web/ws/status.go`
- [ ] T028 [US2] Add browser client tracking `internal/web/emulator/clients.go`
- [ ] T029 [US2] Implement WASM canvas renderer (placeholder) `internal/web/assets/renderer_wasm.go`
- [ ] T030 [US2] Implement JSON frame encoding performance baseline test `tests/integration/web/frame_encoding_test.go`
- [ ] T031 [US2] Implement reconnection backoff algorithm `internal/web/ws/reconnect.go`

## Phase 5: User Story 3 - Standalone Development Emulation Mode (P2)

Goal: Launch with `--emulate` flag, auto browser open, matrix size selection.
Independent Test: Run with flags; browser auto-opens (non-headless); correct matrix dimensions; restart shows updated frames.

- [x] T032 [US3] Implement flag parsing & emulation mode activation `cmd/scoreboard/emulate_flags.go`
- [x] T033 [US3] Implement matrix size parser `internal/web/emulator/matrix_size.go`
- [x] T034 [US3] Implement auto browser launch `internal/web/emulator/launch_browser.go`
- [x] T035 [US3] Implement emulation session lifecycle `internal/web/emulator/session.go`
- [x] T036 [US3] Add indicator for emulation vs physical `internal/web/emulator/mode_indicator.go`
- [x] T037 [US3] Add startup log output with URL `internal/web/emulator/startup_log.go`

## Phase 6: User Story 4 - Configuration Management (P2)

Goal: Modify preferences, display modes, timing, API configurations.
Independent Test: Update config via endpoint; verify validation; changes persist across restart.

- [x] T038 [US4] Implement config GET handler `internal/web/config/handlers_get.go`
- [x] T039 [US4] Implement config PUT handler with validation `internal/web/config/handlers_put.go`
- [x] T040 [US4] Redact sensitive fields for viewer role `internal/web/config/redact.go`
- [x] T041 [US4] Implement config persistence integration `internal/web/config/persistence.go`
- [x] T042 [US4] Add audit logging for config updates `internal/web/config/audit.go`
- [x] T062 [US4] Create `internal/web/assets/config.html` with configuration form
- [x] T063 [US4] Implement JS logic to fetch and populate config form
- [x] T064 [US4] Implement JS logic to save configuration updates
- [x] T065 [US4] Add navigation between Emulator and Config pages

## Phase 7: User Story 5 - Mode Switching & Control (P2)

Goal: Switch between display modes; reflect on physical + emulation.
Independent Test: POST mode change; observe mode update on hardware and emulation clients.

- [ ] T043 [US5] Implement mode GET handler `internal/web/mode/handlers_get.go`
- [ ] T044 [US5] Implement mode POST switch handler `internal/web/mode/handlers_post.go`
- [ ] T045 [US5] Integrate mode changes with existing renderer service `internal/web/mode/integration_renderer.go`
- [ ] T046 [US5] Audit log mode switches `internal/web/mode/audit.go`

## Phase 8: User Story 6 - System Status & Diagnostics (P3)

Goal: Show network/API health, display status, logs, performance metrics.
Independent Test: Access diagnostics; verify uptime, active sessions, emulation client count, CPU/memory metrics.

- [ ] T047 [US6] Implement diagnostics status GET handler `internal/web/diag/handlers_status.go`
- [ ] T048 [US6] Implement health metrics aggregation `internal/web/diag/aggregate.go`
- [ ] T049 [US6] Implement error log retrieval (bounded) `internal/web/diag/logs.go`
- [ ] T050 [US6] Add performance snapshot collection `internal/web/diag/perf_snapshot.go`

## Phase 9: Backup & Restore (Cross-cutting FR-018)

Goal: Create and restore configuration backups.
Independent Test: Create backup; file exists with checksum; restore applies configuration.

- [ ] T051 Implement backups list handler `internal/web/backup/handlers_list.go`
- [ ] T052 Implement backup create handler `internal/web/backup/handlers_create.go`
- [ ] T053 Implement backup restore handler `internal/web/backup/handlers_restore.go`
- [ ] T054 Add backup audit log entries `internal/web/backup/audit.go`

## Phase 10: Polish & Cross-Cutting

- [ ] T055 Add structured logging correlation IDs `internal/web/http/logging.go`
- [ ] T056 Add gzip compression middleware `internal/web/http/compress.go`
- [ ] T057 Add security headers middleware `internal/web/http/security_headers.go`
- [ ] T058 Add responsive CSS asset placeholder `internal/web/assets/css_responsive.go`
- [ ] T059 Add viewer role restrictions middleware `internal/web/auth/role_middleware.go`
- [ ] T060 Optimize frame encoding (bench test) `tests/integration/web/frame_benchmark_test.go`
- [ ] T061 Add graceful shutdown tests `tests/integration/web/shutdown_test.go`

## Implementation Strategy (MVP)

MVP Scope: Complete Phases 1–3 (Secure Access + Pixel-Perfect Emulation + minimal standalone flag). Defer Configuration, Mode Control, Diagnostics, Backup, and polish until core monitoring is stable.

## Validation

Each user story phase ends with an independently testable endpoint or WebSocket. Tests listed are minimal to validate encoding, reconnection, and shutdown.

## Task Counts

- Total Tasks: 61
- US1: 8 tasks
- US2: 8 tasks
- US3: 6 tasks
- US4: 5 tasks
- US5: 4 tasks
- US6: 4 tasks
- Backup Phase: 4 tasks
- Setup + Foundational + Polish: 22 tasks combined

## Parallel Opportunities

Marked with [P] in future refinement (currently none explicitly flagged; many foundational tasks can run in parallel: T006–T015, T024–T031).
