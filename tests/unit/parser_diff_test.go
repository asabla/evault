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
