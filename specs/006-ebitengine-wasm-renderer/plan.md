# Implementation Plan: Ebitengine WASM Renderer for LED Matrix Emulation

**Branch**: `006-ebitengine-wasm-renderer` | **Date**: 2025-11-12 | **Spec**: `/specs/006-ebitengine-wasm-renderer/spec.md`
**Input**: Feature specification from `/specs/006-ebitengine-wasm-renderer/spec.md`

## Summary

Replace the JavaScript Canvas API emulator with a native Go-based WASM renderer using Ebitengine, compiled with TinyGo for optimal binary size (<2MB compressed). The renderer will receive binary-encoded RGB pixel data over WebSocket (event-driven updates only when content changes), display pixel-perfect LED matrix replication with continuous right-to-left text crawl animations, provide automatic reconnection with exponential backoff, and show connection status via a small corner overlay. This ensures consistency between Go codebase and browser rendering, eliminates JavaScript translation errors, and meets performance targets of <200ms latency and 60 FPS.

## Technical Context

**Language/Version**: Go 1.21+ with TinyGo 0.30+ for WASM compilation  
**Primary Dependencies**:

- Ebitengine v2.6+ (2D game engine with WASM support)
- TinyGo compiler (WASM target optimization)
- Existing WebSocket infrastructure from feature 005
**Storage**: N/A (stateless rendering engine)  
**Testing**:
- Go testing framework for WASM module logic
- Browser automation tests (Playwright/Puppeteer) for rendering validation
- Visual regression testing for pixel-perfect accuracy
**Target Platform**: WASM (browser: Chrome 57+, Firefox 52+, Safari 11+, Edge 16+)  
**Project Type**: WASM module embedded in existing web interface  
**Performance Goals**:
- WASM module load <3 seconds on 10+ Mbps connections
- Frame rendering latency <200ms (95th percentile)
- 60 FPS during animations, 30 FPS minimum for static content
- Memory usage <50MB during operation
**Constraints**:
- WASM binary size <2MB compressed (requires TinyGo optimization)
- Browser CPU <25% on mid-range devices (2020+)
- No dependencies on JavaScript Canvas API
**Scale/Scope**:
- Support matrix sizes: 32x32, 64x32, 64x64 pixels
- Handle 100+ consecutive frame updates without degradation
- Support 10+ concurrent browser connections per server

### Subsystems

1. **WASM Renderer Core** (Ebitengine game loop)
   - Pixel buffer management
   - RGB color rendering
   - Frame update processing

2. **WebSocket Client** (browser-side)
   - Binary message decoding
   - Connection lifecycle management
   - Reconnection logic with exponential backoff

3. **Text Crawl Engine**
   - Right-to-left pixel-based scrolling
   - Character positioning and wrapping
   - Smooth 1-pixel-per-frame advancement

4. **Connection Status UI**
   - Corner overlay rendering
   - State transitions (Connected/Disconnected/Reconnecting/Failed)
   - Visual indicators (color coding, text labels)

5. **Frame Data Protocol**
   - Binary RGB pixel array encoding/decoding
   - Event-driven update detection
   - Delta optimization

### Open Questions / NEEDS CLARIFICATION

1. **Ebitengine WASM bundle size**: Can Ebitengine + TinyGo achieve <2MB compressed? (Need measurement)
2. **Font rendering**: How to embed bitmap fonts in WASM for LED text display?
3. **Browser WebAssembly heap limits**: Minimum guaranteed heap size across target browsers?
4. **WebSocket binary message format**: Exact byte layout (header + pixel data + metadata)?
5. **Crawl animation timing**: Server-driven frame rate or client-side interpolation?
6. **Status overlay styling**: CSS overlay vs Ebitengine-rendered UI elements?
7. **Multi-window sync**: How to handle multiple browser tabs connecting to same server?
8. **Build pipeline**: Integration with existing build system (Makefile, CI/CD)?
9. **Debug mode**: Source maps for WASM? Go panic handling in browser console?
10. **Compression**: Brotli vs gzip for WASM binary delivery?

### Assumptions (Until Resolved)

- Ebitengine v2.6+ supports TinyGo WASM compilation with required features
- Binary frame format: `[uint16 width][uint16 height][RGB triplets...]` (6 bytes header + 3N pixel bytes)
- Server controls all animation timing; client renders frames as received
- Status overlay rendered by Ebitengine (not HTML/CSS) for consistency
- Build uses standard `tinygo build -target=wasm` with Ebitengine bundling
- WASM served with gzip compression initially; optimize to Brotli later
- Single browser tab per user typical; multi-tab sync via shared WebSocket
- Font data embedded as Go constants (bitmap arrays)

### Risks

- **Binary size**: Ebitengine + TinyGo may exceed 2MB target despite optimization
- **Browser compatibility**: TinyGo WASM output may have subtle issues in Safari/older browsers
- **Performance**: 60 FPS target may be challenging for 64x64 matrix on mobile devices
- **Font rendering**: Bitmap font quality at small LED pixel sizes may be poor
- **WebSocket overhead**: Binary encoding still significant for 64x64 RGB (12KB per frame)

### Mitigations

- Measure actual WASM size early; consider stripping debug symbols, unused Ebitengine features
- Comprehensive browser testing matrix; polyfills for WebAssembly edge cases
- Frame rate adaptation: detect slow devices, reduce to 30 FPS automatically
- Test font rendering at target sizes; optimize character spacing for LED grid
- Implement delta encoding: transmit only changed pixels if full frames exceed bandwidth

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

Constitution file is placeholder template with no concrete principles. Provisional assessment:

- **Simplicity**: PASS - Replaces JavaScript with Go for consistency, reduces technology stack
- **Testing**: DEFERRED - Test-first approach to be defined in Phase 2 tasks
- **Observability**: PASS - Debug logging in browser console, performance metrics via debug mode
- **Documentation**: PASS - Quickstart.md will document WASM build/deployment

After Phase 1 design: All NEEDS CLARIFICATION items must be resolved in research.md. Technical choices (TinyGo vs standard Go, Ebitengine bundling strategy, binary protocol) must be validated and documented.

## Project Structure

### Documentation (this feature)

```text
specs/006-ebitengine-wasm-renderer/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
│   └── websocket-protocol.md
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
# WASM Renderer Module
internal/web/wasm/
├── renderer/
│   ├── engine.go           # Ebitengine game loop & initialization
│   ├── pixels.go           # Pixel buffer & RGB rendering
│   ├── crawl.go            # Text scroll animation logic
│   └── status.go           # Connection status overlay UI
├── websocket/
│   ├── client.go           # WebSocket connection management
│   ├── protocol.go         # Binary message encoding/decoding
│   └── reconnect.go        # Exponential backoff reconnection
├── fonts/
│   └── embedded.go         # Bitmap font data as Go constants
└── main.go                 # WASM entry point

# Build & Deployment
scripts/
├── build-wasm.sh           # TinyGo compilation script
└── serve-wasm.sh           # Local dev server for testing

# Static Assets (served by web interface)
internal/web/static/
├── wasm/
│   ├── renderer.wasm       # Compiled WASM binary
│   ├── wasm_exec.js        # TinyGo JS glue code
│   └── index.html          # WASM loader page
└── css/
    └── emulator.css        # Minimal styling for container

# Tests
tests/
├── wasm/
│   ├── renderer_test.go    # WASM module unit tests
│   ├── protocol_test.go    # Binary encoding/decoding tests
│   └── integration_test.go # Browser automation tests
└── fixtures/
    └── frames.bin          # Sample binary frame data
```

**Structure Decision**: Single WASM module within `internal/web/wasm/` integrates cleanly with existing feature 005 web interface. Build artifacts (`.wasm`, `wasm_exec.js`) deployed to `internal/web/static/wasm/` for serving. Tests separated into unit tests (pure Go logic) and integration tests (browser automation).

## Complexity Tracking

> No constitution violations identified. Table omitted per template instructions.

## Phase 0 Research - Step-by-Step Breakdown

### Step 1: Ebitengine WASM Feasibility Research

**Request**: "Research Ebitengine WASM compilation with TinyGo: Can it achieve <2MB compressed bundle size? Document compatibility and limitations."

**Resolves**:

- NEEDS CLARIFICATION #1: Binary size target feasibility
- Validate Ebitengine v2.6+ works with TinyGo WASM
- Document any feature limitations

---

### Step 2: Binary Protocol Design

**Request**: "Design WebSocket binary frame protocol: Define exact byte layout with header structure and RGB pixel encoding format."

**Resolves**:

- NEEDS CLARIFICATION #4: Exact byte layout for frame messages
- Header format (width, height, metadata)
- RGB pixel array encoding specification

---

### Step 3: Font Embedding Strategy

**Request**: "Research bitmap font embedding in WASM: How to bundle LED display fonts as Go constants, storage format, and character rendering."

**Resolves**:

- NEEDS CLARIFICATION #2: Font embedding approach
- Font data format and storage
- Character-to-pixel rendering on LED grid

---

### Step 4: Build Pipeline Design

**Request**: "Design TinyGo WASM build pipeline: Compilation flags, optimization settings, compression strategy (gzip vs Brotli), and CI/CD integration."

**Resolves**:

- NEEDS CLARIFICATION #8: Build system integration
- NEEDS CLARIFICATION #10: Compression choice
- Optimization flags for size reduction

---

### Step 5: Debug and Performance Tooling

**Request**: "Research WASM debugging capabilities: Source maps, Go panic handling in browser console, and performance profiling options."

**Resolves**:

- NEEDS CLARIFICATION #9: Debug mode support
- Browser console integration
- Performance monitoring tools

---

### Step 6: Animation Timing Architecture

**Request**: "Design text crawl timing: Server-driven frame updates vs client-side interpolation, frame rate control, and smooth scrolling implementation."

**Resolves**:

- NEEDS CLARIFICATION #5: Animation timing control
- Crawl implementation strategy
- Frame rate adaptation for performance

---

### Step 7: Connection Status UI Design

**Request**: "Design connection status overlay: Ebitengine-rendered vs CSS approach, corner positioning, color coding, and visual styling."

**Resolves**:

- NEEDS CLARIFICATION #6: UI rendering approach
- Status indicator design
- Visual presentation details

---

### Step 8: Multi-Tab Synchronization

**Request**: "Research multi-window WebSocket handling: How to manage multiple browser tabs connecting to same server, connection sharing, and state synchronization."

**Resolves**:

- NEEDS CLARIFICATION #7: Multi-tab sync
- WebSocket connection management
- Concurrent client handling

---

### Step 9: Browser Compatibility Assessment

**Request**: "Research browser WebAssembly heap limits: Minimum guaranteed heap size across Chrome, Firefox, Safari, and Edge for WASM execution."

**Resolves**:

- NEEDS CLARIFICATION #3: Browser heap constraints
- Memory allocation limits
- Cross-browser compatibility considerations

---

**Recommendation**: Start with **Step 1** (Ebitengine WASM Feasibility) since it's the most critical - if TinyGo + Ebitengine can't meet the <2MB target or has incompatibilities, the entire approach may need revision.

## Phase 1 Design & Contracts - Step-by-Step Breakdown

**Prerequisites**: All Phase 0 research steps completed and documented in `research.md`

### Step 1: Data Model Definition

**Request**: "Create data-model.md: Extract and define all entities from spec (WASM Renderer Module, Frame Data, Crawl State, Connection State, Status Indicator, Pixel Buffer, Render Context, Display Configuration). Include fields, types, relationships, and state transitions."

**Outputs**:

- `/specs/006-ebitengine-wasm-renderer/data-model.md`
- Entity definitions with field specifications
- State machine diagrams for connection lifecycle
- Relationships between entities

---

### Step 2: WebSocket Protocol Contract

**Request**: "Create contracts/websocket-protocol.md: Define complete WebSocket message protocol including binary frame format, connection handshake, reconnection messages, status updates, and error responses."

**Outputs**:

- `/specs/006-ebitengine-wasm-renderer/contracts/websocket-protocol.md`
- Binary message format specification
- Message type enumeration
- Example byte sequences for each message type
- Error code definitions

---

### Step 3: Frame Encoding Contract

**Request**: "Create contracts/frame-encoding.md: Define RGB pixel data encoding format, header structure, compression options, and delta encoding scheme for efficient transmission."

**Outputs**:

- `/specs/006-ebitengine-wasm-renderer/contracts/frame-encoding.md`
- Byte-level encoding specification
- Header format (width, height, timestamp, flags)
- Full frame vs delta frame formats
- Compression algorithm selection

---

### Step 4: Ebitengine Renderer API Contract

**Request**: "Create contracts/renderer-api.md: Define the Ebitengine renderer's public interface including initialization, frame update methods, configuration options, and event callbacks."

**Outputs**:

- `/specs/006-ebitengine-wasm-renderer/contracts/renderer-api.md`
- Renderer initialization signature
- Frame update method specification
- Configuration structure definition
- Callback interface for events (connected, disconnected, error)

---

### Step 5: Font Rendering Contract

**Request**: "Create contracts/font-rendering.md: Define bitmap font data structure, character-to-pixel mapping, text layout algorithm, and crawl animation interface."

**Outputs**:

- `/specs/006-ebitengine-wasm-renderer/contracts/font-rendering.md`
- Bitmap font format specification
- Character glyph structure
- Text positioning and spacing rules
- Crawl animation state machine

---

### Step 6: Connection Status UI Contract

**Request**: "Create contracts/status-ui.md: Define status indicator rendering specification including positioning, color schemes, state-to-visual mappings, and animation transitions."

**Outputs**:

- `/specs/006-ebitengine-wasm-renderer/contracts/status-ui.md`
- Corner positioning algorithm
- Color coding for each connection state
- Status text labels and sizing
- Transition animations between states

---

### Step 7: Build and Deployment Contract

**Request**: "Create contracts/build-deployment.md: Define build process, compilation flags, asset bundling, WASM output requirements, and deployment artifact structure."

**Outputs**:

- `/specs/006-ebitengine-wasm-renderer/contracts/build-deployment.md`
- TinyGo compilation command specification
- Optimization flags and settings
- Asset embedding requirements
- Output file structure and naming conventions

---

### Step 8: Testing Contract

**Request**: "Create contracts/testing.md: Define test requirements including unit test coverage targets, integration test scenarios, browser test matrix, and visual regression test approach."

**Outputs**:

- `/specs/006-ebitengine-wasm-renderer/contracts/testing.md`
- Test coverage requirements (>80% for core logic)
- Browser compatibility test matrix
- Performance benchmark specifications
- Visual regression test suite definition

---

### Step 9: Quickstart Guide

**Request**: "Create quickstart.md: Write developer onboarding guide covering local development setup, WASM build process, testing workflow, and debugging techniques."

**Outputs**:

- `/specs/006-ebitengine-wasm-renderer/quickstart.md`
- Environment setup instructions (TinyGo, Ebitengine)
- Build command examples
- Local testing workflow
- Debugging tips and common issues

---

### Step 10: Update Agent Context

**Request**: "Run agent context update script to add Ebitengine and TinyGo technology to copilot-instructions.md, preserving manual additions and existing technologies."

**Outputs**:

- Updated `.github/copilot-instructions.md`
- New technology entries for Ebitengine WASM and TinyGo
- Preserved existing manual additions

---

**Execution Order**: Complete steps 1-9 sequentially, then run step 10 to update agent context. Each contract document should reference the corresponding research findings from Phase 0.
