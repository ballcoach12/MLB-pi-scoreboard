# Frame Encoding Contract

**Date**: 2025-11-18
**Phase**: 1 - API Contract Design
**Status**: Draft
**Branch**: `006-ebitengine-wasm-renderer`
**Input**: Research findings and WebSocket protocol specification

This document specifies the binary encoding format for LED matrix frame data transmission.

---

## Frame Data Encoding Overview

Frame data uses **little-endian** binary encoding for cross-platform compatibility and optimal parsing performance in WebAssembly.

### Encoding Principles

1. **Compactness**: Minimize bandwidth usage for real-time updates
2. **Simplicity**: Fast parsing in WASM with minimal CPU overhead
3. **Extensibility**: Reserved fields for future features
4. **Error Detection**: Built-in validation and sequence tracking

---

## Frame Header Format

**Size**: 8 bytes (64 bits)
**Byte Order**: Little-endian

```text
Offset | Size | Field     | Type   | Range        | Description
-------|------|-----------|--------|--------------|---------------------------
0      | 2    | Width     | uint16 | 1-256        | Matrix width in pixels
2      | 2    | Height    | uint16 | 1-256        | Matrix height in pixels
4      | 1    | Flags     | uint8  | 0x00-0xFF    | Frame type and metadata
5      | 1    | Reserved  | uint8  | 0x00         | Future use (must be zero)
6      | 2    | Sequence  | uint16 | 0-65535      | Frame sequence number
```

### Frame Flags (Offset 4)

```text
Bit | Mask | Name           | Description
----|------|----------------|--------------------------------
0   | 0x01 | FULL_FRAME     | 1=Full frame, 0=Delta frame
1   | 0x02 | STATUS_UPDATE  | 1=Status overlay changed
2   | 0x04 | CRAWL_UPDATE   | 1=Crawl text changed
3   | 0x08 | COMPRESSED     | 1=Data compressed (future)
4   | 0x10 | PRIORITY       | 1=High priority frame
5   | 0x20 | RESERVED_5     | Reserved (must be 0)
6   | 0x40 | RESERVED_6     | Reserved (must be 0)
7   | 0x80 | RESERVED_7     | Reserved (must be 0)
```

**Flag Combinations**:

- `0x01` - Standard full frame
- `0x00` - Delta frame with pixel changes
- `0x03` - Full frame with status overlay update
- `0x05` - Full frame with crawl text update
- `0x11` - High priority full frame (emergency updates)

---

## Full Frame Encoding

**Purpose**: Complete pixel data for entire LED matrix

### Data Layout

```text
[8-byte Header][RGB Pixel Array]
```

### RGB Pixel Array

**Format**: Packed RGB triplets (3 bytes per pixel)
**Order**: Left-to-right, top-to-bottom (row-major)
**Size**: `3 × Width × Height` bytes

```text
Pixel Layout:
[R₀,G₀,B₀][R₁,G₁,B₁][R₂,G₂,B₂]...[Rₙ,Gₙ,Bₙ]

Where n = (Width × Height) - 1
```

**Pixel Index Calculation**:

```go
pixelIndex := (y * width) + x
byteOffset := pixelIndex * 3
r := pixelData[byteOffset + 0]
g := pixelData[byteOffset + 1]
b := pixelData[byteOffset + 2]
```

### Example: 32×32 Matrix

```text
Header: [32,00,32,00,01,00,42,01]  // Width=32, Height=32, Flags=0x01, Seq=322
Pixels: [FF,00,00][00,FF,00][00,00,FF]...  // Red, Green, Blue pixels...
Total Size: 8 + (32×32×3) = 8 + 3072 = 3080 bytes
```

---

## Delta Frame Encoding

**Purpose**: Transmit only changed pixels for bandwidth efficiency

### Data Layout

```text
[8-byte Header][2-byte Count][Delta Pixel Array]
```

### Delta Pixel Format

**Size**: 5 bytes per changed pixel

```text
Offset | Size | Field  | Type   | Description
-------|------|--------|--------|---------------------------
0      | 2    | Index  | uint16 | Linear pixel index
2      | 1    | R      | uint8  | Red value (0-255)
3      | 1    | G      | uint8  | Green value (0-255)
4      | 1    | B      | uint8  | Blue value (0-255)
```

### Delta Array Structure

```text
[Count: uint16][Pixel₀: 5 bytes][Pixel₁: 5 bytes]...[Pixelₙ: 5 bytes]
```

**Count Field**: Number of changed pixels (0-65535)
**Maximum Delta Size**: 2 + (65535 × 5) = 327,677 bytes

### Example: 3 Changed Pixels

```text
Header: [64,00,32,00,00,00,43,01]  // 64×32, Delta, Seq=323
Count:  [03,00]                     // 3 changed pixels
Pixel0: [00,04,FF,00,00]           // Index=1024, Red pixel
Pixel1: [01,04,00,FF,00]           // Index=1025, Green pixel
Pixel2: [02,04,00,00,FF]           // Index=1026, Blue pixel
Total: 8 + 2 + (3×5) = 25 bytes
```

**Bandwidth Savings**: 25 bytes vs 6,152 bytes (99.6% reduction)

---

## Compression Support (Future)

**Status**: Reserved for future implementation
**Flag**: `COMPRESSED` (0x08)

### Proposed Compression Formats

1. **LZ4**: Fast decompression for real-time updates
2. **Run-Length Encoding**: Efficient for large solid color areas
3. **Color Palette**: Reduce to indexed colors for retro LED aesthetic

### Compression Header Extension

```text
[Standard Header][1-byte Codec][Compressed Data]
```

**Codec Values**:

- `0x00` - No compression (current default)
- `0x01` - LZ4 compression
- `0x02` - RLE compression
- `0x03` - Palette compression

---

## Validation Rules

### Header Validation

1. **Dimension Bounds**: `1 ≤ Width,Height ≤ 256`
2. **Reserved Fields**: Must be zero for forward compatibility
3. **Flag Consistency**: Invalid flag combinations rejected
4. **Sequence Monotonic**: Detect dropped frames (gaps allowed)

### Data Validation

1. **Size Consistency**:
   - Full frame: Pixel data length = `Width × Height × 3`
   - Delta frame: Count matches actual delta pixel count
2. **Index Bounds**: Delta pixel indices within matrix bounds
3. **Color Values**: RGB values 0-255 (already constrained by uint8)

### Error Handling

**Invalid Header**: Send error response, request full frame
**Size Mismatch**: Ignore frame, increment error counter
**Sequence Gap**: Log warning, continue processing
**Index Out-of-Bounds**: Ignore invalid delta pixels

---

## Performance Characteristics

### Full Frame Performance

**32×32 Matrix**:

- Size: 3,080 bytes
- Parse time: ~0.1ms (WASM)
- Render time: ~2ms (Ebitengine)

**64×32 Matrix**:

- Size: 6,152 bytes
- Parse time: ~0.2ms (WASM)
- Render time: ~3ms (Ebitengine)

**64×64 Matrix**:

- Size: 12,296 bytes
- Parse time: ~0.3ms (WASM)
- Render time: ~5ms (Ebitengine)

### Delta Frame Performance

**Typical Usage**:

- **Static Screens**: 0-5 changed pixels (25-65 bytes)
- **Scrolling Text**: 20-50 changed pixels (102-252 bytes)
- **Animations**: 100-500 changed pixels (502-2,502 bytes)

**Break-even Point**: Delta frames beneficial when <30% pixels changed

### Network Performance

**Target Latency**: <200ms end-to-end (WebSocket → WASM → Screen)

**Breakdown**:

- Network transmission: <50ms
- WebSocket processing: <10ms
- WASM parsing: <1ms
- Frame rendering: <5ms
- Display update: <16ms (60 FPS)
- Buffer: 118ms remaining

---

## Implementation Guidelines

### Client-Side Parsing

```go
type FrameParser struct {
    expectedSeq uint16
    lastFrame   *FrameData
    errorCount  int
}

func (p *FrameParser) Parse(data []byte) (*FrameData, error) {
    if len(data) < 8 {
        return nil, ErrInvalidHeader
    }

    // Parse header
    header := parseHeader(data[:8])

    // Validate dimensions
    if header.Width == 0 || header.Height == 0 {
        return nil, ErrInvalidDimensions
    }

    // Parse pixel data based on frame type
    if header.Flags&FULL_FRAME != 0 {
        return p.parseFullFrame(header, data[8:])
    } else {
        return p.parseDeltaFrame(header, data[8:])
    }
}
```

### Delta Application

```go
func (pb *PixelBuffer) ApplyDelta(deltas []DeltaPixel) error {
    for _, delta := range deltas {
        if delta.Index >= uint16(len(pb.data)/3) {
            continue // Skip out-of-bounds pixels
        }

        offset := int(delta.Index) * 3
        pb.data[offset+0] = delta.R
        pb.data[offset+1] = delta.G
        pb.data[offset+2] = delta.B
    }
    return nil
}
```

### Server-Side Optimization

```go
func (s *Server) shouldSendDelta(current, previous *FrameData) bool {
    changedPixels := countChangedPixels(current, previous)
    totalPixels := current.Width * current.Height

    // Send delta if <30% changed and >10 total changes
    changeRatio := float64(changedPixels) / float64(totalPixels)
    return changeRatio < 0.3 && changedPixels > 10
}
```

---

## Testing Requirements

### Unit Tests

1. **Header Parsing**: Valid/invalid header combinations
2. **Full Frame**: Various matrix sizes and pixel patterns
3. **Delta Frame**: Edge cases (0 changes, max changes, out-of-bounds)
4. **Validation**: Error handling for malformed data

### Integration Tests

1. **Round-trip**: Encode frame → Parse → Compare with original
2. **Sequence**: Multiple frames with proper sequence numbering
3. **Performance**: Parse timing under various data sizes
4. **Network**: WebSocket transmission with real binary data

### Visual Tests

1. **Pixel Accuracy**: Rendered output matches expected colors
2. **Delta Consistency**: Delta application produces identical result to full frame
3. **Animation Smoothness**: Delta updates maintain smooth motion
4. **Error Recovery**: Graceful handling of corrupted frames

---

This encoding specification ensures efficient, reliable transmission of LED matrix data while maintaining compatibility with the WebSocket protocol and WASM parsing requirements.
