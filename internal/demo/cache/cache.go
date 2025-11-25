package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"mlb-led-scoreboard/internal/demo/historical"
)

// FileSystemCache implements GameLoader using the local file system.
type FileSystemCache struct {
	CacheDir string
	mu       sync.RWMutex
}

// NewFileSystemCache creates a new file system cache.
func NewFileSystemCache(cacheDir string) (*FileSystemCache, error) {
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}
	return &FileSystemCache{
		CacheDir: cacheDir,
	}, nil
}

// LoadGame loads a game from the cache.
func (c *FileSystemCache) LoadGame(gameID string) (*historical.HistoricalGame, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	path := filepath.Join(c.CacheDir, fmt.Sprintf("game_%s.json", gameID))
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read game file: %w", err)
	}

	var game historical.HistoricalGame
	if err := json.Unmarshal(data, &game); err != nil {
		return nil, fmt.Errorf("failed to parse game file: %w", err)
	}

	return &game, nil
}

// SaveGame saves a game to the cache.
func (c *FileSystemCache) SaveGame(game *historical.HistoricalGame) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if game.GamePK == "" {
		return fmt.Errorf("game PK cannot be empty")
	}

	path := filepath.Join(c.CacheDir, fmt.Sprintf("game_%s.json", game.GamePK))
	data, err := json.MarshalIndent(game, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal game: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write game file: %w", err)
	}

	return nil
}

// ListCachedGames lists all games in the cache.
func (c *FileSystemCache) ListCachedGames() ([]historical.GameCacheInfo, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entries, err := os.ReadDir(c.CacheDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read cache directory: %w", err)
	}

	var infos []historical.GameCacheInfo
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		path := filepath.Join(c.CacheDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		var game historical.HistoricalGame
		if err := json.Unmarshal(data, &game); err != nil {
			continue
		}

		infos = append(infos, game.CacheInfo)
	}

	return infos, nil
}
