package unit

import (
	"context"
	"sync/atomic"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/cli/tui/app"
	"evault/src/core/provider"
	"evault/src/models"
)

type countingWriterProvider struct {
	inner provider.SecretProvider

	putCalls    atomic.Int32
	deleteCalls atomic.Int32

	lastVault string
	lastName  string
	lastValue string
}

func (p *countingWriterProvider) ListVaults(ctx context.Context) ([]models.VaultDescriptor, error) {
	return p.inner.ListVaults(ctx)
}

func (p *countingWriterProvider) SearchSecrets(ctx context.Context, vault string, query string, threshold float64) ([]models.SecretSuggestion, error) {
	return p.inner.SearchSecrets(ctx, vault, query, threshold)
}

func (p *countingWriterProvider) FetchSecret(ctx context.Context, vault string, name string) (string, error) {
	return p.inner.FetchSecret(ctx, vault, name)
}

func (p *countingWriterProvider) PutSecret(ctx context.Context, vault string, name string, value string) error {
	_ = ctx
	p.putCalls.Add(1)
	p.lastVault = vault
	p.lastName = name
	p.lastValue = value
	return nil
}

func (p *countingWriterProvider) DeleteSecret(ctx context.Context, vault string, name string) error {
	_ = ctx
	p.deleteCalls.Add(1)
	p.lastVault = vault
	p.lastName = name
	return nil
}

func TestTUIRemotePutSecretRequiresConfirmation(t *testing.T) {
	ctx := context.Background()

	prov := &countingWriterProvider{inner: provider.NewMockProvider()}
	cfg := models.TUIConfig{Mode: "remote", RootDir: ".", Provider: "mock", VaultScope: "example-vault", Threshold: 0.5, EnableWrites: true}
	m := app.TestNewModel(cfg, prov)

	t.Setenv("EVAULT_TUI_PUT_VALUE", "test-value")

	m.TestSetRemoteQuery("API_KEY")
	if err := m.TestRunRemoteSearch(ctx); err != nil {
		t.Fatalf("search: %v", err)
	}

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	m = next.(app.TestModel)

	if got := prov.putCalls.Load(); got != 0 {
		t.Fatalf("expected no put call before confirm, got %d", got)
	}

	// Confirm "yes".
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = next.(app.TestModel)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(app.TestModel)

	if got := prov.putCalls.Load(); got != 1 {
		t.Fatalf("expected put call after confirm, got %d", got)
	}
	if prov.lastVault != "example-vault" {
		t.Fatalf("expected vault example-vault, got %q", prov.lastVault)
	}
	if prov.lastName != "API_KEY" {
		t.Fatalf("expected name API_KEY, got %q", prov.lastName)
	}
	if prov.lastValue != "test-value" {
		t.Fatalf("expected env value passed")
	}
	if m.TestRemoteStatus() != "updated secret" {
		t.Fatalf("expected status updated secret, got %q", m.TestRemoteStatus())
	}
}

func TestTUIRemotePutSecretCancelDoesNotCallWriter(t *testing.T) {
	ctx := context.Background()

	prov := &countingWriterProvider{inner: provider.NewMockProvider()}
	cfg := models.TUIConfig{Mode: "remote", RootDir: ".", Provider: "mock", VaultScope: "example-vault", Threshold: 0.5, EnableWrites: true}
	m := app.TestNewModel(cfg, prov)

	t.Setenv("EVAULT_TUI_PUT_VALUE", "test-value")

	m.TestSetRemoteQuery("API_KEY")
	if err := m.TestRunRemoteSearch(ctx); err != nil {
		t.Fatalf("search: %v", err)
	}

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	m = next.(app.TestModel)

	// Cancel.
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(app.TestModel)

	if got := prov.putCalls.Load(); got != 0 {
		t.Fatalf("expected no put call after cancel, got %d", got)
	}
}

func TestTUIRemoteDeleteSecretRequiresConfirmation(t *testing.T) {
	ctx := context.Background()

	prov := &countingWriterProvider{inner: provider.NewMockProvider()}
	cfg := models.TUIConfig{Mode: "remote", RootDir: ".", Provider: "mock", VaultScope: "example-vault", Threshold: 0.5, EnableWrites: true}
	m := app.TestNewModel(cfg, prov)

	m.TestSetRemoteQuery("API_KEY")
	if err := m.TestRunRemoteSearch(ctx); err != nil {
		t.Fatalf("search: %v", err)
	}

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = next.(app.TestModel)

	if got := prov.deleteCalls.Load(); got != 0 {
		t.Fatalf("expected no delete call before confirm, got %d", got)
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = next.(app.TestModel)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(app.TestModel)

	if got := prov.deleteCalls.Load(); got != 1 {
		t.Fatalf("expected delete call after confirm, got %d", got)
	}
	if prov.lastVault != "example-vault" {
		t.Fatalf("expected vault example-vault, got %q", prov.lastVault)
	}
	if prov.lastName != "API_KEY" {
		t.Fatalf("expected name API_KEY, got %q", prov.lastName)
	}
	if m.TestRemoteStatus() != "deleted secret" {
		t.Fatalf("expected status deleted secret, got %q", m.TestRemoteStatus())
	}
}

func TestTUIRemotePutSecretMissingEnvShowsError(t *testing.T) {
	ctx := context.Background()

	prov := &countingWriterProvider{inner: provider.NewMockProvider()}
	cfg := models.TUIConfig{Mode: "remote", RootDir: ".", Provider: "mock", VaultScope: "example-vault", Threshold: 0.5, EnableWrites: true}
	m := app.TestNewModel(cfg, prov)

	m.TestSetRemoteQuery("API_KEY")
	if err := m.TestRunRemoteSearch(ctx); err != nil {
		t.Fatalf("search: %v", err)
	}

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	m = next.(app.TestModel)

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = next.(app.TestModel)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(app.TestModel)

	if got := prov.putCalls.Load(); got != 0 {
		t.Fatalf("expected no put call when env missing, got %d", got)
	}
	if m.TestRemoteStatus() == "" {
		t.Fatalf("expected status error")
	}
}
