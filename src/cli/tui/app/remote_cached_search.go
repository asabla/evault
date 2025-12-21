package app

import (
	"context"

	"evault/src/core/provider"
	"evault/src/models"
)

func aggregateSearchUsingCachedVaults(ctx context.Context, prov provider.SecretProvider, vaults []models.VaultDescriptor, query string, threshold float64) ([]models.RemoteKey, error) {
	var all []models.RemoteKey
	for _, vault := range vaults {
		if vault.Name == "" {
			continue
		}
		suggestions, err := prov.SearchSecrets(ctx, vault.Name, query, threshold)
		if err != nil {
			return nil, err
		}
		all = append(all, flattenSuggestions(suggestions)...)
	}
	sortRemoteKeys(all)
	return all, nil
}

func flattenSuggestions(suggestions []models.SecretSuggestion) []models.RemoteKey {
	var keys []models.RemoteKey
	for _, s := range suggestions {
		for _, cand := range s.Candidates {
			keys = append(keys, models.RemoteKey{
				VaultName:  cand.VaultName,
				SecretName: cand.SecretName,
				Score:      cand.Score,
				Reason:     cand.Reason,
			})
		}
	}
	return keys
}
