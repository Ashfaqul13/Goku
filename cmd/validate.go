package cmd

import (
	"fmt"
	"os"

	"github.com/Ashfaqul13/Goku/internal/converter"
	"github.com/spf13/cobra"
)

var validateInputFile string

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate a JSON or YAML file",
	Long: `Validate the syntax of a JSON or YAML file.
Reports detailed errors including line and column numbers.

Examples:
  goku validate -i config.json
  goku validate -i data.yaml`,
	RunE: func(cmd *cobra.Command, args []string) error {
		format, err := converter.DetectFormat(validateInputFile)
		if err != nil {
			return err
		}

		data, err := os.ReadFile(validateInputFile)
		if err != nil {
			return fmt.Errorf("could not read file: %w", err)
		}

		switch format {
		case converter.FormatJSON:
			if err := converter.ValidateJSON(data); err != nil {
				return err
			}
		case converter.FormatYAML:
			if err := converter.ValidateYAML(data); err != nil {
				return err
			}
		}

		fmt.Printf("✓ %s is valid %s\n", validateInputFile, format)
		return nil
	},
}

func init() {
	validateCmd.Flags().StringVarP(&validateInputFile, "input", "i", "", "File to validate (required)")
	validateCmd.MarkFlagRequired("input")
	rootCmd.AddCommand(validateCmd)
}
