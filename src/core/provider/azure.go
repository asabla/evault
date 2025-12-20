package provider

import (
	"context"
	"errors"
	"sort"
	"strings"

	"evault/src/core/matching"
	"evault/src/models"
)

type AzureProvider struct {
	matcher *matching.Matcher
}

func NewAzureProvider() *AzureProvider {
	return &AzureProvider{matcher: matching.NewMatcher(0.5)}
}

func (p *AzureProvider) ListVaults(ctx context.Context) ([]models.VaultDescriptor, error) {
	// Placeholder deterministic vault listing; replace with Azure SDK in future.
	return []models.VaultDescriptor{{Name: "mock-vault", AuthState: "cli", Accessible: true}}, nil
}

func (p *AzureProvider) SearchSecrets(ctx context.Context, vault string, query string, threshold float64) ([]models.SecretSuggestion, error) {
	if query == "" {
		return nil, errors.New("query required")
	}
	// Mock candidate list; real implementation would call Azure search APIs.
	candidates := []models.SuggestionCandidate{
		{SecretName: query, VaultName: vault, Score: 1.0, Reason: "exact"},
		{SecretName: strings.ToUpper(query), VaultName: vault, Score: 0.6, Reason: "upper"},
	}
	filtered := p.filterAndRank(candidates, threshold)
	return []models.SecretSuggestion{{ConfigKey: query, Candidates: filtered}}, nil
}

func (p *AzureProvider) FetchSecret(ctx context.Context, vault string, name string) (string, error) {
	if vault == "" || name == "" {
		return "", errors.New("vault and name required")
	}
	return "redacted", nil
}

func (p *AzureProvider) filterAndRank(cands []models.SuggestionCandidate, threshold float64) []models.SuggestionCandidate {
	out := make([]models.SuggestionCandidate, 0, len(cands))
	for _, c := range cands {
		score := p.matcher.Score(c.SecretName, c.SecretName)
		if score == 0 {
			score = c.Score
		}
		if score >= threshold {
			c.Score = score
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			if out[i].VaultName == out[j].VaultName {
				return out[i].SecretName < out[j].SecretName
			}
			return out[i].VaultName < out[j].VaultName
		}
		return out[i].Score > out[j].Score
	})
	for i := range out {
		out[i].DeterministicRank = i + 1
	}
	return out
}
