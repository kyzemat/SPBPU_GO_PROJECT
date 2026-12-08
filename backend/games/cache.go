package games

import (
	"os"
	"strings"
	"sync"
)

type Cache struct {
	mu      sync.RWMutex
	byGenre map[string][]string
}

var cache = &Cache{byGenre: make(map[string][]string)}

// Load читает games.txt один раз при старте.
func Load(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	byGenre := make(map[string][]string)

	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		genre, name, found := strings.Cut(line, "|")
		if !found {
			continue
		}

		genre = strings.TrimSpace(genre)
		name = strings.TrimSpace(name)

		if genre != "" && name != "" {
			byGenre[genre] = append(byGenre[genre], name)
		}
	}

	cache.mu.Lock()
	cache.byGenre = byGenre
	cache.mu.Unlock()

	return nil
}

// ForGenre возвращает копию списка игр для жанра.
func ForGenre(genre string) []string {
	cache.mu.RLock()
	defer cache.mu.RUnlock()

	games := cache.byGenre[genre]
	result := make([]string, len(games))
	copy(result, games)
	return result
}
