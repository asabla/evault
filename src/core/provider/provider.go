package provider

import (
	"context"

	"evault/src/models"
)

type AuthConfig struct {
	UseCLI         bool
	TenantID       string
	SubscriptionID string
	ClientID       string
	ClientSecret   string
}

type SecretProvider interface {
	ListVaults(ctx context.Context) ([]models.VaultDescriptor, error)
	SearchSecrets(ctx context.Context, vault string, query string, threshold float64) ([]models.SecretSuggestion, error)
	FetchSecret(ctx context.Context, vault string, name string) (string, error)
}
