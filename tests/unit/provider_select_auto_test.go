package unit

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"evault/src/cli/commands"
	"evault/src/core/provider"
)

func TestAutoSelectionSingleProviderNoPrompt(t *testing.T) {
	ctx := context.Background()
	var out bytes.Buffer
	forceInteractive := true

	prov, id, _, err := commands.SelectSecretProvider(ctx, "auto", provider.AuthConfig{}, commands.ProviderSelectionConfig{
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
		t.Fatalf("expected mock provider in empty env, got %s", id)
	}
	if out.Len() != 0 {
		t.Fatalf("expected no prompt output")
	}
}

func TestAutoSelectionMultipleProvidersPrompts(t *testing.T) {
	t.Setenv("EVAULT_TEST_FORCE_AZURE_AVAILABLE", "1")
	ctx := context.Background()
	var out bytes.Buffer
	forceInteractive := true

	_, id, _, err := commands.SelectSecretProvider(ctx, "auto", provider.AuthConfig{}, commands.ProviderSelectionConfig{
		Stdout:           &out,
		Stdin:            strings.NewReader("2\n"),
		ForceInteractive: &forceInteractive,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if id != provider.ProviderIDMock {
		t.Fatalf("expected mock chosen (2), got %s", id)
	}
	if !strings.Contains(out.String(), "Multiple secret providers are available") {
		t.Fatalf("expected prompt output")
	}
}

func TestAutoSelectionNonInteractiveRequiresExplicitProviderWhenMultipleAvailable(t *testing.T) {
	t.Setenv("EVAULT_TEST_FORCE_AZURE_AVAILABLE", "1")
	ctx := context.Background()
	var out bytes.Buffer
	forceInteractive := false

	_, _, _, err := commands.SelectSecretProvider(ctx, "auto", provider.AuthConfig{}, commands.ProviderSelectionConfig{
		Stdout:           &out,
		Stdin:            strings.NewReader(""),
		ForceInteractive: &forceInteractive,
	})
	if err == nil {
		t.Fatalf("expected error")
	}
	if !strings.Contains(err.Error(), "multiple secret providers") {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(err.Error(), "--provider") {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("expected no output")
	}
}

func TestAutoSelectionNoProvidersAvailableReturnsActionableError(t *testing.T) {
	t.Setenv("EVAULT_DISABLE_MOCK", "1")
	ctx := context.Background()
	var out bytes.Buffer
	forceInteractive := false

	_, _, _, err := commands.SelectSecretProvider(ctx, "auto", provider.AuthConfig{}, commands.ProviderSelectionConfig{
		Stdout:           &out,
		Stdin:            strings.NewReader(""),
		ForceInteractive: &forceInteractive,
	})
	if err == nil {
		t.Fatalf("expected error")
	}
	if !strings.Contains(err.Error(), "no secret providers available") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAutoSelectionPromptCancelTerminates(t *testing.T) {
	t.Setenv("EVAULT_TEST_FORCE_AZURE_AVAILABLE", "1")
	ctx := context.Background()
	var out bytes.Buffer
	forceInteractive := true

	_, _, _, err := commands.SelectSecretProvider(ctx, "auto", provider.AuthConfig{}, commands.ProviderSelectionConfig{
		Stdout:           &out,
		Stdin:            strings.NewReader("\n"),
		ForceInteractive: &forceInteractive,
	})
	if err == nil {
		t.Fatalf("expected error")
	}
	if !strings.Contains(err.Error(), "cancelled") {
		t.Fatalf("unexpected error: %v", err)
	}
}
