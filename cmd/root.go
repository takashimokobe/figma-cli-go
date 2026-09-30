package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var (
	noColor        bool
	noSpinner      bool
	outputFile     string
	debug          bool
	markdownOutput bool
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
		utils.SetDebugEnabled(debug)
		utils.Debug("Debug logging enabled")

		if outputFile != "" {
			utils.Debug("Setting output file: %s", outputFile)
			if err := utils.SetOutputFile(outputFile); err != nil {
				fmt.Fprintf(os.Stderr, "Error opening output file: %v\n", err)
				os.Exit(1)
			}
		}

		colorEnabled := !noColor && utils.CheckColorSupport()
		utils.SetColorEnabled(colorEnabled)
		utils.SetSpinnerEnabled(!noSpinner && utils.CheckSpinnerSupport())
		utils.Debug("Color enabled: %v, Spinner enabled: %v", colorEnabled, utils.IsSpinnerEnabled())

		md := markdownOutput
		if !md && outputFile != "" && strings.HasSuffix(strings.ToLower(outputFile), ".md") {
			md = true
		}
		utils.SetMarkdownOutput(md)
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		// Close output file if one was opened
		utils.CloseOutputFile()
	},
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	utils.SetSpinnerContext(ctx)

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		code, msg := describeError(err)
		fmt.Fprintln(os.Stderr, msg)
		os.Exit(code)
	}
}

func init() {
	rootCmd.Version = formatVersion()
	rootCmd.SetVersionTemplate("{{.Version}}\n")
	rootCmd.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return &usageError{cmd: cmd, err: err}
	})

	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable color output")
	rootCmd.PersistentFlags().BoolVar(&noSpinner, "no-spinner", false, "Disable loading animations")
	rootCmd.PersistentFlags().StringVarP(&outputFile, "output", "o", "", "Save output to a file")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	rootCmd.PersistentFlags().BoolVar(&markdownOutput, "markdown", false, "Output tables as Markdown")
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "Enable debug logging")

	// Enable completion
	rootCmd.CompletionOptions.DisableDefaultCmd = false
	rootCmd.CompletionOptions.DisableNoDescFlag = false
	rootCmd.CompletionOptions.DisableDescriptions = false
}
