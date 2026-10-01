package cmd

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"time"

	"github.com/takashimokobe/figma-cli-go/internal/config"
	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

const (
	exitOK            = 0
	exitError         = 1
	exitUsage         = 2
	exitAuth          = 4
	exitCancel        = 130
	authLoginTip      = "Tip: run 'fig auth login' to set your API key"
	fileKeyTip        = "Tip: verify the file key is correct, or create a shortcut with 'fig alias set'"
	forbiddenTip      = "Tip: check that your API token has the required scopes. See https://www.figma.com/developers/api#access-tokens"
	rateLimitTip      = "Tip: wait a moment and try again"
	serverErrorTip    = "Tip: this is a temporary issue with Figma's API; try again shortly"
	timeoutTip        = "Tip: check your connection, or use --depth to request less data"
	invalidFileKeyTip = "Tip: file keys can be extracted from Figma URLs or created with 'fig alias set'"
)

var jsonOutput bool

func nextHint(format string, args ...any) {
	if jsonOutput {
		return
	}
	utils.Info("Next: " + fmt.Sprintf(format, args...))
}

func sortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

type usageError struct {
	cmd *cobra.Command
	err error
}

func (e *usageError) Error() string { return e.err.Error() }
func (e *usageError) Unwrap() error { return e.err }

type validationError struct {
	err error
}

func (e *validationError) Error() string { return e.err.Error() }
func (e *validationError) Unwrap() error { return e.err }

func exactArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(n)(cmd, args); err != nil {
			return &usageError{cmd: cmd, err: err}
		}
		return nil
	}
}

func exactValidArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactValidArgs(n)(cmd, args); err != nil {
			return &usageError{cmd: cmd, err: err}
		}
		return nil
	}
}

func commandContext() context.Context {
	if ctx := rootCmd.Context(); ctx != nil {
		return ctx
	}
	return context.Background()
}

func getClient() (*figma.Client, error) {
	utils.Debug("Loading config to create API client")
	cfg, err := config.Load()
	if err != nil {
		utils.Debug("Failed to load config: %v", err)
		return nil, err
	}
	utils.Debug("API client created successfully")
	return figma.NewClient(cfg.APIKey).WithContext(commandContext()), nil
}

func handleAPIError(err error, prefix string) error {
	if err == nil {
		return nil
	}
	if prefix == "" {
		return err
	}
	return fmt.Errorf("%s: %w", prefix, err)
}

func validateFileKey(key string) error {
	if err := utils.ValidateFileKey(key); err != nil {
		return &validationError{err: fmt.Errorf("invalid file key: %w\n\n%s", err, invalidFileKeyTip)}
	}
	return nil
}

func describeError(err error) (int, string) {
	if err == nil {
		return exitOK, ""
	}

	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return exitCancel, "fig: cancelled"
	}

	var uerr *usageError
	if errors.As(err, &uerr) {
		msg := fmt.Sprintf("fig: %s", uerr.err)
		if uerr.cmd != nil {
			msg += "\n" + strings.TrimRight(uerr.cmd.UsageString(), "\n")
		}
		return exitUsage, msg
	}

	var verr *validationError
	if errors.As(err, &verr) {
		return exitUsage, "fig: " + verr.Error()
	}

	msg := err.Error()
	if strings.HasPrefix(msg, "unknown command") || strings.Contains(msg, "unknown flag") || strings.Contains(msg, "unknown shorthand") {
		return exitUsage, "fig: " + msg
	}

	if errors.Is(err, config.ErrNotAuthenticated) {
		return exitAuth, "fig: not authenticated\n\n" + authLoginTip
	}

	var api *figma.APIError
	if errors.As(err, &api) {
		switch {
		case api.Status == 401:
			return exitAuth, fmt.Sprintf("fig: %s\n\n%s", api.Error(), authLoginTip)
		case api.Status == 403:
			return exitAuth, fmt.Sprintf("fig: %s\n\n%s", api.Error(), forbiddenTip)
		case api.Status == 404:
			return exitError, fmt.Sprintf("fig: %s\n\n%s", api.Error(), fileKeyTip)
		case api.Status == 429:
			return exitError, fmt.Sprintf("fig: %s\n\n%s", api.Error(), rateLimitTip)
		case api.Status >= 500:
			return exitError, fmt.Sprintf("fig: %s\n\n%s", api.Error(), serverErrorTip)
		default:
			return exitError, "fig: " + api.Error()
		}
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return exitError, fmt.Sprintf("fig: %s\n\n%s", err.Error(), timeoutTip)
	}

	return exitError, "fig: " + err.Error()
}

func outputJSON(data interface{}) error {
	encoder := json.NewEncoder(utils.GetOutputWriter())
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

func validateDateFormat(date string) error {
	if len(date) != 10 {
		return fmt.Errorf("invalid date format: %s (expected YYYY-MM-DD)", date)
	}
	if date[4] != '-' || date[7] != '-' {
		return fmt.Errorf("invalid date format: %s (expected YYYY-MM-DD)", date)
	}
	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return fmt.Errorf("invalid date: %s (not a valid date)", date)
	}
	return nil
}
