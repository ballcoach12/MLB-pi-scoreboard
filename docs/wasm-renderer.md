# WebAssembly LED Matrix Renderer

## Overview

This document outlines the design for a future high-performance WebAssembly (WASM) renderer for the MLB LED scoreboard emulator. The WASM renderer will replace the current JavaScript Canvas API implementation to achieve lower latency, higher frame rates, and more efficient memory usage.

## Current Implementation Limitations

The existing `emulator.html` uses JavaScript with HTML5 Canvas API:

### Performance Characteristics
- **Frame Rendering**: ~2-3ms per frame (64x64 matrix, 4096 pixels)
- **Memory Allocation**: New arrays allocated per frame
- **JSON Parsing**: ~0.5ms per WebSocket message
- **Base64 Decoding**: ~0.3ms for pixel data
- **Canvas API Overhead**: ~1ms for putImageData

### Bottlenecks
1. **Garbage Collection**: Per-frame allocations trigger GC pauses
2. **Serialization**: JSON encoding/decoding overhead
3. **Type Conversions**: String to binary conversions
4. **Single-Threaded**: JavaScript main thread handles all work

### Target Metrics (Current)
- **Frame Rate**: 30 FPS (33.3ms budget)
- **Latency**: ~50-100ms end-to-end
- **CPU Usage**: 15-25% (single core)
- **Memory**: ~10MB stable state

## WASM Renderer Design

### Architecture

```text
┌─────────────────────────────────────────────────────┐
│                   Browser                            │
│                                                      │
│  ┌────────────────┐         ┌──────────────────┐   │
│  │   JavaScript   │         │  WASM Module     │   │
│  │   WebSocket    │────────▶│  (Rust/Go)       │   │
│  │   Client       │         │                  │   │
│  └────────────────┘         │  - Frame Decoder │   │
│         │                   │  - Pixel Buffer  │   │
│         │                   │  - Color Mapping │   │
│         │                   │  - Canvas API    │   │
│         ▼                   └──────────────────┘   │
│  ┌────────────────┐                │               │
│  │  Canvas 2D     │◀───────────────┘               │
│  │  Context       │                                │
│  └────────────────┘                                │
└─────────────────────────────────────────────────────┘
```

### Implementation Language Options

#### Option 1: Rust + wasm-bindgen
**Pros**:
- Zero-cost abstractions
- Strong type safety
- Excellent WASM tooling (wasm-pack)
- Memory safety guarantees
- Active ecosystem (web-sys, js-sys)

**Cons**:
- Learning curve for team
- Build complexity
- Larger binary size (~100-200KB)

#### Option 2: Go + TinyGo
**Pros**:
- Team already uses Go
- Simpler FFI bindings
- Garbage collection (less manual memory management)
- Standard library compatibility

**Cons**:
- Larger binary size (~500KB-1MB)
- GC pauses (though smaller than JS)
- Less mature WASM support
- syscall/js overhead

#### Recommendation: **Rust**
For maximum performance and control over memory, Rust is preferred despite the learning curve.

### Core Components

#### 1. Frame Decoder
```rust
pub struct FrameDecoder {
    width: u32,
    height: u32,
    pixel_buffer: Vec<u8>, // RGBA buffer
}

impl FrameDecoder {
    pub fn decode(&mut self, json_data: &str) -> Result<(), Error> {
        // Parse JSON without allocations (serde_json + zero-copy)
        // Decode base64 pixel data directly into buffer
        // Apply color corrections/gamma if needed
    }
}
```

#### 2. Pixel Buffer Manager
```rust
pub struct PixelBuffer {
    rgba_data: Vec<u8>,  // Pre-allocated buffer
    width: u32,
    height: u32,
}

impl PixelBuffer {
    pub fn get_image_data(&self) -> ImageData {
        // Return view into buffer without copying
        ImageData::new_with_u8_clamped_array(
            Clamped(&self.rgba_data),
            self.width,
        )
    }
}
```

#### 3. Renderer Interface
```rust
#[wasm_bindgen]
pub struct WasmRenderer {
    decoder: FrameDecoder,
    buffer: PixelBuffer,
    ctx: CanvasRenderingContext2d,
}

#[wasm_bindgen]
impl WasmRenderer {
    pub fn new(canvas_id: &str, width: u32, height: u32) -> Self {
        // Initialize canvas context from DOM
    }
    
    pub fn render_frame(&mut self, json_frame: &str) {
        // 1. Decode JSON to pixel buffer
        // 2. Render buffer to canvas (putImageData)
        // 3. Update stats counters
    }
    
    pub fn get_stats(&self) -> JsValue {
        // Return performance metrics to JS
    }
}
```

### JavaScript Integration

```javascript
import init, { WasmRenderer } from './led_renderer.js';

async function setupWasmRenderer() {
    await init(); // Load WASM module
    
    const renderer = WasmRenderer.new('led-canvas', 64, 64);
    
    ws.onmessage = (event) => {
        renderer.render_frame(event.data); // Direct WASM call
    };
}
```

### Performance Targets

#### Frame Processing
- **JSON Parsing**: <0.2ms (serde_json zero-copy)
- **Base64 Decode**: <0.1ms (direct buffer write)
- **Canvas Render**: <0.5ms (putImageData)
- **Total Per Frame**: <1ms (down from ~3ms)

#### System Metrics
- **Frame Rate**: 60 FPS (16.7ms budget)
- **Latency**: <30ms end-to-end
- **CPU Usage**: <10% (single core)
- **Memory**: <5MB stable state
- **Binary Size**: ~150KB (gzip compressed)

### Memory Management

#### Buffer Pooling
```rust
pub struct BufferPool {
    buffers: Vec<Vec<u8>>,
    available: usize,
}

impl BufferPool {
    pub fn acquire(&mut self) -> Vec<u8> {
        self.buffers.pop().unwrap_or_else(|| {
            vec![0; BUFFER_SIZE]
        })
    }
    
    pub fn release(&mut self, buffer: Vec<u8>) {
        if self.buffers.len() < MAX_POOLED {
            self.buffers.push(buffer);
        }
    }
}
```

#### Zero-Copy Decoding
```rust
use serde::Deserialize;

#[derive(Deserialize)]
struct FrameMessage<'a> {
    #[serde(borrow)]
    pixels: &'a str, // Borrowed from input, no allocation
    width: u32,
    height: u32,
}
```

## Build Pipeline

### Development
```bash
# Install Rust + wasm-pack
curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh
cargo install wasm-pack

# Build WASM module
cd internal/web/wasm-renderer
wasm-pack build --target web --out-dir ../assets/wasm

# Development server with hot reload
wasm-pack build --dev && python3 -m http.server 8080
```

### Production
```bash
# Optimized build with size optimization
wasm-pack build --release --target web --out-dir ../assets/wasm

# Post-processing
wasm-opt -Oz -o renderer_bg.wasm renderer_bg.wasm  # Size optimization
gzip -9 renderer_bg.wasm                             # Compression
```

### Integration with Go Build
```makefile
.PHONY: build-wasm
build-wasm:
	cd internal/web/wasm-renderer && wasm-pack build --release --target web
	cp internal/web/wasm-renderer/pkg/*.wasm internal/web/assets/
	cp internal/web/wasm-renderer/pkg/*.js internal/web/assets/

.PHONY: build
build: build-wasm
	go build -o bin/mlb-scoreboard ./cmd/scoreboard
```

## Fallback Strategy

Support progressive enhancement with JavaScript fallback:

```javascript
async function initRenderer() {
    if (typeof WebAssembly === 'object') {
        try {
            await setupWasmRenderer();
            console.log('WASM renderer initialized');
            return;
        } catch (e) {
            console.warn('WASM failed, falling back to Canvas:', e);
        }
    }
    
    // Fallback to existing Canvas implementation
    setupCanvasRenderer();
}
```

## Testing Strategy

### Unit Tests (Rust)
```rust
#[cfg(test)]
mod tests {
    use super::*;
    
    #[test]
    fn test_decode_frame() {
        let json = r#"{"width":64,"height":64,"pixels":"..."}"#;
        let mut decoder = FrameDecoder::new(64, 64);
        assert!(decoder.decode(json).is_ok());
    }
    
    #[test]
    fn test_buffer_pool_reuse() {
        let mut pool = BufferPool::new();
        let buf1 = pool.acquire();
        pool.release(buf1);
        let buf2 = pool.acquire();
        assert_eq!(pool.buffers.len(), 0); // Buffer was reused
    }
}
```

### Performance Benchmarks
```rust
use criterion::{black_box, criterion_group, criterion_main, Criterion};

fn bench_frame_decode(c: &mut Criterion) {
    let json = generate_test_frame(64, 64);
    let mut decoder = FrameDecoder::new(64, 64);
    
    c.bench_function("decode 64x64 frame", |b| {
        b.iter(|| decoder.decode(black_box(&json)))
    });
}

criterion_group!(benches, bench_frame_decode);
criterion_main!(benches);
```

### Browser Testing
```javascript
// Measure end-to-end latency
const startTime = performance.now();
renderer.render_frame(frameData);
const endTime = performance.now();
console.log(`Render time: ${endTime - startTime}ms`);

// Memory profiling
const before = performance.memory.usedJSHeapSize;
for (let i = 0; i < 1000; i++) {
    renderer.render_frame(testFrame);
}
const after = performance.memory.usedJSHeapSize;
console.log(`Memory delta: ${(after - before) / 1024 / 1024}MB`);
```

## Migration Plan

### Phase 1: Prototype (1 week)
- Set up Rust project structure
- Implement basic frame decoder
- Create minimal Canvas renderer
- Benchmark against JS implementation

### Phase 2: Feature Parity (2 weeks)
- Implement all current emulator features
- Add buffer pooling and optimizations
- Create JS fallback wrapper
- Browser compatibility testing

### Phase 3: Integration (1 week)
- Wire into Go build system
- Update emulator.html to use WASM
- Add feature detection and fallback
- Performance testing and tuning

### Phase 4: Production (1 week)
- Documentation updates
- User acceptance testing
- Gradual rollout with metrics
- Monitor performance in production

## Success Metrics

### Performance
- [ ] 60 FPS sustained frame rate (64x64 matrix)
- [ ] <30ms end-to-end latency
- [ ] <10% CPU usage (single core)
- [ ] <5MB memory footprint
- [ ] No GC pauses >5ms

### Quality
- [ ] Zero visual regressions
- [ ] Works in all major browsers (Chrome, Firefox, Safari, Edge)
- [ ] Graceful fallback to Canvas API
- [ ] No WASM-related console errors

### User Experience
- [ ] Faster initial page load (smaller JS bundle)
- [ ] Smoother animations
- [ ] Lower battery consumption on mobile
- [ ] Better performance on low-end devices

## References

- [WebAssembly Official Site](https://webassembly.org/)
- [Rust and WebAssembly Book](https://rustwasm.github.io/docs/book/)
- [wasm-bindgen Guide](https://rustwasm.github.io/wasm-bindgen/)
- [WebAssembly Performance](https://v8.dev/blog/emscripten-llvm-wasm)
- [Canvas API Performance](https://developer.mozilla.org/en-US/docs/Web/API/Canvas_API/Tutorial/Optimizing_canvas)

## Appendix: Alternative Approaches

### Offscreen Canvas + Worker
Keep JavaScript but move rendering to Web Worker:
- **Pros**: No new language, simpler
- **Cons**: Still has JSON/Canvas overhead, thread coordination complexity

### WebGL Renderer
Use GPU shaders for pixel rendering:
- **Pros**: Hardware acceleration, very fast
- **Cons**: Overkill for simple pixel grid, compatibility issues, complexity

### AssemblyScript
TypeScript-to-WASM compiler:
- **Pros**: Familiar syntax for TS developers
- **Cons**: Less mature, smaller ecosystem, slower than Rust
