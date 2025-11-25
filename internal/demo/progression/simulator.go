package progression

import (
	"time"

	"mlb-led-scoreboard/internal/demo/historical"
	"mlb-led-scoreboard/internal/demo/session"
)

// GameSimulator handles the simulation of a historical game.
type GameSimulator struct {
	Session *session.DemoSession
	Game    *historical.HistoricalGame
}

// NewGameSimulator creates a new game simulator.
func NewGameSimulator(s *session.DemoSession) *GameSimulator {
	return &GameSimulator{
		Session: s,
		Game:    s.GameState.Game,
	}
}

// Tick advances the simulation by one time step.
func (s *GameSimulator) Tick(dt time.Duration) error {
	if s.Session.Status != session.DemoSessionStatusActive {
		return nil
	}

	// Logic to advance game state based on elapsed time and configuration
	// ...

	return nil
}
