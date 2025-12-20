package e2e

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestProviderAutoPromptsWhenMultipleAvailable(t *testing.T) {
	cmd := exec.Command("go", "run", "../../src/cli", "vaults", "--provider", "auto")
	cmd.Env = append(os.Environ(),
		"EVAULT_TEST_FORCE_AZURE_AVAILABLE=1",
		"EVAULT_TEST_FORCE_INTERACTIVE=1",
	)
	cmd.Stdin = strings.NewReader("2\n")

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vaults auto command failed: %v output=%s", err, string(out))
	}
	if len(out) == 0 {
		t.Fatalf("expected output")
	}
}
