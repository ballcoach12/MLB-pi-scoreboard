# WebSocket Reconnection Policy

## Overview

The LED matrix emulation system implements robust reconnection handling for WebSocket connections between the browser client and server. This document describes the reconnection strategies employed on both client and server sides.

## Client-Side Reconnection (Browser)

The browser emulator (`emulator.html`) implements exponential backoff with automatic reconnection on connection failures.

### Policy Parameters

- **Initial Delay**: 1 second (2^0 * 1000ms)
- **Maximum Delay**: 30 seconds (capped)
- **Backoff Multiplier**: 2.0 (exponential)
- **Maximum Attempts**: 10
- **Strategy**: Clean exponential backoff without jitter

### Calculation

```javascript
delay = Math.min(1000 * Math.pow(2, attemptNumber), 30000)
```

### Attempt Timeline

| Attempt | Delay | Cumulative Time |
|---------|-------|-----------------|
| 1       | 1s    | 1s              |
| 2       | 2s    | 3s              |
| 3       | 4s    | 7s              |
| 4       | 8s    | 15s             |
| 5       | 16s   | 31s             |
| 6       | 30s   | 61s             |
| 7-10    | 30s   | 181s (3m 1s)    |

After 10 failed attempts (approximately 3 minutes), reconnection stops.

### Implementation Notes

- Reconnection only triggers on **unclean disconnections** (network errors, server crashes)
- Clean disconnections (user-initiated via disconnect button) do not trigger reconnection
- Reconnection counter resets to 0 on successful connection
- Console logs include attempt number and delay for debugging

### User Experience

- Status indicator shows "Connecting..." during reconnection attempts
- FPS counter and stats are cleared during disconnection
- Canvas maintains last rendered frame state
- Manual disconnect button cancels pending reconnection timers

## Server-Side Policy (Go)

The Go server provides reconnection policy types in `internal/web/ws/reconnect.go` for documentation and future client implementations.

### Default Policy

```go
InitialDelay: 1 * time.Second
MaxDelay:     30 * time.Second
Multiplier:   2.0
JitterFactor: 0.2
MaxAttempts:  0 (unlimited)
```

The default policy includes **jitter** (±20% random variation) to prevent thundering herd problems when multiple clients reconnect simultaneously.

### Alternative Policies

#### Aggressive (Low-Latency)
For local networks or low-latency scenarios:
```go
InitialDelay: 500ms
MaxDelay:     10s
Multiplier:   1.5
JitterFactor: 0.1
MaxAttempts:  10
```

#### Conservative (Bandwidth-Constrained)
For mobile networks or high-latency scenarios:
```go
InitialDelay: 5s
MaxDelay:     5m
Multiplier:   2.5
JitterFactor: 0.3
MaxAttempts:  5
```

## Jitter Implementation

Jitter prevents synchronized reconnection storms when multiple clients lose connection simultaneously (e.g., during server restart).

### Formula

```go
jitter = delay * jitterFactor * (random(-1, +1))
finalDelay = delay + jitter
```

Example with 20% jitter:
- Base delay: 10s
- Jitter range: -2s to +2s
- Final delay: 8s to 12s

### Benefits

1. **Load Distribution**: Reconnection attempts spread over time window
2. **Server Protection**: Prevents connection spike overwhelming server
3. **Fairness**: Random selection ensures no client is systematically disadvantaged

## Connection Health Monitoring

The server sends health status updates every 5 seconds to connected clients:

```json
{
  "type": "status",
  "status": "connected",
  "timestamp": 1699123456789,
  "message": "Health check",
  "data": {
    "server_time": 1699123456789,
    "ping_latency": 42,
    "connection_id": "a1b2c3d4e5f6g7h8"
  }
}
```

Clients can use these messages to:
- Detect connection degradation (high ping latency)
- Trigger proactive reconnection before timeout
- Display connection quality indicator

## Best Practices

### Client Implementation

1. **Reset on Success**: Always reset attempt counter on successful connection
2. **Log Attempts**: Include attempt number and delay in logs for debugging
3. **User Control**: Provide manual disconnect button that prevents auto-reconnect
4. **Visual Feedback**: Update status indicator during connection lifecycle

### Server Implementation

1. **Graceful Shutdown**: Send WebSocket close frame with 1000 status code
2. **Health Checks**: Periodic ping/pong with 60s timeout
3. **Client Tracking**: Monitor connection metadata (IP, user agent, connect time)
4. **Stale Pruning**: Remove inactive clients from tracking after timeout

## Testing Reconnection

### Manual Testing

1. Start emulator: `./scoreboard --console-display --emulator-port=8080`
2. Open browser to `http://localhost:8080`
3. Verify connected status (green indicator)
4. Stop server process
5. Observe reconnection attempts in browser console
6. Restart server within 3 minutes
7. Verify automatic reconnection succeeds

### Network Simulation

Use browser DevTools to simulate network conditions:
- **Network tab** → Throttling → Offline
- Observe reconnection behavior
- Re-enable network and verify recovery

### Load Testing

Simulate multiple simultaneous reconnections:
```bash
# Start 100 clients
for i in {1..100}; do
  wscat -c ws://localhost:8080/api/emulation/frames &
done

# Kill server, observe jitter distribution in reconnection times
# Restart server, monitor reconnection spike
```

## Future Enhancements

1. **Adaptive Backoff**: Adjust policy based on connection success rate
2. **Circuit Breaker**: Temporarily disable reconnection if server persistently unavailable
3. **Quality Metrics**: Expose connection quality score based on latency/jitter
4. **Custom Policies**: Allow clients to request preferred reconnection strategy
5. **Server Hints**: Include recommended retry delay in WebSocket close frame

## References

- RFC 6455: WebSocket Protocol
- Exponential Backoff: https://cloud.google.com/iot/docs/how-tos/exponential-backoff
- Jitter: https://aws.amazon.com/blogs/architecture/exponential-backoff-and-jitter/
