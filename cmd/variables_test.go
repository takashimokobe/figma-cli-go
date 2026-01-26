package cmd

import (
	"testing"
)

func TestToFloat(t *testing.T) {
	tests := []struct {
		name  string
		input interface{}
		want  float64
	}{
		{
			name:  "float64",
			input: float64(3.14),
			want:  3.14,
		},
		{
			name:  "float32",
			input: float32(2.5),
			want:  2.5,
		},
		{
			name:  "int",
			input: 42,
			want:  42.0,
		},
		{
			name:  "int64 (not supported, returns 0)",
			input: int64(100),
			want:  0.0, // toFloat doesn't handle int64
		},
		{
			name:  "string (invalid)",
			input: "not a number",
			want:  0.0,
		},
		{
			name:  "nil",
			input: nil,
			want:  0.0,
		},
		{
			name:  "bool (invalid)",
			input: true,
			want:  0.0,
		},
		{
			name:  "zero float64",
			input: float64(0),
			want:  0.0,
		},
		{
			name:  "negative float64",
			input: float64(-5.5),
			want:  -5.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toFloat(tt.input)
			if got != tt.want {
				t.Errorf("toFloat(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestCleanVariableName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "name with slash and prefix",
			input: "Neutral/NeutralA200",
			want:  "neutral/A200",
		},
		{
			name:  "name with slash no prefix",
			input: "Colors/Red",
			want:  "colors/Red",
		},
		{
			name:  "name without slash",
			input: "PrimaryColor",
			want:  "primarycolor",
		},
		{
			name:  "name with case difference",
			input: "NEUTRAL/neutralA200",
			want:  "neutral/A200",
		},
		{
			name:  "name with multiple slashes",
			input: "Tokens/Colors/Primary",
			want:  "tokens/Colors/Primary", // Only handles first slash
		},
		{
			name:  "empty string",
			input: "",
			want:  "",
		},
		{
			name:  "just folder name",
			input: "Colors/",
			want:  "colors/",
		},
		{
			name:  "folder name matches exactly",
			input: "Colors/Colors",
			want:  "colors/",
		},
		{
			name:  "folder name matches case-insensitive",
			input: "Colors/colors",
			want:  "colors/",
		},
		{
			name:  "long prefix match",
			input: "PrimaryColor/PrimaryColorValue",
			want:  "primarycolor/Value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cleanVariableName(tt.input)
			if got != tt.want {
				t.Errorf("cleanVariableName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestFormatVariableValue(t *testing.T) {
	tests := []struct {
		name          string
		valuesByMode  map[string]interface{}
		resolvedType  string
		variableNames map[string]string
		want          string
	}{
		{
			name:          "empty values",
			valuesByMode:  map[string]interface{}{},
			resolvedType:  "STRING",
			variableNames: map[string]string{},
			want:          "—",
		},
		{
			name:          "nil value",
			valuesByMode:  map[string]interface{}{"mode1": nil},
			resolvedType:  "STRING",
			variableNames: map[string]string{},
			want:          "—",
		},
		{
			name:          "boolean true",
			valuesByMode:  map[string]interface{}{"mode1": true},
			resolvedType:  "BOOLEAN",
			variableNames: map[string]string{},
			want:          "true",
		},
		{
			name:          "boolean false",
			valuesByMode:  map[string]interface{}{"mode1": false},
			resolvedType:  "BOOLEAN",
			variableNames: map[string]string{},
			want:          "false",
		},
		{
			name:          "float whole number",
			valuesByMode:  map[string]interface{}{"mode1": float64(42)},
			resolvedType:  "FLOAT",
			variableNames: map[string]string{},
			want:          "42",
		},
		{
			name:          "float decimal",
			valuesByMode:  map[string]interface{}{"mode1": float64(3.14159)},
			resolvedType:  "FLOAT",
			variableNames: map[string]string{},
			want:          "3.14",
		},
		{
			name:          "string short",
			valuesByMode:  map[string]interface{}{"mode1": "Hello"},
			resolvedType:  "STRING",
			variableNames: map[string]string{},
			want:          "Hello",
		},
		{
			name:          "string long",
			valuesByMode:  map[string]interface{}{"mode1": "This is a very long string that should be truncated"},
			resolvedType:  "STRING",
			variableNames: map[string]string{},
			want:          "This is a very long string ...", // Actual truncation is at 30 chars
		},
		{
			name: "color RGB",
			valuesByMode: map[string]interface{}{
				"mode1": map[string]interface{}{
					"r": 1.0,
					"g": 0.0,
					"b": 0.0,
				},
			},
			resolvedType:  "COLOR",
			variableNames: map[string]string{},
			want:          "#FF0000",
		},
		{
			name: "color RGBA",
			valuesByMode: map[string]interface{}{
				"mode1": map[string]interface{}{
					"r": 1.0,
					"g": 0.0,
					"b": 0.0,
					"a": 0.5,
				},
			},
			resolvedType:  "COLOR",
			variableNames: map[string]string{},
			want:          "rgba(255, 0, 0, 0.50)",
		},
		{
			name: "variable alias",
			valuesByMode: map[string]interface{}{
				"mode1": map[string]interface{}{
					"type": "VARIABLE_ALIAS",
					"id":   "var123",
				},
			},
			resolvedType: "COLOR",
			variableNames: map[string]string{
				"var123": "Primary/Color",
			},
			want: "→ primary/Color",
		},
		{
			name: "variable alias long name",
			valuesByMode: map[string]interface{}{
				"mode1": map[string]interface{}{
					"type": "VARIABLE_ALIAS",
					"id":   "var123",
				},
			},
			resolvedType: "COLOR",
			variableNames: map[string]string{
				"var123": "VeryLongVariableNameThatShouldBeTruncated",
			},
			want: "→ verylongvariablenameth...", // cleanVariableName lowercases, then truncates
		},
		{
			name: "variable alias external",
			valuesByMode: map[string]interface{}{
				"mode1": map[string]interface{}{
					"type": "VARIABLE_ALIAS",
					"id":   "external123",
				},
			},
			resolvedType:  "COLOR",
			variableNames: map[string]string{},
			want:          "(lib)",
		},
		{
			name:          "unknown type",
			valuesByMode:  map[string]interface{}{"mode1": "some value"},
			resolvedType:  "UNKNOWN",
			variableNames: map[string]string{},
			want:          "some value",
		},
		{
			name: "color with float values",
			valuesByMode: map[string]interface{}{
				"mode1": map[string]interface{}{
					"r": float32(0.5),
					"g": float32(0.5),
					"b": float32(0.5),
				},
			},
			resolvedType:  "COLOR",
			variableNames: map[string]string{},
			want:          "#7F7F7F", // 0.5 * 255 = 127.5, rounds to 127 = 0x7F
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatVariableValue(tt.valuesByMode, tt.resolvedType, tt.variableNames)
			if got != tt.want {
				t.Errorf("formatVariableValue() = %q, want %q", got, tt.want)
			}
		})
	}
}
