package historical

// GameLoader defines the interface for loading historical games.
type GameLoader interface {
	LoadGame(gameID string) (*HistoricalGame, error)
	SaveGame(game *HistoricalGame) error
	ListCachedGames() ([]GameCacheInfo, error)
}
