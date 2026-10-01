package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/takashimokobe/figma-cli-go/internal/config"
	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check that fig is ready to use",
	Long:  "Verify the API token, config directory, and connectivity to Figma.",
	RunE:  runDoctor,
}

func runDoctor(cmd *cobra.Command, args []string) error {
	utils.Success("version  " + formatVersion())

	cfgPath, err := config.Path()
	if err != nil {
		utils.Error("config   " + err.Error())
	} else if writable, reason := configWritable(filepath.Dir(cfgPath)); writable {
		utils.Success("config   " + cfgPath + " writable")
	} else {
		utils.Error("config   " + reason)
	}

	cfg, err := config.Load()
	if err != nil {
		if errors.Is(err, config.ErrNotAuthenticated) {
			utils.Error("token    not set")
			utils.Info("Next: fig auth login")
			return fmt.Errorf("not logged in; run 'fig auth login' or set FIGMA_TOKEN")
		}
		utils.Error("token    " + err.Error())
		return err
	}

	source := "config file"
	if cfg.Source == config.SourceEnv {
		source = config.TokenEnv
	}
	utils.Success("token    present (" + source + ")")

	user, err := figma.NewClient(cfg.APIKey).WithContext(commandContext()).GetMe()
	if err != nil {
		utils.Error("api      could not reach Figma")
		return handleAPIError(err, "API check failed")
	}
	who := user.Handle
	if who == "" {
		who = user.Email
	}
	if who == "" {
		who = user.ID
	}
	utils.Success("api      " + who)
	utils.Info("retries  429 and 5xx only; 401/403 are not retried")
	return nil
}

func configWritable(dir string) (bool, string) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return false, dir + " not writable: " + err.Error()
	}
	probe := filepath.Join(dir, ".fig-doctor")
	if err := os.WriteFile(probe, []byte("ok"), 0600); err != nil {
		return false, dir + " not writable: " + err.Error()
	}
	_ = os.Remove(probe)
	return true, ""
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}
