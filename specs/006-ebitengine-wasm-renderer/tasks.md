# Tasks: Ebitengine WASM Renderer (006-ebitengine-wasm-renderer)

**Input**: `/specs/006-ebitengine-wasm-renderer/plan.md`, `/specs/006-ebitengine-wasm-renderer/spec.md`

This file contains a complete task breakdown for all three phases (Phase 0 Research, Phase 1 Design & Contracts, Phase 2 Implementation). Tasks are grouped by phase and by user story. Each task follows the required checklist format:

Format: `- [ ] [TaskID] [P?] [Story?] Description (file path)`

Legend:

- [P] = Can run in parallel with other tasks (no write conflicts)
- Story labels: US1..US6 map to user stories in `spec.md`

---

## Phase 0 — Research (blocking for Phase 1)

Goal: Resolve NEEDS CLARIFICATION items in `plan.md` and produce `research.md`.

- [ ] T000 [US0] Create `/specs/006-ebitengine-wasm-renderer/research.md` and outline research plan (resolve NEEDS_CLARIFICATION #1..#10) (`/workspace/specs/006-ebitengine-wasm-renderer/research.md`)
- [ ] T001 [P] [US0] Perform Ebitengine + TinyGo feasibility: measure compiled WASM size for a minimal Ebitengine app and document results in `research.md` (`/workspace/specs/006-ebitengine-wasm-renderer/research.md`)
- [ ] T002 [P] [US0] Research and document bitmap font embedding strategies and tradeoffs (font size, storage format, glyph packing) (`/workspace/specs/006-ebitengine-wasm-renderer/research.md`)
- [ ] T003 [P] [US0] Measure browser WebAssembly heap/runtime limits across target browsers and note implications (`/workspace/specs/006-ebitengine-wasm-renderer/research.md`)
- [ ] T004 [P] [US0] Design and validate binary WebSocket frame layout (header fields, endianness, metadata) and include sample packets (`/workspace/specs/006-ebitengine-wasm-renderer/research.md`)
- [ ] T005 [P] [US0] Prototype text crawl timing approaches: server-driven frames vs client-side interpolation; record latency and smoothness tradeoffs (`/workspace/specs/006-ebitengine-wasm-renderer/research.md`)
- [ ] T006 [P] [US0] Evaluate status overlay rendering options (Ebitengine-rendered vs HTML/CSS) and document accessibility/visual tradeoffs (`/workspace/specs/006-ebitengine-wasm-renderer/research.md`)
- [ ] T007 [P] [US0] Investigate multi-tab synchronization approaches (SharedWorker, BroadcastChannel, or individual sockets) and recommend approach (`/workspace/specs/006-ebitengine-wasm-renderer/research.md`)
- [ ] T008 [P] [US0] Design TinyGo build pipeline and compile-time flags for size/performance; test gzip vs Brotli compression results (`/workspace/specs/006-ebitengine-wasm-renderer/research.md`)
- [ ] T009 [P] [US0] Research WASM debugging options (source maps, panic handling, logging) and recommended CI steps (`/workspace/specs/006-ebitengine-wasm-renderer/research.md`)
- [ ] T010 [P] [US0] Produce final `research.md` with clear PASS/FAIL criteria for each NEEDS_CLARIFICATION item and list next actions for Phase 1 (`/workspace/specs/006-ebitengine-wasm-renderer/research.md`)

---

## Phase 1 — Design & Contracts (blocking for Phase 2)

Goal: Produce `data-model.md`, contract documents and `quickstart.md` as specified in `plan.md`.

- [ ] T101 [US0] Create `/specs/006-ebitengine-wasm-renderer/data-model.md` documenting entities, types, and state machines from `spec.md` (`/workspace/specs/006-ebitengine-wasm-renderer/data-model.md`)
- [ ] T102 [US1] Create `/specs/006-ebitengine-wasm-renderer/contracts/websocket-protocol.md` with message types, example byte sequences, handshake, error codes (`/workspace/specs/006-ebitengine-wasm-renderer/contracts/websocket-protocol.md`)
- [ ] T103 [US1] Create `/specs/006-ebitengine-wasm-renderer/contracts/frame-encoding.md` specifying header layout, full-frame vs delta-frame formats, compression options and examples (`/workspace/specs/006-ebitengine-wasm-renderer/contracts/frame-encoding.md`)
- [ ] T104 [US1] Create `/specs/006-ebitengine-wasm-renderer/contracts/renderer-api.md` documenting Ebitengine init, lifecycle, public methods, config struct and callbacks (`/workspace/specs/006-ebitengine-wasm-renderer/contracts/renderer-api.md`)
- [ ] T105 [US1] Create `/specs/006-ebitengine-wasm-renderer/contracts/font-rendering.md` with bitmap glyph format, packing, and text layout rules for crawl engine (`/workspace/specs/006-ebitengine-wasm-renderer/contracts/font-rendering.md`)
- [ ] T106 [US3] Create `/specs/006-ebitengine-wasm-renderer/contracts/status-ui.md` specifying status overlay visuals, size, placement and state-to-visual mapping (`/workspace/specs/006-ebitengine-wasm-renderer/contracts/status-ui.md`)
- [ ] T107 [US0] Create `/specs/006-ebitengine-wasm-renderer/contracts/build-deployment.md` describing TinyGo commands, flags, CI steps, and compression pipeline (`/workspace/specs/006-ebitengine-wasm-renderer/contracts/build-deployment.md`)
- [ ] T108 [US0] Create `/specs/006-ebitengine-wasm-renderer/contracts/testing.md` describing unit/integration tests, visual regression approach, and browser matrix (`/workspace/specs/006-ebitengine-wasm-renderer/contracts/testing.md`)
- [ ] T109 [US0] Write `/specs/006-ebitengine-wasm-renderer/quickstart.md` with developer setup, build and debug steps (TinyGo, running in local dev server) (`/workspace/specs/006-ebitengine-wasm-renderer/quickstart.md`)
- [ ] T110 [P] [US0] Run a contract review: ensure all contracts reference `research.md` findings and pass the Phase 1 checklist (`/workspace/specs/006-ebitengine-wasm-renderer/contracts/`)

---

## Phase 2 — Implementation (Setup → Foundational → User Stories → Polish)

Goal: Implement the WASM renderer, WebSocket client, crawl engine and the build/test pipeline. Deliver incremental MVPs (see MVP section below).

### Phase 2A — Setup (project & build infra)

- [ ] T200 [P] [US0] Create source directories per `plan.md`: `internal/web/wasm/renderer`, `internal/web/wasm/websocket`, `internal/web/wasm/fonts`, `scripts/` (`/workspace/internal/web/wasm/`)
- [ ] T201 [P] [US0] Add placeholder `internal/web/wasm/main.go` with TinyGo-compatible `main` and minimal Ebitengine init stub (`/workspace/internal/web/wasm/main.go`)
- [ ] T202 [P] [US0] Add `scripts/build-wasm.sh` that runs the TinyGo compile command and emits `/internal/web/static/wasm/renderer.wasm` (`/workspace/scripts/build-wasm.sh`)
- [ ] T203 [P] [US0] Add `scripts/serve-wasm.sh` local dev server to serve `internal/web/static/wasm/` and provide quick manual smoke test (`/workspace/scripts/serve-wasm.sh`)
- [ ] T204 [P] [US0] Add minimal `internal/web/static/wasm/index.html` and `wasm_exec.js` loader scaffolding (`/workspace/internal/web/static/wasm/index.html`)
- [ ] T205 [P] [US0] Configure CI job (Makefile entry or `.github/workflows/wasm-build.yml`) that runs `scripts/build-wasm.sh` and fails if WASM > 3 MB uncompressed (`/workspace/.github/workflows/wasm-build.yml`)

### Phase 2B — Foundational (core infra that blocks user stories)

- [ ] T300 [US1] Implement `internal/web/wasm/renderer/engine.go` Ebitengine game loop skeleton and frame dispatch pipeline (`/workspace/internal/web/wasm/renderer/engine.go`)
- [ ] T301 [US1] Implement `internal/web/wasm/renderer/pixels.go` pixel buffer and helper methods for writing RGB values and flipping buffers (`/workspace/internal/web/wasm/renderer/pixels.go`)
- [ ] T302 [US1] Implement `internal/web/wasm/websocket/client.go` WebSocket connection manager with binary message handling entry points (`/workspace/internal/web/wasm/websocket/client.go`)
- [ ] T303 [US1] Implement `internal/web/wasm/websocket/protocol.go` decoder for the binary frame protocol defined in `contracts/frame-encoding.md` (`/workspace/internal/web/wasm/websocket/protocol.go`)
- [ ] T304 [US3] Implement `internal/web/wasm/websocket/reconnect.go` reconnection logic with exponential backoff (1s,2s,4s,8s,16s, cap 30s) and status callbacks (`/workspace/internal/web/wasm/websocket/reconnect.go`)
- [ ] T305 [US1] Add `internal/web/wasm/fonts/embedded.go` placeholder for bitmap font embedding and loader API (`/workspace/internal/web/wasm/fonts/embedded.go`)
- [ ] T306 [P] [US0] Add basic logging and debug mode hooks inside WASM module for timing and error visibility (`/workspace/internal/web/wasm/renderer/debug.go`)
- [ ] T307 [US0] Add unit tests for protocol encoder/decoder in `tests/wasm/protocol_test.go` (`/workspace/tests/wasm/protocol_test.go`)

### Phase 2C — User Stories Implementation (priority order)

User Story mapping (from `spec.md`):

- US1: Pixel-Perfect LED Matrix Rendering (P1)
- US2: Real-Time WebSocket Frame Updates (P1)
- US3: Automatic WebSocket Reconnection (P1)
- US4: Cross-Browser Compatibility (P2)
- US5: Efficient Development & Testing Workflow (P2)
- US6: Responsive Display Scaling (P3)

#### US1 — Pixel-Perfect LED Matrix Rendering (P1)

- [ ] T400 [US1] Implement `internal/web/wasm/renderer/pixels_test.go` unit tests comparing reference frame buffers to rendered pixel output (`/workspace/internal/web/wasm/renderer/pixels_test.go`)
- [ ] T401 [US1] Implement `internal/web/wasm/renderer/renderer.go` rendering pipeline that copies pixel buffer to Ebitengine image and draws to screen (`/workspace/internal/web/wasm/renderer/renderer.go`)
- [ ] T402 [US1] Implement full-frame application path: receive binary frame → decode → write into pixel buffer → present frame (`/workspace/internal/web/wasm/websocket/flow_integration.md`)
- [ ] T403 [US1] Add visual regression test harness using headless browser snapshot comparisons for 32x32 and 64x32 frames (`/workspace/tests/wasm/integration_test.go`)

#### US2 — Real-Time WebSocket Frame Updates (P1)

- [ ] T500 [US2] Implement WebSocket message handler that accepts binary frames and triggers render update (`/workspace/internal/web/wasm/websocket/handler.go`)
- [ ] T501 [US2] Implement event-driven change detection: pixel-level hash or region-tracking module to avoid redundant renders (`/workspace/internal/web/wasm/renderer/change_detector.go`)
- [ ] T502 [US2] Add integration test that sends sample `fixtures/frames.bin` messages over a test WebSocket server and asserts correct pixel output (`/workspace/tests/wasm/frames_integration_test.go`)
- [ ] T503 [US2] Implement client-side frame queue with size-limiting and drop policy to handle bursts (`/workspace/internal/web/wasm/websocket/queue.go`)

#### US3 — Automatic WebSocket Reconnection (P1)

- [ ] T600 [US3] Implement reconnection state machine and UI callbacks in `reconnect.go` (`/workspace/internal/web/wasm/websocket/reconnect.go`)
- [ ] T601 [US3] Implement connection status overlay rendering in `internal/web/wasm/renderer/status.go` following `contracts/status-ui.md` (`/workspace/internal/web/wasm/renderer/status.go`)
- [ ] T602 [US3] Add tests for reconnection timing logic (simulated network failures) in `tests/wasm/reconnect_test.go` (`/workspace/tests/wasm/reconnect_test.go`)
- [ ] T603 [US3] Wire status updates to host page code so host can show fallback messaging if WASM is not available (`/workspace/internal/web/static/wasm/index.html`)

#### US4 — Cross-Browser Compatibility (P2)

- [ ] T700 [P] [US4] Run cross-browser smoke tests (Chrome, Firefox, Safari, Edge) with headless runners and record issues (`/workspace/tests/wasm/browser_matrix_report.md`)
- [ ] T701 [US4] Implement browser-specific workarounds discovered during research (e.g., heap flags, event loop differences) (`/workspace/internal/web/wasm/browser_compat/`)
- [ ] T702 [US4] Add CI job that runs the headless browser matrix against `internal/web/static/wasm/index.html` (`/workspace/.github/workflows/wasm-browser-tests.yml`)

#### US5 — Efficient Development & Testing Workflow (P2)

- [ ] T800 [P] [US5] Implement `Makefile` or `mage` targets: `make wasm:build`, `make wasm:serve`, `make wasm:test` (`/workspace/Makefile`)
- [ ] T801 [US5] Add quick integration entrypoint `cmd/wasm-dev/main.go` to run a dev WebSocket server that streams sample frames for local testing (`/workspace/cmd/wasm-dev/main.go`)
- [ ] T802 [P] [US5] Add developer docs for fast iteration in `quickstart.md` (build, load, hot-reload suggestions) (`/workspace/specs/006-ebitengine-wasm-renderer/quickstart.md`)
- [ ] T803 [US5] Implement debug mode metrics (frame times, last message timestamp) visible in browser console (`/workspace/internal/web/wasm/renderer/debug.go`)

#### US6 — Responsive Display Scaling & Presentation (P3)

- [ ] T900 [US6] Implement display scaling controls (zoom, pixel-border toggle, background color) in `internal/web/static/wasm/index.html` and expose to WASM via init config (`/workspace/internal/web/static/wasm/index.html`)
- [ ] T901 [US6] Implement renderer scaling logic in `renderer/renderer.go` to render pixel-perfect grid at arbitrary CSS scales (`/workspace/internal/web/wasm/renderer/renderer.go`)
- [ ] T902 [US6] Add visual tests for scaling behavior at mobile widths and 4K desktop (`/workspace/tests/wasm/scaling_test.go`)

### Phase 2D — Polish & Cross-Cutting

- [ ] T990 [P] [US0] Performance tuning: profile and reduce WASM binary size (strip symbols, build tags) (`/workspace/scripts/build-wasm.sh`)
- [ ] T991 [P] [US0] Add visual regression CI job that compares snapshots against approved references (`/workspace/.github/workflows/wasm-visual-regression.yml`)
- [ ] T992 [P] [US0] Documentation: finalize `quickstart.md`, `README.md` and update `.github/copilot-instructions.md` if required (`/workspace/specs/006-ebitengine-wasm-renderer/quickstart.md`)
- [ ] T993 [P] [US0] Run a release checklist: verify SC-001..SC-018 success criteria and produce a release note draft (`/workspace/specs/006-ebitengine-wasm-renderer/release-notes.md`)

---

## Dependencies & Execution Order

- Phase 0 (Research) MUST complete before Phase 1 (Design & Contracts).
- Phase 1 MUST complete before Phase 2 (Implementation) begins.
- Within Phase 2: Setup (2A) runs first; Foundational (2B) blocks user stories; User Stories (2C) may run in parallel after Foundational passes basic tests.

Parallel opportunities (examples):

- Tasks marked [P] can run simultaneously (e.g., test fixtures, CI config, docs updates).
- Different user stories (US1, US2, US3) can be implemented concurrently by separate developers after the Foundational phase completes.

---

## MVP Scope Recommendation

Minimum viable deliverable to ship an initial renderer and validate product assumptions:

- Implement Phase 0 `research.md` (T000..T010)
- Complete Phase 1 contracts necessary for US1 and US2: `websocket-protocol.md`, `frame-encoding.md`, `renderer-api.md` (T102,T103,T104)
- Complete Phase 2 Setup (T200..T205)
- Complete Foundational core: `engine.go`, `pixels.go`, minimal `client.go`, protocol decoder (T300..T303)
- Implement US1 rendering pipeline and a simple integration with US2 message handling (T401,T402,T500)
- Add `scripts/build-wasm.sh` and a local `index.html` for manual verification (T202,T204)

This MVP allows a developer to build a small WASM bundle, load it in a browser, connect to a test WebSocket that pushes one sample frame, and visually verify pixel-perfect rendering for a 32x32 matrix.

---

## Task Counts & Estimates (rough)

- Phase 0 Research tasks: 11
- Phase 1 Design & Contracts tasks: 10
- Phase 2 Implementation tasks: ~60 (including tests, CI, docs)

Estimated effort (single developer):

- Phase 0: 3–5 days
- Phase 1: 3–6 days
- Phase 2 (Implementation to MVP): 7–14 days

---

## Quick Next Steps (what I'll do if you say Go)

1. Run Phase 0 tasks to produce `research.md` (start with T001 Ebitengine+TinyGo feasibility).  
2. After `research.md` is done, create `data-model.md` and the WebSocket/frame contracts (Phase 1).  
3. Then scaffold the repo and implement the Foundational Phase (Phase 2B) so US1/US2 can start.

If you'd like, I can start by creating `research.md` and running the Ebitengine + TinyGo feasibility experiment in this container (will require installing TinyGo if not present). Say "Start Phase 0" to begin.
