# Renderer API Contract

**Date**: 2025-11-18
**Phase**: 1 - API Contract Design
**Status**: Draft
**Branch**: `006-ebitengine-wasm-renderer`
**Input**: Data model entities and research findings

This document specifies the public API for the Ebitengine WASM renderer module, including initialization, lifecycle management, and configuration.

---

## Overview

The renderer provides a clean interface for WebSocket frame processing, LED matrix display, and user interaction handling.

### Core Components

1. **WASMRenderer**: Main application controller
2. **RenderEngine**: Ebitengine game loop and graphics
3. **FrameProcessor**: WebSocket message handling
4. **ConfigManager**: Runtime configuration updates

---

## Service Interfaces

### WASMRenderer Interface

### Initialization

```go
// NewWASMRenderer creates and initializes the renderer
func NewWASMRenderer(config *DisplayConfig) (*WASMRenderer, error)

// Initialize sets up WebSocket connection and Ebitengine
func (r *WASMRenderer) Initialize(wsURL string) error

// Run starts the main game loop (blocking call)
func (r *WASMRenderer) Run() error

// Shutdown gracefully closes connections and releases resources
func (r *WASMRenderer) Shutdown() error
```

**Initialization Sequence**:

1. Validate configuration
2. Initialize pixel buffers
3. Setup WebSocket client
4. Start Ebitengine game loop
5. Begin frame processing

### Configuration Management

```go
// GetConfig returns current display configuration
func (r *WASMRenderer) GetConfig() *DisplayConfig

// UpdateConfig applies new configuration settings
func (r *WASMRenderer) UpdateConfig(config *DisplayConfig) error

// SetDebugMode enables/disables debug output
func (r *WASMRenderer) SetDebugMode(enabled bool)
```

### Connection Control

```go
// Connect establishes WebSocket connection to server
func (r *WASMRenderer) Connect(url string) error

// Disconnect closes WebSocket connection
func (r *WASMRenderer) Disconnect() error

// GetConnectionState returns current connection status
func (r *WASMRenderer) GetConnectionState() ConnectionState

// SetConnectionHandler registers callback for connection events
func (r *WASMRenderer) SetConnectionHandler(handler ConnectionHandler)
```

### Frame Processing

```go
// ProcessFrame handles incoming WebSocket frame data
func (r *WASMRenderer) ProcessFrame(data []byte) error

// GetFrameStats returns processing statistics
func (r *WASMRenderer) GetFrameStats() FrameStats

// SetFrameHandler registers callback for frame events
func (r *WASMRenderer) SetFrameHandler(handler FrameHandler)
```

---

## DisplayConfig Structure

```go
type DisplayConfig struct {
    // Matrix properties
    MatrixWidth    int    `json:"matrixWidth"`
    MatrixHeight   int    `json:"matrixHeight"`

    // Visual appearance
    PixelSize      int    `json:"pixelSize"`      // Screen pixels per LED pixel
    PixelSpacing   int    `json:"pixelSpacing"`   // Gap between LED pixels
    BackgroundColor RGBA  `json:"backgroundColor"`

    // Status indicator
    StatusEnabled  bool         `json:"statusEnabled"`
    StatusCorner   CornerPos    `json:"statusCorner"`
    StatusAutoHide Duration     `json:"statusAutoHide"`

    // Text crawl
    CrawlEnabled   bool         `json:"crawlEnabled"`
    CrawlSpeed     float64      `json:"crawlSpeed"`     // pixels/second
    CrawlColor     RGBA         `json:"crawlColor"`
    CrawlY         int          `json:"crawlY"`         // vertical position

    // Performance
    TargetFPS      int          `json:"targetFPS"`
    VSync          bool         `json:"vsync"`

    // Debug
    DebugMode      bool         `json:"debugMode"`
    ShowMetrics    bool         `json:"showMetrics"`
}

// Validation and defaults
func (c *DisplayConfig) Validate() error
func (c *DisplayConfig) SetDefaults()
```

**Configuration Validation Rules**:

- Matrix dimensions: 8×8 minimum, 256×256 maximum
- Pixel size: 1-20 pixels (browser performance limit)
- Target FPS: 1-120 (clamped to display refresh rate)
- Colors: Valid RGBA values (0-255 per channel)

---

## Event Handlers

### ConnectionHandler Interface

```go
type ConnectionHandler interface {
    OnConnecting(url string)
    OnConnected(handshake ServerHandshake)
    OnDisconnected(reason string)
    OnReconnecting(attempt int, delay time.Duration)
    OnError(err error)
}

// Built-in handlers
func NewConsoleConnectionHandler() ConnectionHandler
func NewStatusOverlayHandler() ConnectionHandler
```

### FrameHandler Interface

```go
type FrameHandler interface {
    OnFrameReceived(header FrameHeader)
    OnFrameProcessed(stats ProcessingStats)
    OnFrameError(err error, data []byte)
    OnSequenceGap(expected, received uint16)
}

// Built-in handlers
func NewMetricsFrameHandler() FrameHandler
func NewConsoleFrameHandler() FrameHandler
```

### Error Handler Interface

```go
type ErrorHandler interface {
    OnRenderError(err error)
    OnWebSocketError(err error)
    OnConfigError(err error)
    OnCriticalError(err error) // Requires manual intervention
}
```

---

## Statistics and Monitoring

### FrameStats Structure

```go
type FrameStats struct {
    // Processing metrics
    TotalFrames       uint64        `json:"totalFrames"`
    FullFrames        uint64        `json:"fullFrames"`
    DeltaFrames       uint64        `json:"deltaFrames"`
    DroppedFrames     uint64        `json:"droppedFrames"`
    ErrorFrames       uint64        `json:"errorFrames"`

    // Timing metrics
    AvgProcessTime    time.Duration `json:"avgProcessTime"`
    MaxProcessTime    time.Duration `json:"maxProcessTime"`
    AvgRenderTime     time.Duration `json:"avgRenderTime"`
    MaxRenderTime     time.Duration `json:"maxRenderTime"`

    // Data metrics
    TotalBytesReceived uint64       `json:"totalBytesReceived"`
    AvgFrameSize      uint64        `json:"avgFrameSize"`
    CompressionRatio  float64       `json:"compressionRatio"`

    // Current state
    CurrentFPS        float64       `json:"currentFPS"`
    LastFrameTime     time.Time     `json:"lastFrameTime"`
    SequenceNumber    uint16        `json:"sequenceNumber"`
}

func (s *FrameStats) Reset()
func (s *FrameStats) Update(frameData *FrameData, processTime time.Duration)
```

### ConnectionStats Structure

```go
type ConnectionStats struct {
    // Connection lifecycle
    ConnectionAttempts uint64        `json:"connectionAttempts"`
    SuccessfulConnections uint64     `json:"successfulConnections"`
    Disconnections     uint64        `json:"disconnections"`
    ReconnectAttempts  uint64        `json:"reconnectAttempts"`

    // Timing
    ConnectedSince     time.Time     `json:"connectedSince"`
    LastDisconnect     time.Time     `json:"lastDisconnect"`
    TotalUptime        time.Duration `json:"totalUptime"`

    // WebSocket metrics
    MessagesSent       uint64        `json:"messagesSent"`
    MessagesReceived   uint64        `json:"messagesReceived"`
    BytesSent          uint64        `json:"bytesSent"`
    BytesReceived      uint64        `json:"bytesReceived"`

    // Error tracking
    NetworkErrors      uint64        `json:"networkErrors"`
    ProtocolErrors     uint64        `json:"protocolErrors"`
    TimeoutErrors      uint64        `json:"timeoutErrors"`
}
```

---

## Lifecycle Management

### Startup Sequence

```go
func main() {
    // 1. Parse configuration from URL parameters or defaults
    config, err := parseConfig()
    if err != nil {
        log.Fatal("Configuration error:", err)
    }

    // 2. Create renderer instance
    renderer, err := NewWASMRenderer(config)
    if err != nil {
        log.Fatal("Renderer creation failed:", err)
    }

    // 3. Register event handlers
    renderer.SetConnectionHandler(&MyConnectionHandler{})
    renderer.SetFrameHandler(&MyFrameHandler{})

    // 4. Initialize and connect
    wsURL := getWebSocketURL()
    if err := renderer.Initialize(wsURL); err != nil {
        log.Fatal("Initialization failed:", err)
    }

    // 5. Start main loop (blocks until shutdown)
    if err := renderer.Run(); err != nil {
        log.Fatal("Runtime error:", err)
    }
}
```

### Shutdown Sequence

```go
func (r *WASMRenderer) Shutdown() error {
    r.shutdownMutex.Lock()
    defer r.shutdownMutex.Unlock()

    if r.isShutdown {
        return nil
    }

    // 1. Stop accepting new frames
    r.frameProcessor.Stop()

    // 2. Close WebSocket connection
    if r.wsClient != nil {
        r.wsClient.Close()
    }

    // 3. Stop Ebitengine game loop
    r.gameLoop.Stop()

    // 4. Release pixel buffers
    r.pixelBuffer.Release()

    // 5. Clean up resources
    r.cleanup()

    r.isShutdown = true
    return nil
}
```

---

## Error Handling

### Error Types

```go
const (
    ErrConfigInvalid    = "invalid configuration"
    ErrConnectionFailed = "websocket connection failed"
    ErrFrameInvalid     = "invalid frame data"
    ErrRenderFailed     = "rendering failed"
    ErrShutdownTimeout  = "shutdown timeout"
)

type RendererError struct {
    Type      string    `json:"type"`
    Message   string    `json:"message"`
    Timestamp time.Time `json:"timestamp"`
    Context   map[string]interface{} `json:"context"`
}

func (e *RendererError) Error() string
func (e *RendererError) IsRecoverable() bool
```

### Error Recovery

**Recoverable Errors**:

- Invalid frame data → Skip frame, continue processing
- WebSocket disconnect → Attempt reconnection
- Temporary render failure → Retry with previous frame

**Non-Recoverable Errors**:

- Invalid configuration → Require page reload
- Ebitengine initialization failure → Display error message
- Memory allocation failure → Graceful degradation

---

## Performance Optimization

### Memory Management

```go
// Pixel buffer pooling
type PixelBufferPool struct {
    pool sync.Pool
}

func (p *PixelBufferPool) Get(width, height int) *PixelBuffer
func (p *PixelBufferPool) Put(buffer *PixelBuffer)

// Frame data recycling
type FrameDataPool struct {
    fullFrames  sync.Pool
    deltaFrames sync.Pool
}
```

### CPU Optimization

```go
// Frame processing pipeline
type FrameProcessor struct {
    inputQueue    chan []byte
    outputQueue   chan *FrameData
    workerPool    []*Worker
    maxQueueSize  int
}

// Non-blocking frame submission
func (p *FrameProcessor) SubmitFrame(data []byte) bool
func (p *FrameProcessor) GetProcessedFrame() *FrameData
```

### Render Optimization

```go
// Adaptive frame rate
func (r *RenderEngine) UpdateTargetFPS(current, target float64) {
    if current < target*0.9 {
        r.targetFPS = max(30, r.targetFPS-5)
    } else if current > target*1.1 {
        r.targetFPS = min(120, r.targetFPS+5)
    }
}

// Dirty region tracking
func (r *RenderEngine) MarkDirtyRegion(rect image.Rectangle)
func (r *RenderEngine) RenderDirtyRegions() error
```

---

## Browser Integration

### JavaScript Interface

```javascript
// WASM module interface
class WASMRenderer {
    constructor(config) { /* ... */ }

    // Lifecycle
    async initialize(wsURL) { /* ... */ }
    async shutdown() { /* ... */ }

    // Configuration
    updateConfig(config) { /* ... */ }
    getStats() { /* ... */ }

    // Event handling
    addEventListener(type, callback) { /* ... */ }
    removeEventListener(type, callback) { /* ... */ }
}

// Usage example
const renderer = new WASMRenderer({
    matrixWidth: 64,
    matrixHeight: 32,
    pixelSize: 8
});

renderer.addEventListener('connected', () => {
    console.log('Connected to scoreboard');
});

await renderer.initialize('ws://localhost:8080/ws');
```

### URL Configuration

```text
# Configuration via URL parameters
https://example.com/wasm-renderer?
    width=64&
    height=32&
    pixelSize=8&
    wsURL=ws://scoreboard.local:8080/ws&
    debug=true
```

---

## Testing Interface

### Mock Components

```go
// Mock WebSocket for testing
type MockWebSocketClient struct {
    messages [][]byte
    errors   []error
}

func (m *MockWebSocketClient) SendFrame(data []byte)
func (m *MockWebSocketClient) SimulateDisconnect()

// Mock renderer for unit tests
type MockRenderer struct {
    frames    []*FrameData
    stats     FrameStats
    lastError error
}

func NewMockRenderer() *MockRenderer
func (m *MockRenderer) AssertFrameReceived(t *testing.T, expected *FrameData)
```

### Test Utilities

```go
// Frame generation for testing
func GenerateTestFrame(width, height int, pattern string) *FrameData
func GenerateDeltaFrame(base *FrameData, changes []PixelChange) *FrameData

// Performance benchmarking
func BenchmarkFrameProcessing(b *testing.B, frameSize int)
func BenchmarkRenderPipeline(b *testing.B, config *DisplayConfig)
```

---

This API contract provides a comprehensive interface for WASM renderer implementation while maintaining simplicity and performance for browser-based LED matrix display applications.
