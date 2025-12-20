package e2e

import (
	"os/exec"
	"testing"
)

// This test requires real Azure Key Vault access; keep disabled by default.
func TestSecretSyncCLI(t *testing.T) {
	t.Skip("requires Azure credentials and live vault")

	cmd := exec.Command("go", "run", "../../src/cli", "sync", "--vault", "example-vault", "--secret", "api-key", "--output-json")

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("sync command failed: %v output=%s", err, string(out))
	}
	if len(out) == 0 {
		t.Fatalf("expected output")
	}
}
