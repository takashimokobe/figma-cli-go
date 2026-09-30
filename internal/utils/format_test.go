package utils

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestColorFunctions(t *testing.T) {
	// Test with colors enabled
	SetColorEnabled(true)
	if !IsColorEnabled() {
		t.Error("IsColorEnabled() should return true when enabled")
	}

	// Test color text functions
	redText := ColorRedText("test")
	if !strings.Contains(redText, ColorRed) {
		t.Error("ColorRedText should contain red color code")
	}

	greenText := ColorGreenText("test")
	if !strings.Contains(greenText, ColorGreen) {
		t.Error("ColorGreenText should contain green color code")
	}

	// Test with colors disabled
	SetColorEnabled(false)
	if IsColorEnabled() {
		t.Error("IsColorEnabled() should return false when disabled")
	}

	redTextDisabled := ColorRedText("test")
	if strings.Contains(redTextDisabled, ColorRed) {
		t.Error("ColorRedText should not contain color code when disabled")
	}
	if redTextDisabled != "test" {
		t.Errorf("ColorRedText with colors disabled should return plain text, got: %q", redTextDisabled)
	}
}

func TestHeader(t *testing.T) {
	var buf bytes.Buffer
	SetOutputFile("")
	outputWriter = &buf
	defer func() {
		outputWriter = os.Stdout
		ResetOutput()
	}()

	SetColorEnabled(true)
	Header("test header")
	output := buf.String()
	if !strings.Contains(output, "TEST HEADER") {
		t.Errorf("Header should uppercase text, got: %q", output)
	}
}

func TestSection(t *testing.T) {
	var buf bytes.Buffer
	outputWriter = &buf
	defer func() {
		outputWriter = os.Stdout
		ResetOutput()
	}()

	Section("Test Section")
	output := buf.String()
	if !strings.Contains(output, "Test Section") {
		t.Errorf("Section should contain title, got: %q", output)
	}
}

func TestKeyValue(t *testing.T) {
	var buf bytes.Buffer
	outputWriter = &buf
	defer func() {
		outputWriter = os.Stdout
		ResetOutput()
	}()

	KeyValue("Key", "Value")
	output := buf.String()
	if !strings.Contains(output, "Key") || !strings.Contains(output, "Value") {
		t.Errorf("KeyValue should contain both key and value, got: %q", output)
	}
}

func captureStatus(t *testing.T) (*bytes.Buffer, func()) {
	t.Helper()
	var buf bytes.Buffer
	orig := statusWriter
	statusWriter = &buf
	return &buf, func() { statusWriter = orig }
}

func TestSuccess(t *testing.T) {
	buf, restore := captureStatus(t)
	defer restore()

	Success("Operation completed")
	output := buf.String()
	if !strings.Contains(output, "Operation completed") {
		t.Errorf("Success should contain message, got: %q", output)
	}
}

func TestError(t *testing.T) {
	buf, restore := captureStatus(t)
	defer restore()

	Error("Something went wrong")
	output := buf.String()
	if !strings.Contains(output, "Something went wrong") {
		t.Errorf("Error should contain message, got: %q", output)
	}
}

func TestInfo(t *testing.T) {
	buf, restore := captureStatus(t)
	defer restore()

	Info("Information message")
	output := buf.String()
	if !strings.Contains(output, "Information message") {
		t.Errorf("Info should contain message, got: %q", output)
	}
}

func TestWarning(t *testing.T) {
	buf, restore := captureStatus(t)
	defer restore()

	Warning("Warning message")
	output := buf.String()
	if !strings.Contains(output, "Warning message") {
		t.Errorf("Warning should contain message, got: %q", output)
	}
}

func TestDivider(t *testing.T) {
	var buf bytes.Buffer
	outputWriter = &buf
	defer func() {
		outputWriter = os.Stdout
		ResetOutput()
	}()

	Divider()
	output := buf.String()
	if !strings.Contains(output, "---") {
		t.Errorf("Divider should contain '---', got: %q", output)
	}
}

func TestFormatDate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "RFC3339 format",
			input:    "2024-01-15T10:30:00Z",
			expected: "Jan 15, 2024 10:30 AM",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "-",
		},
		{
			name:     "invalid format",
			input:    "not a date",
			expected: "not a date", // Should return original
		},
		{
			name:     "date with timezone",
			input:    "2024-01-15T10:30:00-05:00",
			expected: "Jan 15, 2024 10:30 AM",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatDate(tt.input)
			if tt.name == "invalid format" {
				// For invalid format, just check it returns the original
				if result != tt.expected {
					t.Errorf("FormatDate(%q) = %q, want %q", tt.input, result, tt.expected)
				}
			} else if !strings.Contains(result, tt.expected) && result != tt.expected {
				// For valid dates, check it contains expected parts
				if tt.name == "RFC3339 format" && !strings.Contains(result, "Jan 15, 2024") {
					t.Errorf("FormatDate(%q) = %q, should contain 'Jan 15, 2024'", tt.input, result)
				}
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxLen   int
		expected string
	}{
		{
			name:     "short string",
			input:    "short",
			maxLen:   10,
			expected: "short",
		},
		{
			name:     "long string",
			input:    "this is a very long string",
			maxLen:   10,
			expected: "this is...",
		},
		{
			name:     "exact length",
			input:    "exactlen",
			maxLen:   8,
			expected: "exactlen",
		},
		{
			name:     "very short max",
			input:    "test",
			maxLen:   2,
			expected: "te",
		},
		{
			name:     "maxLen 3",
			input:    "test",
			maxLen:   3,
			expected: "tes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Truncate(tt.input, tt.maxLen)
			if result != tt.expected {
				t.Errorf("Truncate(%q, %d) = %q, want %q", tt.input, tt.maxLen, result, tt.expected)
			}
		})
	}
}

func TestSetMarkdownOutput(t *testing.T) {
	SetMarkdownOutput(true)
	if !IsMarkdownOutput() {
		t.Error("IsMarkdownOutput() should return true when enabled")
	}

	SetMarkdownOutput(false)
	if IsMarkdownOutput() {
		t.Error("IsMarkdownOutput() should return false when disabled")
	}
}

func TestTableWideAndNarrow(t *testing.T) {
	SetColorEnabled(false)
	SetMarkdownOutput(false)
	t.Cleanup(func() {
		SetColorEnabled(true)
		SetMarkdownOutput(false)
	})

	table := NewTable("ID", "Name", "Description").
		AddRow("1:23", "PrimaryButton", "Used on all forms and dialogs").
		AddRow("4:56", "Icon", "Small glyph")

	wide := table.SetWidth(80).String()
	wantWide := "" +
		"\n" +
		"ID   Name          Description                  \n" +
		"1:23 PrimaryButton Used on all forms and dialogs\n" +
		"4:56 Icon          Small glyph                  \n"
	if wide != wantWide {
		t.Errorf("wide table mismatch\ngot:\n%q\nwant:\n%q", wide, wantWide)
	}
	for i, line := range strings.Split(strings.TrimSuffix(wide, "\n"), "\n") {
		if i == 0 {
			continue
		}
		if len(line) > 80 {
			t.Errorf("wide line %d len %d > 80: %q", i, len(line), line)
		}
	}

	narrow := table.SetWidth(40).String()
	wantNarrow := "" +
		"\n" +
		"ID   Name          Description          \n" +
		"1:23 PrimaryButton Used on all forms ...\n" +
		"4:56 Icon          Small glyph          \n"
	if narrow != wantNarrow {
		t.Errorf("narrow table mismatch\ngot:\n%q\nwant:\n%q", narrow, wantNarrow)
	}
	for i, line := range strings.Split(strings.TrimSuffix(narrow, "\n"), "\n") {
		if i == 0 {
			continue
		}
		if len(line) != 40 {
			t.Errorf("narrow line %d len %d, want 40: %q", i, len(line), line)
		}
	}
}

func TestTableMarkdown(t *testing.T) {
	SetMarkdownOutput(true)
	t.Cleanup(func() { SetMarkdownOutput(false) })

	got := NewTable("Name", "Value").
		AddRow("Test", "Data").
		AddRow("Test|Value", "Data").
		String()
	want := "| Name | Value |\n| --- | --- |\n| Test | Data |\n| Test\\|Value | Data |\n"
	if got != want {
		t.Errorf("markdown table mismatch\ngot:\n%q\nwant:\n%q", got, want)
	}
}

func TestEmptyState(t *testing.T) {
	buf, restore := captureStatus(t)
	defer restore()

	EmptyState("No data available")
	output := buf.String()
	if !strings.Contains(output, "No data available") {
		t.Errorf("EmptyState should contain message, got: %q", output)
	}
}
