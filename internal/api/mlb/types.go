package mlb

import (
	"time"
)

// API response structures based on MLB StatsAPI

// ScheduleResponse represents the response from the schedule endpoint
type ScheduleResponse struct {
	Dates []DateSchedule `json:"dates"`
}

// DateSchedule represents games for a specific date
type DateSchedule struct {
	Date  string     `json:"date"`
	Games []GameData `json:"games"`
}

// GameData represents a game in the schedule
type GameData struct {
	GamePK   int        `json:"gamePk"`
	GameDate string     `json:"gameDate"`
	Status   GameStatus `json:"status"`
	Teams    GameTeams  `json:"teams"`
	Venue    Venue      `json:"venue,omitempty"`
	Weather  *Weather   `json:"weather,omitempty"`
}

// GameStatus represents the current status of a game
type GameStatus struct {
	AbstractGameState string `json:"abstractGameState"`
	DetailedState     string `json:"detailedState"`
	StatusCode        string `json:"statusCode"`
}

// GameTeams represents the home and away teams
type GameTeams struct {
	Home TeamGameData `json:"home"`
	Away TeamGameData `json:"away"`
}

// TeamGameData represents team data in a game context
type TeamGameData struct {
	Team  TeamInfo `json:"team"`
	Score int      `json:"score,omitempty"`
}

// TeamInfo represents basic team information
type TeamInfo struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	TeamName     string `json:"teamName"`
	Abbreviation string `json:"abbreviation"`
}

// Venue represents game venue information
type Venue struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Location Location `json:"location,omitempty"`
}

// Location represents venue location
type Location struct {
	City    string `json:"city"`
	State   string `json:"state"`
	Country string `json:"country"`
}

// Weather represents weather information
type Weather struct {
	Condition   string `json:"condition"`
	Temperature int    `json:"temp"`
	Wind        string `json:"wind"`
}

// LiveDataResponse represents the live game data response
type LiveDataResponse struct {
	LiveData LiveData `json:"liveData"`
}

// LiveData contains live game information
type LiveData struct {
	Plays     PlaysData `json:"plays"`
	Linescore Linescore `json:"linescore"`
}

// PlaysData contains current play information
type PlaysData struct {
	CurrentPlay CurrentPlay `json:"currentPlay"`
}

// CurrentPlay represents the current at-bat
type CurrentPlay struct {
	Result    PlayResult `json:"result"`
	Count     Count      `json:"count"`
	PitchData []Pitch    `json:"pitchData,omitempty"`
}

// PlayResult represents the result of a play
type PlayResult struct {
	EventType   string `json:"eventType"`
	Description string `json:"description"`
	RBI         int    `json:"rbi,omitempty"`
}

// Count represents the current count
type Count struct {
	Balls   int `json:"balls"`
	Strikes int `json:"strikes"`
	Outs    int `json:"outs"`
}

// Pitch represents pitch data
type Pitch struct {
	StartSpeed  float64 `json:"startSpeed"`
	PitchType   string  `json:"pitchType"`
	Description string  `json:"description"`
}

// Linescore represents the game score by inning
type Linescore struct {
	CurrentInning int            `json:"currentInning"`
	InningState   string         `json:"inningState"`
	Innings       []InningScore  `json:"innings"`
	Teams         LinescoreTeams `json:"teams"`
}

// InningScore represents score for one inning
type InningScore struct {
	Num  int              `json:"num"`
	Home *InningTeamScore `json:"home,omitempty"`
	Away *InningTeamScore `json:"away,omitempty"`
}

// InningTeamScore represents a team's score in an inning
type InningTeamScore struct {
	Runs   int `json:"runs"`
	Hits   int `json:"hits"`
	Errors int `json:"errors"`
}

// LinescoreTeams represents team totals
type LinescoreTeams struct {
	Home TeamTotals `json:"home"`
	Away TeamTotals `json:"away"`
}

// TeamTotals represents team game totals
type TeamTotals struct {
	Runs   int `json:"runs"`
	Hits   int `json:"hits"`
	Errors int `json:"errors"`
}

// TeamsResponse represents the teams endpoint response
type TeamsResponse struct {
	Teams []Team `json:"teams"`
}

// Team represents detailed team information
type Team struct {
	ID           int      `json:"id"`
	Name         string   `json:"name"`
	TeamName     string   `json:"teamName"`
	Abbreviation string   `json:"abbreviation"`
	LocationName string   `json:"locationName"`
	Division     Division `json:"division"`
	League       League   `json:"league"`
	Venue        Venue    `json:"venue"`
}

// Division represents MLB division information
type Division struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// League represents MLB league information
type League struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// StandingsResponse represents the standings endpoint response
type StandingsResponse struct {
	Records []DivisionStandings `json:"records"`
}

// DivisionStandings represents standings for a division
type DivisionStandings struct {
	Division    Division     `json:"division"`
	TeamRecords []TeamRecord `json:"teamRecords"`
}

// TeamRecord represents a team's record in standings
type TeamRecord struct {
	Team              TeamInfo `json:"team"`
	Wins              int      `json:"wins"`
	Losses            int      `json:"losses"`
	WinningPercentage string   `json:"winningPercentage"`
	GamesBack         string   `json:"gamesBack"`
	Streak            *Streak  `json:"streak,omitempty"`
}

// Streak represents a team's current streak
type Streak struct {
	StreakType   string `json:"streakType"`
	StreakNumber int    `json:"streakNumber"`
	StreakCode   string `json:"streakCode"`
}

// ErrorResponse represents MLB API error responses
type ErrorResponse struct {
	MessageNumber int       `json:"messageNumber"`
	Message       string    `json:"message"`
	Timestamp     time.Time `json:"timestamp"`
}
