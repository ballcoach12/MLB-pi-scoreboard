package session

import (
	"fmt"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/demo/config"
	"mlb-led-scoreboard/internal/demo/historical"

	"github.com/google/uuid"
)

// SessionManager manages the lifecycle of demo sessions.
type SessionManager struct {
	CurrentSession *DemoSession
	Config         *config.DemoConfiguration
	mu             sync.RWMutex
}

// NewSessionManager creates a new session manager.
func NewSessionManager(cfg *config.DemoConfiguration) *SessionManager {
	return &SessionManager{
		Config: cfg,
	}
}

// CreateSession creates a new demo session for a specific game.
func (sm *SessionManager) CreateSession(game *historical.HistoricalGame, sessionConfig config.DemoSessionConfig) (*DemoSession, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.CurrentSession != nil && sm.CurrentSession.Status == DemoSessionStatusActive {
		return nil, fmt.Errorf("a session is already active")
	}

	sessionID := uuid.New().String()
	now := time.Now()

	session := &DemoSession{
		ID:            sessionID,
		GameID:        game.GamePK,
		Status:        DemoSessionStatusPending,
		Config:        sessionConfig,
		CreatedAt:     now,
		UpdatedAt:     now,
		CurrentInning: 1,
		IsTopInning:   true,
		GameState: &DemoGameState{
			Game:       game,
			LastUpdate: now,
			CurrentScore: ScoreState{
				Inning: 1,
				IsTop:  true,
			},
		},
	}

	sm.CurrentSession = session
	return session, nil
}

// StartSession starts the current session.
func (sm *SessionManager) StartSession() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.CurrentSession == nil {
		return fmt.Errorf("no session created")
	}

	if sm.CurrentSession.Status == DemoSessionStatusActive {
		return fmt.Errorf("session already active")
	}

	sm.CurrentSession.Status = DemoSessionStatusActive
	sm.CurrentSession.StartTime = time.Now()
	sm.CurrentSession.UpdatedAt = time.Now()

	return nil
}

// PauseSession pauses the current session.
func (sm *SessionManager) PauseSession() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.CurrentSession == nil {
		return fmt.Errorf("no session created")
	}

	if sm.CurrentSession.Status != DemoSessionStatusActive {
		return fmt.Errorf("session not active")
	}

	sm.CurrentSession.Status = DemoSessionStatusPaused
	sm.CurrentSession.UpdatedAt = time.Now()

	return nil
}

// ResumeSession resumes the current session.
func (sm *SessionManager) ResumeSession() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.CurrentSession == nil {
		return fmt.Errorf("no session created")
	}

	if sm.CurrentSession.Status != DemoSessionStatusPaused {
		return fmt.Errorf("session not paused")
	}

	sm.CurrentSession.Status = DemoSessionStatusActive
	sm.CurrentSession.UpdatedAt = time.Now()

	return nil
}

// StopSession stops the current session.
func (sm *SessionManager) StopSession() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.CurrentSession == nil {
		return fmt.Errorf("no session created")
	}

	sm.CurrentSession.Status = DemoSessionStatusCompleted
	sm.CurrentSession.UpdatedAt = time.Now()
	// We don't clear CurrentSession here to allow inspection after completion
	// It will be overwritten by CreateSession

	return nil
}

// GetCurrentSession returns the current session.
func (sm *SessionManager) GetCurrentSession() *DemoSession {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.CurrentSession
}
