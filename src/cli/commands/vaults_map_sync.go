package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"evault/src/core/provider"
	"evault/src/core/state"
	"evault/src/models"
)

func init() {
	rootCmd.AddCommand(vaultsCmd)
	rootCmd.AddCommand(mapCmd)
	rootCmd.AddCommand(syncCmd)

	mapCmd.Flags().String("vault", "", "Vault name to search")
	mapCmd.Flags().String("query", "", "Config key to map")
	mapCmd.Flags().Float64("threshold", 0.5, "Suggestion score threshold")
	mapCmd.Flags().Bool("output-json", false, "Print suggestions as JSON")

	syncCmd.Flags().String("vault", "", "Vault name to fetch from")
	syncCmd.Flags().String("secret", "", "Secret name to fetch")
	syncCmd.Flags().Bool("output-json", false, "Print fetched secret metadata as JSON")
}

var vaultsCmd = &cobra.Command{
	Use:   "vaults",
	Short: "List vaults",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		prov := provider.NewAzureProvider()
		vaults, err := prov.ListVaults(ctx)
		if err != nil {
			return err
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
		prov := provider.NewAzureProvider()
		suggestions, err := prov.SearchSecrets(ctx, vault, query, threshold)
		if err != nil {
			return err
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
			st.SaveMapping(models.SecretMapping{ConfigKey: query, Provider: "azure", VaultName: best.VaultName, SecretName: best.SecretName, MatchScore: best.Score})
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
		prov := provider.NewAzureProvider()
		val, err := prov.FetchSecret(ctx, vault, secret)
		if err != nil {
			return err
		}
		if outputJSON {
			data, _ := json.MarshalIndent(map[string]string{"vault": vault, "secret": secret, "value": "***"}, "", "  ")
			fmt.Println(string(data))
		} else {
			fmt.Fprintf(os.Stdout, "fetched %s/%s => %s\n", vault, secret, val)
		}
		_ = val
		return nil
	},
}
