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
func KeyValue(key, value string) {
	fmt.Fprintf(getWriter(), "  %s%s:%s %s\n", color(ColorDim), key, color(ColorReset), value)
}

// Success prints a success message to stderr
func Success(message string) {
	fmt.Fprintf(statusWriter, "%s✓%s %s\n", color(ColorGreen), color(ColorReset), message)
}

// Error prints an error message to stderr
func Error(message string) {
	fmt.Fprintf(statusWriter, "%s✗%s %s\n", color(ColorRed), color(ColorReset), message)
}

// Info prints an info message to stderr
func Info(message string) {
	fmt.Fprintf(statusWriter, "%sℹ%s %s\n", color(ColorBlue), color(ColorReset), message)
}

// Warning prints a warning message to stderr
func Warning(message string) {
	fmt.Fprintf(statusWriter, "%s⚠%s %s\n", color(ColorYellow), color(ColorReset), message)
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

// Column width settings
var markdownOutput bool

const (
	tableColSep      = " "
	tableMinColWidth = 3
)

// SetMarkdownOutput enables or disables Markdown table format
func SetMarkdownOutput(enabled bool) {
	markdownOutput = enabled
}

// IsMarkdownOutput returns whether Markdown output is enabled
func IsMarkdownOutput() bool {
	return markdownOutput
}

// Table buffers rows, sizes columns from content, and clamps to a terminal width.
type Table struct {
	headers []string
	rows    [][]string
	width   int
}

// NewTable starts a table with the given headers.
func NewTable(headers ...string) *Table {
	return &Table{headers: headers}
}

// AddRow appends a row.
func (t *Table) AddRow(values ...string) *Table {
	t.rows = append(t.rows, values)
	return t
}

// SetWidth sets the clamp width. 0 uses the terminal (or no clamp off TTY); negative disables clamping.
func (t *Table) SetWidth(width int) *Table {
	t.width = width
	return t
}

func (t *Table) colCount() int {
	n := len(t.headers)
	for _, row := range t.rows {
		if len(row) > n {
			n = len(row)
		}
	}
	return n
}

func (t *Table) naturalWidths() []int {
	n := t.colCount()
	widths := make([]int, n)
	for i, h := range t.headers {
		if len(h) > widths[i] {
			widths[i] = len(h)
		}
	}
	for _, row := range t.rows {
		for i, cell := range row {
			if len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}
	return widths
}

func (t *Table) clampedWidths() []int {
	widths := t.naturalWidths()
	limit := t.width
	if limit == 0 {
		limit = outputTerminalWidth()
	}
	if limit <= 0 || len(widths) == 0 {
		return widths
	}

	total := len(widths) - 1
	if total < 0 {
		total = 0
	}
	for _, w := range widths {
		total += w
	}
	if total <= limit {
		return widths
	}

	flex := 0
	for i, w := range widths {
		if w >= widths[flex] {
			flex = i
		}
	}
	widths[flex] -= total - limit
	if widths[flex] < tableMinColWidth {
		widths[flex] = tableMinColWidth
	}
	return widths
}

func padTruncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if len(s) > width {
		s = Truncate(s, width)
	}
	if len(s) < width {
		return s + strings.Repeat(" ", width-len(s))
	}
	return s
}

func (t *Table) writeMarkdown(w io.Writer) {
	n := t.colCount()
	fmt.Fprint(w, "|")
	for i := 0; i < n; i++ {
		h := ""
		if i < len(t.headers) {
			h = t.headers[i]
		}
		fmt.Fprintf(w, " %s |", h)
	}
	fmt.Fprintln(w)
	fmt.Fprint(w, "|")
	for i := 0; i < n; i++ {
		fmt.Fprint(w, " --- |")
	}
	fmt.Fprintln(w)
	for _, row := range t.rows {
		fmt.Fprint(w, "|")
		for i := 0; i < n; i++ {
			cell := ""
			if i < len(row) {
				cell = strings.ReplaceAll(row[i], "|", "\\|")
			}
			fmt.Fprintf(w, " %s |", cell)
		}
		fmt.Fprintln(w)
	}
}

func (t *Table) writeTo(w io.Writer) {
	if markdownOutput {
		t.writeMarkdown(w)
		return
	}

	n := t.colCount()
	if n == 0 {
		return
	}
	widths := t.clampedWidths()

	fmt.Fprintln(w)
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Fprint(w, tableColSep)
		}
		h := ""
		if i < len(t.headers) {
			h = t.headers[i]
		}
		fmt.Fprintf(w, "%s%s%s", color(ColorBold), padTruncate(h, widths[i]), color(ColorReset))
	}
	fmt.Fprintln(w)

	for _, row := range t.rows {
		for i := 0; i < n; i++ {
			if i > 0 {
				fmt.Fprint(w, tableColSep)
			}
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			fmt.Fprint(w, padTruncate(cell, widths[i]))
		}
		fmt.Fprintln(w)
	}
}

// Render writes the table to the current output writer.
func (t *Table) Render() {
	t.writeTo(getWriter())
}

// String returns the table as text (no color unless color is enabled).
func (t *Table) String() string {
	var b strings.Builder
	t.writeTo(&b)
	return b.String()
}

// EmptyState prints a message when there's no data
func EmptyState(message string) {
	fmt.Fprintf(statusWriter, "%s%s%s\n", color(ColorDim), message, color(ColorReset))
}
