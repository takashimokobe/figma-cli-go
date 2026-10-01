package utils

import (
	"testing"
)

func TestExtractFileKey(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Figma design URL",
			input:    "https://www.figma.com/design/abc123/Name",
			expected: "abc123",
		},
		{
			name:     "Figma file URL",
			input:    "https://www.figma.com/file/xyz789/Project",
			expected: "xyz789",
		},
		{
			name:     "Figma.com design URL",
			input:    "https://figma.com/design/def456/Design",
			expected: "def456",
		},
		{
			name:     "Figma.com file URL",
			input:    "https://figma.com/file/ghi012/File",
			expected: "ghi012",
		},
		{
			name:     "URL with query params",
			input:    "https://www.figma.com/design/abc123/Name?node-id=1:2",
			expected: "abc123",
		},
		{
			name:     "URL with hash",
			input:    "https://www.figma.com/design/abc123/Name#node-id=1:2",
			expected: "abc123",
		},
		{
			name:     "Just the key",
			input:    "abc123",
			expected: "abc123",
		},
		{
			name:     "Invalid URL",
			input:    "not-a-url",
			expected: "not-a-url",
		},
		{
			name:     "Empty string",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExtractFileKey(tt.input)
			if result != tt.expected {
				t.Errorf("ExtractFileKey(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestExtractNodeID(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "copy link hyphen node-id",
			input:    "https://www.figma.com/design/abc123/Name?node-id=1-23",
			expected: "1:23",
		},
		{
			name:     "colon node-id",
			input:    "https://www.figma.com/design/abc123/Name?node-id=1:23",
			expected: "1:23",
		},
		{
			name:     "hash node-id",
			input:    "https://www.figma.com/design/abc123/Name#node-id=4-56",
			expected: "4:56",
		},
		{
			name:     "bare key has no node",
			input:    "abc123",
			expected: "",
		},
		{
			name:     "url without node-id",
			input:    "https://www.figma.com/design/abc123/Name",
			expected: "",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExtractNodeID(tt.input)
			if result != tt.expected {
				t.Errorf("ExtractNodeID(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}
