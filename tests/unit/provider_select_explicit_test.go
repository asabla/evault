package unit

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"evault/src/cli/commands"
	"evault/src/core/provider"
)

func TestExplicitProviderSelectionBypassesPrompt(t *testing.T) {
	ctx := context.Background()
	var out bytes.Buffer
	forceInteractive := true

	prov, id, _, err := commands.SelectSecretProvider(ctx, "mock", provider.AuthConfig{}, commands.ProviderSelectionConfig{
		Stdout:           &out,
		Stdin:            strings.NewReader(""),
		ForceInteractive: &forceInteractive,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if prov == nil {
		t.Fatalf("expected provider")
	}
	if id != provider.ProviderIDMock {
		t.Fatalf("expected mock, got %s", id)
	}
	if out.Len() != 0 {
		t.Fatalf("expected no output")
	}
}

func TestExplicitProviderUnknownError(t *testing.T) {
	ctx := context.Background()
	_, _, _, err := commands.SelectSecretProvider(ctx, "nope", provider.AuthConfig{}, commands.ProviderSelectionConfig{})
	if err == nil {
		t.Fatalf("expected error")
	}
	if !strings.Contains(err.Error(), "unknown provider") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExplicitProviderUnavailableFailsFast(t *testing.T) {
	t.Setenv("EVAULT_DISABLE_MOCK", "1")
	ctx := context.Background()

	_, _, _, err := commands.SelectSecretProvider(ctx, "mock", provider.AuthConfig{}, commands.ProviderSelectionConfig{})
	if err == nil {
		t.Fatalf("expected error")
	}
	if !strings.Contains(err.Error(), "selected provider") {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(err.Error(), "unavailable") {
		t.Fatalf("unexpected error: %v", err)
	}
}
