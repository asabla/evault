package integration

import (
	"context"
	"testing"
	"time"

	"evault/src/core/provider"
)

func TestTUIRemoteAllScopeAggregationIsDeterministic(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	prov := provider.NewMockProvider()

	first, err := provider.AggregateSearch(ctx, prov, "all", "API_KEY", 0.0)
	if err != nil {
		t.Fatalf("aggregate: %v", err)
	}
	second, err := provider.AggregateSearch(ctx, prov, "all", "API_KEY", 0.0)
	if err != nil {
		t.Fatalf("aggregate: %v", err)
	}
	if len(first) != len(second) {
		t.Fatalf("expected stable size")
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("expected deterministic ordering")
		}
		if first[i].VaultName == "" {
			t.Fatalf("expected vault attribution")
		}
	}
}
