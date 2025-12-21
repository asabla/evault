package provider

import (
	"context"
	"sort"

	"evault/src/models"
)

// AggregateSearch searches secrets by either a single vault name, or across
// all accessible vaults when vaultScope is "all".
//
// This helper never fetches secret values.
func AggregateSearch(ctx context.Context, prov SecretProvider, vaultScope string, query string, threshold float64) ([]models.RemoteKey, error) {
	if vaultScope != "all" {
		suggestions, err := prov.SearchSecrets(ctx, vaultScope, query, threshold)
		if err != nil {
			return nil, err
		}
		return flattenSuggestions(suggestions), nil
	}

	vaults, err := prov.ListVaults(ctx)
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(vaults))
	for _, v := range vaults {
		if v.Name == "" {
			continue
		}
		names = append(names, v.Name)
	}
	sort.Strings(names)

	var all []models.RemoteKey
	for _, name := range names {
		suggestions, err := prov.SearchSecrets(ctx, name, query, threshold)
		if err != nil {
			return nil, err
		}
		all = append(all, flattenSuggestions(suggestions)...)
	}

	sort.SliceStable(all, func(i, j int) bool {
		if all[i].VaultName != all[j].VaultName {
			return all[i].VaultName < all[j].VaultName
		}
		if all[i].SecretName != all[j].SecretName {
			return all[i].SecretName < all[j].SecretName
		}
		if all[i].Score != all[j].Score {
			return all[i].Score > all[j].Score
		}
		return all[i].Reason < all[j].Reason
	})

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
