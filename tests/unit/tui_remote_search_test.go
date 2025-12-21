package unit

import (
	"context"
	"testing"
	"time"

	"evault/src/cli/tui/app"
	"evault/src/core/provider"
	"evault/src/models"
)

func TestTUIRemoteSearchFiltersByThresholdDeterministically(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	m := app.TestNewModel(models.TUIConfig{Mode: "remote", RootDir: ".", VaultScope: "all", Threshold: 0.5}, provider.NewMockProvider())

	m.TestSetRemoteVaultScope("example-vault")
	m.TestSetRemoteQuery("API_KEY")
	m.TestSetRemoteThreshold(0.99)

	if err := m.TestRunRemoteSearch(ctx); err != nil {
		t.Fatalf("search: %v", err)
	}
	results := m.TestRemoteResults()
	if len(results) == 0 {
		t.Fatalf("expected results")
	}

	for _, r := range results {
		if r.VaultName != "example-vault" {
			t.Fatalf("expected vault attribution")
		}
		if r.Score < 0.99 {
			t.Fatalf("expected filtering by threshold")
		}
	}

	for i := 1; i < len(results); i++ {
		prev := results[i-1]
		cur := results[i]
		if prev.Score < cur.Score {
			t.Fatalf("expected results sorted by score desc")
		}
		if prev.Score == cur.Score && prev.SecretName > cur.SecretName {
			t.Fatalf("expected results sorted by name for equal score")
		}
	}
}
