package cmd

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/takashimokobe/figma-cli-go/internal/config"
	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

// getClient creates a Figma API client from saved config
func getClient() (*figma.Client, error) {
	utils.Debug("Loading config to create API client")
	cfg, err := config.Load()
	if err != nil {
		utils.Debug("Failed to load config: %v", err)
		return nil, err
	}
	utils.Debug("API client created successfully")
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

// getJSONFlag retrieves the json flag value with proper error handling
func getJSONFlag(cmd *cobra.Command) (bool, error) {
	jsonOutput, err := cmd.Flags().GetBool("json")
	if err != nil {
		return false, fmt.Errorf("failed to get json flag: %w", err)
	}
	return jsonOutput, nil
}

// outputJSON encodes data as JSON and writes it to the output writer
func outputJSON(data interface{}) error {
	encoder := json.NewEncoder(utils.GetOutputWriter())
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// validateDateFormat validates that a date string is in YYYY-MM-DD format and is a valid date
func validateDateFormat(date string) error {
	if len(date) != 10 {
		return fmt.Errorf("invalid date format: %s (expected YYYY-MM-DD)", date)
	}
	if date[4] != '-' || date[7] != '-' {
		return fmt.Errorf("invalid date format: %s (expected YYYY-MM-DD)", date)
	}
	// Parse the actual date to validate it's a real date
	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return fmt.Errorf("invalid date: %s (not a valid date)", date)
	}
	return nil
}
