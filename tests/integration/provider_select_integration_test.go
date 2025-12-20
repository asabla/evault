package integration

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"evault/src/cli/commands"
	"evault/src/core/provider"
)

func TestProviderAutoSelectionUsesVaultWhenSelected(t *testing.T) {
	fv := newFakeVault(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	t.Setenv("EVAULT_TEST_FORCE_AZURE_AVAILABLE", "1")
	t.Setenv("EVAULT_TEST_FORCE_INTERACTIVE", "1")
	t.Setenv("VAULT_ADDR", fv.server.URL)
	t.Setenv("VAULT_TOKEN", "token")

	forceInteractive := true
	prov, id, _, err := commands.SelectSecretProvider(ctx, "auto", provider.AuthConfig{}, commands.ProviderSelectionConfig{
		Stdin:            strings.NewReader("2\n"),
		Stdout:           io.Discard,
		ForceInteractive: &forceInteractive,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if id != provider.ProviderIDVault {
		t.Fatalf("expected vault selected, got %s", id)
	}
	if prov == nil {
		t.Fatalf("expected provider instance")
	}
}
