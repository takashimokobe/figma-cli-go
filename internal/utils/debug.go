package utils

import (
	"fmt"
	"os"
	"time"
)

var debugEnabled bool

// SetDebugEnabled enables or disables debug logging
func SetDebugEnabled(enabled bool) {
	debugEnabled = enabled
}

// IsDebugEnabled returns whether debug logging is enabled
func IsDebugEnabled() bool {
	return debugEnabled
}

// Debug prints a debug message to stderr if debug mode is enabled
func Debug(format string, args ...interface{}) {
	if !debugEnabled {
		return
	}
	timestamp := time.Now().Format("15:04:05.000")
	message := fmt.Sprintf(format, args...)
	fmt.Fprintf(os.Stderr, "[DEBUG %s] %s\n", timestamp, message)
}

// Debugf is an alias for Debug for consistency
func Debugf(format string, args ...interface{}) {
	Debug(format, args...)
}
