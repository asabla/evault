package e2e

import (
	"os/exec"
	"testing"
)

func TestTUIRemoteMockSearchCLI(t *testing.T) {
	cmd := exec.Command(
		"go",
		"run",
		"../../src/cli",
		"tui",
		"--provider",
		"mock",
		"--mode",
		"remote",
		"--vault-scope",
		"example-vault",
		"--threshold",
		"0",
		"--smoke",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("tui remote smoke failed: %v output=%s", err, string(out))
	}
	if len(out) == 0 {
		t.Fatalf("expected some output")
	}
}
