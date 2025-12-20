package integration

import (
	"os"
	"path/filepath"
	"testing"

	"evault/src/core/state"
	"evault/src/models"
)

func TestMappingStorePersistence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	store := state.NewStore().WithPath(path)
	store.SaveMapping(models.SecretMapping{ConfigKey: "API_KEY", Provider: "azure", VaultName: "v1", SecretName: "api-key", MatchScore: 0.9})
	if err := store.SaveToDisk(); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	loaded := state.NewStore().WithPath(path)
	if err := loaded.LoadFromDisk(); err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if len(loaded.Mappings) != 1 {
		t.Fatalf("expected 1 mapping, got %d", len(loaded.Mappings))
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected state file persisted: %v", err)
	}
}
