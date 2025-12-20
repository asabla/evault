package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(vaultsCmd)
	rootCmd.AddCommand(mapCmd)
	rootCmd.AddCommand(syncCmd)
}

var vaultsCmd = &cobra.Command{
	Use:   "vaults",
	Short: "List vaults",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("vaults not implemented")
		return nil
	},
}

var mapCmd = &cobra.Command{
	Use:   "map",
	Short: "Map config keys to secrets",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("map not implemented")
		return nil
	},
}

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync secrets locally",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("sync not implemented")
		return nil
	},
}
