package e2e

import (
	"os/exec"
	"testing"
)

func TestSecretsCLIMockProvider(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{
			name: "vaults",
			args: []string{"go", "run", "../../src/cli", "vaults", "--provider", "mock"},
		},
		{
			name: "map",
			args: []string{"go", "run", "../../src/cli", "map", "--provider", "mock", "--vault", "example-vault", "--query", "API_KEY", "--threshold", "0.5", "--output-json"},
		},
		{
			name: "sync",
			args: []string{"go", "run", "../../src/cli", "sync", "--provider", "mock", "--vault", "example-vault", "--secret", "API_KEY", "--output-json"},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(tc.args[0], tc.args[1:]...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("command failed: %v output=%s", err, string(out))
			}
			if len(out) == 0 {
				t.Fatalf("expected output")
			}
		})
	}
}
