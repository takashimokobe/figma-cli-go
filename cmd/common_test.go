package cmd

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

func TestGetJSONFlag(t *testing.T) {
	tests := []struct {
		name      string
		setupCmd  func() *cobra.Command
		want      bool
		wantError bool
	}{
		{
			name: "flag exists and is false",
			setupCmd: func() *cobra.Command {
				cmd := &cobra.Command{}
				cmd.Flags().Bool("json", false, "Output as JSON")
				return cmd
			},
			want:      false,
			wantError: false,
		},
		{
			name: "flag exists and is true",
			setupCmd: func() *cobra.Command {
				cmd := &cobra.Command{}
				cmd.Flags().Bool("json", false, "Output as JSON")
				cmd.Flags().Set("json", "true")
				return cmd
			},
			want:      true,
			wantError: false,
		},
		{
			name: "flag doesn't exist",
			setupCmd: func() *cobra.Command {
				cmd := &cobra.Command{}
				// Don't add json flag
				return cmd
			},
			want:      false,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := tt.setupCmd()
			got, err := getJSONFlag(cmd)
			if (err != nil) != tt.wantError {
				t.Errorf("getJSONFlag() error = %v, wantError %v", err, tt.wantError)
				return
			}
			if got != tt.want {
				t.Errorf("getJSONFlag() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOutputJSON(t *testing.T) {
	tests := []struct {
		name      string
		data      interface{}
		wantError bool
	}{
		{
			name:      "valid map data",
			data:      map[string]string{"key": "value"},
			wantError: false,
		},
		{
			name:      "valid struct data",
			data:      struct{ Name string }{"test"},
			wantError: false,
		},
		{
			name:      "nil data",
			data:      nil,
			wantError: false,
		},
		{
			name:      "empty map",
			data:      map[string]string{},
			wantError: false,
		},
		{
			name:      "slice data",
			data:      []string{"a", "b", "c"},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use a temp file to capture output
			tmpFile, err := os.CreateTemp("", "test-output-*.json")
			if err != nil {
				t.Fatalf("Failed to create temp file: %v", err)
			}
			tmpFile.Close()
			defer os.Remove(tmpFile.Name())

			// Set output to temp file
			if err := utils.SetOutputFile(tmpFile.Name()); err != nil {
				t.Fatalf("Failed to set output file: %v", err)
			}
			defer utils.ResetOutput()

			err = outputJSON(tt.data)
			if (err != nil) != tt.wantError {
				t.Errorf("outputJSON() error = %v, wantError %v", err, tt.wantError)
				return
			}

			if !tt.wantError {
				// Read back the file to verify JSON was written
				content, readErr := os.ReadFile(tmpFile.Name())
				if readErr != nil {
					t.Errorf("Failed to read output file: %v", readErr)
					return
				}
				output := string(content)
				if output == "" && tt.data != nil {
					t.Error("outputJSON() wrote no output")
				}
				// Verify it's valid JSON (basic check)
				if tt.data != nil && !strings.Contains(output, "{") && !strings.Contains(output, "[") {
					t.Errorf("outputJSON() output doesn't look like JSON: %q", output)
				}
			}
		})
	}
}

func TestValidateDateFormat(t *testing.T) {
	tests := []struct {
		name    string
		date    string
		wantErr bool
	}{
		{
			name:    "valid date",
			date:    "2024-01-15",
			wantErr: false,
		},
		{
			name:    "valid date end of year",
			date:    "2024-12-31",
			wantErr: false,
		},
		{
			name:    "valid date start of year",
			date:    "2024-01-01",
			wantErr: false,
		},
		{
			name:    "invalid format with slashes",
			date:    "2024/01/15",
			wantErr: true,
		},
		{
			name:    "invalid format missing dashes",
			date:    "20240115",
			wantErr: true,
		},
		{
			name:    "too short",
			date:    "2024-01",
			wantErr: true,
		},
		{
			name:    "too long",
			date:    "2024-01-15-12",
			wantErr: true,
		},
		{
			name:    "empty string",
			date:    "",
			wantErr: true,
		},
		{
			name:    "wrong separator position",
			date:    "2024-1-15",
			wantErr: true,
		},
		{
			name:    "wrong separator position 2",
			date:    "2024-01-1",
			wantErr: true,
		},
		{
			name:    "invalid characters",
			date:    "2024-XX-15",
			wantErr: true, // Now validates actual date, so invalid characters should error
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDateFormat(tt.date)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateDateFormat(%q) error = %v, wantErr %v", tt.date, err, tt.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), "invalid date") {
				t.Errorf("validateDateFormat(%q) error message should contain 'invalid date', got: %v", tt.date, err)
			}
		})
	}
}

func TestHandleAPIError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		context     string
		wantNil     bool
		wantMessage string
	}{
		{
			name:        "nil error",
			err:         nil,
			context:     "test context",
			wantNil:     true,
			wantMessage: "",
		},
		{
			name:        "401 unauthorized error",
			err:         errors.New("401 unauthorized"),
			context:     "Failed to fetch",
			wantNil:     false,
			wantMessage: "Tip: Check your API token",
		},
		{
			name:        "404 not found error",
			err:         errors.New("404 not found"),
			context:     "Failed to fetch file",
			wantNil:     false,
			wantMessage: "Tip: Verify the file key is correct",
		},
		{
			name:        "403 forbidden error",
			err:         errors.New("403 forbidden"),
			context:     "Failed to access",
			wantNil:     false,
			wantMessage: "Tip: Check that your API token has the required scopes",
		},
		{
			name:        "generic error",
			err:         errors.New("network error"),
			context:     "Failed to connect",
			wantNil:     false,
			wantMessage: "",
		},
		{
			name:        "error with 'unauthorized' keyword",
			err:         errors.New("request unauthorized"),
			context:     "test",
			wantNil:     false,
			wantMessage: "Tip: Check your API token",
		},
		{
			name:        "error with 'not found' keyword",
			err:         errors.New("resource not found"),
			context:     "test",
			wantNil:     false,
			wantMessage: "Tip: Verify the file key is correct",
		},
		{
			name:        "error with 'forbidden' keyword",
			err:         errors.New("access forbidden"),
			context:     "test",
			wantNil:     false,
			wantMessage: "Tip: Check that your API token has the required scopes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handleAPIError(tt.err, tt.context)
			if tt.wantNil {
				if result != nil {
					t.Errorf("handleAPIError() = %v, want nil", result)
				}
				return
			}

			if result == nil {
				t.Error("handleAPIError() returned nil, want error")
				return
			}

			errMsg := result.Error()
			if tt.wantMessage != "" && !strings.Contains(errMsg, tt.wantMessage) {
				t.Errorf("handleAPIError() error message should contain %q, got: %q", tt.wantMessage, errMsg)
			}

			// handleAPIError wraps utils.FormatAPIError which formats the context
			// For generic errors, verify the message is not empty
			if tt.wantMessage == "" && !strings.Contains(errMsg, "error") && !strings.Contains(errMsg, tt.context) {
				if errMsg == "" {
					t.Error("handleAPIError() returned empty error message")
				}
			}
		})
	}
}

func TestValidateFileKey(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		wantErr bool
	}{
		{
			name:    "valid file key",
			key:     "abc123xyz456",
			wantErr: false,
		},
		{
			name:    "valid long file key",
			key:     "abcdefghijklmnopqrstuvwxyz1234567890",
			wantErr: false,
		},
		{
			name:    "empty string",
			key:     "",
			wantErr: true,
		},
		{
			name:    "too short",
			key:     "short",
			wantErr: true,
		},
		{
			name:    "minimum valid length",
			key:     "1234567890",
			wantErr: false,
		},
		{
			name:    "just below minimum",
			key:     "123456789",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateFileKey(tt.key)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateFileKey(%q) error = %v, wantErr %v", tt.key, err, tt.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), "invalid file key") {
				t.Errorf("validateFileKey(%q) error message should contain 'invalid file key', got: %v", tt.key, err)
			}
		})
	}
}

func TestGetClient(t *testing.T) {
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)

	tmpDir := t.TempDir()
	os.Setenv("HOME", tmpDir)

	client, err := getClient()
	if err == nil {
		t.Error("getClient() should fail when config doesn't exist")
	}
	if client != nil {
		t.Error("getClient() should return nil client when error occurs")
	}
}

func TestOutputJSONWithWriterError(t *testing.T) {
	tmpDir := t.TempDir()

	if err := utils.SetOutputFile(tmpDir); err == nil {
		defer utils.ResetOutput()

		err := outputJSON(map[string]string{"test": "value"})
		_ = err
	}
}

// TestValidateDateFormatEdgeCases tests edge cases for date validation
func TestValidateDateFormatEdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		date    string
		wantErr bool
	}{
		{
			name:    "exactly 10 characters valid",
			date:    "2024-01-15",
			wantErr: false,
		},
		{
			name:    "exactly 10 characters invalid format",
			date:    "2024/01/15",
			wantErr: true,
		},
		{
			name:    "9 characters",
			date:    "2024-01-1",
			wantErr: true,
		},
		{
			name:    "11 characters",
			date:    "2024-01-150",
			wantErr: true,
		},
		{
			name:    "dash at wrong position",
			date:    "202-401-15",
			wantErr: true,
		},
		{
			name:    "no dashes",
			date:    "2024011512",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDateFormat(tt.date)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateDateFormat(%q) error = %v, wantErr %v", tt.date, err, tt.wantErr)
			}
		})
	}
}
