package cmd

import (
	"fmt"
	"os"

	"github.com/Ashfaqul13/Goku/internal/converter"
	"github.com/spf13/cobra"
)

var convertInputFile string
var convertOutputFile string

var convertCmd = &cobra.Command{
	Use:   "convert",
	Short: "Convert between JSON and YAML formats",
	Long: `Convert a JSON file to YAML or a YAML file to JSON.

Examples:
  goku convert -i config.json -o config.yaml
  goku convert -i data.yaml -o data.json

Edge case — same format in/out returns an error:
  goku convert -i config.json -o other.json  →  Error`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Detect input format
		inputFormat, err := converter.DetectFormat(convertInputFile)
		if err != nil {
			return fmt.Errorf("input file: %w", err)
		}

		// Detect output format
		outputFormat, err := converter.DetectFormat(convertOutputFile)
		if err != nil {
			return fmt.Errorf("output file: %w", err)
		}

		// Read input file
		data, err := os.ReadFile(convertInputFile)
		if err != nil {
			return fmt.Errorf("could not read input file: %w", err)
		}

		// Convert
		result, err := converter.Convert(data, inputFormat, outputFormat)
		if err != nil {
			return fmt.Errorf("conversion failed: %w", err)
		}

		// Write output file
		if err := os.WriteFile(convertOutputFile, result, 0644); err != nil {
			return fmt.Errorf("could not write output file: %w", err)
		}

		fmt.Printf("✓ Converted %s → %s\n", convertInputFile, convertOutputFile)
		return nil
	},
}

func init() {
	convertCmd.Flags().StringVarP(&convertInputFile, "input", "i", "", "Input file path (required)")
	convertCmd.Flags().StringVarP(&convertOutputFile, "output", "o", "", "Output file path (required)")
	convertCmd.MarkFlagRequired("input")
	convertCmd.MarkFlagRequired("output")
	rootCmd.AddCommand(convertCmd)
}
