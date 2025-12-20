package unit

import (
	"testing"

	"evault/src/core/diff"
	"evault/src/core/parser"
	"evault/src/models"
)

func TestParserNormalizationEnv(t *testing.T) {
	ldr := parser.NewLoader()
	pair := models.ConfigurationPair{Format: "env"}
	example := []byte("API_KEY=CHANGEME\nPORT=8080\nEMPTY_VALUE=\n")
	real := []byte("PORT=8080\nEMPTY_VALUE=\n")
	loaded, err := ldr.Load(pair, example, real)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Keys) != 3 {
		t.Fatalf("expected 3 keys, got %d", len(loaded.Keys))
	}
}

func TestParserNormalizationYAML(t *testing.T) {
	ldr := parser.NewLoader()
	pair := models.ConfigurationPair{Format: "yaml"}
	example := []byte("server:\n  host: changeme\n  port: 8080\nfeatures:\n  - name: a\n    enabled: true\n")
	real := []byte("server:\n  port: 8080\nfeatures:\n  - name: a\n    enabled: true\n")
	loaded, err := ldr.Load(pair, example, real)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Keys) < 3 {
		t.Fatalf("expected at least 3 keys, got %d", len(loaded.Keys))
	}
	var hostEntry *models.KeyEntry
	for i := range loaded.Keys {
		if loaded.Keys[i].Key == "server.host" {
			hostEntry = &loaded.Keys[i]
			break
		}
	}
	if hostEntry == nil {
		t.Fatalf("expected server.host entry present")
	}
	if hostEntry.Presence != "example-only" {
		t.Fatalf("expected missing key to be example-only, got %s", hostEntry.Presence)
	}
}

func TestDiffClassificationFlagsEmptyAndMissing(t *testing.T) {
	pairs := []models.ConfigurationPair{{
		Format: "env",
		Keys: []models.KeyEntry{
			{Key: "API_KEY", Presence: "example-only", ExampleValueState: "placeholder", RealValueState: "empty"},
			{Key: "EMPTY_VALUE", Presence: "both", ExampleValueState: "empty", RealValueState: "empty"},
		},
	}}
	issues := diff.Classify(pairs)
	if len(issues) < 2 {
		t.Fatalf("expected issues, got %d", len(issues))
	}
}
