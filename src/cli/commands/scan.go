package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(scanCmd)
}

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan repository configs",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("scan not implemented")
		return nil
	},
}
