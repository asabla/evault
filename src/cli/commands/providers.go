package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"evault/src/core/provider"
)

func init() {
	providersCmd.Flags().Bool("output-json", false, "Print providers as JSON")
	bindAuthFlags(providersCmd)
	rootCmd.AddCommand(providersCmd)
}

var providersCmd = &cobra.Command{
	Use:   "providers",
	Short: "List detected secret providers",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		outputJSON, err := cmd.Flags().GetBool("output-json")
		if err != nil {
			return fmt.Errorf("read flag output-json: %w", err)
		}

		auth := authConfig(cmd)
		descriptors := provider.DiscoverProviders(ctx, auth, false)

		if outputJSON {
			data, err := json.MarshalIndent(descriptors, "", "  ")
			if err != nil {
				return fmt.Errorf("marshal providers: %w", err)
			}
			_, _ = cmd.OutOrStdout().Write(append(data, '\n'))
			return nil
		}

		out := cmd.OutOrStdout()
		for _, d := range descriptors {
			status := "unavailable"
			if d.Available {
				status = "available"
			}
			if d.Reason != "" {
				fmt.Fprintf(out, "%s (%s): %s\n", d.ProviderID, status, d.Reason)
				continue
			}
			fmt.Fprintf(out, "%s (%s)\n", d.ProviderID, status)
		}
		return nil
	},
}
