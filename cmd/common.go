package cmd

import (
	"fmt"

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
	return utils.FormatAPIError(err, context)
}

// validateFileKey validates a file key before making API calls
func validateFileKey(key string) error {
	if err := utils.ValidateFileKey(key); err != nil {
		return fmt.Errorf("invalid file key: %w\n\nTip: File keys can be extracted from Figma URLs or use aliases with 'fig alias set'", err)
	}
	return nil
}
