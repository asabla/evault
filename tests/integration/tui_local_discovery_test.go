package integration

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"evault/src/core/scanner"
)

func TestTUILocalDiscoveryDeterministicOrdering(t *testing.T) {
	root := t.TempDir()

	paths := []string{
		filepath.Join(root, "a.env"),
		filepath.Join(root, "b.json"),
		filepath.Join(root, "c.yaml"),
		filepath.Join(root, "nested", "d.env"),
	}
	for _, p := range paths {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(p, []byte("KEY=value\n"), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}

	first, err := scanner.DiscoverLocalConfigFiles(root)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	second, err := scanner.DiscoverLocalConfigFiles(root)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}

	if !reflect.DeepEqual(first, second) {
		t.Fatalf("expected deterministic results")
	}
}
