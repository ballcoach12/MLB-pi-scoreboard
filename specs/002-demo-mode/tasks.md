# Implementation Tasks: Demo Mode

**Feature**: 002-demo-mode
**Status**: In Progress

## Phase 2: Core Implementation

### 1. Configuration & Session Management

- [x] **T001**: Create `internal/demo/config` package and define `DemoConfig` struct.
- [x] **T002**: Implement configuration loading from JSON (with defaults).
- [x] **T003**: Create `internal/demo/session` package and define `SessionManager`.
- [x] **T004**: Implement session lifecycle (Start, Stop, Pause, Resume).

### 2. Data Layer (Historical Games)

- [x] **T005**: Create `internal/demo/historical` package.
- [x] **T006**: Implement `GameLoader` interface and JSON file implementation.
- [x] **T007**: Create `internal/demo/cache` package for offline storage.
- [x] **T008**: Implement MLB API integration for fetching historical games (if not cached).

### 3. Game Simulation Engine

- [x] **T009**: Create `internal/demo/progression` package.
- [ ] **T010**: Implement `GameSimulator` to replay game events.
- [ ] **T011**: Implement timing control (speed multiplier, pause between innings).
- [ ] **T012**: Implement event generation (score updates, play-by-play).

### 4. Display Integration

- [ ] **T013**: Create adapter for `internal/display` to accept demo events.
- [ ] **T014**: Implement `DemoDisplayController` to manage screen transitions.
- [ ] **T015**: Integrate with existing LED matrix rendering logic.

### 5. CLI & Entry Point

- [ ] **T016**: Update `cmd/demo/main.go` to initialize Demo Mode components.
- [ ] **T017**: Add CLI flags for demo configuration (game ID, speed, etc.).

## Phase 3: Testing & Validation

- [ ] **T018**: Write unit tests for `GameSimulator`.
- [ ] **T019**: Write integration tests for full demo session.
- [ ] **T020**: Verify offline capability.
- [ ] **T021**: Performance testing (memory usage, timing accuracy).

## Phase 4: Documentation & Polish

- [ ] **T022**: Update `README.md` with usage instructions.
- [ ] **T023**: Create demo script/scenario documentation.
