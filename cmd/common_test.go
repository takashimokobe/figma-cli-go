package cmd

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/takashimokobe/figma-cli-go/internal/config"
	"github.com/takashimokobe/figma-cli-go/internal/figma"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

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

func TestDescribeError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode int
		wantMsg  string
	}{
		{
			name:     "not authenticated is not treated as 404",
			err:      handleAPIError(config.ErrNotAuthenticated, "Failed to initialize API client"),
			wantCode: exitAuth,
			wantMsg:  authLoginTip,
		},
		{
			name:     "401",
			err:      handleAPIError(&figma.APIError{Status: 401, Message: "Unauthorized"}, "Failed to fetch"),
			wantCode: exitAuth,
			wantMsg:  authLoginTip,
		},
		{
			name:     "404",
			err:      handleAPIError(&figma.APIError{Status: 404, Message: "Not found"}, "Failed to fetch file"),
			wantCode: exitError,
			wantMsg:  fileKeyTip,
		},
		{
			name:     "403",
			err:      &figma.APIError{Status: 403, Message: "Forbidden"},
			wantCode: exitAuth,
			wantMsg:  "required scopes",
		},
		{
			name:     "429",
			err:      &figma.APIError{Status: 429, Message: "rate limited"},
			wantCode: exitError,
			wantMsg:  rateLimitTip,
		},
		{
			name:     "500",
			err:      &figma.APIError{Status: 500, Message: "boom"},
			wantCode: exitError,
			wantMsg:  serverErrorTip,
		},
		{
			name:     "unknown command",
			err:      errors.New(`unknown command "fil" for "fig"`),
			wantCode: exitUsage,
			wantMsg:  "fig: unknown command",
		},
		{
			name:     "validation",
			err:      validateFileKey("short"),
			wantCode: exitUsage,
			wantMsg:  "invalid file key",
		},
		{
			name:     "generic",
			err:      errors.New("network error"),
			wantCode: exitError,
			wantMsg:  "fig: network error",
		},
		{
			name:     "cancelled",
			err:      handleAPIError(context.Canceled, "Failed to fetch file"),
			wantCode: exitCancel,
			wantMsg:  "fig: cancelled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, msg := describeError(tt.err)
			if code != tt.wantCode {
				t.Errorf("describeError() code = %d, want %d\nmsg: %s", code, tt.wantCode, msg)
			}
			if !strings.Contains(msg, tt.wantMsg) {
				t.Errorf("describeError() msg %q should contain %q", msg, tt.wantMsg)
			}
		})
	}
}

func TestDescribeUsageErrorIncludesUsage(t *testing.T) {
	cmd := &cobra.Command{Use: "demo"}
	code, msg := describeError(&usageError{cmd: cmd, err: errors.New("accepts 1 arg(s), received 0")})
	if code != exitUsage {
		t.Fatalf("code = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(msg, "fig: accepts 1 arg(s), received 0") {
		t.Errorf("missing error text: %s", msg)
	}
	if !strings.Contains(msg, "Usage:") {
		t.Errorf("expected usage in output: %s", msg)
	}
}

func TestHandleAPIErrorWraps(t *testing.T) {
	if err := handleAPIError(nil, "ctx"); err != nil {
		t.Fatalf("nil should stay nil, got %v", err)
	}
	orig := &figma.APIError{Status: 404, Message: "missing"}
	wrapped := handleAPIError(orig, "Failed to fetch file")
	var api *figma.APIError
	if !errors.As(wrapped, &api) {
		t.Fatalf("wrapped error should still be APIError, got %v", wrapped)
	}
	if !strings.Contains(wrapped.Error(), "Failed to fetch file") {
		t.Errorf("wrapped error missing context: %v", wrapped)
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
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("FIGMA_TOKEN", "")

	client, err := getClient()
	if err == nil {
		t.Error("getClient() should fail when config doesn't exist")
	}
	if !errors.Is(err, config.ErrNotAuthenticated) {
		t.Errorf("getClient() error = %v, want ErrNotAuthenticated", err)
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

func TestNextHintSkippedForJSON(t *testing.T) {
	orig := jsonOutput
	jsonOutput = true
	t.Cleanup(func() { jsonOutput = orig })
	nextHint("fig file nodes %s --depth 2", "ABC123XYZ")
}

func TestSortedKeys(t *testing.T) {
	got := sortedKeys(map[string]int{"c": 1, "a": 2, "b": 3})
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("sortedKeys() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sortedKeys() = %v, want %v", got, want)
		}
	}
	if got := sortedKeys(map[string]int{}); len(got) != 0 {
		t.Errorf("sortedKeys(empty) = %v, want empty", got)
	}
}
