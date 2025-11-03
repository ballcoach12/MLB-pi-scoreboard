package scheduler

import (
	"context"
	"sort"
	"time"

	"mlb-led-scoreboard/internal/models"
)

// ContentRotationManager handles intelligent content rotation
type ContentRotationManager struct {
	service *Service
	config  RotationConfig

	// Content pools
	liveGames  []ContentItem
	pregames   []ContentItem
	standings  []ContentItem
	finalGames []ContentItem
	news       []ContentItem
	weather    []ContentItem

	// Rotation state
	rotationQueue []ContentItem
	priorityCache map[ContentType]int
	lastUpdate    time.Time
}

// NewContentRotationManager creates a new rotation manager
func NewContentRotationManager(service *Service, config RotationConfig) *ContentRotationManager {
	return &ContentRotationManager{
		service:       service,
		config:        config,
		liveGames:     make([]ContentItem, 0),
		pregames:      make([]ContentItem, 0),
		standings:     make([]ContentItem, 0),
		news:          make([]ContentItem, 0),
		weather:       make([]ContentItem, 0),
		rotationQueue: make([]ContentItem, 0),
		priorityCache: make(map[ContentType]int),
		lastUpdate:    time.Now(),
	}
}

// BuildRotationQueue creates the content rotation queue based on current content and preferences
func (crm *ContentRotationManager) BuildRotationQueue(ctx context.Context) error {
	crm.service.logger.Debug("Building rotation queue for mode: %d", crm.service.currentMode)

	// Clear existing queue
	crm.rotationQueue = make([]ContentItem, 0)

	// Build content pools based on current mode
	switch crm.service.currentMode {
	case ModeAuto, ModeMixed:
		crm.buildMixedRotation(ctx)
	case ModeGamesOnly:
		crm.buildGamesOnlyRotation(ctx)
	case ModePregameOnly:
		crm.buildPregameOnlyRotation(ctx)
	case ModeStandingsOnly:
		crm.buildStandingsOnlyRotation(ctx)
	case ModeFavoritesOnly:
		crm.buildFavoritesOnlyRotation(ctx)
	default:
		crm.buildMixedRotation(ctx) // Default fallback
	}

	// Sort rotation queue by priority and preferences
	crm.sortRotationQueue()

	// Update rotation state
	crm.service.rotationState.TotalItems = len(crm.rotationQueue)
	crm.service.rotationState.LastUpdate = time.Now()
	crm.lastUpdate = time.Now()

	crm.service.logger.Debug("Built rotation queue with %d items", len(crm.rotationQueue))
	return nil
}

// GetCurrentContent returns the current content item
func (crm *ContentRotationManager) GetCurrentContent() *ContentItem {
	if len(crm.rotationQueue) == 0 {
		return nil
	}

	index := crm.service.currentIndex % len(crm.rotationQueue)
	return &crm.rotationQueue[index]
}

// GetNextContent returns the next content item without advancing
func (crm *ContentRotationManager) GetNextContent() *ContentItem {
	if len(crm.rotationQueue) == 0 {
		return nil
	}

	nextIndex := (crm.service.currentIndex + 1) % len(crm.rotationQueue)
	return &crm.rotationQueue[nextIndex]
}

// AdvanceRotation moves to the next content item
func (crm *ContentRotationManager) AdvanceRotation() *ContentItem {
	if len(crm.rotationQueue) == 0 {
		return nil
	}

	crm.service.currentIndex = (crm.service.currentIndex + 1) % len(crm.rotationQueue)
	crm.service.rotationState.CurrentIndex = crm.service.currentIndex

	current := &crm.rotationQueue[crm.service.currentIndex]
	current.LastShown = time.Now()

	crm.service.logger.Debug("Advanced to content item %d/%d: %s",
		crm.service.currentIndex+1, len(crm.rotationQueue), crm.getContentDescription(current))

	return current
}

// ReverseRotation moves to the previous content item
func (crm *ContentRotationManager) ReverseRotation() *ContentItem {
	if len(crm.rotationQueue) == 0 {
		return nil
	}

	crm.service.currentIndex = (crm.service.currentIndex - 1 + len(crm.rotationQueue)) % len(crm.rotationQueue)
	crm.service.rotationState.CurrentIndex = crm.service.currentIndex

	current := &crm.rotationQueue[crm.service.currentIndex]
	current.LastShown = time.Now()

	crm.service.logger.Debug("Reversed to content item %d/%d: %s",
		crm.service.currentIndex+1, len(crm.rotationQueue), crm.getContentDescription(current))

	return current
}

// UpdateContent refreshes content pools from service data
func (crm *ContentRotationManager) UpdateContent(ctx context.Context) error {
	crm.service.logger.Debug("Updating content pools")

	// Update live games
	if crm.service.config.Content.ShowLiveGames {
		crm.updateLiveGames()
	}

	// Update pregames
	if crm.service.config.Content.ShowPregames {
		crm.updatePregames()
	}

	// Update standings
	if crm.service.config.Content.ShowStandings {
		crm.updateStandings()
	}

	// Rebuild rotation queue with updated content
	return crm.BuildRotationQueue(ctx)
}

// Helper methods for building different rotation types

func (crm *ContentRotationManager) buildMixedRotation(ctx context.Context) {
	// Intelligent mixed rotation based on content availability and preferences
	crm.updateAllContentPools()

	// Add content with intelligent prioritization
	totalContent := 0

	// Priority 1: Live games (highest priority)
	if len(crm.liveGames) > 0 {
		crm.addContentWithWeight(crm.liveGames, 3) // Show live games 3x more often
		totalContent += len(crm.liveGames) * 3
	}

	// Priority 2: Pregames (medium priority)
	if len(crm.pregames) > 0 {
		crm.addContentWithWeight(crm.pregames, 1)
		totalContent += len(crm.pregames)
	}

	// Priority 3: Standings (lower priority, but always included)
	if len(crm.standings) > 0 {
		crm.addContentWithWeight(crm.standings, 1)
		totalContent += len(crm.standings)
	}

	// Priority 4: Final games/postgame (low priority for context)
	if len(crm.finalGames) > 0 {
		crm.addContentWithWeight(crm.finalGames, 1)
		totalContent += len(crm.finalGames)
	}

	// Ensure minimum content
	if totalContent < crm.service.config.Content.MinimumContent {
		crm.addFallbackContent()
	}
}

func (crm *ContentRotationManager) buildGamesOnlyRotation(ctx context.Context) {
	crm.updateLiveGames()
	crm.rotationQueue = append(crm.rotationQueue, crm.liveGames...)

	if len(crm.rotationQueue) == 0 {
		// Fallback to pregames if no live games
		crm.updatePregames()
		crm.rotationQueue = append(crm.rotationQueue, crm.pregames...)
	}
}

func (crm *ContentRotationManager) buildPregameOnlyRotation(ctx context.Context) {
	crm.updatePregames()
	crm.rotationQueue = append(crm.rotationQueue, crm.pregames...)
}

func (crm *ContentRotationManager) buildStandingsOnlyRotation(ctx context.Context) {
	crm.updateStandings()
	crm.rotationQueue = append(crm.rotationQueue, crm.standings...)
}

func (crm *ContentRotationManager) buildFavoritesOnlyRotation(ctx context.Context) {
	crm.updateAllContentPools()

	// Filter for favorite teams only
	favoriteGames := crm.filterFavoriteContent(crm.liveGames)
	favoritePregames := crm.filterFavoriteContent(crm.pregames)

	if len(favoriteGames) > 0 {
		crm.addContentWithWeight(favoriteGames, 2)
	}
	if len(favoritePregames) > 0 {
		crm.addContentWithWeight(favoritePregames, 1)
	}

	// Always include standings as fallback
	if len(crm.rotationQueue) == 0 && len(crm.standings) > 0 {
		crm.rotationQueue = append(crm.rotationQueue, crm.standings...)
	}
}

// Helper methods for content management

func (crm *ContentRotationManager) updateAllContentPools() {
	if crm.service.config.Content.ShowLiveGames {
		crm.updateLiveGames()
	}
	if crm.service.config.Content.ShowPregames {
		crm.updatePregames()
	}
	if crm.service.config.Content.ShowStandings {
		crm.updateStandings()
	}
	// Always update final games for postgame display
	crm.updateFinalGames()
}

func (crm *ContentRotationManager) updateLiveGames() {
	crm.liveGames = make([]ContentItem, 0)

	for _, game := range crm.service.games {
		// Only include live/active games for live rotation
		if game.Status == models.StatusLive {
			item := ContentItem{
				Type:       ContentGame,
				Data:       game,
				Priority:   crm.calculateGamePriority(game),
				Duration:   crm.config.GameDisplayDuration,
				IsFavorite: crm.isFavoriteGame(game),
			}

			// Apply preference multiplier for favorites
			if item.IsFavorite {
				item.Duration = time.Duration(float64(item.Duration) * crm.config.PreferredMultiplier)
				item.Priority += 100 // Boost priority
			}

			crm.liveGames = append(crm.liveGames, item)
		}
	}

	crm.service.logger.Debug("Updated live games pool: %d items", len(crm.liveGames))
}

func (crm *ContentRotationManager) updateFinalGames() {
	crm.finalGames = make([]ContentItem, 0)

	for _, game := range crm.service.games {
		// Include final games for postgame display
		if game.Status == models.StatusFinal {
			item := ContentItem{
				Type:       ContentPostgame,
				Data:       game,
				Priority:   crm.calculateGamePriority(game),
				Duration:   crm.config.GameDisplayDuration, // Use same duration as live games
				IsFavorite: crm.isFavoriteGame(game),
			}

			// Apply preference multiplier for favorites
			if item.IsFavorite {
				item.Duration = time.Duration(float64(item.Duration) * crm.config.PreferredMultiplier)
				item.Priority += 100 // Boost priority
			}

			crm.finalGames = append(crm.finalGames, item)
		}
	}

	crm.service.logger.Debug("Updated final games pool: %d items", len(crm.finalGames))
}

func (crm *ContentRotationManager) updatePregames() {
	crm.pregames = make([]ContentItem, 0)

	for _, game := range crm.service.games {
		// Include upcoming games for pregame rotation
		if game.Status == models.StatusPreview {
			item := ContentItem{
				Type:       ContentPregame,
				Data:       game,
				Priority:   crm.calculateGamePriority(game),
				Duration:   crm.config.PregameDisplayDuration,
				IsFavorite: crm.isFavoriteGame(game),
			}

			// Apply preference multiplier for favorites
			if item.IsFavorite {
				item.Duration = time.Duration(float64(item.Duration) * crm.config.PreferredMultiplier)
				item.Priority += 50 // Moderate boost
			}

			crm.pregames = append(crm.pregames, item)
		}
	}

	crm.service.logger.Debug("Updated pregames pool: %d items", len(crm.pregames))
}

func (crm *ContentRotationManager) updateStandings() {
	crm.standings = make([]ContentItem, 0)

	for _, division := range crm.service.divisions {
		item := ContentItem{
			Type:     ContentStandings,
			Data:     division,
			Priority: crm.calculateDivisionPriority(division),
			Duration: crm.config.StandingsDisplayDuration,
		}

		// Check if division contains favorite teams
		if crm.hasFavoriteTeamInDivision(division) {
			item.IsFavorite = true
			item.Duration = time.Duration(float64(item.Duration) * crm.config.PreferredMultiplier)
			item.Priority += 25 // Small boost
		}

		crm.standings = append(crm.standings, item)
	}

	crm.service.logger.Debug("Updated standings pool: %d items", len(crm.standings))
}

func (crm *ContentRotationManager) addContentWithWeight(content []ContentItem, weight int) {
	for i := 0; i < weight; i++ {
		crm.rotationQueue = append(crm.rotationQueue, content...)
	}
}

func (crm *ContentRotationManager) addFallbackContent() {
	// Add standings as fallback content
	if len(crm.standings) == 0 {
		crm.updateStandings()
	}
	crm.rotationQueue = append(crm.rotationQueue, crm.standings...)
}

func (crm *ContentRotationManager) sortRotationQueue() {
	// Sort by priority (descending), then by whether it's a favorite
	sort.Slice(crm.rotationQueue, func(i, j int) bool {
		a, b := crm.rotationQueue[i], crm.rotationQueue[j]

		// Favorites first
		if a.IsFavorite != b.IsFavorite {
			return a.IsFavorite
		}

		// Then by priority
		if a.Priority != b.Priority {
			return a.Priority > b.Priority
		}

		// Then by type preference (live > pregame > standings)
		return a.Type < b.Type
	})
}

func (crm *ContentRotationManager) filterFavoriteContent(content []ContentItem) []ContentItem {
	if crm.service.prefEngine == nil {
		return content
	}

	var favorites []ContentItem
	for _, item := range content {
		if item.IsFavorite {
			favorites = append(favorites, item)
		}
	}
	return favorites
}

// Priority calculation methods

func (crm *ContentRotationManager) calculateGamePriority(game models.Game) int {
	priority := 0

	// Base priority by status
	switch game.Status {
	case models.StatusLive:
		priority += 1000 // Highest priority for live games
	case models.StatusPreview:
		priority += 500 // Medium priority for upcoming games
	case models.StatusFinal:
		priority += 100 // Low priority for completed games
	}

	// Boost for favorite teams
	if crm.isFavoriteGame(game) {
		priority += 200
	}

	// Boost for close games (live games only)
	if game.Status == models.StatusLive {
		scoreDiff := abs(game.Score.Home - game.Score.Away)
		if scoreDiff <= 3 {
			priority += 100 - (scoreDiff * 20) // Closer games get higher priority
		}
	}

	// Boost for games starting soon (pregame only)
	if game.Status == models.StatusPreview {
		timeToStart := time.Until(game.StartTime)
		if timeToStart <= 2*time.Hour {
			priority += 50
		}
	}

	return priority
}

func (crm *ContentRotationManager) calculateDivisionPriority(division models.Division) int {
	priority := 100 // Base priority for divisions

	// Boost if division contains favorite teams
	if crm.hasFavoriteTeamInDivision(division) {
		priority += 100
	}

	return priority
}

// Preference checking methods

func (crm *ContentRotationManager) isFavoriteGame(game models.Game) bool {
	if crm.service.prefEngine == nil {
		return false
	}

	config := crm.service.prefEngine.GetConfig()

	for _, team := range config.FavoriteTeams {
		if game.HomeTeam.Abbreviation == team || game.HomeTeam.Name == team ||
			game.AwayTeam.Abbreviation == team || game.AwayTeam.Name == team {
			return true
		}
	}

	return false
}

func (crm *ContentRotationManager) hasFavoriteTeamInDivision(division models.Division) bool {
	if crm.service.prefEngine == nil {
		return false
	}

	config := crm.service.prefEngine.GetConfig()

	for _, divisionTeam := range division.Teams {
		for _, favoriteTeam := range config.FavoriteTeams {
			if divisionTeam.Team.Abbreviation == favoriteTeam || divisionTeam.Team.Name == favoriteTeam {
				return true
			}
		}
	}

	return false
}

// Utility methods

func (crm *ContentRotationManager) getContentDescription(item *ContentItem) string {
	switch item.Type {
	case ContentGame:
		if game, ok := item.Data.(models.Game); ok {
			return game.AwayTeam.Abbreviation + " @ " + game.HomeTeam.Abbreviation
		}
	case ContentPregame:
		if game, ok := item.Data.(models.Game); ok {
			return "Pregame: " + game.AwayTeam.Abbreviation + " @ " + game.HomeTeam.Abbreviation
		}
	case ContentStandings:
		if division, ok := item.Data.(models.Division); ok {
			return "Standings: " + division.Name
		}
	}
	return "Unknown content"
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// GetRotationStats returns statistics about the current rotation
func (crm *ContentRotationManager) GetRotationStats() ContentStats {
	stats := ContentStats{}

	for _, item := range crm.rotationQueue {
		switch item.Type {
		case ContentGame:
			stats.LiveGames++
		case ContentPregame:
			stats.Pregames++
		case ContentStandings:
			stats.Standings++
		case ContentNews:
			stats.News++
		case ContentWeather:
			stats.Weather++
		}
	}

	return stats
}

// IsContentFresh checks if content pools need refreshing
func (crm *ContentRotationManager) IsContentFresh(maxAge time.Duration) bool {
	return time.Since(crm.lastUpdate) <= maxAge
}

// GetQueueLength returns the current rotation queue length
func (crm *ContentRotationManager) GetQueueLength() int {
	return len(crm.rotationQueue)
}

// GetCurrentIndex returns the current rotation index
func (crm *ContentRotationManager) GetCurrentIndex() int {
	return crm.service.currentIndex
}
