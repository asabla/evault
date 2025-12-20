package provider

import (
	"sort"

	"evault/src/models"
)

// Suggest sorts candidates deterministically by score then name.
func Suggest(cands []models.SuggestionCandidate, threshold float64) []models.SuggestionCandidate {
	filtered := make([]models.SuggestionCandidate, 0, len(cands))
	for _, c := range cands {
		if c.Score >= threshold {
			filtered = append(filtered, c)
		}
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		if filtered[i].Score == filtered[j].Score {
			if filtered[i].VaultName == filtered[j].VaultName {
				return filtered[i].SecretName < filtered[j].SecretName
			}
			return filtered[i].VaultName < filtered[j].VaultName
		}
		return filtered[i].Score > filtered[j].Score
	})
	for i := range filtered {
		filtered[i].DeterministicRank = i + 1
	}
	return filtered
}
