package provider

import (
	"context"

	"evault/src/models"
)

type SecretProvider interface {
	ListVaults(ctx context.Context) ([]models.VaultDescriptor, error)
	SearchSecrets(ctx context.Context, vault string, query string, threshold float64) ([]models.SecretSuggestion, error)
	FetchSecret(ctx context.Context, vault string, name string) (string, error)
}
