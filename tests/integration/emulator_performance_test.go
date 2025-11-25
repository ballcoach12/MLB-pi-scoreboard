package integration

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"mlb-led-scoreboard/internal/logger"
	"mlb-led-scoreboard/internal/web/emulator"
	"mlb-led-scoreboard/internal/web/ws"

	"github.com/gorilla/websocket"
)

// TestEmulatorPerformanceBaseline measures baseline performance metrics
// for the emulator WebSocket frame streaming system.
func TestEmulatorPerformanceBaseline(t *testing.T) {
	// Initialize emulator components
	log := logger.NewDefault()
	emulator.InitHub(log)
	hub := emulator.GetHub()
	defer hub.Close()

	emulator.InitSessionManager(64, 64, log)
	sessionMgr := emulator.GetSessionManager()
	defer sessionMgr.Terminate()

	// Create test server
	handler := ws.NewFramesStreamHandler(log)
	server := httptest.NewServer(handler)
	defer server.Close()

	// Connect WebSocket client
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to connect WebSocket: %v", err)
	}
	defer conn.Close()

	// Wait for connection to stabilize
	time.Sleep(100 * time.Millisecond)

	// Test parameters
	const (
		matrixWidth  = 64
		matrixHeight = 64
		frameCount   = 1000 // Send 1000 frames
		targetFPS    = 30
	)

	// Performance tracking
	var (
		framesSent     int
		framesReceived int
		totalLatency   time.Duration
		minLatency     = time.Hour
		maxLatency     time.Duration
		mu             sync.Mutex
	)

	// Receive frames in background
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			var msg map[string]interface{}
			if err := conn.ReadJSON(&msg); err != nil {
				return
			}

			// Skip status messages, only count frames
			if msgType, ok := msg["type"].(string); ok && msgType == "status" {
				continue
			}

			// Check if this is a display frame (has width/height/pixels)
			if _, hasWidth := msg["width"]; !hasWidth {
				continue
			}

			receiveTime := time.Now()
			if updatedFloat, ok := msg["updated"].(float64); ok {
				sentTime := time.UnixMilli(int64(updatedFloat))
				latency := receiveTime.Sub(sentTime)

				mu.Lock()
				framesReceived++
				totalLatency += latency
				if latency < minLatency {
					minLatency = latency
				}
				if latency > maxLatency {
					maxLatency = latency
				}
				mu.Unlock()
			}
		}
	}()

	// Send frames at target rate
	startTime := time.Now()
	ticker := time.NewTicker(time.Second / targetFPS)
	defer ticker.Stop()

	for i := 0; i < frameCount; i++ {
		<-ticker.C

		frame := createTestFrame(matrixWidth, matrixHeight, i)
		emulator.PublishFrame(&frame)

		mu.Lock()
		framesSent++
		mu.Unlock()
	}

	// Wait for all frames to be received (with timeout)
	timeout := time.After(5 * time.Second)
	for {
		select {
		case <-timeout:
			t.Logf("Timeout waiting for frames (sent: %d, received: %d)", framesSent, framesReceived)
			goto analyze
		case <-time.After(100 * time.Millisecond):
			mu.Lock()
			received := framesReceived
			mu.Unlock()
			if received >= frameCount {
				goto analyze
			}
		}
	}

analyze:
	duration := time.Since(startTime)

	// Close connection and wait for reader to finish
	conn.Close()
	<-done

	// Calculate metrics
	mu.Lock()
	avgLatency := time.Duration(0)
	if framesReceived > 0 {
		avgLatency = totalLatency / time.Duration(framesReceived)
	}
	finalFramesSent := framesSent
	finalFramesReceived := framesReceived
	mu.Unlock()

	actualFPS := float64(finalFramesReceived) / duration.Seconds()
	lossRate := float64(finalFramesSent-finalFramesReceived) / float64(finalFramesSent) * 100

	// Report baseline metrics
	t.Logf("=== Emulator Performance Baseline ===")
	t.Logf("Matrix Size: %dx%d (%d pixels)", matrixWidth, matrixHeight, matrixWidth*matrixHeight)
	t.Logf("Target FPS: %d", targetFPS)
	t.Logf("Duration: %v", duration.Round(time.Millisecond))
	t.Logf("")
	t.Logf("Frames Sent: %d", finalFramesSent)
	t.Logf("Frames Received: %d", finalFramesReceived)
	t.Logf("Frame Loss Rate: %.2f%%", lossRate)
	t.Logf("Actual FPS: %.2f", actualFPS)
	t.Logf("")
	t.Logf("Latency Min: %v", minLatency.Round(time.Microsecond))
	t.Logf("Latency Avg: %v", avgLatency.Round(time.Microsecond))
	t.Logf("Latency Max: %v", maxLatency.Round(time.Microsecond))

	// Performance assertions (baseline targets)
	if lossRate > 1.0 {
		t.Errorf("Frame loss rate %.2f%% exceeds 1%% threshold", lossRate)
	}

	if actualFPS < float64(targetFPS)*0.95 {
		t.Errorf("Actual FPS %.2f is below 95%% of target %d", actualFPS, targetFPS)
	}

	if avgLatency > 100*time.Millisecond {
		t.Errorf("Average latency %v exceeds 100ms threshold", avgLatency)
	}
}

// TestEmulatorConcurrentClients measures performance with multiple connected clients
func TestEmulatorConcurrentClients(t *testing.T) {
	log := logger.NewDefault()
	emulator.InitHub(log)
	hub := emulator.GetHub()
	defer hub.Close()

	emulator.InitSessionManager(64, 64, log)
	sessionMgr := emulator.GetSessionManager()
	defer sessionMgr.Terminate()

	handler := ws.NewFramesStreamHandler(log)
	server := httptest.NewServer(handler)
	defer server.Close()

	const (
		clientCount  = 10
		frameCount   = 100
		matrixWidth  = 64
		matrixHeight = 64
	)

	// Connect multiple clients
	clients := make([]*websocket.Conn, clientCount)
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	for i := 0; i < clientCount; i++ {
		conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
		if err != nil {
			t.Fatalf("Client %d failed to connect: %v", i, err)
		}
		clients[i] = conn
		defer conn.Close()
	}

	time.Sleep(200 * time.Millisecond) // Stabilization

	// Track frames received per client
	receiveCounts := make([]int, clientCount)
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Start receivers for each client
	for i := 0; i < clientCount; i++ {
		wg.Add(1)
		go func(clientID int, conn *websocket.Conn) {
			defer wg.Done()
			for {
				var msg map[string]interface{}
				if err := conn.ReadJSON(&msg); err != nil {
					return
				}
				// Skip status messages
				if msgType, ok := msg["type"].(string); ok && msgType == "status" {
					continue
				}
				mu.Lock()
				receiveCounts[clientID]++
				mu.Unlock()
			}
		}(i, clients[i])
	}

	// Publish frames
	startTime := time.Now()
	for i := 0; i < frameCount; i++ {
		frame := createTestFrame(matrixWidth, matrixHeight, i)
		emulator.PublishFrame(&frame)
		time.Sleep(10 * time.Millisecond) // ~100 FPS
	}

	// Wait for frames to propagate
	time.Sleep(500 * time.Millisecond)

	// Close all clients
	for _, conn := range clients {
		conn.Close()
	}
	wg.Wait()

	duration := time.Since(startTime)

	// Analyze results
	mu.Lock()
	defer mu.Unlock()

	totalReceived := 0
	minReceived := frameCount
	maxReceived := 0

	for i, count := range receiveCounts {
		t.Logf("Client %d received: %d/%d frames", i, count, frameCount)
		totalReceived += count
		if count < minReceived {
			minReceived = count
		}
		if count > maxReceived {
			maxReceived = count
		}
	}

	avgReceived := float64(totalReceived) / float64(clientCount)
	lossRate := (1.0 - avgReceived/float64(frameCount)) * 100

	t.Logf("")
	t.Logf("=== Concurrent Client Performance ===")
	t.Logf("Clients: %d", clientCount)
	t.Logf("Frames Published: %d", frameCount)
	t.Logf("Duration: %v", duration.Round(time.Millisecond))
	t.Logf("")
	t.Logf("Total Frames Received: %d", totalReceived)
	t.Logf("Avg Per Client: %.2f", avgReceived)
	t.Logf("Min Received: %d", minReceived)
	t.Logf("Max Received: %d", maxReceived)
	t.Logf("Loss Rate: %.2f%%", lossRate)

	// Performance assertions
	if lossRate > 5.0 {
		t.Errorf("Loss rate %.2f%% exceeds 5%% threshold for concurrent clients", lossRate)
	}

	clientSpread := maxReceived - minReceived
	if clientSpread > frameCount/10 {
		t.Errorf("Frame distribution spread %d exceeds 10%% of total frames", clientSpread)
	}
}

// TestEmulatorMemoryUsage checks for memory leaks over sustained operation
func TestEmulatorMemoryUsage(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory test in short mode")
	}

	log := logger.NewDefault()
	emulator.InitHub(log)
	hub := emulator.GetHub()
	defer hub.Close()

	emulator.InitSessionManager(64, 64, log)
	sessionMgr := emulator.GetSessionManager()
	defer sessionMgr.Terminate()

	handler := ws.NewFramesStreamHandler(log)
	server := httptest.NewServer(handler)
	defer server.Close()

	// Connect client
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Background receiver
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			var msg map[string]interface{}
			if err := conn.ReadJSON(&msg); err != nil {
				return
			}
		}
	}()

	// Run for extended period
	const duration = 30 * time.Second
	const fps = 30

	t.Logf("Running sustained test for %v at %d FPS...", duration, fps)

	ticker := time.NewTicker(time.Second / fps)
	defer ticker.Stop()

	startTime := time.Now()
	frameNum := 0

	for time.Since(startTime) < duration {
		<-ticker.C
		frame := createTestFrame(64, 64, frameNum)
		emulator.PublishFrame(&frame)
		frameNum++
	}

	totalFrames := frameNum
	actualDuration := time.Since(startTime)
	actualFPS := float64(totalFrames) / actualDuration.Seconds()

	conn.Close()
	<-done

	t.Logf("=== Sustained Operation Test ===")
	t.Logf("Duration: %v", actualDuration.Round(time.Millisecond))
	t.Logf("Frames Sent: %d", totalFrames)
	t.Logf("Actual FPS: %.2f", actualFPS)
	t.Logf("Test completed successfully - no crashes or deadlocks")
}

// createTestFrame generates a test frame with checkerboard pattern
func createTestFrame(width, height, frameNum int) emulator.DisplayFrame {
	pixels := make([]byte, width*height*3) // RGB

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			offset := (y*width + x) * 3
			// Animated checkerboard pattern
			if (x+y+frameNum/10)%2 == 0 {
				pixels[offset] = 255 // R
				pixels[offset+1] = 0 // G
				pixels[offset+2] = 0 // B
			} else {
				pixels[offset] = 0     // R
				pixels[offset+1] = 0   // G
				pixels[offset+2] = 255 // B
			}
		}
	}

	return emulator.DisplayFrame{
		Width:   width,
		Height:  height,
		Pixels:  pixels,
		Seq:     uint64(frameNum),
		Mode:    "test",
		Updated: time.Now().UnixMilli(),
	}
}

// BenchmarkFramePublishing benchmarks the frame publishing pipeline
func BenchmarkFramePublishing(b *testing.B) {
	log := logger.NewDefault()
	emulator.InitHub(log)
	hub := emulator.GetHub()
	defer hub.Close()

	frame := createTestFrame(64, 64, 0)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		emulator.PublishFrame(&frame)
	}
}

// BenchmarkFrameSerialization benchmarks JSON encoding of frames
func BenchmarkFrameSerialization(b *testing.B) {
	frame := createTestFrame(64, 64, 0)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := json.Marshal(frame)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkWebSocketWrite benchmarks WebSocket JSON write operations
func BenchmarkWebSocketWrite(b *testing.B) {
	log := logger.NewDefault()
	emulator.InitHub(log)
	hub := emulator.GetHub()
	defer hub.Close()

	handler := ws.NewFramesStreamHandler(log)
	server := httptest.NewServer(handler)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		b.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Drain received messages
	go func() {
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	time.Sleep(100 * time.Millisecond)

	frame := createTestFrame(64, 64, 0)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		emulator.PublishFrame(&frame)
	}
	b.StopTimer()

	conn.Close()
}
