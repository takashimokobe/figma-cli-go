package utils

import (
	"fmt"
	"strings"
)

// formatErrorLabel returns a formatted error label string
func formatErrorLabel(label string) string {
	if IsColorEnabled() {
		return fmt.Sprintf("%s✗%s %s", ColorRed, ColorReset, label)
	}
	return fmt.Sprintf("✗ %s", label)
}

// formatWarningLabel returns a formatted warning label string
func formatWarningLabel(label string) string {
	if IsColorEnabled() {
		return fmt.Sprintf("%s⚠%s %s", ColorYellow, ColorReset, label)
	}
	return fmt.Sprintf("⚠ %s", label)
}

// FormatAPIError formats API errors with helpful suggestions
func FormatAPIError(err error, context string) error {
	if err == nil {
		return nil
	}

	errStr := err.Error()
	var suggestions string
	var label string

	// Provide helpful suggestions based on error type
	if strings.Contains(errStr, "403") || strings.Contains(errStr, "Forbidden") {
		suggestions = "• Check that your API key is valid and not expired\n" +
			"• Verify you have the required scopes/permissions\n" +
			"• Ensure you have access to the requested resource"
		label = formatErrorLabel("Authentication failed")
		return fmt.Errorf("%s\n\n%s\n%s", errStr, label, suggestions)
	}

	if strings.Contains(errStr, "404") || strings.Contains(errStr, "Not Found") {
		suggestions = "• Verify the file key, project ID, or team ID is correct\n" +
			"• Check that you have access to the resource\n" +
			"• Ensure the resource hasn't been deleted"
		label = formatWarningLabel("Resource not found")
		return fmt.Errorf("%s\n\n%s\n%s", errStr, label, suggestions)
	}

	if strings.Contains(errStr, "401") || strings.Contains(errStr, "Unauthorized") {
		suggestions = "• Run 'fig auth set' to configure your API key\n" +
			"• Verify your API key is valid"
		label = formatErrorLabel("Authentication required")
		return fmt.Errorf("%s\n\n%s\n%s", errStr, label, suggestions)
	}

	if strings.Contains(errStr, "429") || strings.Contains(errStr, "rate limit") {
		suggestions = "• Wait a moment and try again\n" +
			"• Reduce the frequency of your requests"
		label = formatWarningLabel("Rate limit exceeded")
		return fmt.Errorf("%s\n\n%s\n%s", errStr, label, suggestions)
	}

	if strings.Contains(errStr, "500") || strings.Contains(errStr, "502") || strings.Contains(errStr, "503") {
		suggestions = "• This is a temporary issue with Figma's API\n" +
			"• Please try again in a few moments"
		label = formatWarningLabel("Server error")
		return fmt.Errorf("%s\n\n%s\n%s", errStr, label, suggestions)
	}

	if strings.Contains(errStr, "timeout") || strings.Contains(errStr, "deadline exceeded") {
		suggestions = "• Check your internet connection\n" +
			"• The request took too long - try again\n" +
			"• For large files, consider using --depth flag to limit data"
		label = formatWarningLabel("Request timeout")
		return fmt.Errorf("%s\n\n%s\n%s", errStr, label, suggestions)
	}

	// Add context if provided
	if context != "" {
		return fmt.Errorf("%s\n\n%s", errStr, context)
	}

	return err
}

// ValidateFileKey validates a Figma file key format
func ValidateFileKey(key string) error {
	if key == "" {
		return fmt.Errorf("file key cannot be empty")
	}
	if len(key) < 10 {
		return fmt.Errorf("file key appears to be invalid (too short)")
	}
	// Figma file keys are typically alphanumeric with some special chars
	return nil
}

// ValidateAPIKey validates API key format
func ValidateAPIKey(key string) error {
	if key == "" {
		return fmt.Errorf("API key cannot be empty")
	}
	if !strings.HasPrefix(key, "figd_") {
		return fmt.Errorf("API key should start with 'figd_'")
	}
	if len(key) < 20 {
		return fmt.Errorf("API key appears to be invalid (too short)")
	}
	return nil
}
