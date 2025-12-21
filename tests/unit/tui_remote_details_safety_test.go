package unit

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"evault/src/cli/tui/app"
	"evault/src/core/provider"
	"evault/src/models"
)

type noFetchProvider struct {
	inner      provider.SecretProvider
	fetchCalls atomic.Int32
}

func (p *noFetchProvider) ListVaults(ctx context.Context) ([]models.VaultDescriptor, error) {
	return p.inner.ListVaults(ctx)
}

func (p *noFetchProvider) SearchSecrets(ctx context.Context, vault string, query string, threshold float64) ([]models.SecretSuggestion, error) {
	return p.inner.SearchSecrets(ctx, vault, query, threshold)
}

func (p *noFetchProvider) FetchSecret(ctx context.Context, vault string, name string) (string, error) {
	_ = ctx
	_ = vault
	_ = name
	p.fetchCalls.Add(1)
	return "", errors.New("FetchSecret must not be called by details view")
}

func TestTUIRemoteDetailsViewDoesNotFetchSecrets(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	prov := &noFetchProvider{inner: provider.NewMockProvider()}
	m := app.TestNewModel(models.TUIConfig{Mode: "remote", RootDir: ".", VaultScope: "all", Threshold: 0.0}, prov)

	m.TestSetRemoteVaultScope("example-vault")
	m.TestSetRemoteQuery("API_KEY")

	if err := m.TestRunRemoteSearch(ctx); err != nil {
		t.Fatalf("search: %v", err)
	}

	_ = m.View()

	if got := prov.fetchCalls.Load(); got != 0 {
		t.Fatalf("expected no FetchSecret calls, got %d", got)
	}
}
