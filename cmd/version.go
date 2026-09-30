package cmd

import (
	"fmt"
	"time"

	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var (
	version   = "dev"
	buildDate = "unknown"
	gitCommit = "unknown"
)

func formatVersion() string {
	date := buildDate
	if t, err := time.Parse(time.RFC3339, buildDate); err == nil {
		date = t.Format("2006-01-02")
	}
	return fmt.Sprintf("fig version %s (%s) %s", version, date, gitCommit)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Long:  "Display version, build date, and git commit information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Fprintln(utils.GetOutputWriter(), formatVersion())
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
