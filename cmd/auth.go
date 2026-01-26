package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/takashimokobe/figma-cli-go/internal/config"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage API authentication",
	Long:  "Set, view, or remove your Figma API key",
}

var authSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set your Figma API key",
	Long:  "Set your Figma API key. You can provide it via --token flag or it will prompt you.",
	RunE: func(cmd *cobra.Command, args []string) error {
		token, err := cmd.Flags().GetString("token")
		if err != nil {
			return fmt.Errorf("failed to get token flag: %w", err)
		}

		if token == "" {
			reader := bufio.NewReader(os.Stdin)
			fmt.Print("Enter your Figma API key: ")
			input, err := reader.ReadString('\n')
			if err != nil {
				return fmt.Errorf("failed to read input: %w", err)
			}
			token = strings.TrimSpace(input)
		}

		if token == "" {
			return fmt.Errorf("API key cannot be empty")
		}

		// Validate API key format
		if err := utils.ValidateAPIKey(token); err != nil {
			return fmt.Errorf("invalid API key format: %w\n\nTip: API keys should start with 'figd_' and can be created at https://www.figma.com/settings", err)
		}

		if err := config.Save(token); err != nil {
			return fmt.Errorf("failed to save API key: %w", err)
		}

		utils.Success("API key saved successfully!")
		return nil
	},
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check authentication status",
	Long: `Check if an API key is currently saved.
By default, the API key is masked for security. Use --show-key to display it in full.`,
	Example: `  fig auth status
  fig auth status --show-key`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !config.Exists() {
			utils.Warning("No API key found. Run 'fig auth set' to set your API key.")
			return nil
		}

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		showKey, err := cmd.Flags().GetBool("show-key")
		if err != nil {
			return fmt.Errorf("failed to get show-key flag: %w", err)
		}

		utils.Header("AUTHENTICATION STATUS")
		if showKey {
			utils.KeyValue("API Key", cfg.APIKey)
			utils.Warning("⚠ API key displayed in full - keep this secure!")
		} else {
			// Mask the API key for security
			maskedKey := maskAPIKey(cfg.APIKey)
			utils.KeyValue("API Key", maskedKey)
			utils.Info("Use --show-key flag to display full API key")
		}
		utils.Success("Authenticated")
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove saved API key",
	Long:  "Remove the saved API key from your configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.Remove(); err != nil {
			return fmt.Errorf("failed to remove API key: %w", err)
		}

		utils.Success("API key removed successfully!")
		return nil
	},
}

func maskAPIKey(key string) string {
	if len(key) < 8 {
		return "***"
	}
	return key[:4] + "..." + key[len(key)-4:]
}

func init() {
	authSetCmd.Flags().StringP("token", "t", "", "Figma API key")
	authStatusCmd.Flags().Bool("show-key", false, "Display the full API key (use with caution)")
	authCmd.AddCommand(authSetCmd)
	authCmd.AddCommand(authStatusCmd)
	authCmd.AddCommand(authLogoutCmd)
	rootCmd.AddCommand(authCmd)
}
