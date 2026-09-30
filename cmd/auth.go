package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/takashimokobe/figma-cli-go/internal/config"
	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var (
	authToken     string
	authWithToken bool
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage API authentication",
	Long:  "Log in, inspect, or remove your Figma API key",
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Log in with a Figma API key",
	Long: `Save a Figma API key for later commands.

Provide the key with --token, pipe it with --with-token, or enter it at the prompt.
The key is verified against the Figma API before it is saved.`,
	Example: `  fig auth login --token figd_your_token_here
  echo "$FIGMA_TOKEN" | fig auth login --with-token`,
	RunE: func(cmd *cobra.Command, args []string) error {
		token, err := readLoginToken()
		if err != nil {
			return err
		}
		if token == "" {
			return fmt.Errorf("API key cannot be empty")
		}

		if err := utils.ValidateAPIKey(token); err != nil {
			return fmt.Errorf("invalid API key format: %w\n\nTip: API keys should start with 'figd_' and can be created at https://www.figma.com/settings", err)
		}

		user, err := figma.NewClient(token).WithContext(commandContext()).GetMe()
		if err != nil {
			return handleAPIError(err, "Failed to verify API key")
		}

		if err := config.Save(token); err != nil {
			return fmt.Errorf("failed to save API key: %w", err)
		}

		handle := user.Handle
		if handle == "" {
			handle = user.Email
		}
		if handle == "" {
			handle = user.ID
		}
		fmt.Fprintf(os.Stderr, "Logged in as %s\n", handle)
		return nil
	},
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check authentication status",
	Long:  "Check whether an API key is available from FIGMA_TOKEN or the config file, then verify it with the Figma API.",
	Example: `  fig auth status
  FIGMA_TOKEN=figd_... fig auth status`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			if errors.Is(err, config.ErrNotAuthenticated) {
				return fmt.Errorf("not logged in; run 'fig auth login' or set FIGMA_TOKEN")
			}
			return err
		}

		utils.Header("AUTHENTICATION STATUS")
		utils.KeyValue("API Key", maskAPIKey(cfg.APIKey))
		switch cfg.Source {
		case config.SourceEnv:
			utils.KeyValue("Source", config.TokenEnv)
		case config.SourceFile:
			utils.KeyValue("Source", cfg.Path)
		}
		utils.Info("Use 'fig auth token' to print the full API key")

		user, err := figma.NewClient(cfg.APIKey).WithContext(commandContext()).GetMe()
		if err != nil {
			return handleAPIError(err, "Token is set but could not be verified")
		}
		if user.Handle != "" {
			utils.KeyValue("User", user.Handle)
		}
		if user.Email != "" {
			utils.KeyValue("Email", user.Email)
		}
		utils.Success("Authenticated")
		fmt.Fprintln(utils.GetOutputWriter())
		return nil
	},
}

var authTokenCmd = &cobra.Command{
	Use:   "token",
	Short: "Print the current API key",
	Long:  "Print the raw API key from FIGMA_TOKEN or the config file to stdout.",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		fmt.Fprintln(utils.GetOutputWriter(), cfg.APIKey)
		return nil
	},
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove saved API key",
	Long:  "Remove the saved API key from your configuration. FIGMA_TOKEN is left unchanged.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.Remove(); err != nil {
			return fmt.Errorf("failed to remove API key: %w", err)
		}

		utils.Success("API key removed from config")
		if os.Getenv(config.TokenEnv) != "" {
			utils.Warning(fmt.Sprintf("%s is still set in the environment", config.TokenEnv))
		}
		return nil
	},
}

func readLoginToken() (string, error) {
	if authToken != "" && authWithToken {
		return "", fmt.Errorf("specify only one of --token or --with-token")
	}
	if authToken != "" {
		return strings.TrimSpace(authToken), nil
	}
	if authWithToken {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("failed to read token from stdin: %w", err)
		}
		return strings.TrimSpace(string(data)), nil
	}

	fmt.Fprint(os.Stderr, "Enter your Figma API key: ")
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		b, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", fmt.Errorf("failed to read input: %w", err)
		}
		return strings.TrimSpace(string(b)), nil
	}

	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", fmt.Errorf("failed to read input: %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}

func maskAPIKey(key string) string {
	if len(key) < 8 {
		return "***"
	}
	return key[:4] + "..." + key[len(key)-4:]
}

func init() {
	authLoginCmd.Flags().StringVarP(&authToken, "token", "t", "", "Figma API key")
	authLoginCmd.Flags().BoolVar(&authWithToken, "with-token", false, "Read API key from stdin")
	authCmd.AddCommand(authLoginCmd)
	authCmd.AddCommand(authStatusCmd)
	authCmd.AddCommand(authTokenCmd)
	authCmd.AddCommand(authLogoutCmd)
	rootCmd.AddCommand(authCmd)
}
