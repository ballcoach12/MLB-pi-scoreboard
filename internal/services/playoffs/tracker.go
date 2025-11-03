package playoffs

import (
	"context"
	"fmt"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/models"
)

// PlayoffTracker manages MLB postseason bracket information and series tracking
type PlayoffTracker struct {
	mu               sync.RWMutex
	bracket          *PlayoffBracket
	series           map[string]*PlayoffSeries
	currentRound     PlayoffRound
	season           int
	lastUpdate       time.Time
	isActive         bool
	championshipTeam *models.Team
	logger           Logger
}

// Logger interface for playoff tracker logging
type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
}

// PlayoffRound represents the current stage of playoffs
type PlayoffRound string

const (
	RoundWildCard     PlayoffRound = "wild_card"
	RoundDivisional   PlayoffRound = "divisional"
	RoundChampionship PlayoffRound = "championship"
	RoundWorldSeries  PlayoffRound = "world_series"
	RoundComplete     PlayoffRound = "complete"
)

// PlayoffBracket represents the complete playoff bracket structure
type PlayoffBracket struct {
	Season         int               `json:"season"`
	LastUpdated    time.Time         `json:"last_updated"`
	AmericanLeague PlayoffConference `json:"american_league"`
	NationalLeague PlayoffConference `json:"national_league"`
	WorldSeries    *PlayoffSeries    `json:"world_series,omitempty"`
	Champion       *models.Team      `json:"champion,omitempty"`
}

// PlayoffConference represents AL or NL playoff bracket
type PlayoffConference struct {
	League       string           `json:"league"`
	WildCard     []*PlayoffSeries `json:"wild_card"`
	Divisional   []*PlayoffSeries `json:"divisional"`
	Championship *PlayoffSeries   `json:"championship,omitempty"`
}

// PlayoffSeries represents a playoff series between two teams
type PlayoffSeries struct {
	ID           string        `json:"id"`
	Round        PlayoffRound  `json:"round"`
	League       string        `json:"league"`
	HomeTeam     models.Team   `json:"home_team"`
	AwayTeam     models.Team   `json:"away_team"`
	HomeWins     int           `json:"home_wins"`
	AwayWins     int           `json:"away_wins"`
	GamesPlayed  int           `json:"games_played"`
	SeriesLength int           `json:"series_length"` // Best of 3, 5, or 7
	Winner       *models.Team  `json:"winner,omitempty"`
	IsComplete   bool          `json:"is_complete"`
	Games        []models.Game `json:"games"`
	StartDate    time.Time     `json:"start_date"`
	EndDate      *time.Time    `json:"end_date,omitempty"`
}

// SeriesStatus represents the status of a playoff series
type SeriesStatus struct {
	SeriesID     string       `json:"series_id"`
	Round        PlayoffRound `json:"round"`
	HomeTeam     string       `json:"home_team"`
	AwayTeam     string       `json:"away_team"`
	Wins         string       `json:"wins"`   // "4-2", "3-1", etc.
	Status       string       `json:"status"` // "In Progress", "Complete", "Upcoming"
	NextGameDate *time.Time   `json:"next_game_date,omitempty"`
	Winner       *string      `json:"winner,omitempty"`
}

// TrackerConfig defines configuration for the playoff tracker
type TrackerConfig struct {
	UpdateInterval time.Duration `json:"update_interval"`
	Season         int           `json:"season"`
	EnableBracket  bool          `json:"enable_bracket"`
	ShowProgress   bool          `json:"show_progress"`
	CacheTimeout   time.Duration `json:"cache_timeout"`
}

// NewPlayoffTracker creates a new playoff tracker instance
func NewPlayoffTracker(config TrackerConfig, logger Logger) *PlayoffTracker {
	return &PlayoffTracker{
		series:       make(map[string]*PlayoffSeries),
		currentRound: RoundWildCard,
		season:       config.Season,
		lastUpdate:   time.Time{},
		isActive:     false,
		logger:       logger,
	}
}

// Start begins playoff tracking for the season
func (pt *PlayoffTracker) Start(ctx context.Context) error {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	if pt.isActive {
		return fmt.Errorf("playoff tracker already active")
	}

	pt.isActive = true
	pt.logger.Info("Starting playoff tracker for season %d", pt.season)

	// Initialize bracket structure
	if err := pt.initializeBracket(); err != nil {
		return fmt.Errorf("failed to initialize bracket: %w", err)
	}

	// Start tracking goroutine
	go pt.trackingLoop(ctx)

	return nil
}

// Stop stops the playoff tracker
func (pt *PlayoffTracker) Stop() error {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	if !pt.isActive {
		return fmt.Errorf("playoff tracker not active")
	}

	pt.isActive = false
	pt.logger.Info("Stopping playoff tracker")

	return nil
}

// GetBracket returns the current playoff bracket
func (pt *PlayoffTracker) GetBracket() *PlayoffBracket {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	if pt.bracket == nil {
		return nil
	}

	// Return a copy to prevent concurrent modification
	bracket := *pt.bracket
	return &bracket
}

// GetSeries returns a specific playoff series by ID
func (pt *PlayoffTracker) GetSeries(seriesID string) *PlayoffSeries {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	if series, exists := pt.series[seriesID]; exists {
		// Return a copy
		seriesCopy := *series
		return &seriesCopy
	}

	return nil
}

// GetAllSeries returns all current playoff series
func (pt *PlayoffTracker) GetAllSeries() []*PlayoffSeries {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	series := make([]*PlayoffSeries, 0, len(pt.series))
	for _, s := range pt.series {
		// Create copies to prevent concurrent modification
		seriesCopy := *s
		series = append(series, &seriesCopy)
	}

	return series
}

// GetSeriesByRound returns all series in a specific round
func (pt *PlayoffTracker) GetSeriesByRound(round PlayoffRound) []*PlayoffSeries {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	series := make([]*PlayoffSeries, 0)
	for _, s := range pt.series {
		if s.Round == round {
			seriesCopy := *s
			series = append(series, &seriesCopy)
		}
	}

	return series
}

// GetCurrentRound returns the current playoff round
func (pt *PlayoffTracker) GetCurrentRound() PlayoffRound {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	return pt.currentRound
}

// IsPlayoffsActive returns whether playoffs are currently active
func (pt *PlayoffTracker) IsPlayoffsActive() bool {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	return pt.isActive && pt.currentRound != RoundComplete
}

// GetChampion returns the World Series champion, if determined
func (pt *PlayoffTracker) GetChampion() *models.Team {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	return pt.championshipTeam
}

// UpdateSeries updates a playoff series with new game information
func (pt *PlayoffTracker) UpdateSeries(seriesID string, games []models.Game) error {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	series, exists := pt.series[seriesID]
	if !exists {
		return fmt.Errorf("series %s not found", seriesID)
	}

	// Update series with new games
	series.Games = games
	series.GamesPlayed = len(games)

	// Calculate wins for each team
	series.HomeWins = 0
	series.AwayWins = 0

	for _, game := range games {
		if game.Status == models.StatusFinal {
			if game.Score.Home > game.Score.Away {
				series.HomeWins++
			} else {
				series.AwayWins++
			}
		}
	}

	// Check if series is complete
	requiredWins := (series.SeriesLength + 1) / 2 // 2 for best-of-3, 3 for best-of-5, 4 for best-of-7
	if series.HomeWins >= requiredWins {
		series.IsComplete = true
		series.Winner = &series.HomeTeam
		endTime := time.Now()
		series.EndDate = &endTime
	} else if series.AwayWins >= requiredWins {
		series.IsComplete = true
		series.Winner = &series.AwayTeam
		endTime := time.Now()
		series.EndDate = &endTime
	}

	pt.lastUpdate = time.Now()
	pt.logger.Debug("Updated series %s: %s %d-%d %s", seriesID, series.AwayTeam.Abbreviation, series.AwayWins, series.HomeWins, series.HomeTeam.Abbreviation)

	// Check if round advancement is needed
	if series.IsComplete {
		pt.checkRoundAdvancement()
	}

	return nil
}

// GetSeriesStatus returns formatted status for all active series
func (pt *PlayoffTracker) GetSeriesStatus() []SeriesStatus {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	statuses := make([]SeriesStatus, 0, len(pt.series))

	for _, series := range pt.series {
		status := SeriesStatus{
			SeriesID: series.ID,
			Round:    series.Round,
			HomeTeam: series.HomeTeam.Abbreviation,
			AwayTeam: series.AwayTeam.Abbreviation,
			Wins:     fmt.Sprintf("%d-%d", series.AwayWins, series.HomeWins),
		}

		if series.IsComplete {
			status.Status = "Complete"
			if series.Winner != nil {
				winner := series.Winner.Abbreviation
				status.Winner = &winner
			}
		} else if series.GamesPlayed > 0 {
			status.Status = "In Progress"
			// Find next game date
			for _, game := range series.Games {
				if game.Status == models.StatusPreview && status.NextGameDate == nil {
					status.NextGameDate = &game.StartTime
					break
				}
			}
		} else {
			status.Status = "Upcoming"
			if len(series.Games) > 0 {
				status.NextGameDate = &series.Games[0].StartTime
			}
		}

		statuses = append(statuses, status)
	}

	return statuses
}

// initializeBracket creates the initial bracket structure
func (pt *PlayoffTracker) initializeBracket() error {
	pt.bracket = &PlayoffBracket{
		Season:      pt.season,
		LastUpdated: time.Now(),
		AmericanLeague: PlayoffConference{
			League:     "AL",
			WildCard:   make([]*PlayoffSeries, 0),
			Divisional: make([]*PlayoffSeries, 0),
		},
		NationalLeague: PlayoffConference{
			League:     "NL",
			WildCard:   make([]*PlayoffSeries, 0),
			Divisional: make([]*PlayoffSeries, 0),
		},
	}

	pt.logger.Debug("Initialized playoff bracket for season %d", pt.season)
	return nil
}

// trackingLoop runs the main tracking loop
func (pt *PlayoffTracker) trackingLoop(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute) // Check for updates every 5 minutes
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			pt.logger.Info("Playoff tracking loop stopped")
			return
		case <-ticker.C:
			if pt.isActive {
				pt.updateBracket()
			}
		}
	}
}

// updateBracket fetches and updates bracket information
func (pt *PlayoffTracker) updateBracket() {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	// In a real implementation, this would fetch from MLB API
	// For now, we maintain the existing bracket structure
	if pt.bracket != nil {
		pt.bracket.LastUpdated = time.Now()
	}

	pt.logger.Debug("Updated playoff bracket")
}

// checkRoundAdvancement checks if the current round is complete and advances if needed
func (pt *PlayoffTracker) checkRoundAdvancement() {
	currentSeries := pt.getSeriesInCurrentRound()

	allComplete := true
	for _, series := range currentSeries {
		if !series.IsComplete {
			allComplete = false
			break
		}
	}

	if allComplete {
		switch pt.currentRound {
		case RoundWildCard:
			pt.currentRound = RoundDivisional
			pt.logger.Info("Advanced to Divisional Round")
		case RoundDivisional:
			pt.currentRound = RoundChampionship
			pt.logger.Info("Advanced to Championship Round")
		case RoundChampionship:
			pt.currentRound = RoundWorldSeries
			pt.logger.Info("Advanced to World Series")
		case RoundWorldSeries:
			pt.currentRound = RoundComplete
			pt.logger.Info("World Series complete")
			// Set champion if World Series is complete
			if pt.bracket != nil && pt.bracket.WorldSeries != nil && pt.bracket.WorldSeries.IsComplete {
				pt.championshipTeam = pt.bracket.WorldSeries.Winner
				if pt.championshipTeam != nil {
					pt.logger.Info("World Series Champion: %s", pt.championshipTeam.Name)
				}
			}
		}
	}
}

// getSeriesInCurrentRound returns all series in the current round
func (pt *PlayoffTracker) getSeriesInCurrentRound() []*PlayoffSeries {
	series := make([]*PlayoffSeries, 0)

	for _, s := range pt.series {
		if s.Round == pt.currentRound {
			series = append(series, s)
		}
	}

	return series
}

// AddSeries adds a new playoff series to track
func (pt *PlayoffTracker) AddSeries(series *PlayoffSeries) error {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	if series == nil {
		return fmt.Errorf("series cannot be nil")
	}

	if series.ID == "" {
		return fmt.Errorf("series ID cannot be empty")
	}

	pt.series[series.ID] = series
	pt.logger.Debug("Added playoff series: %s", series.ID)

	return nil
}

// RemoveSeries removes a playoff series from tracking
func (pt *PlayoffTracker) RemoveSeries(seriesID string) error {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	if _, exists := pt.series[seriesID]; !exists {
		return fmt.Errorf("series %s not found", seriesID)
	}

	delete(pt.series, seriesID)
	pt.logger.Debug("Removed playoff series: %s", seriesID)

	return nil
}

// GetLastUpdate returns the timestamp of the last bracket update
func (pt *PlayoffTracker) GetLastUpdate() time.Time {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	return pt.lastUpdate
}

// DefaultTrackerConfig returns default configuration for playoff tracker
func DefaultTrackerConfig() TrackerConfig {
	return TrackerConfig{
		UpdateInterval: 5 * time.Minute,
		Season:         time.Now().Year(),
		EnableBracket:  true,
		ShowProgress:   true,
		CacheTimeout:   30 * time.Minute,
	}
}
