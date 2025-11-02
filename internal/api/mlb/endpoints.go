package mlb

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// BaseURL is the MLB Stats API base URL
	BaseURL = "https://statsapi.mlb.com/api/v1"

	// UserAgent for API requests
	UserAgent = "MLB-LED-Scoreboard/1.0"

	// API endpoints
	ScheduleEndpoint  = "/schedule"
	LiveDataEndpoint  = "/game/%d/liveData"
	TeamsEndpoint     = "/teams"
	StandingsEndpoint = "/standings"
)

// EndpointBuilder helps construct MLB API URLs
type EndpointBuilder struct {
	baseURL string
}

// NewEndpointBuilder creates a new endpoint builder
func NewEndpointBuilder() *EndpointBuilder {
	return &EndpointBuilder{
		baseURL: BaseURL,
	}
}

// ScheduleURL builds the schedule endpoint URL
func (e *EndpointBuilder) ScheduleURL(date time.Time, sportID int) string {
	params := url.Values{}
	params.Set("sportId", strconv.Itoa(sportID))
	params.Set("date", date.Format("2006-01-02"))

	return fmt.Sprintf("%s%s?%s", e.baseURL, ScheduleEndpoint, params.Encode())
}

// ScheduleRangeURL builds the schedule endpoint URL for a date range
func (e *EndpointBuilder) ScheduleRangeURL(startDate, endDate time.Time, sportID int) string {
	params := url.Values{}
	params.Set("sportId", strconv.Itoa(sportID))
	params.Set("startDate", startDate.Format("2006-01-02"))
	params.Set("endDate", endDate.Format("2006-01-02"))

	return fmt.Sprintf("%s%s?%s", e.baseURL, ScheduleEndpoint, params.Encode())
}

// LiveDataURL builds the live data endpoint URL for a specific game
func (e *EndpointBuilder) LiveDataURL(gameID int) string {
	return fmt.Sprintf("%s%s", e.baseURL, fmt.Sprintf(LiveDataEndpoint, gameID))
}

// TeamsURL builds the teams endpoint URL
func (e *EndpointBuilder) TeamsURL(teamID *int) string {
	baseURL := fmt.Sprintf("%s%s", e.baseURL, TeamsEndpoint)

	if teamID != nil {
		return fmt.Sprintf("%s/%d", baseURL, *teamID)
	}

	return baseURL
}

// StandingsURL builds the standings endpoint URL
func (e *EndpointBuilder) StandingsURL(leagueIDs []int, season int, standingsTypes []string) string {
	params := url.Values{}

	// Add league IDs
	if len(leagueIDs) > 0 {
		leagueIDStrings := make([]string, len(leagueIDs))
		for i, id := range leagueIDs {
			leagueIDStrings[i] = strconv.Itoa(id)
		}
		params.Set("leagueId", strings.Join(leagueIDStrings, ","))
	}

	// Add season
	if season > 0 {
		params.Set("season", strconv.Itoa(season))
	}

	// Add standings types
	if len(standingsTypes) > 0 {
		params.Set("standingsTypes", strings.Join(standingsTypes, ","))
	}

	return fmt.Sprintf("%s%s?%s", e.baseURL, StandingsEndpoint, params.Encode())
}

// Constants for common MLB IDs and parameters
const (
	// Sport ID for MLB
	MLBSportID = 1

	// League IDs
	AmericanLeagueID = 103
	NationalLeagueID = 104

	// Common standings types
	RegularSeasonStandings = "regularSeason"
	WildCardStandings      = "wildCard"

	// Division IDs
	ALEastID    = 201
	ALCentralID = 202
	ALWestID    = 200
	NLEastID    = 204
	NLCentralID = 205
	NLWestID    = 203
)

// GetCurrentSeason returns the current MLB season year
func GetCurrentSeason() int {
	now := time.Now()
	year := now.Year()

	// MLB season typically runs from March/April to October/November
	// If it's January or February, we're likely in the offseason of the previous year
	if now.Month() <= 2 {
		return year - 1
	}

	return year
}

// GetAllLeagueIDs returns both AL and NL league IDs
func GetAllLeagueIDs() []int {
	return []int{AmericanLeagueID, NationalLeagueID}
}

// GetDivisionIDByName returns division ID by name
func GetDivisionIDByName(name string) (int, bool) {
	divisions := map[string]int{
		"AL East":    ALEastID,
		"AL Central": ALCentralID,
		"AL West":    ALWestID,
		"NL East":    NLEastID,
		"NL Central": NLCentralID,
		"NL West":    NLWestID,
	}

	id, exists := divisions[name]
	return id, exists
}

// GetLeagueIDByName returns league ID by name
func GetLeagueIDByName(name string) (int, bool) {
	leagues := map[string]int{
		"AL":              AmericanLeagueID,
		"American League": AmericanLeagueID,
		"NL":              NationalLeagueID,
		"National League": NationalLeagueID,
	}

	id, exists := leagues[name]
	return id, exists
}
