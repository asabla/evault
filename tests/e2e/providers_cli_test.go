package e2e

import (
	"os/exec"
	"testing"
)

func TestProvidersCLI(t *testing.T) {
	cmd := exec.Command("go", "run", "../../src/cli", "providers", "--output-json")

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("providers command failed: %v output=%s", err, string(out))
	}
	if len(out) == 0 {
		t.Fatalf("expected output")
	}
}
