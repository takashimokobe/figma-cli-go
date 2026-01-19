package utils

import (
	"fmt"
	"io"
	"strings"
	"time"
)

// getWriter returns the output writer (file or stdout)
func getWriter() io.Writer {
	return outputWriter
}

const (
	// ANSI color codes
	ColorReset  = "\033[0m"
	ColorBold   = "\033[1m"
	ColorDim    = "\033[2m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
)

// color returns the color code if colors are enabled, empty string otherwise
func color(code string) string {
	if IsColorEnabled() {
		return code
	}
	return ""
}

// ColoredText wraps text with a color code
func coloredText(text, colorCode string) string {
	if IsColorEnabled() {
		return colorCode + text + ColorReset
	}
	return text
}

// Color helper functions for external use
func ColorRedText(text string) string     { return coloredText(text, ColorRed) }
func ColorGreenText(text string) string   { return coloredText(text, ColorGreen) }
func ColorYellowText(text string) string  { return coloredText(text, ColorYellow) }
func ColorBlueText(text string) string    { return coloredText(text, ColorBlue) }
func ColorMagentaText(text string) string { return coloredText(text, ColorPurple) }
func ColorCyanText(text string) string    { return coloredText(text, ColorCyan) }
func ColorWhiteText(text string) string   { return coloredText(text, ColorWhite) }
func ColorDimText(text string) string     { return coloredText(text, ColorDim) }

// Header prints a formatted section header
func Header(title string) {
	upperTitle := strings.ToUpper(title)
	fmt.Fprintf(getWriter(), "\n%s%s%s\n", color(ColorBold+ColorCyan), upperTitle, color(ColorReset))
}

// Section prints a subsection header
func Section(title string) {
	fmt.Fprintf(getWriter(), "\n%s%s%s\n", color(ColorBold), title, color(ColorReset))
}

// Label prints a formatted label-value pair
func Label(label, value string) {
	fmt.Fprintf(getWriter(), "%s%s:%s %s\n", color(ColorDim), label, color(ColorReset), value)
}

// KeyValue prints a key-value pair with consistent formatting
func KeyValue(key, value string) {
	fmt.Fprintf(getWriter(), "  %s%s:%s %s\n", color(ColorDim), key, color(ColorReset), value)
}

// Success prints a success message
func Success(message string) {
	fmt.Fprintf(getWriter(), "%s✓%s %s\n", color(ColorGreen), color(ColorReset), message)
}

// Error prints an error message
func Error(message string) {
	fmt.Fprintf(getWriter(), "%s✗%s %s\n", color(ColorRed), color(ColorReset), message)
}

// Info prints an info message
func Info(message string) {
	fmt.Fprintf(getWriter(), "%sℹ%s %s\n", color(ColorBlue), color(ColorReset), message)
}

// Warning prints a warning message
func Warning(message string) {
	fmt.Fprintf(getWriter(), "%s⚠%s %s\n", color(ColorYellow), color(ColorReset), message)
}

// Divider prints a visual divider
func Divider() {
	fmt.Fprintln(getWriter(), "---")
}

// FormatDate formats a date string for better readability
func FormatDate(dateStr string) string {
	if dateStr == "" {
		return "-"
	}

	// Try parsing common date formats
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05.000Z",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t.Format("Jan 2, 2006 3:04 PM")
		}
	}

	// If parsing fails, return original
	return dateStr
}

// Truncate truncates a string to a maximum length
func Truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// Column width settings - compact but readable
var tableColumnWidths []int
var markdownOutput bool

// SetMarkdownOutput enables or disables Markdown table format
func SetMarkdownOutput(enabled bool) {
	markdownOutput = enabled
}

// IsMarkdownOutput returns whether Markdown output is enabled
func IsMarkdownOutput() bool {
	return markdownOutput
}

// getColumnWidth returns appropriate width for a header type
func getColumnWidth(header string) int {
	switch header {
	case "Node ID", "ID":
		return 12
	case "Key", "File Key", "Project ID":
		return 28
	case "Name", "Component", "Style", "Variable", "File":
		return 32
	case "Type":
		return 10
	case "Description":
		return 40
	case "Image URL", "URL":
		return 60
	case "Week":
		return 12
	case "Value":
		return 32
	case "Web":
		return 48
	case "iOS", "Android":
		return 36
	default:
		width := len(header)
		if width < 10 {
			return 10
		}
		if width > 32 {
			return 32
		}
		return width
	}
}

// TableHeader prints a table header with column widths
func TableHeader(headers ...string) {
	// Calculate column widths
	tableColumnWidths = make([]int, len(headers))
	for i, h := range headers {
		tableColumnWidths[i] = getColumnWidth(h)
	}

	if markdownOutput {
		// Markdown table header
		fmt.Fprint(getWriter(), "|")
		for _, header := range headers {
			fmt.Fprintf(getWriter(), " %s |", header)
		}
		fmt.Fprintln(getWriter())
		// Separator line
		fmt.Fprint(getWriter(), "|")
		for range headers {
			fmt.Fprint(getWriter(), " --- |")
		}
		fmt.Fprintln(getWriter())
		return
	}

	fmt.Fprintln(getWriter())
	for i, header := range headers {
		if i > 0 {
			fmt.Fprint(getWriter(), " ")
		}
		fmt.Fprintf(getWriter(), "%s%-*s%s", color(ColorBold), tableColumnWidths[i], header, color(ColorReset))
	}
	fmt.Fprintln(getWriter())
}

// TableRow prints a table row with aligned columns
func TableRow(values ...string) {
	if markdownOutput {
		// Markdown table row
		fmt.Fprint(getWriter(), "|")
		for _, value := range values {
			// Escape pipe characters in values
			escaped := strings.ReplaceAll(value, "|", "\\|")
			fmt.Fprintf(getWriter(), " %s |", escaped)
		}
		fmt.Fprintln(getWriter())
		return
	}

	for i, value := range values {
		if i > 0 {
			fmt.Fprint(getWriter(), " ")
		}
		if i < len(tableColumnWidths) {
			width := tableColumnWidths[i]
			// Truncate if too long
			if len(value) > width {
				value = Truncate(value, width)
			}
			fmt.Fprintf(getWriter(), "%-*s", width, value)
		} else {
			fmt.Fprint(getWriter(), value)
		}
	}
	fmt.Fprintln(getWriter())
}

// EmptyState prints a message when there's no data
func EmptyState(message string) {
	fmt.Fprintf(getWriter(), "%s%s%s\n", color(ColorDim), message, color(ColorReset))
}
