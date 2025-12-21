package unit

import (
	"context"
	"sync/atomic"
	"testing"

	"evault/src/cli/tui/app"
	"evault/src/core/provider"
	"evault/src/models"
)

type countingListVaultsProvider struct {
	inner provider.SecretProvider

	listCalls atomic.Int32
}

func (p *countingListVaultsProvider) ListVaults(ctx context.Context) ([]models.VaultDescriptor, error) {
	p.listCalls.Add(1)
	return p.inner.ListVaults(ctx)
}

func (p *countingListVaultsProvider) SearchSecrets(ctx context.Context, vault string, query string, threshold float64) ([]models.SecretSuggestion, error) {
	return p.inner.SearchSecrets(ctx, vault, query, threshold)
}

func (p *countingListVaultsProvider) FetchSecret(ctx context.Context, vault string, name string) (string, error) {
	return p.inner.FetchSecret(ctx, vault, name)
}

func TestTUIRemoteAllScopeSearchUsesCachedVaultList(t *testing.T) {
	ctx := context.Background()

	prov := &countingListVaultsProvider{inner: provider.NewMockProvider()}
	cfg := models.TUIConfig{Mode: "remote", RootDir: ".", Provider: "mock", VaultScope: "all", Threshold: 0.5}
	m := app.TestNewModel(cfg, prov)

	cmd := m.Init()
	if cmd == nil {
		t.Fatalf("expected init cmd")
	}
	msg := cmd()
	updated, _ := m.Update(msg)
	m = updated.(app.TestModel)

	if got := prov.listCalls.Load(); got != 1 {
		t.Fatalf("expected 1 ListVaults call after init, got %d", got)
	}

	m.TestSetRemoteQuery("API_KEY")
	if err := m.TestRunRemoteSearch(ctx); err != nil {
		t.Fatalf("search: %v", err)
	}

	if got := prov.listCalls.Load(); got != 1 {
		t.Fatalf("expected all-scope search to avoid ListVaults, got %d", got)
	}
}
