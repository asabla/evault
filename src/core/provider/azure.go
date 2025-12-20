package provider

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/keyvault/armkeyvault"
	"github.com/Azure/azure-sdk-for-go/sdk/security/keyvault/azsecrets"

	"evault/src/core/matching"
	"evault/src/models"
)

// AzureProvider implements SecretProvider using Azure Key Vault.
type AzureProvider struct {
	matcher *matching.Matcher
	auth    AuthConfig
	cred    azcore.TokenCredential
}

func NewAzureProvider(auth AuthConfig) *AzureProvider {
	return &AzureProvider{matcher: matching.NewMatcher(0.7), auth: auth}
}

func (p *AzureProvider) credential(ctx context.Context) (azcore.TokenCredential, error) {
	if p.cred != nil {
		return p.cred, nil
	}
	if p.auth.UseCLI {
		cred, err := azidentity.NewAzureCLICredential(nil)
		if err != nil {
			return nil, fmt.Errorf("azure credential (cli): %w", err)
		}
		p.cred = cred
		return cred, nil
	}
	if p.auth.ClientID != "" && p.auth.ClientSecret != "" && p.auth.TenantID != "" {
		cred, err := azidentity.NewClientSecretCredential(p.auth.TenantID, p.auth.ClientID, p.auth.ClientSecret, nil)
		if err != nil {
			return nil, fmt.Errorf("azure credential (client secret): %w", err)
		}
		p.cred = cred
		return cred, nil
	}
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return nil, fmt.Errorf("azure credential (default): %w", err)
	}
	p.cred = cred
	return cred, nil
}

func (p *AzureProvider) ListVaults(ctx context.Context) ([]models.VaultDescriptor, error) {
	if p.auth.SubscriptionID == "" {
		return []models.VaultDescriptor{{Name: "mock-vault", AuthState: authStateLabel(p.auth), Accessible: false, Warnings: []string{"subscription id not provided"}}}, nil
	}
	cred, err := p.credential(ctx)
	if err != nil {
		return nil, fmt.Errorf("list vaults: credential: %w", err)
	}
	client, err := armkeyvault.NewVaultsClient(p.auth.SubscriptionID, cred, nil)
	if err != nil {
		return nil, fmt.Errorf("list vaults: client: %w", err)
	}

	pager := client.NewListBySubscriptionPager(nil)
	var out []models.VaultDescriptor
	for pager.More() {
		resp, err := pager.NextPage(ctx)
		if err != nil {
			return out, fmt.Errorf("list vaults: next page: %w", err)
		}

		for _, v := range resp.Value {
			desc := models.VaultDescriptor{
				Name:          safeString(v.Name),
				Subscription:  p.auth.SubscriptionID,
				ResourceGroup: resourceGroupFromID(safeString(v.ID)),
				Location:      safeString(v.Location),
				AuthState:     authStateLabel(p.auth),
				Accessible:    true,
			}
			out = append(out, desc)
		}
	}
	if len(out) == 0 {
		out = append(out, models.VaultDescriptor{Name: "mock-vault", AuthState: authStateLabel(p.auth), Accessible: false, Warnings: []string{"no vaults listed"}})
	}
	return out, nil
}

func (p *AzureProvider) SearchSecrets(ctx context.Context, vault string, query string, threshold float64) ([]models.SecretSuggestion, error) {
	if query == "" {
		return nil, errors.New("query required")
	}
	if vault == "" {
		return nil, errors.New("vault required")
	}

	if p.shouldMock(vault) {
		candidates := []models.SuggestionCandidate{
			{SecretName: query, VaultName: vault, Score: 1.0, Reason: "exact"},
			{SecretName: strings.ToUpper(query), VaultName: vault, Score: 0.6, Reason: "upper"},
		}
		filtered := p.filterAndRank(candidates, threshold)
		return []models.SecretSuggestion{{ConfigKey: query, Candidates: filtered}}, nil
	}

	cred, err := p.credential(ctx)
	if err != nil {
		return nil, fmt.Errorf("search secrets: credential: %w", err)
	}
	client, err := azsecrets.NewClient(vaultBaseURL(vault), cred, nil)
	if err != nil {
		return nil, fmt.Errorf("search secrets: client: %w", err)
	}

	pager := client.NewListSecretPropertiesPager(nil)
	var cands []models.SuggestionCandidate
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("search secrets: next page: %w", err)
		}

		for _, prop := range page.Value {
			if prop == nil || prop.ID == nil {
				continue
			}
			name := prop.ID.Name()
			if name == "" {
				continue
			}
			cands = append(cands, models.SuggestionCandidate{
				SecretName: name,
				VaultName:  vault,
				Score:      p.matcher.Score(query, name),
				Reason:     "list",
			})
		}
	}
	if len(cands) == 0 {
		cands = append(cands, models.SuggestionCandidate{SecretName: query, VaultName: vault, Score: 1.0, Reason: "fallback"})
	}
	filtered := p.filterAndRank(cands, threshold)
	return []models.SecretSuggestion{{ConfigKey: query, Candidates: filtered}}, nil
}

func (p *AzureProvider) FetchSecret(ctx context.Context, vault string, name string) (string, error) {
	if vault == "" || name == "" {
		return "", errors.New("vault and name required")
	}
	if p.shouldMock(vault) {
		return "redacted", nil
	}
	cred, err := p.credential(ctx)
	if err != nil {
		return "", fmt.Errorf("fetch secret: credential: %w", err)
	}
	client, err := azsecrets.NewClient(vaultBaseURL(vault), cred, nil)
	if err != nil {
		return "", fmt.Errorf("fetch secret: client: %w", err)
	}
	resp, err := client.GetSecret(ctx, name, "", nil)
	if err != nil {
		return "", fmt.Errorf("fetch secret: get secret: %w", err)
	}

	if resp.Value == nil {
		return "", fmt.Errorf("secret %s has no value", name)
	}
	return *resp.Value, nil
}

func (p *AzureProvider) filterAndRank(cands []models.SuggestionCandidate, threshold float64) []models.SuggestionCandidate {
	out := make([]models.SuggestionCandidate, 0, len(cands))
	for _, c := range cands {
		score := c.Score
		if score == 0 {
			score = p.matcher.Score(c.SecretName, c.SecretName)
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

func (p *AzureProvider) shouldMock(vault string) bool {
	return strings.HasPrefix(strings.ToLower(vault), "mock")
}

func vaultBaseURL(name string) string {
	if strings.HasPrefix(name, "http://") || strings.HasPrefix(name, "https://") {
		return name
	}
	return fmt.Sprintf("https://%s.vault.azure.net", name)
}

func safeString(ptr *string) string {
	if ptr == nil {
		return ""
	}
	return *ptr
}

func resourceGroupFromID(id string) string {
	parts := strings.Split(id, "/")
	for i := 0; i < len(parts); i++ {
		if strings.EqualFold(parts[i], "resourceGroups") && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return ""
}

func authStateLabel(auth AuthConfig) string {
	switch {
	case auth.UseCLI:
		return "cli"
	case auth.ClientID != "" && auth.ClientSecret != "":
		return "client-credentials"
	default:
		return "default"
	}
}
