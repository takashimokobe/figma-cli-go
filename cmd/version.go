package cmd

import (
	"fmt"

	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var (
	version   = "dev"
	buildDate = "unknown"
	gitCommit = "unknown"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Long:  "Display version, build date, and git commit information",
	Run: func(cmd *cobra.Command, args []string) {
		utils.Header("VERSION")
		utils.KeyValue("Version", version)
		utils.KeyValue("Build Date", buildDate)
		utils.KeyValue("Git Commit", gitCommit)
		fmt.Fprintln(utils.GetOutputWriter())
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}

// SetVersion sets the version information (called from main.go)
func SetVersion(v, date, commit string) {
	version = v
	buildDate = date
	gitCommit = commit
	SetRootVersion(v)
}
