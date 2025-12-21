package e2e

import (
	"os/exec"
	"testing"
)

func TestTUISmokeCLI(t *testing.T) {
	cmd := exec.Command("go", "run", "../../src/cli", "tui", "--provider", "mock", "--smoke")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("tui smoke failed: %v output=%s", err, string(out))
	}
}
