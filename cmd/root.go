package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "goku",
	Short: "A fast CLI tool for converting and processing YAML and JSON files",
	Long: `goku — Convert, validate, and format YAML/JSON files with ease.

Examples:
  goku convert -i config.json -o config.yaml
  goku validate -i config.yaml
  goku format -i messy.json`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
