package models

import (
	"time"
)

// Game represents a scheduled, live, or completed MLB game
type Game struct {
	ID          string        `json:"id"`
	Date        time.Time     `json:"date"`
	Status      GameStatus    `json:"status"`
	Inning      int           `json:"inning"`
	InningHalf  string        `json:"inning_half"`
	HomeTeam    Team          `json:"home_team"`
	AwayTeam    Team          `json:"away_team"`
	Score       Score         `json:"score"`
	AtBat       AtBat         `json:"at_bat"`
	Weather     *Weather      `json:"weather,omitempty"`
	Broadcast   []string      `json:"broadcast"`
	StartTime   time.Time     `json:"start_time"`
	LastUpdated time.Time     `json:"last_updated"`
	Postgame    *PostgameInfo `json:"postgame,omitempty"` // Postgame statistics and summary
}

// GameStatus represents the current state of a game
type GameStatus string

const (
	StatusPreview   GameStatus = "Preview"
	StatusLive      GameStatus = "Live"
	StatusFinal     GameStatus = "Final"
	StatusPostponed GameStatus = "Postponed"
	StatusCancelled GameStatus = "Cancelled"
	StatusSuspended GameStatus = "Suspended"
)

// Team represents an MLB team
type Team struct {
	ID           int        `json:"id"`
	Name         string     `json:"name"`
	Abbreviation string     `json:"abbreviation"`
	Division     string     `json:"division"`
	League       string     `json:"league"`
	Record       Record     `json:"record"`
	Colors       TeamColors `json:"colors"`
	Logo         string     `json:"logo"`
	Location     string     `json:"location"`
}

// Record represents a team's win-loss record
type Record struct {
	Wins      int     `json:"wins"`
	Losses    int     `json:"losses"`
	WinPct    float64 `json:"win_percentage"`
	GamesBack float64 `json:"games_back"`
	Streak    string  `json:"streak"`
}

// TeamColors represents team color scheme
type TeamColors struct {
	Primary    string `json:"primary"`
	Secondary  string `json:"secondary"`
	Text       string `json:"text"`
	Background string `json:"background"`
}

// Score represents current game scoring information
type Score struct {
	Home   int           `json:"home"`
	Away   int           `json:"away"`
	Inning []InningScore `json:"innings"`
	Hits   Hits          `json:"hits"`
	Errors Errors        `json:"errors"`
}

// InningScore represents score by inning
type InningScore struct {
	Inning int `json:"inning"`
	Home   int `json:"home"`
	Away   int `json:"away"`
}

// Hits represents hit totals
type Hits struct {
	Home int `json:"home"`
	Away int `json:"away"`
}

// Errors represents error totals
type Errors struct {
	Home int `json:"home"`
	Away int `json:"away"`
}

// AtBat represents current at-bat situation
type AtBat struct {
	Batter     Player `json:"batter"`
	Pitcher    Player `json:"pitcher"`
	Count      Count  `json:"count"`
	Outs       int    `json:"outs"`
	Bases      Bases  `json:"bases"`
	LastPitch  *Pitch `json:"last_pitch,omitempty"`
	LastPlay   *Play  `json:"last_play,omitempty"`
	PitchCount int    `json:"pitch_count"`
}

// Player represents a baseball player
type Player struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Number     string  `json:"number"`
	Position   string  `json:"position"`
	BattingAvg float64 `json:"batting_avg"`
	ERA        float64 `json:"era,omitempty"`
}

// Count represents balls and strikes
type Count struct {
	Balls   int `json:"balls"`
	Strikes int `json:"strikes"`
}

// Bases represents base runner status
type Bases struct {
	First  bool `json:"first"`
	Second bool `json:"second"`
	Third  bool `json:"third"`
}

// Pitch represents a single pitch
type Pitch struct {
	Type        string  `json:"type"`
	Speed       float64 `json:"speed"`
	Result      string  `json:"result"`
	Description string  `json:"description"`
}

// Play represents a play result
type Play struct {
	Description string `json:"description"`
	Result      string `json:"result"`
	RBI         int    `json:"rbi"`
	RunsScored  int    `json:"runs_scored"`
}

// Weather represents weather conditions (legacy - kept for compatibility)
type Weather struct {
	Location    string    `json:"location"`
	Temperature float64   `json:"temperature"`
	Condition   string    `json:"condition"`
	Icon        string    `json:"icon"`
	WindSpeed   float64   `json:"wind_speed"`
	WindDir     int       `json:"wind_direction"`
	Humidity    int       `json:"humidity"`
	LastUpdated time.Time `json:"last_updated"`
}

// Location represents geographical location data
type Location struct {
	City      string  `json:"city"`
	State     string  `json:"state,omitempty"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// WeatherData represents comprehensive weather information
type WeatherData struct {
	Location  Location       `json:"location"`
	Current   CurrentWeather `json:"current"`
	Timestamp time.Time      `json:"timestamp"`
}

// CurrentWeather represents current weather conditions
type CurrentWeather struct {
	Temperature   float64 `json:"temperature"`    // Temperature in Fahrenheit
	FeelsLike     float64 `json:"feels_like"`     // Feels like temperature
	Humidity      int     `json:"humidity"`       // Humidity percentage
	Pressure      float64 `json:"pressure"`       // Atmospheric pressure in hPa
	Condition     string  `json:"condition"`      // Weather condition (Clear, Clouds, Rain, etc.)
	Description   string  `json:"description"`    // Detailed description
	CloudCover    int     `json:"cloud_cover"`    // Cloud coverage percentage
	Visibility    float64 `json:"visibility"`     // Visibility in kilometers
	UVIndex       float64 `json:"uv_index"`       // UV index
	WindSpeed     float64 `json:"wind_speed"`     // Wind speed in mph
	WindDirection float64 `json:"wind_direction"` // Wind direction in degrees
}

// WeatherForecast represents forecast data for a specific time
type WeatherForecast struct {
	Timestamp     time.Time `json:"timestamp"`
	Temperature   float64   `json:"temperature"`
	FeelsLike     float64   `json:"feels_like"`
	Humidity      int       `json:"humidity"`
	Pressure      float64   `json:"pressure"`
	Condition     string    `json:"condition"`
	Description   string    `json:"description"`
	CloudCover    int       `json:"cloud_cover"`
	WindSpeed     float64   `json:"wind_speed"`
	WindDirection float64   `json:"wind_direction"`
	Precipitation float64   `json:"precipitation"` // Expected precipitation in mm
}

// Venue represents a baseball stadium/venue
type Venue struct {
	ID        int      `json:"id"`
	Name      string   `json:"name"`
	Location  Location `json:"location"`
	Capacity  int      `json:"capacity"`
	Surface   string   `json:"surface"`   // grass, artificial turf, etc.
	RoofType  string   `json:"roof_type"` // open, retractable, dome
	Timezone  string   `json:"timezone"`
	Elevation float64  `json:"elevation"` // feet above sea level
}

// NewsItem represents a news headline
type NewsItem struct {
	Title       string    `json:"title"`
	Summary     string    `json:"summary"`
	Source      string    `json:"source"`
	URL         string    `json:"url"`
	Team        string    `json:"team,omitempty"`
	PublishedAt time.Time `json:"published_at"`
	Category    string    `json:"category"`
}

// Division represents MLB division standings
type Division struct {
	Name  string         `json:"name"`
	Teams []TeamStanding `json:"teams"`
}

// TeamStanding represents a team's standing in a division
type TeamStanding struct {
	Team   Team   `json:"team"`
	Record Record `json:"record"`
}

// PostgameInfo represents postgame statistics and summary information
type PostgameInfo struct {
	FinalScore     FinalScore    `json:"final_score"`     // Final game score details
	WinningPitcher *Player       `json:"winning_pitcher"` // Winning pitcher (W)
	LosingPitcher  *Player       `json:"losing_pitcher"`  // Losing pitcher (L)
	SavePitcher    *Player       `json:"save_pitcher"`    // Save pitcher (S) if applicable
	HomeRuns       []HomeRun     `json:"home_runs"`       // Home runs hit during the game
	GameSummary    GameSummary   `json:"game_summary"`    // Key game statistics and highlights
	Duration       time.Duration `json:"duration"`        // Game duration
	Attendance     int           `json:"attendance"`      // Stadium attendance
	GameHighlights []string      `json:"game_highlights"` // Notable plays or events
	PostgameNotes  string        `json:"postgame_notes"`  // Additional postgame information
}

// FinalScore represents the final score breakdown
type FinalScore struct {
	Home         int           `json:"home"`          // Home team final score
	Away         int           `json:"away"`          // Away team final score
	InningsTotal int           `json:"innings_total"` // Total innings played
	ExtraInnings bool          `json:"extra_innings"` // Whether game went to extra innings
	GameType     FinalGameType `json:"game_type"`     // Regular, playoff, etc.
}

// FinalGameType represents the type of completed game
type FinalGameType string

const (
	FinalTypeRegular     FinalGameType = "regular"     // Regular season game
	FinalTypePlayoffs    FinalGameType = "playoffs"    // Playoff game
	FinalTypeWildCard    FinalGameType = "wildcard"    // Wild card game
	FinalTypeWorldSeries FinalGameType = "worldseries" // World Series game
	FinalTypeExhibition  FinalGameType = "exhibition"  // Exhibition/Spring Training
)

// HomeRun represents a home run hit during the game
type HomeRun struct {
	Player   Player  `json:"player"`    // Player who hit the home run
	Team     string  `json:"team"`      // Team abbreviation
	Inning   int     `json:"inning"`    // Inning when hit
	RBI      int     `json:"rbi"`       // RBIs for this home run
	Runners  int     `json:"runners"`   // Number of runners on base (solo, 2-run, etc.)
	Distance int     `json:"distance"`  // Distance in feet (if available)
	ExitVelo float64 `json:"exit_velo"` // Exit velocity in mph (if available)
}

// GameSummary represents key statistics and summary of the completed game
type GameSummary struct {
	TotalHits         Hits          `json:"total_hits"`         // Final hit totals
	TotalErrors       Errors        `json:"total_errors"`       // Final error totals
	LOB               LOB           `json:"lob"`                // Left on base
	PitchCounts       PitchCounts   `json:"pitch_counts"`       // Total pitches thrown
	TopPerformers     TopPerformers `json:"top_performers"`     // Game's top performers
	KeyPlays          []string      `json:"key_plays"`          // Important plays of the game
	WeatherConditions *Weather      `json:"weather_conditions"` // Game weather conditions
	UmpireInfo        UmpireInfo    `json:"umpire_info"`        // Umpiring crew information
}

// LOB represents left on base statistics
type LOB struct {
	Home int `json:"home"` // Home team runners left on base
	Away int `json:"away"` // Away team runners left on base
}

// PitchCounts represents total pitches thrown
type PitchCounts struct {
	Home int `json:"home"` // Home team total pitches
	Away int `json:"away"` // Away team total pitches
}

// TopPerformers represents the game's standout players
type TopPerformers struct {
	HomeBatter  *Player `json:"home_batter"`  // Top home team batter
	AwayBatter  *Player `json:"away_batter"`  // Top away team batter
	HomePitcher *Player `json:"home_pitcher"` // Top home team pitcher
	AwayPitcher *Player `json:"away_pitcher"` // Top away team pitcher
}

// UmpireInfo represents umpire crew information
type UmpireInfo struct {
	HomePlate  string `json:"home_plate"`  // Home plate umpire
	FirstBase  string `json:"first_base"`  // First base umpire
	SecondBase string `json:"second_base"` // Second base umpire
	ThirdBase  string `json:"third_base"`  // Third base umpire
}

// Playoff and Series Models

// PlayoffSeries represents a postseason series
type PlayoffSeries struct {
	ID           string          `json:"id"`            // Unique series identifier
	Round        PlayoffRound    `json:"round"`         // Playoff round (Wild Card, Division, Championship, World Series)
	SeriesStatus SeriesStatus    `json:"series_status"` // Current series status
	HomeTeam     Team            `json:"home_team"`     // Higher seed/home advantage team
	AwayTeam     Team            `json:"away_team"`     // Lower seed/away team
	Wins         SeriesWins      `json:"wins"`          // Win counts for each team
	Games        []Game          `json:"games"`         // Games in this series
	Format       SeriesFormat    `json:"format"`        // Series format (best of 3, 5, 7)
	StartDate    time.Time       `json:"start_date"`    // Series start date
	Winner       *Team           `json:"winner"`        // Series winner (if complete)
	Clinched     bool            `json:"clinched"`      // Whether series is clinched
	NextSeries   string          `json:"next_series"`   // ID of next series for winner
	Bracket      BracketPosition `json:"bracket"`       // Position in playoff bracket
}

// PlayoffRound represents the round of playoffs
type PlayoffRound string

const (
	RoundWildCard     PlayoffRound = "Wild Card"
	RoundDivision     PlayoffRound = "Division Series"
	RoundChampionship PlayoffRound = "Championship Series"
	RoundWorldSeries  PlayoffRound = "World Series"
)

// SeriesStatus represents the current state of a series
type SeriesStatus string

const (
	SeriesScheduled  SeriesStatus = "Scheduled"
	SeriesInProgress SeriesStatus = "In Progress"
	SeriesComplete   SeriesStatus = "Complete"
	SeriesPostponed  SeriesStatus = "Postponed"
)

// SeriesWins tracks wins for each team in a series
type SeriesWins struct {
	Home int `json:"home"` // Home team wins
	Away int `json:"away"` // Away team wins
}

// SeriesFormat defines the series format
type SeriesFormat string

const (
	FormatBestOf3 SeriesFormat = "Best of 3"
	FormatBestOf5 SeriesFormat = "Best of 5"
	FormatBestOf7 SeriesFormat = "Best of 7"
)

// BracketPosition represents position in playoff bracket
type BracketPosition struct {
	League      string `json:"league"`       // AL or NL
	Matchup     int    `json:"matchup"`      // Matchup number (1-4 for division series, etc.)
	SeedHome    int    `json:"seed_home"`    // Home team seed
	SeedAway    int    `json:"seed_away"`    // Away team seed
	BracketSlot string `json:"bracket_slot"` // Visual bracket position
}

// PlayoffBracket represents the complete playoff structure
type PlayoffBracket struct {
	Year         int                        `json:"year"`
	WildCard     map[string][]PlayoffSeries `json:"wild_card"`    // League -> series
	Division     map[string][]PlayoffSeries `json:"division"`     // League -> series
	Championship map[string]PlayoffSeries   `json:"championship"` // League -> series
	WorldSeries  *PlayoffSeries             `json:"world_series"` // World Series
	Updated      time.Time                  `json:"updated"`      // Last update time
}

// ClinchScenario represents a potential series clinch situation
type ClinchScenario struct {
	Team           Team       `json:"team"`
	WinsNeeded     int        `json:"wins_needed"`     // Wins needed to clinch
	GamesRemaining int        `json:"games_remaining"` // Maximum games remaining
	CanClinchNext  bool       `json:"can_clinch_next"` // Can clinch in next game
	MagicNumber    int        `json:"magic_number"`    // Combined wins needed + opponent losses
	EliminatedDate *time.Time `json:"eliminated_date"` // When team was eliminated (if applicable)
}
