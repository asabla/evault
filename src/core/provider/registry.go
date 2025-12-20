package provider

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"

	"evault/src/models"
)

const (
	ProviderIDAzure = "azure"
	ProviderIDVault = "vault"
	ProviderIDMock  = "mock"
)

// SupportedProviderIDs returns the stable provider ordering used
// for prompts and command output.
func SupportedProviderIDs() []string {
	return []string{ProviderIDAzure, ProviderIDVault, ProviderIDMock}
}

func ProviderDisplayName(providerID string) string {
	switch providerID {
	case ProviderIDAzure:
		return "Azure Key Vault"
	case ProviderIDVault:
		return "HashiCorp Vault"
	case ProviderIDMock:
		return "Mock"
	default:
		return providerID
	}
}

type providerAvailability struct {
	available bool
	reason    string
	warnings  []string
}

func discoverAzure(auth AuthConfig, requireSubscription bool) providerAvailability {
	if os.Getenv("EVAULT_TEST_FORCE_AZURE_AVAILABLE") == "1" {
		return providerAvailability{available: true}
	}
	if requireSubscription && strings.TrimSpace(auth.SubscriptionID) == "" {
		return providerAvailability{reason: "azure subscription id missing"}
	}

	hasAnyCred := auth.ClientID != "" || auth.ClientSecret != "" || auth.TenantID != ""
	hasAllCreds := auth.ClientID != "" && auth.ClientSecret != "" && auth.TenantID != ""
	if hasAnyCred && !hasAllCreds {
		return providerAvailability{reason: "azure client credentials incomplete"}
	}
	if hasAllCreds {
		return providerAvailability{available: true}
	}

	if auth.UseCLI {
		_, err := exec.LookPath("az")
		if err != nil {
			return providerAvailability{reason: "azure cli not found"}
		}
		return providerAvailability{available: true}
	}

	return providerAvailability{reason: "azure auth not configured"}
}

func discoverVault(ctx context.Context) providerAvailability {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	available, reason, warnings, err := VaultAvailability(ctx)
	if err != nil {
		if reason == "" {
			reason = err.Error()
		}
		return providerAvailability{available: available, reason: reason, warnings: warnings}
	}

	return providerAvailability{available: available, reason: reason, warnings: warnings}
}

func discoverMock() providerAvailability {
	if os.Getenv("EVAULT_DISABLE_MOCK") == "1" {
		return providerAvailability{reason: "mock provider disabled"}
	}
	return providerAvailability{available: true}
}

func availabilityFor(ctx context.Context, providerID string, auth AuthConfig, requireSubscription bool) providerAvailability {
	switch providerID {
	case ProviderIDAzure:
		return discoverAzure(auth, requireSubscription)
	case ProviderIDVault:
		return discoverVault(ctx)
	case ProviderIDMock:
		return discoverMock()
	default:
		return providerAvailability{reason: "unknown provider"}
	}
}

// DiscoverProviders returns all supported providers with a stable ordering.
func DiscoverProviders(ctx context.Context, auth AuthConfig, requireSubscription bool) []models.ProviderDescriptor {
	ids := SupportedProviderIDs()
	out := make([]models.ProviderDescriptor, 0, len(ids))
	for _, id := range ids {
		avail := availabilityFor(ctx, id, auth, requireSubscription)
		out = append(out, models.ProviderDescriptor{
			ProviderID:  id,
			DisplayName: ProviderDisplayName(id),
			Available:   avail.available,
			Reason:      avail.reason,
			Warnings:    avail.warnings,
		})
	}
	return out
}
