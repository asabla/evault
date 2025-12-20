package integration

import (
	"context"
	"testing"
	"time"

	"evault/src/core/provider"
)

func TestVaultAvailabilityWithFakeServer(t *testing.T) {
	fv := newFakeVault(t)
	t.Setenv("VAULT_ADDR", fv.server.URL)
	t.Setenv("VAULT_TOKEN", "token")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	available, reason, _, err := provider.VaultAvailability(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !available {
		t.Fatalf("expected available, reason=%q", reason)
	}
}
