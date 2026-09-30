package utils

import (
	"fmt"
	"strings"
)

func ValidateFileKey(key string) error {
	if key == "" {
		return fmt.Errorf("file key cannot be empty")
	}
	if len(key) < 10 {
		return fmt.Errorf("file key appears to be invalid (too short)")
	}
	return nil
}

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
