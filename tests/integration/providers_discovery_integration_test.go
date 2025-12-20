package integration

import (
	"context"
	"testing"
	"time"

	"evault/src/core/provider"
)

func TestProviderDiscoveryVaultUnavailableWhenAddrMissing(t *testing.T) {
	t.Setenv("VAULT_ADDR", "")
	t.Setenv("VAULT_TOKEN", "")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	descriptors := provider.DiscoverProviders(ctx, provider.AuthConfig{}, false)

	var vaultAvailable bool
	var vaultReason string
	var found bool
	for _, d := range descriptors {
		if d.ProviderID == provider.ProviderIDVault {
			vaultAvailable = d.Available
			vaultReason = d.Reason
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected vault descriptor")
	}
	if vaultAvailable {
		t.Fatalf("expected vault unavailable")
	}
	if vaultReason == "" {
		t.Fatalf("expected reason")
	}
}
