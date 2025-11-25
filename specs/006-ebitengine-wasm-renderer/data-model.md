# Data Model: Ebitengine WASM Renderer

**Date**: 2025-11-18  
**Branch**: `006-ebitengine-wasm-renderer`  
**Input**: `/specs/006-ebitengine-wasm-renderer/spec.md` entities and `/specs/006-ebitengine-wasm-renderer/research.md` findings

This document defines all data structures, entities, and state machines for the WASM renderer implementation.

---

## Core Entities

### 1. WASM Renderer Module

**Purpose**: Main Ebitengine application managing the complete rendering pipeline

```go
type WASMRenderer struct {
    // Core engine
    engine       *EbitengineCore
    pixelBuffer  *PixelBuffer
    
    // Communication
    wsClient     *WebSocketClient
    
    // UI components
    statusUI     *StatusIndicator
    crawlEngine  *CrawlEngine
    
    // Configuration
    config       *DisplayConfig
    
    // State
    isRunning    bool
    lastFrame    time.Time
    frameCount   uint64
}
```

**Lifecycle States**:

- `Initializing` → WebSocket connection attempt
- `Connected` → Receiving frame data, rendering active
- `Disconnected` → Show offline indicator, attempt reconnection
- `Failed` → Critical error, manual refresh required

---

### 2. Frame Data

**Purpose**: Represents a complete LED matrix frame with metadata

```go
type FrameData struct {
    Header       FrameHeader
    PixelData    []byte          // RGB triplets
    DeltaPixels  []DeltaPixel    // For delta frames
    Timestamp    time.Time
    Sequence     uint16
}

type FrameHeader struct {
    Width        uint16
    Height       uint16
    Flags        FrameFlags
    Reserved     uint8
    Sequence     uint16
}

type FrameFlags struct {
    IsFullFrame     bool  // false = delta frame
    HasStatusUpdate bool  // status overlay changed
    HasCrawlUpdate  bool  // crawl text changed
    Reserved        uint8 // bits 3-7
}

type DeltaPixel struct {
    Offset  uint16  // Linear pixel index
    R, G, B uint8   // New RGB values
}
```

**Frame Types**:

- **Full Frame**: Complete pixel data (3 × W × H bytes)
- **Delta Frame**: Only changed pixels (header + delta array)
- **Handshake**: Connection negotiation message
- **Status**: Connection health updates

---

### 3. Crawl State

**Purpose**: Manages scrolling text animation state

```go
type CrawlState struct {
    // Content
    Text         string
    Font         *LEDFont
    
    // Animation
    ScrollOffset float64    // Current pixel position
    ScrollSpeed  float64    // Pixels per second
    Direction    CrawlDirection
    
    // Layout
    StartX       int        // Text entry point
    EndX         int        // Text exit point
    Y            int        // Vertical position
    Width        int        // Total text width in pixels
    
    // State
    IsActive     bool
    LastUpdate   time.Time
}

type CrawlDirection int
const (
    LeftToRight CrawlDirection = iota
    RightToLeft  // Primary: news feeds
    TopToBottom
    BottomToTop
)
```

**State Transitions**:

- `Idle` → No active crawl
- `ScrollingIn` → Text entering from edge
- `Scrolling` → Text moving across display
- `ScrollingOut` → Text exiting display
- `Complete` → Animation finished, ready for new content

---

### 4. Connection State

**Purpose**: WebSocket connection lifecycle management

```go
type ConnectionState struct {
    Status          ConnectionStatus
    LastConnected   time.Time
    ReconnectCount  int
    NextRetryDelay  time.Duration
    LastError       error
    ServerInfo      ServerHandshake
}

type ConnectionStatus int
const (
    Disconnected ConnectionStatus = iota
    Connecting
    Connected
    Reconnecting
    Failed      // Manual intervention required
)

type ServerHandshake struct {
    MatrixWidth     uint16
    MatrixHeight    uint16
    SupportedCodecs []string
    UpdateRate      uint16    // Target FPS
    Features        []string  // "delta", "crawl", "status"
}
```

**Reconnection State Machine**:

```
Disconnected → Connecting → Connected
     ↑              ↓
Reconnecting ← Failed (after max retries)
```

**Backoff Schedule**: 1s, 2s, 4s, 8s, 16s, 30s (cap)

---

### 5. Status Indicator

**Purpose**: Visual connection status overlay in corner

```go
type StatusIndicator struct {
    // Positioning
    Corner      CornerPosition
    Size        image.Point
    Padding     int
    
    // Visual state
    Status      ConnectionStatus
    BlinkState  bool           // For "reconnecting" animation
    LastBlink   time.Time
    
    // Rendering
    Font        *LEDFont
    Colors      StatusColors
    
    // Configuration
    Enabled     bool
    AutoHide    time.Duration  // Hide after successful connection
}

type CornerPosition int
const (
    TopLeft CornerPosition = iota
    TopRight     // Recommended default
    BottomLeft
    BottomRight
)

type StatusColors struct {
    Connected    color.RGBA  // Green
    Connecting   color.RGBA  // Blue
    Disconnected color.RGBA  // Red
    Reconnecting color.RGBA  // Yellow (blinking)
    Failed       color.RGBA  // Red (solid)
    Background   color.RGBA  // Semi-transparent black
}
```

---

### 6. Pixel Buffer

**Purpose**: RGB frame buffer with efficient updates

```go
type PixelBuffer struct {
    // Dimensions
    Width   int
    Height  int
    
    // Data storage
    Current []byte    // RGB triplets (3 * W * H)
    Previous []byte   // For delta detection
    
    // Change tracking
    DirtyRegions []image.Rectangle
    ChangeHash   uint64
    
    // Access control
    mutex    sync.RWMutex
    
    // Performance
    pooledBuffers sync.Pool  // Reuse allocations
}
```

**Operations**:

- `SetPixel(x, y int, r, g, b uint8)` - Set single pixel
- `SetRegion(rect image.Rectangle, data []byte)` - Bulk update
- `GetChanged() []DeltaPixel` - Extract deltas since last frame
- `Flip()` - Swap current/previous buffers
- `Clear(color.RGBA)` - Fill with solid color

---

### 7. Render Context

**Purpose**: Frame rendering pipeline state

```go
type RenderContext struct {
    // Target
    Screen      *ebiten.Image
    Buffer      *PixelBuffer
    
    // Layers (rendering order)
    MatrixLayer  *ebiten.Image  // LED matrix pixels
    CrawlLayer   *ebiten.Image  // Scrolling text
    StatusLayer  *ebiten.Image  // Connection indicator
    
    // Scaling
    PixelSize    int            // LED pixel size in screen pixels
    Scale        float64        // Overall display scale
    
    // Performance
    FrameTime    time.Duration
    SkippedFrames int
    
    // Debug
    ShowFPS      bool
    ShowStats    bool
}
```

---

### 8. Display Configuration

**Purpose**: Runtime configuration and user preferences

```go
type DisplayConfig struct {
    // Matrix properties
    MatrixWidth    int
    MatrixHeight   int
    
    // Visual appearance
    PixelSize      int     // Screen pixels per LED pixel
    PixelSpacing   int     // Gap between LED pixels
    BackgroundColor color.RGBA
    
    // Status indicator
    StatusConfig   StatusConfig
    
    // Text crawl
    CrawlConfig    CrawlConfig
    
    // Performance
    TargetFPS      int
    VSync          bool
    
    // Debug
    DebugMode      bool
    ShowMetrics    bool
}

type StatusConfig struct {
    Enabled        bool
    Corner         CornerPosition
    AutoHide       time.Duration
    Size           image.Point
}

type CrawlConfig struct {
    DefaultSpeed   float64  // pixels/second
    Font           string   // font identifier
    Color          color.RGBA
    Y              int      // vertical position
}
```

---

### 9. LED Font

**Purpose**: Bitmap font optimized for LED matrix display

```go
type LEDFont struct {
    Name     string
    Width    int              // Character width in pixels
    Height   int              // Character height in pixels
    Spacing  int              // Pixels between characters
    
    // Glyph storage
    Glyphs   map[rune][8]uint8  // 8 rows × 5 bits packed
    
    // Metadata
    Baseline int              // Baseline offset from top
    CapHeight int             // Height of capital letters
    
    // Character sets
    ASCII    bool             // Basic ASCII support
    Extended bool             // Extended character support
}
```

**Font Formats**:

- **Compact**: 5×8 pixels, 8 bytes per character
- **Wide**: 8×8 pixels for better readability
- **Tall**: 5×16 pixels for large displays

---

## Entity Relationships

```mermaid
graph TD
    WR[WASM Renderer] --> PB[Pixel Buffer]
    WR --> WSC[WebSocket Client]
    WR --> SI[Status Indicator]
    WR --> CE[Crawl Engine]
    WR --> DC[Display Config]
    
    WSC --> CS[Connection State]
    WSC --> FD[Frame Data]
    
    CE --> CRS[Crawl State]
    CE --> LF[LED Font]
    
    SI --> CS
    
    PB --> RC[Render Context]
    RC --> Screen[Ebitengine Screen]
    
    FD --> PB
    CRS --> RC
    SI --> RC
```

---

## State Machine: Connection Lifecycle

```mermaid
stateDiagram-v2
    [*] --> Disconnected
    
    Disconnected --> Connecting: Start connection
    Connecting --> Connected: Handshake success
    Connecting --> Reconnecting: Connection failed
    
    Connected --> Disconnected: Server disconnect
    Connected --> Reconnecting: Network error
    
    Reconnecting --> Connecting: Retry attempt
    Reconnecting --> Failed: Max retries exceeded
    
    Failed --> Disconnected: Manual reset
    
    Connected --> Connected: Frame received
```

---

## State Machine: Frame Processing

```mermaid
stateDiagram-v2
    [*] --> Waiting
    
    Waiting --> Processing: Frame received
    Processing --> Rendering: Valid frame
    Processing --> Error: Invalid frame
    
    Rendering --> Complete: Render success
    Error --> Waiting: Error handled
    Complete --> Waiting: Ready for next
    
    Processing --> Processing: Delta frame merge
    Rendering --> Rendering: Multi-layer composite
```

---

## Memory Layout & Performance

### Pixel Buffer Memory Usage

For 64×64 RGB matrix:

- Current buffer: 64×64×3 = 12,288 bytes
- Previous buffer: 12,288 bytes  
- Total: ~24KB per matrix

### Frame Message Sizes

- **Full frame**: 8 bytes header + 12,288 bytes = 12,296 bytes
- **Delta frame**: 8 bytes header + (5 × changed pixels)
- **Typical delta**: 8 + (5 × 50) = 258 bytes (98% smaller)

### WebSocket Message Types

| Type | Size | Frequency | Purpose |
|------|------|-----------|---------|
| Full Frame | 12KB | Low (static screens) | Complete pixel data |
| Delta Frame | 0.2-2KB | High (animations) | Changed pixels only |
| Handshake | 64B | Once | Connection setup |
| Status | 32B | Periodic | Health monitoring |

---

## Validation Rules

### Frame Data Validation

1. **Header bounds**: Width/Height must match configured matrix size
2. **Sequence order**: Detect dropped or out-of-order frames  
3. **Data integrity**: Pixel data length must match header dimensions
4. **Delta consistency**: Delta offsets must be within buffer bounds

### Connection State Validation

1. **Timeout handling**: Connection attempts timeout after 10 seconds
2. **Backoff limits**: Maximum 30-second retry delay
3. **Error recovery**: Clear error state on successful reconnection
4. **Resource cleanup**: Close WebSocket on state transitions

### Performance Constraints

1. **Frame rate**: Target 60 FPS, degrade gracefully to 30 FPS
2. **Memory usage**: Stay below 50MB working set
3. **Latency**: <200ms from WebSocket message to screen render
4. **Buffer size**: Limit WebSocket message queue to 10 frames

---

This data model provides the foundation for Phase 1 contract specifications and Phase 2 implementation.
