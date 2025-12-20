package provider

import "sort"

// Suggest sorts candidates deterministically by score then name.
func Suggest(cands []SecretCandidate, threshold float64) []SecretCandidate {
	filtered := make([]SecretCandidate, 0, len(cands))
	for _, c := range cands {
		if c.Score >= threshold {
			filtered = append(filtered, c)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].Score == filtered[j].Score {
			return filtered[i].SecretName < filtered[j].SecretName
		}
		return filtered[i].Score > filtered[j].Score
	})
	return filtered
}
