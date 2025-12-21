package integration

import (
	"context"
	"testing"
	"time"

	"evault/src/core/provider"
)

func TestTUIRemoteAggregateAllScopeIncludesVaultAttribution(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	prov := provider.NewMockProvider()
	results, err := provider.AggregateSearch(ctx, prov, "all", "API_KEY", 0.0)
	if err != nil {
		t.Fatalf("aggregate: %v", err)
	}
	if len(results) == 0 {
		t.Fatalf("expected results")
	}
	for _, r := range results {
		if r.VaultName == "" {
			t.Fatalf("expected vault name on result")
		}
		if r.SecretName == "" {
			t.Fatalf("expected secret name")
		}
	}
}
