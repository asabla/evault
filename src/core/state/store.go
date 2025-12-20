package state

import (
	"encoding/json"
	"os"
	"path/filepath"

	"evault/src/models"
)

type Store struct {
	Mappings map[string]models.SecretMapping
	Vaults   []models.VaultDescriptor
	path     string
}

func NewStore() *Store {
	return &Store{
		Mappings: make(map[string]models.SecretMapping),
		Vaults:   []models.VaultDescriptor{},
	}
}

func (s *Store) WithPath(path string) *Store {
	s.path = path
	return s
}

func (s *Store) SaveMapping(m models.SecretMapping) {
	s.Mappings[m.ConfigKey] = m
}

func (s *Store) ListMappings() []models.SecretMapping {
	out := make([]models.SecretMapping, 0, len(s.Mappings))
	for _, v := range s.Mappings {
		out = append(out, v)
	}
	return out
}

func (s *Store) SaveToDisk() error {
	if s.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

func (s *Store) LoadFromDisk() error {
	if s.path == "" {
		return nil
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, s)
}
