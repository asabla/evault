package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"evault/src/core/scanner"
)

func init() {
	rootCmd.AddCommand(scanCmd)
	scanCmd.Flags().StringP("root", "r", ".", "Root directory to scan")
	scanCmd.Flags().StringP("output", "o", "json", "Output format: json|table")
}

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan repository configs",
	RunE: func(cmd *cobra.Command, args []string) error {
		root, _ := cmd.Flags().GetString("root")
		output, _ := cmd.Flags().GetString("output")

		report, err := scanner.Scan(root)
		if err != nil {
			return err
		}

		formatter := scanner.NewFormatter()
		switch output {
		case "table":
			text, err := formatter.ToTable(report.Pairs)
			if err != nil {
				return err
			}
			fmt.Println(text)
		default:
			data, err := formatter.ToJSON(report.Pairs)
			if err != nil {
				return err
			}
			os.Stdout.Write(data)
		}
		return nil
	},
}
