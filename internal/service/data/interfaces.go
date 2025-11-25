package data

import (
	"context"
	"time"

	"mlb-led-scoreboard/internal/models"
)

// MLBClient interface for dependency injection in testing
type MLBClient interface {
	GetSchedule(ctx context.Context, date time.Time) ([]models.Game, error)
	GetScheduleRange(ctx context.Context, startDate, endDate time.Time) ([]models.Game, error)
	GetLiveGame(ctx context.Context, gameID string, game *models.Game) error
	GetStandings(ctx context.Context, divisions []string) ([]models.Division, error)
	GetTeam(ctx context.Context, teamID int) (*models.Team, error)
	GetAllTeams(ctx context.Context) ([]models.Team, error)
}

// RSSClient interface for dependency injection in testing
type RSSClient interface {
	FetchNews(ctx context.Context, feedURLs []string) ([]models.NewsItem, error)
	FetchTeamNews(ctx context.Context, teamNames []string) ([]models.NewsItem, error)
	ParseGameDataFromFeed(ctx context.Context, feedURL string) ([]models.Game, error)
}

// WeatherClient interface for dependency injection in testing
type WeatherClient interface {
	GetCurrentWeather(ctx context.Context, lat, lon float64) (*models.WeatherData, error)
	GetWeatherByCity(ctx context.Context, city, state, country string) (*models.WeatherData, error)
	GetGameWeather(ctx context.Context, venue models.Venue) (*models.WeatherData, error)
}
