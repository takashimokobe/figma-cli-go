package cmd

import (
	"fmt"
	"strings"

	"github.com/takashimokobe/figma-cli-go/internal/config"
	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"
)

// getClient creates a Figma API client from saved config
func getClient() (*figma.Client, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	return figma.NewClient(cfg.APIKey), nil
}

// handleAPIError formats and returns API errors with helpful context
func handleAPIError(err error, context string) error {
	if err == nil {
		return nil
	}

	// Add suggestions for common errors
	errMsg := err.Error()
	if strings.Contains(errMsg, "401") || strings.Contains(errMsg, "unauthorized") {
		return fmt.Errorf("%s\n\nTip: Check your API token with 'fig auth status' or set it with 'fig auth set'", utils.FormatAPIError(err, context))
	}
	if strings.Contains(errMsg, "404") || strings.Contains(errMsg, "not found") {
		return fmt.Errorf("%s\n\nTip: Verify the file key is correct. You can use 'fig alias set' to create shortcuts.", utils.FormatAPIError(err, context))
	}
	if strings.Contains(errMsg, "403") || strings.Contains(errMsg, "forbidden") {
		return fmt.Errorf("%s\n\nTip: Check that your API token has the required scopes. See https://www.figma.com/developers/api#access-tokens", utils.FormatAPIError(err, context))
	}

	return utils.FormatAPIError(err, context)
}

// validateFileKey validates a file key before making API calls
func validateFileKey(key string) error {
	if err := utils.ValidateFileKey(key); err != nil {
		return fmt.Errorf("invalid file key: %w\n\nTip: File keys can be extracted from Figma URLs or use aliases with 'fig alias set'", err)
	}
	return nil
}
