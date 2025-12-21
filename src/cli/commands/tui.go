package commands

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"evault/src/cli/tui/app"
	"evault/src/models"
)

func init() {
	rootCmd.AddCommand(tuiCmd)

	tuiCmd.Flags().String("mode", "remote", "Initial mode: local|remote")
	tuiCmd.Flags().String("root", ".", "Root directory for local mode")
	tuiCmd.Flags().String("provider", providerAuto, "Secret provider: auto|azure|vault|mock")
	tuiCmd.Flags().String("vault-scope", "all", "Vault name, or special 'all'")
	tuiCmd.Flags().Float64("threshold", 0.5, "Suggestion score threshold")
	tuiCmd.Flags().Bool("smoke", false, "Run non-interactive smoke sanity")
	tuiCmd.Flags().Bool("enable-writes", false, "Enable write and destructive actions")

	bindAuthFlags(tuiCmd)
}

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Launch interactive TUI secret explorer",
	RunE: func(cmd *cobra.Command, args []string) error {
		mode, _ := cmd.Flags().GetString("mode")
		root, _ := cmd.Flags().GetString("root")
		vaultScope, _ := cmd.Flags().GetString("vault-scope")
		threshold, _ := cmd.Flags().GetFloat64("threshold")
		smoke, _ := cmd.Flags().GetBool("smoke")
		enableWrites, _ := cmd.Flags().GetBool("enable-writes")

		if threshold <= 0 {
			threshold = 0.5
		}

		baseCtx := cmd.Context()
		if baseCtx == nil {
			baseCtx = context.Background()
		}

		selectionCtx, cancel := context.WithTimeout(baseCtx, 10*time.Second)
		defer cancel()

		auth := authConfig(cmd)
		prov, providerID, notice, err := selectSecretProvider(selectionCtx, cmd, auth, false)
		if err != nil {
			return err
		}
		if notice != "" {
			fmt.Fprintln(cmd.ErrOrStderr(), notice)
		}

		cfg := models.TUIConfig{
			Mode:         mode,
			RootDir:      root,
			Provider:     providerID,
			VaultScope:   vaultScope,
			Threshold:    threshold,
			Smoke:        smoke,
			EnableWrites: enableWrites,
		}

		if cfg.Mode == "" {
			cfg.Mode = "remote"
		}
		if cfg.RootDir == "" {
			cfg.RootDir = "."
		}
		if cfg.VaultScope == "" {
			cfg.VaultScope = "all"
		}

		if cfg.Mode != "local" && cfg.Mode != "remote" {
			return errors.New("mode must be local or remote")
		}

		return app.Run(baseCtx, cfg, prov)
	},
}
