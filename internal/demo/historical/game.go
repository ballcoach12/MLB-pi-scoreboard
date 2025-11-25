package historical

import (
	"time"
)

// HistoricalGame represents a cached completed MLB game with comprehensive metadata.
type HistoricalGame struct {
	GamePK        string            `json:"game_pk"`        // MLB game primary key
	GameDate      time.Time         `json:"game_date"`      // Official game date
	Season        string            `json:"season"`         // Season year (e.g., "2023")
	GameType      string            `json:"game_type"`      // "R"=regular, "P"=playoff, etc.
	HomeTeam      TeamInfo          `json:"home_team"`      // Home team details
	AwayTeam      TeamInfo          `json:"away_team"`      // Away team details
	FinalScore    FinalScoreInfo    `json:"final_score"`    // Game final results
	InningScores  []InningScoreInfo `json:"inning_scores"`  // Inning-by-inning scoring
	GameContext   GameContext       `json:"game_context"`   // Venue, weather, attendance
	PlayerStats   GamePlayerStats   `json:"player_stats"`   // Individual player performance
	PitchingStats GamePitchingStats `json:"pitching_stats"` // Pitching performance
	GameNotes     []string          `json:"game_notes"`     // Significant events, records
	CacheInfo     GameCacheInfo     `json:"cache_info"`     // Cache metadata
}

// TeamInfo represents team details.
type TeamInfo struct {
	TeamID       int        `json:"team_id"`      // MLB team ID
	TeamCode     string     `json:"team_code"`    // Three-letter code (e.g., "TOR")
	TeamName     string     `json:"team_name"`    // Full team name
	TeamCity     string     `json:"team_city"`    // City name
	Abbreviation string     `json:"abbreviation"` // Common abbreviation
	Record       TeamRecord `json:"record"`       // Season record at game time
}

// TeamRecord represents team record at game time.
type TeamRecord struct {
	Wins       int     `json:"wins"`       // Wins at game time
	Losses     int     `json:"losses"`     // Losses at game time
	Percentage float64 `json:"percentage"` // Win percentage
	GamesBack  string  `json:"games_back"` // Games behind division leader
	RunDiff    int     `json:"run_diff"`   // Season run differential
}

// FinalScoreInfo represents game final results.
type FinalScoreInfo struct {
	HomeRuns     int    `json:"home_runs"`     // Final home score
	AwayRuns     int    `json:"away_runs"`     // Final away score
	HomeHits     int    `json:"home_hits"`     // Total home hits
	AwayHits     int    `json:"away_hits"`     // Total away hits
	HomeErrors   int    `json:"home_errors"`   // Total home errors
	AwayErrors   int    `json:"away_errors"`   // Total away errors
	TotalInnings int    `json:"total_innings"` // Game length in innings
	GameDuration string `json:"game_duration"` // Game time (e.g., "2:45")
	Winner       string `json:"winner"`        // Winning team code
}

// InningScoreInfo represents inning-by-inning scoring.
type InningScoreInfo struct {
	Inning     int `json:"inning"`      // Inning number (1-based)
	HomeRuns   int `json:"home_runs"`   // Home runs scored this inning
	AwayRuns   int `json:"away_runs"`   // Away runs scored this inning
	HomeHits   int `json:"home_hits"`   // Home hits this inning
	AwayHits   int `json:"away_hits"`   // Away hits this inning
	HomeErrors int `json:"home_errors"` // Home errors this inning
	AwayErrors int `json:"away_errors"` // Away errors this inning
}

// GameContext represents venue, weather, attendance.
type GameContext struct {
	Venue      string `json:"venue"`
	Weather    string `json:"weather"`
	Attendance int    `json:"attendance"`
}

// GamePlayerStats represents individual player performance.
type GamePlayerStats struct {
	HomePlayers []PlayerGameStats `json:"home_players"`
	AwayPlayers []PlayerGameStats `json:"away_players"`
}

// PlayerGameStats represents stats for a single player in a game.
type PlayerGameStats struct {
	PlayerID int                    `json:"player_id"`
	Name     string                 `json:"name"`
	Stats    map[string]interface{} `json:"stats"`
}

// GamePitchingStats represents pitching performance.
type GamePitchingStats struct {
	HomePitchers []PitcherGameStats `json:"home_pitchers"`
	AwayPitchers []PitcherGameStats `json:"away_pitchers"`
}

// PitcherGameStats represents stats for a single pitcher in a game.
type PitcherGameStats struct {
	PlayerID int                    `json:"player_id"`
	Name     string                 `json:"name"`
	Stats    map[string]interface{} `json:"stats"`
}

// GameCacheInfo represents cache metadata.
type GameCacheInfo struct {
	SourceAPI        string    `json:"source_api"`        // "mlb-stats" or "rss-fallback"
	CachedAt         time.Time `json:"cached_at"`         // When data was cached
	LastRefreshed    time.Time `json:"last_refreshed"`    // Last refresh attempt
	RefreshCount     int       `json:"refresh_count"`     // Number of refreshes
	DataCompleteness float64   `json:"data_completeness"` // Percentage of expected data present
	FileSize         int64     `json:"file_size"`         // Cache file size in bytes
	Checksum         string    `json:"checksum"`          // Data integrity checksum
}
