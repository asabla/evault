package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"evault/src/core/parser"
)

func TestTUILocalKeyExtractionReturnsValueStateOnly(t *testing.T) {
	tmp := t.TempDir()
	root := filepath.Join(tmp, "repo")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	examplePath := filepath.Join(root, "app.env.example")
	realPath := filepath.Join(root, "app.env")

	example := "API_KEY=CHANGEME\nPORT=8080\nEMPTY_VALUE=\n"
	real := "API_KEY=super-secret-value\nPORT=8080\nEMPTY_VALUE=\n"

	if err := os.WriteFile(examplePath, []byte(example), 0o644); err != nil {
		t.Fatalf("write example: %v", err)
	}
	if err := os.WriteFile(realPath, []byte(real), 0o644); err != nil {
		t.Fatalf("write real: %v", err)
	}

	keys, err := parser.ExtractLocalKeys(realPath, "env")
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if len(keys) != 3 {
		t.Fatalf("expected 3 keys, got %d", len(keys))
	}

	for _, k := range keys {
		if k.Key == "" {
			t.Fatalf("expected key name")
		}
		if k.Presence == "" {
			t.Fatalf("expected presence")
		}
		if k.ValueState == "" {
			t.Fatalf("expected valueState")
		}
		// Safety invariant: never return secret values.
		if strings.Contains(k.ValueState, "super-secret-value") {
			t.Fatalf("unexpected secret value in valueState")
		}
		if strings.Contains(k.Key, "super-secret-value") {
			t.Fatalf("unexpected secret value in key")
		}
		if strings.Contains(k.FilePath, "super-secret-value") {
			t.Fatalf("unexpected secret value in filePath")
		}
	}
}
