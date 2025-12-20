package e2e

import (
	"os/exec"
	"testing"
)

func TestSecretSyncCLI(t *testing.T) {
	cmd := exec.Command("go", "run", "../../src/cli", "sync", "--vault", "mock-vault", "--secret", "api-key", "--output-json")

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("sync command failed: %v output=%s", err, string(out))
	}
	if len(out) == 0 {
		t.Fatalf("expected output")
	}
}
