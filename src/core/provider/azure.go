package provider

import (
	"context"
)

type AzureProvider struct{}

func NewAzureProvider() *AzureProvider {
	return &AzureProvider{}
}

func (p *AzureProvider) ListVaults(ctx context.Context) ([]VaultDescriptor, error) {
	return []VaultDescriptor{{Name: "mock-vault", AuthState: "cli", Accessible: true}}, nil
}

func (p *AzureProvider) SearchSecrets(ctx context.Context, vault string, query string, threshold float64) ([]SecretSuggestion, error) {
	return []SecretSuggestion{{ConfigKey: query, Candidates: []SecretCandidate{{SecretName: query, VaultName: vault, Score: 1.0, Reason: "mock"}}}}, nil
}

func (p *AzureProvider) FetchSecret(ctx context.Context, vault string, name string) (string, error) {
	return "redacted", nil
}
