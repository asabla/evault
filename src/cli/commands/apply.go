package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"evault/src/core/writer"
)

func init() {
	rootCmd.AddCommand(applyCmd)
	applyCmd.Flags().Bool("dry-run", true, "Dry run apply")
	applyCmd.Flags().Bool("confirm", false, "Confirm writes")
}

var applyCmd = &cobra.Command{
	Use:   "apply",
	Short: "Apply plan to create/update configs",
	RunE: func(cmd *cobra.Command, args []string) error {
		dry, _ := cmd.Flags().GetBool("dry-run")
		confirm, _ := cmd.Flags().GetBool("confirm")
		plan := writer.BuildPlan(nil)
		req := writer.PlanRequest{
			Plan: plan,
			Safety: writer.SafetyOptions{
				DryRun:  dry,
				Confirm: confirm,
			},
		}
		if err := writer.Execute(req); err != nil {
			return err
		}
		fmt.Println("apply completed")
		return nil
	},
}
