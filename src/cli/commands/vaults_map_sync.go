package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"evault/src/core/provider"
	"evault/src/core/state"
	"evault/src/models"
)

const (
	providerAuto  = "auto"
	providerAzure = "azure"
	providerMock  = "mock"
)

func bindAuthFlags(cmd *cobra.Command) {
	cmd.Flags().Bool("cli-auth", true, "Use Azure CLI auth (default)")
	cmd.Flags().String("tenant-id", "", "Azure Tenant ID")
	cmd.Flags().String("subscription-id", "", "Azure Subscription ID")
	cmd.Flags().String("client-id", "", "Azure Client ID")
	cmd.Flags().String("client-secret", "", "Azure Client Secret")
}

func bindProviderFlags(cmd *cobra.Command) {
	cmd.Flags().String("provider", providerAuto, "Secret provider: auto|azure|mock")
}

func providerMode(cmd *cobra.Command) (string, error) {
	mode, _ := cmd.Flags().GetString("provider")
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		mode = providerAuto
	}
	switch mode {
	case providerAuto, providerAzure, providerMock:
		return mode, nil
	default:
		return "", fmt.Errorf("unknown provider %q", mode)
	}
}

func authConfig(cmd *cobra.Command) provider.AuthConfig {
	cliAuth, _ := cmd.Flags().GetBool("cli-auth")
	tenant, _ := cmd.Flags().GetString("tenant-id")
	subscription, _ := cmd.Flags().GetString("subscription-id")
	clientID, _ := cmd.Flags().GetString("client-id")
	clientSecret, _ := cmd.Flags().GetString("client-secret")

	if subscription == "" {
		subscription = os.Getenv("AZURE_SUBSCRIPTION_ID")
	}

	return provider.AuthConfig{
		UseCLI:         cliAuth,
		TenantID:       tenant,
		SubscriptionID: subscription,
		ClientID:       clientID,
		ClientSecret:   clientSecret,
	}
}

func azureUsable(auth provider.AuthConfig, requireSubscription bool) bool {
	if requireSubscription && auth.SubscriptionID == "" {
		return false
	}

	hasAnyCred := auth.ClientID != "" || auth.ClientSecret != "" || auth.TenantID != ""
	hasAllCreds := auth.ClientID != "" && auth.ClientSecret != "" && auth.TenantID != ""
	if hasAnyCred && !hasAllCreds {
		return false
	}
	if hasAllCreds {
		return true
	}

	if auth.UseCLI {
		_, err := exec.LookPath("az")
		return err == nil
	}
	return false
}

func selectSecretProvider(cmd *cobra.Command, auth provider.AuthConfig, requireSubscription bool) (provider.SecretProvider, string, string, error) {
	mode, err := providerMode(cmd)
	if err != nil {
		return nil, "", "", err
	}

	switch mode {
	case providerAzure:
		return provider.NewAzureProvider(auth), providerAzure, "", nil
	case providerMock:
		return provider.NewMockProvider(), providerMock, "", nil
	default:
		if azureUsable(auth, requireSubscription) {
			return provider.NewAzureProvider(auth), providerAzure, "", nil
		}
		return provider.NewMockProvider(), providerMock, "azure key vault unavailable; using mock provider", nil
	}
}

func init() {
	rootCmd.AddCommand(vaultsCmd)
	rootCmd.AddCommand(mapCmd)
	rootCmd.AddCommand(syncCmd)

	bindAuthFlags(vaultsCmd)
	bindProviderFlags(vaultsCmd)

	mapCmd.Flags().String("vault", "", "Vault name to search")
	mapCmd.Flags().String("query", "", "Config key to map")
	mapCmd.Flags().Float64("threshold", 0.5, "Suggestion score threshold")
	mapCmd.Flags().Bool("output-json", false, "Print suggestions as JSON")
	bindAuthFlags(mapCmd)
	bindProviderFlags(mapCmd)

	syncCmd.Flags().String("vault", "", "Vault name to fetch from")
	syncCmd.Flags().String("secret", "", "Secret name to fetch")
	syncCmd.Flags().Bool("output-json", false, "Print fetched secret metadata as JSON")
	bindAuthFlags(syncCmd)
	bindProviderFlags(syncCmd)
}

var vaultsCmd = &cobra.Command{
	Use:   "vaults",
	Short: "List vaults",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		auth := authConfig(cmd)
		prov, _, notice, err := selectSecretProvider(cmd, auth, true)
		if err != nil {
			return err
		}
		if notice != "" {
			fmt.Fprintln(os.Stderr, notice)
		}

		vaults, err := prov.ListVaults(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error listing vaults: %v\n", err)
			return fmt.Errorf("failed to list vaults: %w", err)
		}
		data, _ := json.MarshalIndent(vaults, "", "  ")
		fmt.Println(string(data))
		return nil
	},
}

var mapCmd = &cobra.Command{
	Use:   "map",
	Short: "Map config keys to secrets",
	RunE: func(cmd *cobra.Command, args []string) error {
		vault, _ := cmd.Flags().GetString("vault")
		query, _ := cmd.Flags().GetString("query")
		threshold, _ := cmd.Flags().GetFloat64("threshold")
		outputJSON, _ := cmd.Flags().GetBool("output-json")
		if vault == "" || query == "" {
			return errors.New("vault and query are required")
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		auth := authConfig(cmd)
		prov, providerName, notice, err := selectSecretProvider(cmd, auth, false)
		if err != nil {
			return err
		}
		if notice != "" {
			fmt.Fprintln(os.Stderr, notice)
		}

		suggestions, err := prov.SearchSecrets(ctx, vault, query, threshold)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error searching secrets: %v\n", err)
			return fmt.Errorf("failed to search secrets: %w", err)
		}

		if outputJSON {
			data, _ := json.MarshalIndent(suggestions, "", "  ")
			fmt.Println(string(data))
		} else {
			for _, s := range suggestions {
				fmt.Fprintf(os.Stdout, "config: %s\n", s.ConfigKey)
				for _, c := range s.Candidates {
					fmt.Fprintf(os.Stdout, "- %s (%s) score=%.2f reason=%s\n", c.SecretName, c.VaultName, c.Score, c.Reason)
				}
			}
		}

		if len(suggestions) > 0 && len(suggestions[0].Candidates) > 0 {
			st := state.NewStore()
			best := suggestions[0].Candidates[0]
			st.SaveMapping(models.SecretMapping{ConfigKey: query, Provider: providerName, VaultName: best.VaultName, SecretName: best.SecretName, MatchScore: best.Score})
		}
		return nil
	},
}

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync secrets locally",
	RunE: func(cmd *cobra.Command, args []string) error {
		vault, _ := cmd.Flags().GetString("vault")
		secret, _ := cmd.Flags().GetString("secret")
		outputJSON, _ := cmd.Flags().GetBool("output-json")
		if vault == "" || secret == "" {
			return errors.New("vault and secret are required")
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		auth := authConfig(cmd)
		prov, _, notice, err := selectSecretProvider(cmd, auth, false)
		if err != nil {
			return err
		}
		if notice != "" {
			fmt.Fprintln(os.Stderr, notice)
		}

		val, err := prov.FetchSecret(ctx, vault, secret)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error fetching secret: %v\n", err)
			return fmt.Errorf("failed to fetch secret: %w", err)
		}

		if outputJSON {
			data, _ := json.MarshalIndent(map[string]string{"vault": vault, "secret": secret, "value": "***"}, "", "  ")
			fmt.Println(string(data))
		} else {
			fmt.Fprintf(os.Stdout, "fetched %s/%s\n", vault, secret)
		}
		_ = val
		return nil
	},
}
