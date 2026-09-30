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

var jsonOutput bool

func addJSONFlag(cmd *cobra.Command) {
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
}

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

func handleAPIError(err error, context string) error {
	if err == nil {
		return nil
	}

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

func validateFileKey(key string) error {
	if err := utils.ValidateFileKey(key); err != nil {
		return fmt.Errorf("invalid file key: %w\n\nTip: File keys can be extracted from Figma URLs or use aliases with 'fig alias set'", err)
	}
	return nil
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
