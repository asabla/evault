package app

import (
	"errors"
	"os"
	"path/filepath"

	"evault/src/core/state"
	"evault/src/models"
)

func defaultMappingsPath(rootDir string) string {
	if rootDir == "" {
		rootDir = "."
	}
	return filepath.Join(rootDir, ".evault", "state.json")
}

func loadMappings(path string) (map[string]models.SecretMapping, error) {
	if path == "" {
		return nil, errors.New("mappings path required")
	}
	store := state.NewStore().WithPath(path)
	if err := store.LoadFromDisk(); err != nil {
		return nil, err
	}
	out := make(map[string]models.SecretMapping, len(store.Mappings))
	for k, v := range store.Mappings {
		out[k] = v
	}
	return out, nil
}

func loadMappingsIfExists(path string) (map[string]models.SecretMapping, error) {
	mappings, err := loadMappings(path)
	if err == nil {
		return mappings, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return nil, err
}

func saveMappings(path string, mappings map[string]models.SecretMapping) error {
	if path == "" {
		return errors.New("mappings path required")
	}
	store := state.NewStore().WithPath(path)
	for _, m := range mappings {
		store.SaveMapping(m)
	}
	return store.SaveToDisk()
}
