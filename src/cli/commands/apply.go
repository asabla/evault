package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"evault/src/core/writer"
)

func init() {
	rootCmd.AddCommand(applyCmd)
	applyCmd.Flags().Bool("dry-run", true, "Dry run apply")
}

var applyCmd = &cobra.Command{
	Use:   "apply",
	Short: "Apply plan to create/update configs",
	RunE: func(cmd *cobra.Command, args []string) error {
		dry, _ := cmd.Flags().GetBool("dry-run")
		plan := writer.BuildPlan(nil)
		pr := writer.PlanRequest{DryRun: dry, Plan: plan}
		if err := writer.Execute(pr); err != nil {
			return err
		}
		fmt.Println("apply completed")
		return nil
	},
}
