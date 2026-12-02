package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type Source struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	API     string `json:"api"`
	Enabled bool   `json:"enabled"`
}

type Favorite struct {
	Key        string `json:"key"`
	SourceID   string `json:"source_id"`
	SourceName string `json:"source_name"`
	VodID      string `json:"vod_id"`
	Title      string `json:"title"`
	Poster     string `json:"poster"`
	Year       string `json:"year"`
	Remarks    string `json:"remarks"`
	AddedAt    int64  `json:"added_at"`
}

type HistoryItem struct {
	Key         string  `json:"key"`
	SourceID    string  `json:"source_id"`
	SourceName  string  `json:"source_name"`
	VodID       string  `json:"vod_id"`
	Title       string  `json:"title"`
	Poster      string  `json:"poster"`
	EpisodeName string  `json:"episode_name"`
	EpisodeURL  string  `json:"episode_url"`
	EpisodeIdx  int     `json:"episode_idx"`
	Position    float64 `json:"position"`
	Duration    float64 `json:"duration"`
	UpdatedAt   int64   `json:"updated_at"`
}

type Settings struct {
	TMDBKey string `json:"tmdb_key"`
}

type Data struct {
	Sources   []Source               `json:"sources"`
	Favorites map[string]Favorite    `json:"favorites"`
	History   map[string]HistoryItem `json:"history"`
	Settings  Settings               `json:"settings"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	data Data
}

func New() (*Store, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		cfgDir = "."
	}
	dir := filepath.Join(cfgDir, "LumenTV")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	p := filepath.Join(dir, "data.json")
	s := &Store{
		path: p,
		data: Data{
			Sources:   []Source{},
			Favorites: map[string]Favorite{},
			History:   map[string]HistoryItem{},
		},
	}
	_ = s.load()
	return s, nil
}

func (s *Store) load() error {
	b, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	var d Data
	if err := json.Unmarshal(b, &d); err != nil {
		return err
	}
	if d.Sources == nil {
		d.Sources = []Source{}
	}
	if d.Favorites == nil {
		d.Favorites = map[string]Favorite{}
	}
	if d.History == nil {
		d.History = map[string]HistoryItem{}
	}
	s.data = d
	return nil
}

func (s *Store) saveLocked() error {
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) GetSources() []Source {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Source, len(s.data.Sources))
	copy(out, s.data.Sources)
	return out
}

func (s *Store) SaveSources(sources []Source) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Sources = sources
	return s.saveLocked()
}

func (s *Store) GetFavorites() []Favorite {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Favorite, 0, len(s.data.Favorites))
	for _, v := range s.data.Favorites {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AddedAt > out[j].AddedAt })
	return out
}

func (s *Store) ToggleFavorite(fav Favorite) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data.Favorites[fav.Key]; exists {
		delete(s.data.Favorites, fav.Key)
		return false, s.saveLocked()
	}
	fav.AddedAt = time.Now().Unix()
	s.data.Favorites[fav.Key] = fav
	return true, s.saveLocked()
}

func (s *Store) GetHistory() []HistoryItem {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]HistoryItem, 0, len(s.data.History))
	for _, v := range s.data.History {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt > out[j].UpdatedAt })
	if len(out) > 60 {
		out = out[:60]
	}
	return out
}

func (s *Store) UpsertHistory(item HistoryItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item.UpdatedAt = time.Now().Unix()
	s.data.History[item.Key] = item
	return s.saveLocked()
}

func (s *Store) DeleteHistory(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data.History, key)
	return s.saveLocked()
}

func (s *Store) GetSettings() Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.Settings
}

func (s *Store) SaveSettings(cfg Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Settings = cfg
	return s.saveLocked()
}
