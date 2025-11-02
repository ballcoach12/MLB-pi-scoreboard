package mlb

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"mlb-led-scoreboard/internal/models"
)

// Parser converts MLB API responses to internal data models
type Parser struct{}

// NewParser creates a new MLB API response parser
func NewParser() *Parser {
	return &Parser{}
}

// ParseSchedule converts ScheduleResponse to internal Game models
func (p *Parser) ParseSchedule(response *ScheduleResponse) ([]models.Game, error) {
	var games []models.Game

	for _, dateSchedule := range response.Dates {
		for _, gameData := range dateSchedule.Games {
			game, err := p.parseGameData(&gameData)
			if err != nil {
				// Log error but continue with other games
				continue
			}
			games = append(games, *game)
		}
	}

	return games, nil
}

// ParseLiveData converts LiveDataResponse to update an existing Game model
func (p *Parser) ParseLiveData(response *LiveDataResponse, game *models.Game) error {
	liveData := response.LiveData

	// Update game status and inning information
	game.Inning = liveData.Linescore.CurrentInning
	game.InningHalf = strings.ToLower(liveData.Linescore.InningState)

	// Update scores
	game.Score.Home = liveData.Linescore.Teams.Home.Runs
	game.Score.Away = liveData.Linescore.Teams.Away.Runs
	game.Score.Hits.Home = liveData.Linescore.Teams.Home.Hits
	game.Score.Hits.Away = liveData.Linescore.Teams.Away.Hits
	game.Score.Errors.Home = liveData.Linescore.Teams.Home.Errors
	game.Score.Errors.Away = liveData.Linescore.Teams.Away.Errors

	// Update inning-by-inning scores
	game.Score.Inning = make([]models.InningScore, 0, len(liveData.Linescore.Innings))
	for _, inning := range liveData.Linescore.Innings {
		inningScore := models.InningScore{
			Inning: inning.Num,
		}

		if inning.Home != nil {
			inningScore.Home = inning.Home.Runs
		}
		if inning.Away != nil {
			inningScore.Away = inning.Away.Runs
		}

		game.Score.Inning = append(game.Score.Inning, inningScore)
	}

	// Update at-bat information
	currentPlay := liveData.Plays.CurrentPlay
	game.AtBat.Count.Balls = currentPlay.Count.Balls
	game.AtBat.Count.Strikes = currentPlay.Count.Strikes
	game.AtBat.Outs = currentPlay.Count.Outs

	// Update last play information
	if currentPlay.Result.Description != "" {
		game.AtBat.LastPlay = &models.Play{
			Description: currentPlay.Result.Description,
			Result:      currentPlay.Result.EventType,
			RBI:         currentPlay.Result.RBI,
		}
	}

	// Update pitch information if available
	if len(currentPlay.PitchData) > 0 {
		lastPitch := currentPlay.PitchData[len(currentPlay.PitchData)-1]
		game.AtBat.LastPitch = &models.Pitch{
			Type:        lastPitch.PitchType,
			Speed:       lastPitch.StartSpeed,
			Description: lastPitch.Description,
		}
	}

	game.LastUpdated = time.Now()

	return nil
}

// ParseTeams converts TeamsResponse to internal Team models
func (p *Parser) ParseTeams(response *TeamsResponse) ([]models.Team, error) {
	teams := make([]models.Team, 0, len(response.Teams))

	for _, teamData := range response.Teams {
		team := models.Team{
			ID:           teamData.ID,
			Name:         teamData.Name,
			Abbreviation: teamData.Abbreviation,
			Division:     teamData.Division.Name,
			League:       teamData.League.Name,
			Location:     teamData.LocationName,
			Colors:       p.getDefaultTeamColors(teamData.Abbreviation),
		}

		teams = append(teams, team)
	}

	return teams, nil
}

// ParseStandings converts StandingsResponse to internal Division models
func (p *Parser) ParseStandings(response *StandingsResponse) ([]models.Division, error) {
	divisions := make([]models.Division, 0, len(response.Records))

	for _, divisionData := range response.Records {
		division := models.Division{
			Name:  divisionData.Division.Name,
			Teams: make([]models.TeamStanding, 0, len(divisionData.TeamRecords)),
		}

		for _, teamRecord := range divisionData.TeamRecords {
			winPct, _ := strconv.ParseFloat(teamRecord.WinningPercentage, 64)
			gamesBack, _ := strconv.ParseFloat(teamRecord.GamesBack, 64)

			standing := models.TeamStanding{
				Team: models.Team{
					ID:           teamRecord.Team.ID,
					Name:         teamRecord.Team.Name,
					Abbreviation: teamRecord.Team.Abbreviation,
				},
				Record: models.Record{
					Wins:      teamRecord.Wins,
					Losses:    teamRecord.Losses,
					WinPct:    winPct,
					GamesBack: gamesBack,
				},
			}

			// Parse streak information if available
			if teamRecord.Streak != nil {
				standing.Record.Streak = fmt.Sprintf("%s%d",
					strings.ToUpper(string(teamRecord.Streak.StreakType[0])),
					teamRecord.Streak.StreakNumber)
			}

			division.Teams = append(division.Teams, standing)
		}

		divisions = append(divisions, division)
	}

	return divisions, nil
}

// parseGameData converts a single GameData to internal Game model
func (p *Parser) parseGameData(gameData *GameData) (*models.Game, error) {
	// Parse game date
	gameDate, err := time.Parse(time.RFC3339, gameData.GameDate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse game date: %w", err)
	}

	// Parse game status
	status := p.parseGameStatus(gameData.Status.AbstractGameState)

	// Create game model
	game := &models.Game{
		ID:        strconv.Itoa(gameData.GamePK),
		Date:      gameDate,
		Status:    status,
		StartTime: gameDate,

		HomeTeam: models.Team{
			ID:           gameData.Teams.Home.Team.ID,
			Name:         gameData.Teams.Home.Team.Name,
			Abbreviation: gameData.Teams.Home.Team.Abbreviation,
			Colors:       p.getDefaultTeamColors(gameData.Teams.Home.Team.Abbreviation),
		},

		AwayTeam: models.Team{
			ID:           gameData.Teams.Away.Team.ID,
			Name:         gameData.Teams.Away.Team.Name,
			Abbreviation: gameData.Teams.Away.Team.Abbreviation,
			Colors:       p.getDefaultTeamColors(gameData.Teams.Away.Team.Abbreviation),
		},

		Score: models.Score{
			Home: gameData.Teams.Home.Score,
			Away: gameData.Teams.Away.Score,
		},

		AtBat: models.AtBat{
			Count: models.Count{},
		},

		LastUpdated: time.Now(),
	}

	// Parse weather if available
	if gameData.Weather != nil {
		game.Weather = &models.Weather{
			Temperature: float64(gameData.Weather.Temperature),
			Condition:   gameData.Weather.Condition,
			LastUpdated: time.Now(),
		}

		// Parse wind information if available
		if gameData.Weather.Wind != "" {
			// Wind format is typically "X mph, Direction"
			windParts := strings.Split(gameData.Weather.Wind, " ")
			if len(windParts) >= 2 {
				if speed, err := strconv.ParseFloat(windParts[0], 64); err == nil {
					game.Weather.WindSpeed = speed
				}
			}
		}
	}

	// Set venue location for weather if available
	if gameData.Venue.Location.City != "" {
		location := fmt.Sprintf("%s,%s,%s",
			gameData.Venue.Location.City,
			gameData.Venue.Location.State,
			gameData.Venue.Location.Country)

		if game.Weather == nil {
			game.Weather = &models.Weather{}
		}
		game.Weather.Location = location
	}

	return game, nil
}

// parseGameStatus converts MLB API status to internal status
func (p *Parser) parseGameStatus(abstractState string) models.GameStatus {
	switch abstractState {
	case "Preview":
		return models.StatusPreview
	case "Live":
		return models.StatusLive
	case "Final":
		return models.StatusFinal
	default:
		// Handle other states like "Postponed", "Cancelled", etc.
		switch abstractState {
		case "Postponed":
			return models.StatusPostponed
		case "Cancelled":
			return models.StatusCancelled
		case "Suspended":
			return models.StatusSuspended
		default:
			return models.StatusPreview // Default fallback
		}
	}
}

// getDefaultTeamColors returns default colors for a team by abbreviation
func (p *Parser) getDefaultTeamColors(abbreviation string) models.TeamColors {
	// Default team color mappings - this would ideally come from configuration
	teamColors := map[string]models.TeamColors{
		"NYY": {Primary: "#132448", Secondary: "#FFFFFF", Text: "#FFFFFF", Background: "#132448"},
		"BOS": {Primary: "#BD3039", Secondary: "#0C2340", Text: "#FFFFFF", Background: "#BD3039"},
		"TOR": {Primary: "#134A8E", Secondary: "#1D2D5C", Text: "#FFFFFF", Background: "#134A8E"},
		"TB":  {Primary: "#092C5C", Secondary: "#8FBCE6", Text: "#FFFFFF", Background: "#092C5C"},
		"BAL": {Primary: "#DF4601", Secondary: "#000000", Text: "#FFFFFF", Background: "#DF4601"},
		// Add more teams as needed...
	}

	if colors, exists := teamColors[abbreviation]; exists {
		return colors
	}

	// Default colors if team not found
	return models.TeamColors{
		Primary:    "#FFFFFF",
		Secondary:  "#000000",
		Text:       "#FFFFFF",
		Background: "#000000",
	}
}
