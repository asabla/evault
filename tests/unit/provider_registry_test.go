package unit

import (
	"context"
	"testing"

	"evault/src/core/provider"
)

func TestProviderRegistryOrdering(t *testing.T) {
	ids := provider.SupportedProviderIDs()
	if len(ids) != 3 {
		t.Fatalf("expected 3 providers, got %d", len(ids))
	}
	if ids[0] != provider.ProviderIDAzure {
		t.Fatalf("expected azure first, got %s", ids[0])
	}
	if ids[1] != provider.ProviderIDVault {
		t.Fatalf("expected vault second, got %s", ids[1])
	}
	if ids[2] != provider.ProviderIDMock {
		t.Fatalf("expected mock last, got %s", ids[2])
	}
}

func TestProviderRegistryAvailabilityIncludesAllProviders(t *testing.T) {
	ctx := context.Background()
	list := provider.DiscoverProviders(ctx, provider.AuthConfig{}, false)
	if len(list) != 3 {
		t.Fatalf("expected 3 providers, got %d", len(list))
	}
	for _, d := range list {
		if d.ProviderID == "" {
			t.Fatalf("expected provider id")
		}
		if d.DisplayName == "" {
			t.Fatalf("expected display name")
		}
	}
}
