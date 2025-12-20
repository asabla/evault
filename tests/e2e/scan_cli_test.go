package e2e

import (
	"os/exec"
	"testing"
)

func TestScanCLI(t *testing.T) {
	cmd := exec.Command("go", "run", "../../src/cli", "scan", "--root", "../../tests/fixtures", "--output", "json")

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("scan command failed: %v output=%s", err, string(out))
	}
	if len(out) == 0 {
		t.Fatalf("expected output")
	}
}
