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
	debug      bool
)

var rootCmd = &cobra.Command{
	Use:   "fig",
	Short: "A CLI tool for interacting with Figma's REST API",
	Long: `fig is a command-line tool for interacting with Figma's REST API.
It allows you to get information about your Figma projects, files, variables, and more.

EXAMPLES
  # Get file information
  fig file get ABC123XYZ
  
  # Export images from components
  fig image ABC123XYZ --components --dir ./icons
  
  # List local variables
  fig variables local ABC123XYZ
  
  # Create an alias for easier access
  fig alias set mydesign ABC123XYZ
  fig file get @mydesign

LEARN MORE
  Documentation: https://github.com/takashimokobe/figma-cli-go
  Use 'fig <command> --help' for more information about a command.`,
	Example: `  fig file get ABC123XYZ
  fig image ABC123XYZ --components
  fig variables local ABC123XYZ`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// Initialize debug logging
		utils.SetDebugEnabled(debug)
		utils.Debug("Debug logging enabled")

		// Initialize color and spinner settings
		colorEnabled := !noColor && utils.CheckColorSupport()
		utils.SetColorEnabled(colorEnabled)
		utils.SetSpinnerEnabled(!noSpinner && colorEnabled)
		utils.Debug("Color enabled: %v, Spinner enabled: %v", colorEnabled, !noSpinner && colorEnabled)

		// Set output file if specified
		if outputFile != "" {
			utils.Debug("Setting output file: %s", outputFile)
			if err := utils.SetOutputFile(outputFile); err != nil {
				fmt.Fprintf(os.Stderr, "Error opening output file: %v\n", err)
				os.Exit(1)
			}
			// Enable Markdown format for .md files
			if strings.HasSuffix(strings.ToLower(outputFile), ".md") {
				utils.SetMarkdownOutput(true)
				utils.Debug("Markdown output enabled")
			}
		}
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		// Close output file if one was opened
		utils.CloseOutputFile()
	},
	Run: func(cmd *cobra.Command, args []string) {
		// Check for --version flag
		if versionFlag, err := cmd.Flags().GetBool("version"); err == nil && versionFlag {
			cmd.Println(getVersion())
			return
		}
		// Show help if no arguments provided
		cmd.Help()
	},
	Version: getVersion(),
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Oops. An error occurred while executing the actions: %v\n", err)
		os.Exit(1)
	}
}

var rootVersion = "dev"

// SetRootVersion sets the version for the root command (called from version.go)
func SetRootVersion(v string) {
	rootVersion = v
}

func getVersion() string {
	return rootVersion
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable color output")
	rootCmd.PersistentFlags().BoolVar(&noSpinner, "no-spinner", false, "Disable loading animations")
	rootCmd.PersistentFlags().StringVarP(&outputFile, "output", "o", "", "Save output to a file")
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "Enable debug logging")

	// Add --version flag
	rootCmd.Flags().BoolP("version", "V", false, "Print version information")
	rootCmd.SetVersionTemplate("{{.Version}}\n")

	// Enable completion
	rootCmd.CompletionOptions.DisableDefaultCmd = false
	rootCmd.CompletionOptions.DisableNoDescFlag = false
	rootCmd.CompletionOptions.DisableDescriptions = false
}
