package emulator

import (
	"image/color"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/logger"
)

// Integrator bridges the display service to the emulator hub by capturing
// frames from the display canvas and publishing them to connected clients.
type Integrator struct {
	mu        sync.RWMutex
	enabled   bool
	seqNumber uint64
	mode      string
	log       *logger.Logger
}

// NewIntegrator creates a new display-to-emulator integrator.
func NewIntegrator(log *logger.Logger) *Integrator {
	return &Integrator{
		enabled: false,
		mode:    "live",
		log:     log.WithComponent("emulator-integrator"),
	}
}

// Enable activates frame publishing.
func (i *Integrator) Enable() {
	i.mu.Lock()
	i.enabled = true
	i.mu.Unlock()
	i.log.Info("Emulator frame publishing enabled")
}

// Disable stops frame publishing.
func (i *Integrator) Disable() {
	i.mu.Lock()
	i.enabled = false
	i.mu.Unlock()
	i.log.Info("Emulator frame publishing disabled")
}

// SetMode updates the current display mode identifier.
func (i *Integrator) SetMode(mode string) {
	i.mu.Lock()
	i.mode = mode
	i.mu.Unlock()
}

// CaptureAndPublish captures the current canvas state and publishes it to the hub.
// This should be called after each display.Show() operation.
func (i *Integrator) CaptureAndPublish(canvas display.Canvas) {
	i.mu.RLock()
	if !i.enabled {
		i.log.Debug("Frame capture called but publishing disabled")
		i.mu.RUnlock()
		return
	}
	i.mu.RUnlock()

	// Capture frame from canvas
	bounds := canvas.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	i.mu.Lock()
	i.seqNumber++
	seq := i.seqNumber
	mode := i.mode
	i.mu.Unlock()

	i.log.Debug("Capturing frame #%d (%dx%d)", seq, w, h)

	frame := NewFrame(w, h, seq, mode, time.Now().UnixMilli())

	// Copy pixel data from canvas
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := canvas.At(x, y)
			// Convert color.Color to color.RGBA
			r, g, b, _ := c.RGBA()
			frame.SetPixel(x, y, color.RGBA{
				R: uint8(r >> 8),
				G: uint8(g >> 8),
				B: uint8(b >> 8),
				A: 255,
			})
		}
	}

	// Publish frame to hub (non-blocking)
	PublishFrame(frame)

	i.log.Debug("Published frame #%d to hub", seq)

	// Update session frame count if session manager is initialized
	if sessionManager != nil {
		sessionManager.IncrementFrameCount()
	}
}

var (
	globalIntegrator     *Integrator
	globalIntegratorOnce sync.Once
)

// InitIntegrator initializes the global integrator. Call this once at startup.
func InitIntegrator(log *logger.Logger) {
	globalIntegratorOnce.Do(func() {
		globalIntegrator = NewIntegrator(log)
		log.Info("Emulator integrator initialized")
	})
}

// GetIntegrator returns the global integrator instance. Panics if not initialized.
func GetIntegrator() *Integrator {
	if globalIntegrator == nil {
		panic("emulator integrator not initialized; call InitIntegrator first")
	}
	return globalIntegrator
}

// EnableFramePublishing is a convenience wrapper for GetIntegrator().Enable().
func EnableFramePublishing() {
	if globalIntegrator != nil {
		globalIntegrator.Enable()
	}
}

// DisableFramePublishing is a convenience wrapper for GetIntegrator().Disable().
func DisableFramePublishing() {
	if globalIntegrator != nil {
		globalIntegrator.Disable()
	}
}

// SetDisplayMode is a convenience wrapper for GetIntegrator().SetMode(mode).
func SetDisplayMode(mode string) {
	if globalIntegrator != nil {
		globalIntegrator.SetMode(mode)
	}
}

// CaptureFrame is a convenience wrapper for GetIntegrator().CaptureAndPublish(canvas).
func CaptureFrame(canvas display.Canvas) {
	if globalIntegrator != nil {
		globalIntegrator.CaptureAndPublish(canvas)
	}
}
