# WebSocket Protocol Contract

**Date**: 2025-11-18
**Phase**: 1 - API Contract Design
**Status**: Draft
**Branch**: `006-ebitengine-wasm-renderer`
**Input**: Research findings from `/specs/006-ebitengine-wasm-renderer/research.md`

This document specifies the complete WebSocket message protocol between the server and WASM client.

---

## Overview

All WebSocket messages use **binary encoding** for optimal performance and bandwidth efficiency.

### Message Structure

```
[1 byte: Message Type][Variable: Message Body]
```

**Message Types**:

- `0x01` - Frame Update (full or delta)
- `0x02` - Connection Handshake
- `0x03` - Status Update
- `0x04` - Configuration Change
- `0xFF` - Error Response

---

## API Endpoints

### Frame Update Messages (0x01)

**Purpose**: Transmit LED matrix pixel data to client

### Frame Header (8 bytes)

```
Offset | Size | Field     | Type   | Description
-------|------|-----------|--------|---------------------------
0      | 1    | Type      | uint8  | 0x01 (Frame Update)
1      | 2    | Width     | uint16 | Matrix width (little-endian)
3      | 2    | Height    | uint16 | Matrix height (little-endian)
5      | 1    | Flags     | uint8  | Frame flags (see below)
6      | 1    | Reserved  | uint8  | Padding/future use (0x00)
7      | 2    | Sequence  | uint16 | Frame sequence number
```

### Frame Flags (offset 5)

```
Bit | Mask | Meaning
----|------|------------------
0   | 0x01 | Full frame (1) vs Delta frame (0)
1   | 0x02 | Status overlay updated (1) or unchanged (0)
2   | 0x04 | Crawl text updated (1) or unchanged (0)
3   | 0x08 | Reserved
4   | 0x10 | Reserved
5   | 0x20 | Reserved
6   | 0x40 | Reserved
7   | 0x80 | Reserved
```

### Full Frame Body

**Format**: `[8-byte header][RGB pixel data]`

**Pixel Data Layout**:

```
[R0,G0,B0][R1,G1,B1][R2,G2,B2]...[Rn,Gn,Bn]
```

**Pixel Order**: Left-to-right, top-to-bottom
**Size**: `3 × Width × Height` bytes

**Example** (32×32 matrix):

- Header: 8 bytes
- Pixel data: 3 × 32 × 32 = 3,072 bytes
- Total: 3,080 bytes

### Delta Frame Body

**Format**: `[8-byte header][2-byte count][delta pixels...]`

**Delta Pixel Format** (5 bytes each):

```
Offset | Size | Field  | Description
-------|------|--------|-------------------------
0      | 2    | Index  | Linear pixel index (uint16)
2      | 1    | R      | Red value (uint8)
3      | 1    | G      | Green value (uint8)
4      | 1    | B      | Blue value (uint8)
```

**Pixel Index Calculation**:

```go
index := y * width + x  // Linear index from (x,y) coordinates
```

**Example Delta Frame**:

```
[Header: 8 bytes]
[Count: 2 bytes = 0x0003]  // 3 changed pixels
[Pixel 0: index=1024, R=255, G=0, B=0]     // 5 bytes
[Pixel 1: index=1025, R=0, G=255, B=0]     // 5 bytes
[Pixel 2: index=1026, R=0, G=0, B=255]     // 5 bytes
```

**Total**: 8 + 2 + (3 × 5) = 25 bytes

---

## Connection Handshake Messages (0x02)

### Client → Server Handshake

**Purpose**: Negotiate connection parameters and capabilities

```
Offset | Size | Field            | Description
-------|------|------------------|---------------------------
0      | 1    | Type             | 0x02 (Handshake)
1      | 1    | Version          | Protocol version (0x01)
2      | 1    | Flags            | Client capabilities
3      | 1    | Reserved         | 0x00
4      | 2    | PreferredWidth   | Preferred matrix width
6      | 2    | PreferredHeight  | Preferred matrix height
8      | 4    | ClientID         | Random client identifier
12     | N    | UserAgent        | UTF-8 string (length-prefixed)
```

**Client Capability Flags**:

```
Bit | Meaning
----|------------------
0   | Supports delta frames
1   | Supports compression
2   | Supports status overlay
3   | Supports text crawl
4-7 | Reserved (must be 0)
```

**UserAgent Format**:

```
[1 byte: length][N bytes: UTF-8 string]
Example: [0x18]"WASMRenderer/1.0 Ebitengine/2.9"
```

### Server → Client Handshake Response

```
Offset | Size | Field           | Description
-------|------|-----------------|---------------------------
0      | 1    | Type            | 0x02 (Handshake)
1      | 1    | Status          | 0x00=Success, 0x01=Error
2      | 2    | MatrixWidth     | Actual matrix width
4      | 2    | MatrixHeight    | Actual matrix height
6      | 1    | ServerFlags     | Server capabilities
7      | 1    | UpdateRate      | Target FPS (0=variable)
8      | 4    | SessionID       | Server-assigned session ID
12     | N    | ServerInfo      | JSON metadata (length-prefixed)
```

**Server Capability Flags**:

```
Bit | Meaning
----|------------------
0   | Will send delta frames
1   | Supports compression
2   | Will send status updates
3   | Will send crawl updates
4-7 | Reserved
```

**ServerInfo JSON Example**:

```json
{
  "server": "MLB-Scoreboard/1.0",
  "features": ["delta", "crawl", "status"],
  "maxClients": 100,
  "updateInterval": 33
}
```

---

## Status Update Messages (0x03)

**Purpose**: Notify client of server health and connection status

```
Offset | Size | Field      | Description
-------|------|------------|---------------------------
0      | 1    | Type       | 0x03 (Status Update)
1      | 1    | Status     | Server status code
2      | 4    | Timestamp  | Unix timestamp (uint32)
6      | 2    | ClientCount| Connected client count
8      | N    | Message    | UTF-8 status message (length-prefixed)
```

**Status Codes**:

```
Code | Meaning
-----|------------------------
0x00 | Healthy
0x01 | High load (>80% CPU)
0x02 | Memory pressure
0x03 | Data source offline
0x04 | Scheduled maintenance
0xFF | Critical error
```

**Status Message Examples**:

- `[0x00]` (Healthy, no message)
- `[0x10]"Server restarting in 60s"`
- `[0x0C]"MLB API offline"`

---

## Configuration Change Messages (0x04)

**Purpose**: Update client display settings during runtime

```
Offset | Size | Field     | Description
-------|------|-----------|---------------------------
0      | 1    | Type      | 0x04 (Configuration)
1      | 1    | ConfigType| Configuration category
2      | N    | Data      | Type-specific configuration
```

**Configuration Types**:

- `0x01` - Matrix dimensions change
- `0x02` - Display appearance update
- `0x03` - Crawl settings change
- `0x04` - Status indicator settings

### Matrix Dimensions (0x01)

```
Offset | Size | Field     | Description
-------|------|-----------|---------------------------
2      | 2    | NewWidth  | New matrix width
4      | 2    | NewHeight | New matrix height
6      | 1    | Transition| Transition type (0=immediate)
```

### Crawl Settings (0x03)

```
Offset | Size | Field     | Description
-------|------|-----------|---------------------------
2      | 2    | Speed     | Pixels per second (uint16)
4      | 1    | Direction | 0=L2R, 1=R2L, 2=T2B, 3=B2T
5      | 1    | Y         | Vertical position
6      | N    | Text      | UTF-8 crawl text (length-prefixed)
```

---

## Error Response Messages (0xFF)

**Purpose**: Report protocol or processing errors

```
Offset | Size | Field      | Description
-------|------|------------|---------------------------
0      | 1    | Type       | 0xFF (Error)
1      | 1    | ErrorCode  | Error category
2      | 2    | Sequence   | Failed message sequence (if applicable)
4      | N    | ErrorMsg   | UTF-8 error description (length-prefixed)
```

**Error Codes**:

```
Code | Meaning
-----|------------------------
0x01 | Invalid message format
0x02 | Unsupported message type
0x03 | Invalid frame dimensions
0x04 | Sequence number gap
0x05 | Client buffer full
0x10 | Authentication required
0x11 | Rate limit exceeded
0x20 | Server error
```

---

## Connection Flow

### Initial Connection

```mermaid
sequenceDiagram
    participant C as WASM Client
    participant S as Server

    C->>S: WebSocket Connect
    S->>C: WebSocket Accept

    C->>S: Client Handshake (0x02)
    S->>C: Server Handshake Response (0x02)

    Note over C,S: Connection established

    S->>C: Initial Full Frame (0x01)
    C->>C: Render frame

    loop Ongoing Updates
        S->>C: Delta Frame (0x01)
        C->>C: Apply delta & render
    end
```

### Error Recovery

```mermaid
sequenceDiagram
    participant C as WASM Client
    participant S as Server

    Note over C,S: Connection active

    S->>C: Frame (sequence=100)
    C->>C: Process frame

    Note over C,S: Network error - frame 101 lost

    S->>C: Frame (sequence=102)
    C->>C: Detect gap (expected 101)
    C->>S: Error Response (0xFF, code=0x04)

    S->>C: Full Frame (sequence=103)
    C->>C: Reset state, render frame

    Note over C,S: Recovery complete
```

---

## Implementation Requirements

### Client Requirements

1. **Message Validation**: Verify message type and structure
2. **Sequence Tracking**: Detect dropped or out-of-order frames
3. **Buffer Management**: Limit incoming message queue to prevent memory growth
4. **Error Handling**: Send error responses for invalid messages
5. **Graceful Degradation**: Handle missing features gracefully

### Server Requirements

1. **Client Capability Detection**: Respect client handshake flags
2. **Delta Optimization**: Send delta frames when beneficial
3. **Rate Limiting**: Prevent client message spam
4. **Connection Monitoring**: Track client health and responsiveness
5. **Broadcast Efficiency**: Send same frame to multiple clients efficiently

### Performance Targets

- **Handshake latency**: <100ms
- **Frame processing**: <16ms (60 FPS target)
- **Delta frame size**: <500 bytes average (static content)
- **Full frame frequency**: <1 per second (except during major updates)
- **Error recovery time**: <1 second

---

## Protocol Versioning

**Current Version**: 1.0

**Compatibility Strategy**:

- Version field in handshake enables future protocol evolution
- Unknown message types should be ignored (forward compatibility)
- Critical changes require version bump and negotiation

**Future Considerations**:

- Message compression (gzip/brotli)
- Audio synchronization
- Multi-matrix support
- Authentication/authorization
