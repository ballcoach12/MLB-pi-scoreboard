# Feature Specification: Ebitengine WASM Renderer for LED Matrix Emulation

**Feature Branch**: `006-ebitengine-wasm-renderer`  
**Created**: November 12, 2025  
**Status**: Draft  
**Input**: User description: "WASM rendering engine using Ebitengine to replace JavaScript implementation in emulator"

## Clarifications

### Session 2025-11-12

- Q: How should text crawl/scroll when content exceeds the LED matrix width? → A: Text crawls continuously right-to-left, characters moving one pixel at a time across display
- Q: What data format should be used for WebSocket frame transmission? → A: Always use binary encoding (compact, efficient for RGB pixel data arrays)
- Q: How frequently should frame updates be sent over WebSocket? → A: Send only when display content changes (delta-based, event-driven updates)
- Q: Where should the connection status indicator appear on the display? → A: Small corner overlay (top-right or bottom-left) visible at all times
- Q: Which Go WASM compilation toolchain should be used? → A: TinyGo - optimized for WASM, smaller binaries, some stdlib limitations

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Pixel-Perfect LED Matrix Rendering in Browser (Priority: P1)

Users can view an exact pixel-perfect replication of the LED matrix display in their web browser, with the rendering engine built using Ebitengine compiled to WebAssembly, eliminating the need for JavaScript Canvas API and providing native Go rendering performance.

**Why this priority**: This is the core functionality that enables the entire emulation system. Without accurate LED matrix rendering, the emulator cannot fulfill its primary purpose. Using Ebitengine ensures consistency between the Go codebase and browser rendering, eliminating translation errors between technologies.

**Independent Test**: Can be fully tested by loading the emulator in a browser and verifying that every pixel of the LED matrix displays with exact color accuracy, proper spacing, and correct brightness levels, delivering immediate visual fidelity value.

**Acceptance Scenarios**:

1. **Given** the emulator page loads in a supported browser, **When** the WASM module initializes, **Then** the LED matrix canvas appears with exact dimensions matching the configured matrix size (32x32, 64x32, or 64x64)
2. **Given** a frame update is received from the server, **When** the WASM renderer processes the frame data, **Then** each pixel is rendered with exact RGB color values matching the source LED matrix
3. **Given** different display modes are active (live game, standings, news scroll), **When** viewing the emulator, **Then** all text, graphics, team logos, and animations render identically to the physical LED matrix
4. **Given** the matrix displays colors across the full RGB spectrum, **When** viewing in the browser, **Then** color reproduction is pixel-perfect with no dithering, color shifting, or brightness variations
5. **Given** rapid display updates occur (scrolling text, animations), **When** the WASM renderer processes frames, **Then** updates appear smooth at 60 FPS with no tearing or artifacts
6. **Given** news feed or RSS content exceeds the matrix width, **When** the crawl animation is active, **Then** text moves continuously right-to-left at one pixel per frame with smooth character transitions and proper wrapping

---

### User Story 2 - Real-Time WebSocket Frame Updates (Priority: P1)

The WASM renderer receives real-time frame updates from the server via WebSocket connection and immediately applies them to the displayed LED matrix, maintaining synchronization with the physical display within 200 milliseconds.

**Why this priority**: Real-time updates are essential for the emulator to serve as a monitoring tool. Users need to see changes as they happen on the physical display. This capability makes the emulator useful for remote monitoring and troubleshooting.

**Independent Test**: Can be tested by triggering a display change on the server and measuring the time until the browser emulator reflects that change, delivering real-time monitoring value.

**Acceptance Scenarios**:

1. **Given** WebSocket connection is established, **When** server sends a frame update message, **Then** the WASM renderer receives and processes the frame within 100 milliseconds
2. **Given** multiple rapid frame updates are sent, **When** WASM renderer receives them, **Then** each frame is rendered in sequence without dropping frames or causing visual glitches
3. **Given** large frame data is transmitted (full 64x64 RGB matrix), **When** received over WebSocket, **Then** the WASM renderer decodes and renders the complete frame within 200 milliseconds
4. **Given** the physical LED matrix displays live game score updates, **When** those updates are sent to the browser, **Then** the emulator reflects the changes within 200 milliseconds with exact visual fidelity
5. **Given** display content remains static (no pixel changes), **When** monitoring WebSocket traffic, **Then** no frame update messages are transmitted until content changes occur

---

### User Story 3 - Automatic WebSocket Reconnection with Visual Feedback (Priority: P1)

When the WebSocket connection is interrupted, the WASM renderer automatically attempts to reconnect using exponential backoff strategy and provides clear visual indicators of connection status (connected, disconnecting, reconnecting, connection failed).

**Why this priority**: Network reliability issues are common, especially in development environments. Automatic reconnection ensures the emulator remains useful without requiring manual page refreshes. Visual feedback prevents user confusion about whether they're seeing live data.

**Independent Test**: Can be tested by deliberately interrupting the WebSocket connection and verifying automatic reconnection occurs with appropriate visual status indicators, delivering reliability value.

**Acceptance Scenarios**:

1. **Given** WebSocket connection is lost, **When** the disconnection is detected, **Then** the WASM renderer displays a clear "Disconnected" indicator overlay within 1 second
2. **Given** disconnection has occurred, **When** the reconnection timer triggers, **Then** the status changes to "Reconnecting..." and a connection attempt begins
3. **Given** reconnection attempts are failing, **When** each retry occurs, **Then** the backoff delay doubles (1s, 2s, 4s, 8s, 16s) up to a maximum of 30 seconds between attempts
4. **Given** connection is successfully re-established, **When** WebSocket handshake completes, **Then** the status indicator shows "Connected" and immediately requests current frame state to resynchronize
5. **Given** multiple consecutive connection failures occur, **When** the maximum retry limit is reached, **Then** status displays "Connection Failed - Retry" with manual reconnect button
6. **Given** connection status changes, **When** the indicator updates, **Then** it appears as a small overlay in the corner (top-right or bottom-left) that remains visible without obscuring primary display content

---

### User Story 4 - Cross-Browser Compatibility (Priority: P2)

The Ebitengine WASM renderer works consistently across major desktop and mobile browsers (Chrome, Firefox, Safari, Edge) that support WebAssembly, providing the same pixel-perfect rendering and performance on all supported platforms.

**Why this priority**: Browser compatibility ensures the emulator is accessible to all users regardless of their platform choice. While critical for production use, this can be validated after core rendering functionality is proven on a primary browser.

**Independent Test**: Can be tested by loading the emulator in each major browser and verifying identical rendering quality, performance, and WebSocket communication, delivering cross-platform accessibility value.

**Acceptance Scenarios**:

1. **Given** user opens emulator in Chrome, Firefox, Safari, or Edge, **When** the WASM module loads, **Then** the LED matrix renders with identical pixel accuracy across all browsers
2. **Given** different browsers have varying WebAssembly performance characteristics, **When** rendering frames, **Then** all supported browsers maintain at least 30 FPS during normal operation
3. **Given** mobile browsers (iOS Safari, Chrome Mobile) are used, **When** accessing the emulator, **Then** the display scales appropriately while maintaining LED pixel visual appearance
4. **Given** browser lacks WebAssembly support, **When** user attempts to load emulator, **Then** a clear error message explains the requirement and suggests compatible browsers

---

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST compile Ebitengine-based rendering code to WebAssembly for browser execution
- **FR-001a**: System MUST use TinyGo compilation toolchain for WASM target to produce optimized, compact binaries meeting size requirements
- **FR-002**: System MUST render LED matrix displays at configured sizes (32x32, 64x32, 64x64 pixels) with exact dimensional accuracy
- **FR-003**: System MUST display each LED pixel with exact RGB color values (0-255 per channel) matching source frame data
- **FR-004**: System MUST receive frame updates from server via WebSocket connection using binary message format for efficient transmission of RGB pixel data
- **FR-004a**: System MUST use event-driven frame transmission where updates are sent only when display content changes, minimizing bandwidth usage during static display periods
- **FR-005**: System MUST process and render received frames within 200 milliseconds of WebSocket message receipt
- **FR-006**: System MUST maintain 60 FPS rendering rate during active display updates and animations
- **FR-007**: System MUST detect WebSocket disconnections within 3 seconds and display connection status indicator
- **FR-008**: System MUST automatically attempt WebSocket reconnection using exponential backoff (1s, 2s, 4s, 8s, 16s, max 30s)
- **FR-009**: System MUST provide visual connection status overlay showing: Connected, Disconnected, Reconnecting, Connection Failed states
- **FR-009a**: System MUST display connection status indicator as a small corner overlay (top-right or bottom-left) that remains visible at all times without obscuring primary LED matrix content
- **FR-010**: System MUST request full frame state synchronization immediately after WebSocket reconnection succeeds
- **FR-011**: System MUST support all existing display content types: live games, standings, news scrolling, weather, team logos, player stats
- **FR-012**: System MUST render text using the same font rendering as physical LED matrix (bitmap fonts with exact pixel positioning)
- **FR-013**: System MUST display team logo ASCII art patterns with exact character-to-pixel mapping
- **FR-014**: System MUST handle color intensity and brightness variations matching LED matrix capabilities
- **FR-015**: System MUST work in browsers supporting WebAssembly (Chrome 57+, Firefox 52+, Safari 11+, Edge 16+)
- **FR-016**: System MUST provide graceful error handling when WebAssembly is not supported
- **FR-017**: System MUST render scrolling text animations smoothly without jitter or frame skipping
- **FR-017a**: System MUST render text crawl animations where content moves continuously right-to-left, advancing one pixel per frame update for news feeds, RSS items, and other content exceeding matrix width
- **FR-018**: System MUST scale display appropriately for different screen sizes while maintaining LED pixel visual appearance
- **FR-019**: System MUST initialize WASM module and establish WebSocket connection within 5 seconds of page load
- **FR-020**: System MUST use efficient binary encoding for frame data to minimize WebSocket message size
- **FR-020a**: System MUST encode RGB pixel data as compact byte arrays (3 bytes per pixel: R, G, B values 0-255) for WebSocket transmission

### Key Entities

- **WASM Renderer Module**: The compiled Ebitengine application running in the browser, managing the rendering loop, frame buffer, and display updates
- **Frame Data**: Complete LED matrix state including pixel positions, RGB color values, brightness levels, and update timestamps transmitted from server to browser
- **Crawl State**: Text crawl animation state tracking current pixel offset, content length, scroll speed (pixels per frame), and wrapping behavior for continuous right-to-left text movement
- **WebSocket Connection**: Bidirectional communication channel between Go server and WASM client, handling frame updates, control messages, and connection lifecycle
- **Pixel Buffer**: In-memory representation of the current LED matrix state maintained by the WASM renderer for efficient updates
- **Connection State**: Tracks WebSocket status (Connected, Disconnected, Reconnecting, Failed) with retry counters and backoff timers
- **Status Indicator**: Visual overlay component positioned in display corner showing current connection state with color coding (green=Connected, yellow=Reconnecting, red=Disconnected/Failed)
- **Render Context**: Ebitengine drawing surface and graphics context used to paint pixels to the browser canvas
- **Display Configuration**: Matrix dimensions, pixel size scaling, color profiles, and rendering parameters loaded on initialization

---

### User Story 5 - Efficient Development and Testing Workflow (Priority: P2)

Developers can build, test, and debug the WASM renderer locally using standard Go tools and browser developer tools, with hot-reload capabilities for rapid iteration and WASM-specific debugging support.

**Why this priority**: Developer productivity is essential for maintaining and enhancing the renderer. While the end-user functionality is more critical, a good development workflow ensures the feature can be effectively maintained and improved over time.

**Independent Test**: Can be tested by making changes to the renderer code, rebuilding the WASM module, and verifying changes appear in the browser, with access to debugging information through browser console.

**Acceptance Scenarios**:

1. **Given** developer modifies renderer code, **When** they rebuild the WASM module, **Then** compilation completes within 30 seconds and produces optimized WASM binary
2. **Given** WASM module is loaded in browser, **When** developer opens browser console, **Then** they can view Go panic stack traces and debug logging output
3. **Given** rendering errors occur, **When** viewing browser developer tools, **Then** error messages clearly identify the source of the problem with actionable information
4. **Given** developer wants to test different matrix sizes, **When** they modify configuration and reload, **Then** the new dimensions are applied without requiring code changes
5. **Given** performance profiling is needed, **When** developer enables debug mode, **Then** frame rendering times and WebSocket message processing metrics are logged
6. **Given** TinyGo compilation toolchain is used, **When** building WASM module, **Then** output binary size is optimized for fast browser loading while maintaining Ebitengine compatibility

---

### User Story 6 - Responsive Display Scaling and Presentation (Priority: P3)

The emulator adapts to different screen sizes and resolutions while maintaining the visual appearance of LED pixels, with optional display enhancements like pixel borders, background colors, and zoom controls for improved visibility.

**Why this priority**: While visual presentation enhancements improve usability, the core rendering functionality works without them. These features can be added progressively to enhance the user experience after fundamental functionality is validated.

**Independent Test**: Can be tested by resizing the browser window, testing on different devices, and verifying the LED matrix display remains readable and visually consistent across all screen sizes.

**Acceptance Scenarios**:

1. **Given** user views emulator on a small screen, **When** the display is rendered, **Then** the matrix scales down while maintaining visible individual pixels
2. **Given** user views emulator on a large 4K display, **When** rendering occurs, **Then** pixels scale up appropriately without appearing blurry or distorted
3. **Given** user wants to examine specific display details, **When** they use zoom controls, **Then** the display magnifies while maintaining pixel grid alignment
4. **Given** LED pixel appearance needs enhancement, **When** pixel border mode is enabled, **Then** subtle borders appear between pixels improving visibility without distorting content
5. **Given** different viewing environments, **When** user adjusts background color, **Then** the surrounding area changes to improve contrast and reduce eye strain

---

### Edge Cases

- What happens when WebSocket messages arrive faster than the renderer can process them (frame buffer overflow)?
- How does the system handle malformed or corrupted frame data received over WebSocket?
- How does event-driven frame transmission detect content changes (pixel-level comparison, hash-based, region tracking)?
- What occurs when network issues cause frame updates to arrive out of sequence or with significant delays?
- How does the crawl animation behave when content length changes dynamically (e.g., new news items added mid-scroll)?
- What occurs when crawl speed configuration changes while animation is in progress?
- What occurs when the WASM module runs out of memory during operation?
- How does the renderer behave when browser tab is backgrounded or device goes to sleep?
- What happens when user has multiple emulator tabs/windows open simultaneously?
- How does system handle extremely large matrix sizes (e.g., 128x128) if configuration allows them?
- What occurs when network latency exceeds 1000ms causing significant update delays?
- How does the system respond when the server sends frame updates in a different format than expected?
- What happens when browser enforces strict Content Security Policy that restricts WASM execution?
- How does the renderer handle rapid browser window resizing during active display updates?
- What occurs when attempting to connect to a server that doesn't support the WebSocket protocol?
- How does system behave when JavaScript is disabled in the browser?
- What happens during the transition between connection states (e.g., reconnecting → connected → disconnected)?

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: WASM module loads and initializes in under 3 seconds on standard broadband connections (10+ Mbps)
- **SC-002**: Frame rendering latency remains below 200 milliseconds from WebSocket message receipt to pixel display 95% of the time
- **SC-002a**: Event-driven frame updates reduce bandwidth usage by 70%+ during static display periods compared to fixed-rate transmission
- **SC-003**: Renderer maintains 60 FPS during active animations and scrolling text without frame drops
- **SC-004**: Static display content (scores, standings) renders at consistent 30 FPS minimum across all supported browsers
- **SC-005**: Pixel color accuracy achieves 100% RGB value match between server frame data and browser display
- **SC-006**: WebSocket reconnection succeeds within 5 seconds of network restoration in 90% of disconnection scenarios
- **SC-007**: WASM module size remains under 2 MB after compression for fast download and initialization
- **SC-008**: Memory usage stays below 50 MB during normal operation across all matrix sizes
- **SC-009**: The renderer works correctly in Chrome, Firefox, Safari, and Edge browsers on both desktop and mobile platforms
- **SC-010**: WebAssembly compilation of renderer code completes in under 60 seconds in CI/CD pipeline
- **SC-011**: 95% of frame updates display with pixel-perfect accuracy compared to reference screenshots
- **SC-012**: Connection status indicator updates within 1 second of actual WebSocket state changes
- **SC-012a**: Connection status indicator occupies less than 5% of total display area and does not obscure scoreboard data
- **SC-013**: Browser CPU usage remains below 25% during active rendering on mid-range devices (2020+ hardware)
- **SC-014**: Scrolling text animations display smooth character transitions at 30+ updates per second
- **SC-014a**: Text crawl animations (news feeds, RSS) move continuously right-to-left at 1 pixel per frame without visible stuttering or gaps between characters
- **SC-015**: Developers can build, deploy, and test renderer changes in under 2 minutes for rapid iteration
- **SC-016**: Error messages in browser console provide actionable troubleshooting information for 100% of common failure scenarios
- **SC-017**: Display scales correctly across screen sizes from 320px mobile to 4K desktop without visual degradation
- **SC-018**: WASM module handles 100+ consecutive frame updates without memory leaks or performance degradation

## Assumptions

- **A-001**: Target browsers support WebAssembly 1.0 specification (Chrome 57+, Firefox 52+, Safari 11+, Edge 16+)
- **A-002**: Network latency between server and browser remains under 500ms for acceptable real-time performance
- **A-003**: Ebitengine library supports compilation to WASM target with required graphics capabilities
- **A-003a**: Ebitengine maintains full compatibility with TinyGo WASM compilation target for rendering functionality
- **A-004**: WebSocket connections are not blocked by corporate firewalls or proxy servers in target deployment environments
- **A-005**: Browser JavaScript heap size is sufficient for WASM module execution (minimum 100 MB available)
- **A-006**: Server provides frame data in consistent format (either binary or JSON, specified at connection time)
- **A-006**: Server transmits frame data using binary encoding with RGB pixel arrays for optimal performance and minimal payload size
- **A-007**: Users have modern devices capable of 60 FPS rendering (2015+ hardware for desktop, 2018+ for mobile)
- **A-008**: Browser Content Security Policy allows WebAssembly execution and WebSocket connections
- **A-009**: The existing Go codebase frame buffer structure can be efficiently serialized for WebSocket transmission
- **A-010**: Development environment has Go 1.21+ with WASM compilation support enabled
- **A-010a**: Development environment has TinyGo toolchain installed and configured for WASM compilation with Ebitengine support

## Dependencies

- **D-001**: Ebitengine library with WASM compilation target support
- **D-002**: Go 1.21+ compiler with WebAssembly output capability
- **D-003**: WebSocket server implementation in the main scoreboard application (from feature 005)
- **D-004**: Frame buffer and display state management from existing LED matrix rendering code
- **D-005**: HTML/CSS host page infrastructure for embedding WASM module
- **D-006**: Binary or JSON serialization format for frame data transmission
- **D-006**: Binary serialization format for compact RGB pixel data encoding and WebSocket transmission
- **D-007**: Browser WebAssembly runtime and Canvas API support
- **D-008**: TinyGo or standard Go WASM compilation toolchain
- **D-008**: TinyGo compilation toolchain with Ebitengine WASM target support for optimized binary generation
- **D-009**: Web server to serve WASM binary and supporting assets (wasm_exec.js)
