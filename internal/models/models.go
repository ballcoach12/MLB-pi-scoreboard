package models

import (
	"time"
)

// Game represents a scheduled, live, or completed MLB game
type Game struct {
	ID          string     `json:"id"`
	Date        time.Time  `json:"date"`
	Status      GameStatus `json:"status"`
	Inning      int        `json:"inning"`
	InningHalf  string     `json:"inning_half"`
	HomeTeam    Team       `json:"home_team"`
	AwayTeam    Team       `json:"away_team"`
	Score       Score      `json:"score"`
	AtBat       AtBat      `json:"at_bat"`
	Weather     *Weather   `json:"weather,omitempty"`
	Broadcast   []string   `json:"broadcast"`
	StartTime   time.Time  `json:"start_time"`
	LastUpdated time.Time  `json:"last_updated"`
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
