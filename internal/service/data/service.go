package data

import (
	"context"
	"fmt"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/api/rss"
	"mlb-led-scoreboard/internal/api/weather"
	"mlb-led-scoreboard/internal/errors"
	"mlb-led-scoreboard/internal/models"
)

// Service provides unified data access with fallback capabilities
type Service struct {
	mlbClient     MLBClient
	rssClient     RSSClient
	weatherClient WeatherClient

	logger Logger

	// Cache and state management
	gameCache    map[string]*models.Game
	newsCache    []models.NewsItem
	weatherCache map[string]*models.WeatherData
	cacheMutex   sync.RWMutex

	// Configuration
	config Config

	// Last update timestamps
	lastGameUpdate    time.Time
	lastNewsUpdate    time.Time
	lastWeatherUpdate time.Time
}

// Logger interface for data service
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// Config represents data service configuration
type Config struct {
	// Update intervals
	GameUpdateInterval    time.Duration `json:"game_update_interval"`
	NewsUpdateInterval    time.Duration `json:"news_update_interval"`
	WeatherUpdateInterval time.Duration `json:"weather_update_interval"`

	// Fallback configuration
	EnableRSSFallback bool     `json:"enable_rss_fallback"`
	FavoriteTeams     []string `json:"favorite_teams"`

	// Weather configuration
	UserLocation struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		City      string  `json:"city"`
		State     string  `json:"state"`
		Country   string  `json:"country"`
	} `json:"user_location"`

	// Cache settings
	CacheGameData    bool          `json:"cache_game_data"`
	CacheNewsData    bool          `json:"cache_news_data"`
	CacheWeatherData bool          `json:"cache_weather_data"`
	CacheTTL         time.Duration `json:"cache_ttl"`
}

// DefaultConfig returns default data service configuration
func DefaultConfig() Config {
	return Config{
		GameUpdateInterval:    30 * time.Second,
		NewsUpdateInterval:    5 * time.Minute,
		WeatherUpdateInterval: 10 * time.Minute,
		EnableRSSFallback:     true,
		CacheGameData:         true,
		CacheNewsData:         true,
		CacheWeatherData:      true,
		CacheTTL:              15 * time.Minute,
	}
}

// NewService creates a new data orchestration service
func NewService(
	mlbClient MLBClient,
	rssClient RSSClient,
	weatherClient WeatherClient,
	config Config,
	logger Logger,
) *Service {
	return &Service{
		mlbClient:     mlbClient,
		rssClient:     rssClient,
		weatherClient: weatherClient,
		logger:        logger,
		config:        config,
		gameCache:     make(map[string]*models.Game),
		weatherCache:  make(map[string]*models.WeatherData),
	}
}

// GetTodaysGames retrieves today's MLB games with fallback support
func (s *Service) GetTodaysGames(ctx context.Context) ([]models.Game, error) {
	s.logger.Debug("Fetching today's games")

	// Check cache first if enabled
	if s.config.CacheGameData {
		cacheTTL := s.config.CacheTTL
		if cacheTTL <= 0 {
			cacheTTL = s.config.GameUpdateInterval // fallback to default
		}
		if time.Since(s.lastGameUpdate) < cacheTTL {
			s.cacheMutex.RLock()
			cachedGames := make([]models.Game, 0, len(s.gameCache))
			today := time.Now().Format("2006-01-02")
			for _, game := range s.gameCache {
				if game.Date.Format("2006-01-02") == today {
					cachedGames = append(cachedGames, *game)
				}
			}
			s.cacheMutex.RUnlock()

			if len(cachedGames) > 0 {
				s.logger.Debug("Returning cached today's games: %d games", len(cachedGames))
				return cachedGames, nil
			}
		}
	}

	// Try MLB API first (use GetSchedule with today's date)
	today := time.Now()
	games, err := s.mlbClient.GetSchedule(ctx, today)
	if err != nil {
		s.logger.Error("MLB API failed: %v", err)

		// Check for cached data first
		if s.config.CacheGameData {
			s.cacheMutex.RLock()
			cachedGames := make([]models.Game, 0, len(s.gameCache))
			todayStr := today.Format("2006-01-02")
			for _, game := range s.gameCache {
				if game.Date.Format("2006-01-02") == todayStr {
					cachedGames = append(cachedGames, *game)
				}
			}
			s.cacheMutex.RUnlock()

			if len(cachedGames) > 0 {
				s.logger.Warn("Returning cached games due to API failure")
				return cachedGames, nil
			}
		}

		// If RSS fallback is enabled, try RSS feeds
		if s.config.EnableRSSFallback {
			s.logger.Info("Falling back to RSS feeds for game data")
			return s.getGamesFromRSS(ctx)
		}

		return nil, err
	}

	// Cache successful results
	if s.config.CacheGameData {
		s.cacheGames(games)
	}

	// Enhance games with weather data (skip if weather client is unavailable)
	if s.weatherClient != nil {
		s.enhanceGamesWithWeather(ctx, games)
	}

	s.lastGameUpdate = time.Now()
	s.logger.Debug("Retrieved %d games from MLB API", len(games))

	return games, nil
}

// GetGamesByDate retrieves games for a specific date
func (s *Service) GetGamesByDate(ctx context.Context, date time.Time) ([]models.Game, error) {
	s.logger.Debug("Fetching games for date: %s", date.Format("2006-01-02"))

	// Try MLB API first (use GetSchedule)
	games, err := s.mlbClient.GetSchedule(ctx, date)
	if err != nil {
		s.logger.Error("MLB API failed for date %s: %v", date.Format("2006-01-02"), err)

		// RSS fallback for historical data is limited, return error
		return nil, err
	}

	// Cache successful results
	if s.config.CacheGameData {
		s.cacheGames(games)
	}

	s.logger.Debug("Retrieved %d games for date %s", len(games), date.Format("2006-01-02"))

	return games, nil
}

// GetLiveGame retrieves live game data with real-time updates
func (s *Service) GetLiveGame(ctx context.Context, gameID string) (*models.Game, error) {
	// Get game data without weather enhancement first
	game, err := s.getGameWithoutWeather(ctx, gameID)
	if err != nil {
		return nil, err
	}

	// Enhance with weather data (skip if weather client is unavailable)
	if s.weatherClient != nil {
		s.enhanceGameWithWeather(ctx, game)
	}

	return game, nil
}

// getGameWithoutWeather retrieves game data without weather enhancement to avoid recursion
func (s *Service) getGameWithoutWeather(ctx context.Context, gameID string) (*models.Game, error) {
	s.logger.Debug("Fetching live game data: %s", gameID)

	// Check cache first for recent data
	if s.config.CacheGameData {
		if cached := s.getCachedGame(gameID); cached != nil {
			if time.Since(s.lastGameUpdate) < s.config.GameUpdateInterval {
				s.logger.Debug("Returning cached live game data: %s", gameID)
				return cached, nil
			}
		}
	}

	// Try MLB API first - GetLiveGame updates an existing game object
	var game models.Game
	err := s.mlbClient.GetLiveGame(ctx, gameID, &game)
	if err != nil {
		s.logger.Error("MLB API failed for live game %s: %v", gameID, err)

		// Return cached data if available
		if cached := s.getCachedGame(gameID); cached != nil {
			s.logger.Warn("Returning stale cached data for game %s", gameID)
			return cached, nil
		}

		return nil, err
	}

	// Cache successful results
	if s.config.CacheGameData {
		s.cacheGame(&game)
	}

	s.logger.Debug("Retrieved live game data: %s", gameID)

	return &game, nil
}

// GetTeamSchedule retrieves schedule for a specific team (using date range)
func (s *Service) GetTeamSchedule(ctx context.Context, teamName string, days int) ([]models.Game, error) {
	s.logger.Debug("Fetching schedule for team: %s (%d days)", teamName, days)

	// Use GetScheduleRange for multiple days
	startDate := time.Now()
	endDate := startDate.AddDate(0, 0, days)

	games, err := s.mlbClient.GetScheduleRange(ctx, startDate, endDate)
	if err != nil {
		s.logger.Error("Failed to get team schedule for %s: %v", teamName, err)
		return nil, err
	}

	// Filter games for the specific team
	var teamGames []models.Game
	for _, game := range games {
		if game.HomeTeam.Name == teamName || game.AwayTeam.Name == teamName {
			teamGames = append(teamGames, game)
		}
	}

	s.logger.Debug("Retrieved %d games for team %s", len(teamGames), teamName)

	return teamGames, nil
}

// GetMLBNews retrieves MLB news with fallback support
func (s *Service) GetMLBNews(ctx context.Context, limit int) ([]models.NewsItem, error) {
	s.logger.Debug("Fetching MLB news (limit: %d)", limit)

	// Check cache first
	if s.config.CacheNewsData && len(s.newsCache) > 0 {
		cacheTTL := s.config.CacheTTL
		if cacheTTL <= 0 {
			cacheTTL = s.config.NewsUpdateInterval // fallback to default
		}
		if time.Since(s.lastNewsUpdate) < cacheTTL {
			s.logger.Debug("Returning cached news data")
			return s.limitNews(s.newsCache, limit), nil
		}
	}

	// Try RSS feeds (primary source for news)
	feedURLs := rss.GetDefaultFeedURLs()
	news, err := s.rssClient.FetchNews(ctx, feedURLs)
	if err != nil {
		s.logger.Error("RSS feed failed: %v", err)

		// Return cached data if available
		if len(s.newsCache) > 0 {
			s.logger.Warn("Returning stale cached news data")
			return s.limitNews(s.newsCache, limit), nil
		}

		return nil, err
	}

	// Cache successful results
	if s.config.CacheNewsData {
		s.newsCache = news
	}

	s.lastNewsUpdate = time.Now()
	s.logger.Debug("Retrieved %d news items from RSS", len(news))

	return s.limitNews(news, limit), nil
}

// GetTeamNews retrieves team-specific news
func (s *Service) GetTeamNews(ctx context.Context, teamNames []string, limit int) ([]models.NewsItem, error) {
	s.logger.Debug("Fetching team news for: %v (limit: %d)", teamNames, limit)

	news, err := s.rssClient.FetchTeamNews(ctx, teamNames)
	if err != nil {
		s.logger.Error("Failed to get team news: %v", err)
		return nil, err
	}

	s.logger.Debug("Retrieved %d team news items", len(news))

	return s.limitNews(news, limit), nil
}

// GetCurrentWeather retrieves current weather for user location
func (s *Service) GetCurrentWeather(ctx context.Context) (*models.WeatherData, error) {
	s.logger.Debug("Fetching current weather for user location")

	// Check cache first
	cacheKey := s.getUserLocationCacheKey()
	if s.config.CacheWeatherData {
		if cached := s.getCachedWeather(cacheKey); cached != nil {
			if time.Since(s.lastWeatherUpdate) < s.config.WeatherUpdateInterval {
				s.logger.Debug("Returning cached weather data")
				return cached, nil
			}
		}
	}

	// Check if weather client is available
	if s.weatherClient == nil {
		s.logger.Debug("Weather client not available")
		return &models.WeatherData{
			Current: models.CurrentWeather{
				Condition:   "Unknown",
				Description: "Weather data unavailable",
			},
			Timestamp: time.Now(),
		}, nil
	}

	var weather *models.WeatherData
	var err error

	// Use coordinates if available
	if s.config.UserLocation.Latitude != 0 && s.config.UserLocation.Longitude != 0 {
		weather, err = s.weatherClient.GetCurrentWeather(ctx,
			s.config.UserLocation.Latitude, s.config.UserLocation.Longitude)
	} else if s.config.UserLocation.City != "" {
		weather, err = s.weatherClient.GetWeatherByCity(ctx,
			s.config.UserLocation.City, s.config.UserLocation.State, s.config.UserLocation.Country)
	} else {
		return nil, errors.NewServiceError(
			errors.ErrConfigInvalid,
			"user location not configured",
			"data-service",
		)
	}

	if err != nil {
		s.logger.Error("Weather API failed: %v", err)

		// Return cached data if available
		if cached := s.getCachedWeather(cacheKey); cached != nil {
			s.logger.Warn("Returning stale cached weather data")
			return cached, nil
		}

		return nil, err
	}

	// Cache successful results
	if s.config.CacheWeatherData {
		s.cacheWeather(cacheKey, weather)
	}

	s.lastWeatherUpdate = time.Now()
	s.logger.Debug("Retrieved weather data: %s, %.1f°F",
		weather.Current.Condition, weather.Current.Temperature)

	return weather, nil
}

// GetGameWeather retrieves weather for a specific game venue
func (s *Service) GetGameWeather(ctx context.Context, gameID string) (*models.WeatherData, error) {
	s.logger.Debug("Fetching weather for game: %s", gameID)

	// Check if weather client is available
	if s.weatherClient == nil {
		s.logger.Debug("Weather client not available, skipping weather data")
		return &models.WeatherData{
			Current: models.CurrentWeather{
				Condition:   "Unknown",
				Description: "Weather data unavailable",
			},
			Timestamp: time.Now(),
		}, nil
	}

	// Get game details first to determine venue - use internal method to avoid recursion
	game, err := s.getGameWithoutWeather(ctx, gameID)
	if err != nil {
		return nil, fmt.Errorf("failed to get game details: %w", err)
	}

	// Get venue information
	venue, exists := weather.GetVenueForTeam(game.HomeTeam.Name)
	if !exists {
		return nil, errors.NewServiceError(
			errors.ErrConfigInvalid,
			fmt.Sprintf("no venue information for team: %s", game.HomeTeam.Name),
			"data-service",
		)
	}

	// Check if venue is indoor (weather doesn't matter)
	if weather.IsIndoorVenue(venue) {
		s.logger.Debug("Game at indoor venue, weather not relevant")
		return &models.WeatherData{
			Location: venue.Location,
			Current: models.CurrentWeather{
				Condition:   "Indoor",
				Description: "Climate controlled indoor venue",
			},
			Timestamp: time.Now(),
		}, nil
	}

	// Check cache
	cacheKey := fmt.Sprintf("venue_%d", venue.ID)
	if s.config.CacheWeatherData {
		if cached := s.getCachedWeather(cacheKey); cached != nil {
			if time.Since(cached.Timestamp) < s.config.WeatherUpdateInterval {
				s.logger.Debug("Returning cached venue weather")
				return cached, nil
			}
		}
	}

	// Check if weather client is available before calling it
	if s.weatherClient == nil {
		s.logger.Debug("Weather client not available for venue weather (nil check before GetGameWeather call)")
		return &models.WeatherData{
			Location: venue.Location,
			Current: models.CurrentWeather{
				Condition:   "Unknown",
				Description: "Weather data unavailable",
			},
			Timestamp: time.Now(),
		}, nil
	}

	s.logger.Debug("Weather client IS available, calling GetGameWeather for venue %d", venue.ID)

	// Get weather for venue
	weather, err := s.weatherClient.GetGameWeather(ctx, venue)
	if err != nil {
		s.logger.Error("Failed to get venue weather: %v", err)

		// Return cached data if available
		if cached := s.getCachedWeather(cacheKey); cached != nil {
			s.logger.Warn("Returning stale cached venue weather")
			return cached, nil
		}

		return nil, err
	}

	// Cache successful results
	if s.config.CacheWeatherData {
		s.cacheWeather(cacheKey, weather)
	}

	s.logger.Debug("Retrieved venue weather: %s, %.1f°F",
		weather.Current.Condition, weather.Current.Temperature)

	return weather, nil
}

// GetStandings retrieves current division standings
func (s *Service) GetStandings(ctx context.Context) ([]models.Division, error) {
	s.logger.Debug("Fetching division standings")

	// Get standings for all divisions
	divisions := []string{"AL East", "AL Central", "AL West", "NL East", "NL Central", "NL West"}
	standings, err := s.mlbClient.GetStandings(ctx, divisions)
	if err != nil {
		s.logger.Error("Failed to get standings: %v", err)
		return nil, err
	}

	s.logger.Debug("Retrieved standings for %d divisions", len(standings))

	return standings, nil
}

// Helper methods for fallback and caching

// getGamesFromRSS attempts to extract game information from RSS feeds
func (s *Service) getGamesFromRSS(ctx context.Context) ([]models.Game, error) {
	s.logger.Debug("Attempting to get games from RSS feeds")

	feedURLs := rss.GetDefaultFeedURLs()

	// Add team-specific feeds if favorite teams are configured
	if len(s.config.FavoriteTeams) > 0 {
		teamURLs := rss.GetFeedURLsForTeams(s.config.FavoriteTeams)
		feedURLs = append(feedURLs, teamURLs...)
	}

	// Parse games from RSS feed content
	var games []models.Game

	// Try to parse game data from each feed URL
	for _, feedURL := range feedURLs {
		feedGames, err := s.rssClient.ParseGameDataFromFeed(ctx, feedURL)
		if err != nil {
			s.logger.Warn("Failed to parse games from feed %s: %v", feedURL, err)
			continue
		}
		games = append(games, feedGames...)
	}

	s.logger.Debug("Extracted %d games from RSS feeds", len(games))

	return games, nil
}

// enhanceGamesWithWeather adds weather data to games
func (s *Service) enhanceGamesWithWeather(ctx context.Context, games []models.Game) {
	// Skip weather enhancement if client is not available
	// Check for nil interface properly - both interface and value must be checked
	if s.weatherClient == nil {
		s.logger.Debug("Skipping weather enhancement - weather client interface is nil")
		return
	}

	// Additional check: try to use reflection to check if the underlying value is nil
	// Or just wrap the whole thing in a defer/recover for safety
	defer func() {
		if r := recover(); r != nil {
			s.logger.Error("Panic in weather enhancement (likely nil weather client): %v", r)
		}
	}()

	for i := range games {
		s.enhanceGameWithWeather(ctx, &games[i])
	}
}

// enhanceGameWithWeather adds weather data to a single game
func (s *Service) enhanceGameWithWeather(ctx context.Context, game *models.Game) {
	weather, err := s.GetGameWeather(ctx, game.ID)
	if err != nil {
		s.logger.Warn("Failed to get weather for game %s: %v", game.ID, err)
		return
	}

	// Convert WeatherData to legacy Weather format
	game.Weather = &models.Weather{
		Location:    weather.Location.City + ", " + weather.Location.State,
		Temperature: weather.Current.Temperature,
		Condition:   weather.Current.Condition,
		WindSpeed:   weather.Current.WindSpeed,
		WindDir:     int(weather.Current.WindDirection),
		Humidity:    weather.Current.Humidity,
		LastUpdated: weather.Timestamp,
	}
}

// Cache management methods

func (s *Service) cacheGames(games []models.Game) {
	s.cacheMutex.Lock()
	defer s.cacheMutex.Unlock()

	for _, game := range games {
		s.gameCache[game.ID] = &game
	}
}

func (s *Service) cacheGame(game *models.Game) {
	s.cacheMutex.Lock()
	defer s.cacheMutex.Unlock()

	s.gameCache[game.ID] = game
}

func (s *Service) getCachedGame(gameID string) *models.Game {
	s.cacheMutex.RLock()
	defer s.cacheMutex.RUnlock()

	return s.gameCache[gameID]
}

func (s *Service) cacheWeather(key string, weather *models.WeatherData) {
	s.cacheMutex.Lock()
	defer s.cacheMutex.Unlock()

	s.weatherCache[key] = weather
}

func (s *Service) getCachedWeather(key string) *models.WeatherData {
	s.cacheMutex.RLock()
	defer s.cacheMutex.RUnlock()

	return s.weatherCache[key]
}

func (s *Service) getUserLocationCacheKey() string {
	if s.config.UserLocation.Latitude != 0 && s.config.UserLocation.Longitude != 0 {
		return fmt.Sprintf("user_%.6f_%.6f", s.config.UserLocation.Latitude, s.config.UserLocation.Longitude)
	}

	return fmt.Sprintf("user_%s_%s_%s",
		s.config.UserLocation.City, s.config.UserLocation.State, s.config.UserLocation.Country)
}

func (s *Service) limitNews(news []models.NewsItem, limit int) []models.NewsItem {
	if limit <= 0 || limit >= len(news) {
		return news
	}

	return news[:limit]
}

// ClearCache clears all cached data
func (s *Service) ClearCache() {
	s.cacheMutex.Lock()
	defer s.cacheMutex.Unlock()

	s.gameCache = make(map[string]*models.Game)
	s.weatherCache = make(map[string]*models.WeatherData)
	s.newsCache = nil

	s.logger.Info("Data service cache cleared")
}

// GetCacheStats returns cache statistics
func (s *Service) GetCacheStats() map[string]interface{} {
	s.cacheMutex.RLock()
	defer s.cacheMutex.RUnlock()

	return map[string]interface{}{
		"games_cached":        len(s.gameCache),
		"weather_locations":   len(s.weatherCache),
		"news_items":          len(s.newsCache),
		"last_game_update":    s.lastGameUpdate,
		"last_news_update":    s.lastNewsUpdate,
		"last_weather_update": s.lastWeatherUpdate,
	}
}
