package session

import (
	"time"

	"mlb-led-scoreboard/internal/demo/config"
	"mlb-led-scoreboard/internal/demo/historical"
)

// DemoSessionStatus represents the current state of a demo session.
type DemoSessionStatus string

const (
	DemoSessionStatusPending   DemoSessionStatus = "pending"   // Created but not started
	DemoSessionStatusActive    DemoSessionStatus = "active"    // Currently playing
	DemoSessionStatusPaused    DemoSessionStatus = "paused"    // Paused by user
	DemoSessionStatusCompleted DemoSessionStatus = "completed" // Game finished
	DemoSessionStatusError     DemoSessionStatus = "error"     // Error state
)

// DemoSession represents an active demo game session with state tracking and configuration.
type DemoSession struct {
	ID            string                   `json:"id"`             // Unique session identifier
	GameID        string                   `json:"game_id"`        // MLB game PK
	Status        DemoSessionStatus        `json:"status"`         // Current session state
	StartTime     time.Time                `json:"start_time"`     // Session start timestamp
	CurrentInning int                      `json:"current_inning"` // 1-9 (or extra innings)
	IsTopInning   bool                     `json:"is_top_inning"`  // true=top, false=bottom
	ElapsedTime   time.Duration            `json:"elapsed_time"`   // Total elapsed session time
	Config        config.DemoSessionConfig `json:"config"`         // Session-specific configuration
	GameState     *DemoGameState           `json:"game_state"`     // Current game state
	ProgressLog   []DemoProgressEntry      `json:"progress_log"`   // Inning progression history
	CreatedAt     time.Time                `json:"created_at"`     // Session creation timestamp
	UpdatedAt     time.Time                `json:"updated_at"`     // Last update timestamp
}

// DemoGameState represents the current state of the demo game including scores, players, and context.
type DemoGameState struct {
	Game          *historical.HistoricalGame `json:"game"`           // Base game information
	CurrentScore  ScoreState                 `json:"current_score"`  // Live score progression
	InningDetails []InningState              `json:"inning_details"` // Per-inning breakdown
	BattingOrder  BattingOrderState          `json:"batting_order"`  // Current batting information
	PitchingState PitchingState              `json:"pitching_state"` // Current pitching information
	Context       GameContextState           `json:"context"`        // Venue, weather, situation
	LastUpdate    time.Time                  `json:"last_update"`    // Last state update time
}

// ScoreState represents the live score progression.
type ScoreState struct {
	HomeScore    int  `json:"home_score"`    // Current home team runs
	AwayScore    int  `json:"away_score"`    // Current away team runs
	HomeHits     int  `json:"home_hits"`     // Current home team hits
	AwayHits     int  `json:"away_hits"`     // Current away team hits
	HomeErrors   int  `json:"home_errors"`   // Current home team errors
	AwayErrors   int  `json:"away_errors"`   // Current away team errors
	Inning       int  `json:"inning"`        // Current inning (1-based)
	IsTop        bool `json:"is_top"`        // Top or bottom of inning
	GameComplete bool `json:"game_complete"` // Game finished flag
}

// InningState represents per-inning breakdown.
type InningState struct {
	Number      int        `json:"number"`       // Inning number (1-based)
	HomeRuns    int        `json:"home_runs"`    // Runs scored by home team
	AwayRuns    int        `json:"away_runs"`    // Runs scored by away team
	HomeHits    int        `json:"home_hits"`    // Hits by home team
	AwayHits    int        `json:"away_hits"`    // Hits by away team
	HomeErrors  int        `json:"home_errors"`  // Errors by home team
	AwayErrors  int        `json:"away_errors"`  // Errors by away team
	Completed   bool       `json:"completed"`    // Inning completed flag
	CompletedAt *time.Time `json:"completed_at"` // Completion timestamp
}

// BattingOrderState represents current batting information.
type BattingOrderState struct {
	CurrentBatter PlayerInfo `json:"current_batter"` // At-bat player
	OnDeck        PlayerInfo `json:"on_deck"`        // Next batter
	InHole        PlayerInfo `json:"in_hole"`        // Third batter
	BattingTeam   string     `json:"batting_team"`   // Current batting team code
	BattingOrder  int        `json:"batting_order"`  // Position in lineup (1-9)
}

// PitchingState represents current pitching information.
type PitchingState struct {
	CurrentPitcher PlayerInfo `json:"current_pitcher"` // Pitching player
	PitchingTeam   string     `json:"pitching_team"`   // Current pitching team code
	InningsPitched float64    `json:"innings_pitched"` // IP this game
	PitchCount     int        `json:"pitch_count"`     // Total pitches (estimated)
	EarnedRuns     int        `json:"earned_runs"`     // ER allowed this game
}

// PlayerInfo represents player details for display.
type PlayerInfo struct {
	PlayerID       int                    `json:"player_id"`       // MLB player ID
	FullName       string                 `json:"full_name"`       // Display name
	Position       string                 `json:"position"`        // Primary position
	JerseyNumber   string                 `json:"jersey_number"`   // Uniform number
	BattingAverage float64                `json:"batting_average"` // Season BA
	SeasonStats    map[string]interface{} `json:"season_stats"`    // Additional season statistics
}

// GameContextState represents venue, weather, situation.
type GameContextState struct {
	Venue   string `json:"venue"`
	Weather string `json:"weather"`
}

// DemoProgressEntry tracks inning progression for session history and debugging.
type DemoProgressEntry struct {
	Timestamp   time.Time     `json:"timestamp"`    // When inning completed
	Inning      int           `json:"inning"`       // Inning number
	IsTop       bool          `json:"is_top"`       // Top/bottom half
	ScoreBefore ScoreState    `json:"score_before"` // Score at inning start
	ScoreAfter  ScoreState    `json:"score_after"`  // Score at inning end
	RunsScored  int           `json:"runs_scored"`  // Runs added this inning
	KeyEvents   []string      `json:"key_events"`   // Notable events (HR, pitching change)
	Duration    time.Duration `json:"duration"`     // Actual inning duration
}
