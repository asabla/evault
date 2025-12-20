package integration

import (
	"testing"

	"evault/src/core/parser"
	"evault/src/core/writer"
	"evault/src/models"
)

func TestApplyPlanGeneration(t *testing.T) {
	ldr := parser.NewLoader()
	pair := models.ConfigurationPair{Format: "env", ExamplePath: "tests/fixtures/app.env.example", RealPath: "tests/fixtures/app.env"}
	example := []byte("API_KEY=CHANGEME\nEMPTY=\n")
	real := []byte("EMPTY=\n")
	loaded, err := ldr.Load(pair, example, real)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	plan := writer.BuildPlan([]models.ConfigurationPair{loaded})
	if len(plan.Actions) == 0 {
		t.Fatalf("expected actions, got none")
	}
	foundCreate := false
	for _, a := range plan.Actions {
		if a.Type == "create_file" {
			foundCreate = true
		}
	}
	if !foundCreate {
		t.Fatalf("expected create_file action")
	}
}
