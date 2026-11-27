package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const maxRecents = 30

// Recent es una entrada de la lista de archivos recientes.
type Recent struct {
	Path     string    `json:"path"`
	Name     string    `json:"name"`
	OpenedAt time.Time `json:"openedAt"`
	Exists   bool      `json:"exists"`
}

type recentStore struct {
	mu    sync.Mutex
	file  string
	items []Recent
}

func newRecentStore() *recentStore {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "markdown-viewer")
	_ = os.MkdirAll(dir, 0o755)
	s := &recentStore{file: filepath.Join(dir, "recents.json")}
	if data, err := os.ReadFile(s.file); err == nil {
		_ = json.Unmarshal(data, &s.items)
	}
	return s
}

func (s *recentStore) save() {
	data, err := json.Marshal(s.items)
	if err != nil {
		return
	}
	tmp := s.file + ".tmp"
	if os.WriteFile(tmp, data, 0o644) == nil {
		_ = os.Rename(tmp, s.file)
	}
}

func (s *recentStore) Add(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := []Recent{{Path: path, Name: filepath.Base(path), OpenedAt: time.Now()}}
	for _, r := range s.items {
		if r.Path != path {
			items = append(items, r)
		}
	}
	if len(items) > maxRecents {
		items = items[:maxRecents]
	}
	s.items = items
	s.save()
}

func (s *recentStore) Remove(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := s.items[:0:0]
	for _, r := range s.items {
		if r.Path != path {
			items = append(items, r)
		}
	}
	s.items = items
	s.save()
}

func (s *recentStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = nil
	s.save()
}

func (s *recentStore) List() []Recent {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Recent, len(s.items))
	for i, r := range s.items {
		_, err := os.Stat(r.Path)
		r.Exists = err == nil
		out[i] = r
	}
	return out
}
