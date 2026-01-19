package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var (
	noColor    bool
	noSpinner  bool
	outputFile string
)

var rootCmd = &cobra.Command{
	Use:   "fig",
	Short: "fig is a cli tool for interacting with Figma's rest api",
	Long: `fig is a cli tool for interacting with Figma's rest api.
	It allows you to get information about your Figma projects and files.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// Initialize color and spinner settings
		colorEnabled := !noColor && utils.CheckColorSupport()
		utils.SetColorEnabled(colorEnabled)
		utils.SetSpinnerEnabled(!noSpinner && colorEnabled)

		// Set output file if specified
		if outputFile != "" {
			if err := utils.SetOutputFile(outputFile); err != nil {
				fmt.Fprintf(os.Stderr, "Error opening output file: %v\n", err)
				os.Exit(1)
			}
			// Enable Markdown format for .md files
			if strings.HasSuffix(strings.ToLower(outputFile), ".md") {
				utils.SetMarkdownOutput(true)
			}
		}
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		// Close output file if one was opened
		utils.CloseOutputFile()
	},
	Run: func(cmd *cobra.Command, args []string) {
		// Show help if no arguments provided
		cmd.Help()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Oops. An error occurred while executing the actions: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable color output")
	rootCmd.PersistentFlags().BoolVar(&noSpinner, "no-spinner", false, "Disable loading animations")
	rootCmd.PersistentFlags().StringVarP(&outputFile, "output", "o", "", "Save output to a file")
}
