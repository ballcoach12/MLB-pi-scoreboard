# Tasks: Console Display Mode

**Input**: Design documents from `/specs/006-console-display/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: No explicit test requirements found in specification - focusing on implementation tasks

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic console display infrastructure

- [ ] T001 Add golang.org/x/term dependency to go.mod for terminal capability detection
- [ ] T002 [P] Create internal/display/terminal/ directory structure for new terminal components
- [ ] T003 [P] Create internal/display/console.go for ConsoleRenderer implementation stub

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core terminal infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [ ] T004 Implement TerminalCapabilities struct in internal/display/terminal/capabilities.go
- [ ] T005 [P] Implement ANSICell struct in internal/display/terminal/renderer.go
- [ ] T006 [P] Implement FrameBuffer struct in internal/display/terminal/buffer.go
- [ ] T007 Add ConsoleOutput bool field to DisplayConfig struct in internal/display/display.go
- [ ] T008 Implement terminal capability detection function in internal/display/terminal/capabilities.go
- [ ] T009 [P] Implement ANSI color code generation functions in internal/display/terminal/renderer.go
- [ ] T010 [P] Implement Unicode character mapping for monochrome fallback in internal/display/terminal/renderer.go
- [ ] T011 Implement frame buffer initialization and management in internal/display/terminal/buffer.go
- [ ] T012 Add --console-display flag parsing to cmd/scoreboard/main.go

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Developer Testing with Console Display (Priority: P1) 🎯 MVP

**Goal**: Enable developers to see LED matrix output directly in terminal with --console-display flag

**Independent Test**: Run `./scoreboard --console-display --demo-mode` and verify LED matrix appears as colored blocks in terminal

### Implementation for User Story 1

- [ ] T013 [P] [US1] Implement ConsoleRenderer.Initialize() method in internal/display/console.go
- [ ] T014 [P] [US1] Implement ConsoleRenderer.RenderFrame() method in internal/display/console.go
- [ ] T015 [P] [US1] Implement RGB to ANSI color conversion in internal/display/terminal/renderer.go
- [ ] T016 [US1] Modify EmulatedDisplay.Show() to check ConsoleOutput flag and delegate to ConsoleRenderer in internal/display/emulated.go
- [ ] T017 [US1] Add ConsoleRenderer instance creation to NewEmulatedDisplay() in internal/display/emulated.go
- [ ] T018 [US1] Implement terminal display clearing and cursor positioning in internal/display/console.go
- [ ] T019 [US1] Add output redirection detection and error handling in cmd/scoreboard/main.go
- [ ] T020 [US1] Test with demo mode to verify basic console display functionality works

**Checkpoint**: At this point, User Story 1 should be fully functional - basic console display working with --console-display flag

---

## Phase 4: User Story 2 - Remote Development and SSH Sessions (Priority: P2)

**Goal**: Ensure console display works in headless environments and SSH sessions without GUI access

**Independent Test**: SSH to remote server, run `./scoreboard --console-display` and verify display works without file system dependencies

### Implementation for User Story 2

- [ ] T021 [P] [US2] Implement terminal size detection and validation in internal/display/terminal/capabilities.go
- [ ] T022 [P] [US2] Implement display clipping when terminal smaller than LED matrix in internal/display/console.go
- [ ] T023 [US2] Add monochrome fallback using different Unicode characters (█▓▒░) in internal/display/terminal/renderer.go
- [ ] T024 [US2] Implement color support detection (COLORTERM, TERM environment variables) in internal/display/terminal/capabilities.go
- [ ] T025 [US2] Test console display in various terminal environments (bash, zsh) for compatibility

**Checkpoint**: At this point, User Stories 1 AND 2 should both work - console display adapts to terminal limitations and SSH environments

---

## Phase 5: User Story 3 - Automated Testing and CI/CD Integration (Priority: P3)

**Goal**: Enable automated testing and CI/CD pipelines to validate display output without file generation

**Independent Test**: Run automated script that captures terminal output and validates display content programmatically

### Implementation for User Story 3

- [ ] T026 [P] [US3] Implement frame skipping for high-frequency updates in internal/display/terminal/buffer.go
- [ ] T027 [P] [US3] Implement diff-based terminal updates to minimize write operations in internal/display/console.go
- [ ] T028 [US3] Add performance monitoring and frame rate limiting (30 FPS) in internal/display/terminal/buffer.go
- [ ] T029 [US3] Implement proper cleanup and terminal restoration on application exit in internal/display/console.go
- [ ] T030 [US3] Add comprehensive error handling for all edge cases in internal/display/console.go

**Checkpoint**: All user stories should now be independently functional - console display optimized for automated environments

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories and overall system integration

- [ ] T031 [P] Update DefaultDisplayConfig() to include ConsoleOutput field in internal/display/display.go
- [ ] T032 [P] Add console display documentation and usage examples to README
- [ ] T033 [P] Implement color cache for frequently used ANSI codes in internal/display/terminal/renderer.go
- [ ] T034 [P] Add comprehensive error messages for terminal compatibility issues in internal/display/console.go
- [ ] T035 Verify console display works with all existing scoreboard modes (game, off-season, demo)
- [ ] T036 Performance testing and optimization for 64x32 LED matrix rendering
- [ ] T037 Add logging for console display operations and terminal capability detection
- [ ] T038 Run quickstart.md validation and update examples

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2 → P3)
- **Polish (Phase 6)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) - Independent but builds on US1 terminal infrastructure
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) - Independent but benefits from US1/US2 terminal handling

### Within Each User Story

- Core ConsoleRenderer methods before EmulatedDisplay integration
- Terminal capability detection before rendering logic
- Basic rendering before optimization features
- Error handling after core functionality

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- Once Foundational phase completes, all user stories can start in parallel (if team capacity allows)
- Models and utilities within a story marked [P] can run in parallel
- Different user stories can be worked on in parallel by different team members

---

## Parallel Example: User Story 1

```bash
# Launch foundational components together:
Task: "Implement ANSICell struct in internal/display/terminal/renderer.go"
Task: "Implement FrameBuffer struct in internal/display/terminal/buffer.go"

# Launch core rendering components together:
Task: "Implement ConsoleRenderer.Initialize() method in internal/display/console.go"
Task: "Implement RGB to ANSI color conversion in internal/display/terminal/renderer.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: Test User Story 1 independently with `./scoreboard --console-display --demo-mode`
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!) - Basic console display working
3. Add User Story 2 → Test independently → Deploy/Demo - SSH and terminal compatibility
4. Add User Story 3 → Test independently → Deploy/Demo - Automated testing support
5. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (Core console display)
   - Developer B: User Story 2 (Terminal compatibility)
   - Developer C: User Story 3 (Performance optimization)
3. Stories complete and integrate independently

---

## Key Integration Points

### Command Line Flag Integration
- T012: Add flag parsing to main.go
- T019: Add validation and error handling for redirected output

### Display System Integration
- T007: Extend DisplayConfig struct
- T016: Modify EmulatedDisplay.Show() method
- T017: Add ConsoleRenderer to EmulatedDisplay constructor

### Terminal Infrastructure
- T004-T011: Core terminal capability detection and rendering infrastructure
- T008: Terminal feature detection (color, size, unicode support)
- T009-T010: ANSI color generation and character mapping

### Performance and Compatibility
- T026-T028: Frame rate limiting and diff-based updates
- T022-T024: Terminal size adaptation and fallback handling
- T029: Cleanup and terminal restoration

---

## Success Criteria Validation

Each user story maps to specific success criteria from the specification:

**User Story 1**: Validates SC-001 (1 second startup), SC-004 (startup performance parity)
**User Story 2**: Validates SC-003 (terminal compatibility), SC-006 (color/monochrome readability)  
**User Story 3**: Validates SC-002 (100ms update latency), SC-005 (clean terminal exit)

---

## Notes

- [P] tasks = different files, no dependencies within the phase
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Focus on integration with existing EmulatedDisplay system without breaking changes
- Maintain backward compatibility - PNG output remains default behavior
- Terminal detection and graceful degradation are critical for robustness
- Frame rate limiting prevents terminal performance issues