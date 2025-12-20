package provider

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"evault/src/core/matching"
	"evault/src/models"
)

// MockProvider implements SecretProvider without external dependencies.
// It is used for smoke tests and local development when Azure is unavailable.
type MockProvider struct {
	matcher *matching.Matcher
}

func NewMockProvider() *MockProvider {
	return &MockProvider{matcher: matching.NewMatcher(0.0)}
}

func (p *MockProvider) ListVaults(ctx context.Context) ([]models.VaultDescriptor, error) {
	_ = ctx
	return []models.VaultDescriptor{{
		Name:       "example-vault",
		AuthState:  "mock",
		Accessible: true,
	}}, nil
}

func (p *MockProvider) SearchSecrets(ctx context.Context, vault string, query string, threshold float64) ([]models.SecretSuggestion, error) {
	_ = ctx
	if vault == "" {
		return nil, errors.New("vault required")
	}
	if query == "" {
		return nil, errors.New("query required")
	}

	known := []string{
		"API_KEY",
		"PORT",
		"DATABASE_URL",
		"EMPTY_VALUE",
	}

	cands := make([]models.SuggestionCandidate, 0, len(known)+1)
	for _, name := range known {
		cands = append(cands, models.SuggestionCandidate{
			SecretName: name,
			VaultName:  vault,
			Score:      p.matcher.Score(query, name),
			Reason:     "mock",
		})
	}

	cands = append(cands, models.SuggestionCandidate{
		SecretName: query,
		VaultName:  vault,
		Score:      1.0,
		Reason:     "mock-exact",
	})

	filtered := make([]models.SuggestionCandidate, 0, len(cands))
	for _, cand := range cands {
		if cand.Score >= threshold {
			filtered = append(filtered, cand)
		}
	}

	sort.SliceStable(filtered, func(i, j int) bool {
		if filtered[i].Score == filtered[j].Score {
			return filtered[i].SecretName < filtered[j].SecretName
		}
		return filtered[i].Score > filtered[j].Score
	})

	for i := range filtered {
		filtered[i].DeterministicRank = i + 1
	}

	if len(filtered) == 0 {
		filtered = []models.SuggestionCandidate{{
			SecretName:        query,
			VaultName:         vault,
			Score:             1.0,
			Reason:            "mock-fallback",
			DeterministicRank: 1,
		}}
	}

	return []models.SecretSuggestion{{ConfigKey: query, Candidates: filtered}}, nil
}

func (p *MockProvider) FetchSecret(ctx context.Context, vault string, name string) (string, error) {
	_ = ctx
	if vault == "" || name == "" {
		return "", errors.New("vault and name required")
	}
	return fmt.Sprintf("mock:%s", name), nil
}
