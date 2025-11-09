package emulator

import (
	"sync"
	"time"

	"mlb-led-scoreboard/internal/logger"
)

// EmulationSession represents an active emulation session
type EmulationSession struct {
	ID               string
	MatrixWidth      int
	MatrixHeight     int
	StartedAt        time.Time
	Active           bool
	ConnectedClients int
	FrameCount       uint64
	LastFrameAt      time.Time
	mu               sync.RWMutex
}

// SessionManager manages the lifecycle of emulation sessions
type SessionManager struct {
	session *EmulationSession
	log     *logger.Logger
	mu      sync.RWMutex
}

var (
	sessionManager     *SessionManager
	sessionManagerOnce sync.Once
)

// InitSessionManager initializes the global session manager singleton
func InitSessionManager(matrixWidth, matrixHeight int, log *logger.Logger) {
	sessionManagerOnce.Do(func() {
		sessionManager = &SessionManager{
			log: log,
		}
		sessionManager.startSession(matrixWidth, matrixHeight)
		log.Info("Emulation session manager initialized")
	})
}

// GetSessionManager returns the global session manager instance
func GetSessionManager() *SessionManager {
	if sessionManager == nil {
		panic("session manager not initialized - call InitSessionManager first")
	}
	return sessionManager
}

// startSession creates and starts a new emulation session
func (sm *SessionManager) startSession(matrixWidth, matrixHeight int) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.session = &EmulationSession{
		ID:           generateSessionID(),
		MatrixWidth:  matrixWidth,
		MatrixHeight: matrixHeight,
		StartedAt:    time.Now(),
		Active:       true,
	}

	sm.log.Info("Emulation session started: %s (%dx%d)", sm.session.ID, matrixWidth, matrixHeight)
}

// GetSession returns the current emulation session (read-only copy)
func (sm *SessionManager) GetSession() EmulationSession {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if sm.session == nil {
		return EmulationSession{}
	}

	sm.session.mu.RLock()
	defer sm.session.mu.RUnlock()

	return *sm.session
}

// IncrementFrameCount increments the frame counter and updates last frame time
func (sm *SessionManager) IncrementFrameCount() {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if sm.session == nil {
		return
	}

	sm.session.mu.Lock()
	defer sm.session.mu.Unlock()

	sm.session.FrameCount++
	sm.session.LastFrameAt = time.Now()
}

// IncrementClientCount increments the connected clients counter
func (sm *SessionManager) IncrementClientCount() int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if sm.session == nil {
		return 0
	}

	sm.session.mu.Lock()
	defer sm.session.mu.Unlock()

	sm.session.ConnectedClients++
	count := sm.session.ConnectedClients

	sm.log.Info("Client connected - total clients: %d", count)
	return count
}

// DecrementClientCount decrements the connected clients counter
func (sm *SessionManager) DecrementClientCount() int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if sm.session == nil {
		return 0
	}

	sm.session.mu.Lock()
	defer sm.session.mu.Unlock()

	if sm.session.ConnectedClients > 0 {
		sm.session.ConnectedClients--
	}
	count := sm.session.ConnectedClients

	sm.log.Info("Client disconnected - total clients: %d", count)
	return count
}

// GetClientCount returns the current number of connected clients
func (sm *SessionManager) GetClientCount() int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if sm.session == nil {
		return 0
	}

	sm.session.mu.RLock()
	defer sm.session.mu.RUnlock()

	return sm.session.ConnectedClients
}

// GetUptime returns the duration since session started
func (sm *SessionManager) GetUptime() time.Duration {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if sm.session == nil {
		return 0
	}

	sm.session.mu.RLock()
	defer sm.session.mu.RUnlock()

	return time.Since(sm.session.StartedAt)
}

// Terminate marks the session as inactive and performs cleanup
func (sm *SessionManager) Terminate() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.session == nil {
		return
	}

	sm.session.mu.Lock()
	defer sm.session.mu.Unlock()

	sm.session.Active = false
	uptime := time.Since(sm.session.StartedAt)

	sm.log.Info("Emulation session terminated: %s (uptime: %s, frames: %d, clients: %d)",
		sm.session.ID,
		uptime.Round(time.Second),
		sm.session.FrameCount,
		sm.session.ConnectedClients,
	)
}

// generateSessionID creates a unique session identifier
func generateSessionID() string {
	return time.Now().Format("20060102-150405")
}
