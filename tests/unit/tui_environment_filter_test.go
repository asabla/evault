package unit

import (
	"os"
	"path/filepath"
	"testing"

	"evault/src/core/state"
)

func TestEnvironmentFilterVisibilityRules(t *testing.T) {
	t.Run("missing file yields no environments", func(t *testing.T) {
		dir := t.TempDir()
		envs, err := state.LoadEnvironments(dir)
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		if len(envs) != 0 {
			t.Fatalf("expected no environments")
		}
	})

	t.Run("file yields sorted unique environments", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, ".evault"), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		path := filepath.Join(dir, ".evault", "environments.json")
		data := []byte(`{"environments": ["prod", "dev", "dev", "   "]}`)
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}

		envs, err := state.LoadEnvironments(dir)
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		if len(envs) != 2 {
			t.Fatalf("expected 2 environments, got %d", len(envs))
		}
		if envs[0] != "dev" || envs[1] != "prod" {
			t.Fatalf("expected sorted envs, got %v", envs)
		}
	})
}
