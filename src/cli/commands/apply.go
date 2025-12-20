package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"evault/src/core/scanner"
	"evault/src/core/writer"
)

func init() {
	rootCmd.AddCommand(applyCmd)
	applyCmd.Flags().Bool("dry-run", true, "Dry run apply")
	applyCmd.Flags().Bool("confirm", false, "Confirm writes")
	applyCmd.Flags().String("root", ".", "Root directory to scan for plan")
	applyCmd.Flags().Bool("output-json", false, "Print apply plan as JSON")
}

var applyCmd = &cobra.Command{
	Use:   "apply",
	Short: "Apply plan to create/update configs",
	RunE: func(cmd *cobra.Command, args []string) error {
		dry, _ := cmd.Flags().GetBool("dry-run")
		confirm, _ := cmd.Flags().GetBool("confirm")
		root, _ := cmd.Flags().GetString("root")
		outputJSON, _ := cmd.Flags().GetBool("output-json")

		report, err := scanner.Scan(root)
		if err != nil {
			return err
		}
		plan := writer.BuildPlan(report.Pairs)
		plan.DryRun = dry

		if outputJSON {
			encoded, _ := json.MarshalIndent(plan, "", "  ")
			fmt.Println(string(encoded))
		}

		if len(plan.Actions) == 0 {
			return errors.New("no actions to apply")
		}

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
		fmt.Fprintln(os.Stdout, "apply completed")
		return nil
	},
}
