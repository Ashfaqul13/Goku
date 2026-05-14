package cmd

import (
	"fmt"
	"os"

	"github.com/Ashfaqul13/Goku/internal/converter"
	"github.com/spf13/cobra"
)

var formatInputFile string
var formatOutputFile string
var formatInPlace bool

var formatCmd = &cobra.Command{
	Use:   "format",
	Short: "Pretty-print and reformat a JSON or YAML file",
	Long: `Reformat a JSON or YAML file with consistent indentation and structure.

Examples:
  goku format -i messy.json                   # print to stdout
  goku format -i messy.json -o clean.json     # write to new file
  goku format -i messy.yaml --in-place        # overwrite in place`,
	RunE: func(cmd *cobra.Command, args []string) error {
		format, err := converter.DetectFormat(formatInputFile)
		if err != nil {
			return err
		}

		data, err := os.ReadFile(formatInputFile)
		if err != nil {
			return fmt.Errorf("could not read file: %w", err)
		}

		var result []byte
		switch format {
		case converter.FormatJSON:
			result, err = converter.ExecuteFormatJSON(data)
		case converter.FormatYAML:
			result, err = converter.ExecuteFormatYAML(data)
		}
		if err != nil {
			return fmt.Errorf("format failed: %w", err)
		}

		// Determine output target
		outPath := formatOutputFile
		if formatInPlace {
			outPath = formatInputFile
		}

		if outPath == "" {
			// Print to stdout
			fmt.Println(string(result))
			return nil
		}

		if err := os.WriteFile(outPath, result, 0644); err != nil {
			return fmt.Errorf("could not write output: %w", err)
		}
		fmt.Printf("✓ Formatted %s → %s\n", formatInputFile, outPath)
		return nil
	},
}

func init() {
	formatCmd.Flags().StringVarP(&formatInputFile, "input", "i", "", "Input file to format (required)")
	formatCmd.Flags().StringVarP(&formatOutputFile, "output", "o", "", "Output file (optional, default: stdout)")
	formatCmd.Flags().BoolVar(&formatInPlace, "in-place", false, "Overwrite the input file in place")
	formatCmd.MarkFlagRequired("input")
	rootCmd.AddCommand(formatCmd)
}
