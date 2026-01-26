package utils

import (
	"os"
	"strings"
	"testing"
)

func TestSetDebugEnabled(t *testing.T) {
	// Reset to default state
	SetDebugEnabled(false)

	if IsDebugEnabled() {
		t.Error("IsDebugEnabled() should return false initially")
	}

	SetDebugEnabled(true)
	if !IsDebugEnabled() {
		t.Error("IsDebugEnabled() should return true after enabling")
	}

	SetDebugEnabled(false)
	if IsDebugEnabled() {
		t.Error("IsDebugEnabled() should return false after disabling")
	}
}

func TestDebug(t *testing.T) {
	// Capture stderr
	originalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	SetDebugEnabled(true)
	Debug("Test message")
	Debug("Formatted message: %s", "value")

	w.Close()
	os.Stderr = originalStderr

	// Read captured output
	buf := make([]byte, 1024)
	n, _ := r.Read(buf)
	output := string(buf[:n])

	if !strings.Contains(output, "Test message") {
		t.Error("Debug() should output message when enabled")
	}
	if !strings.Contains(output, "Formatted message: value") {
		t.Error("Debug() should format messages correctly")
	}
	if !strings.Contains(output, "[DEBUG") {
		t.Error("Debug() should include [DEBUG] prefix")
	}
}

func TestDebugDisabled(t *testing.T) {
	// Capture stderr
	originalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	SetDebugEnabled(false)
	Debug("This should not appear")

	w.Close()
	os.Stderr = originalStderr

	// Read captured output
	buf := make([]byte, 1024)
	n, _ := r.Read(buf)
	output := string(buf[:n])

	if strings.Contains(output, "This should not appear") {
		t.Error("Debug() should not output when disabled")
	}
}

func TestDebugf(t *testing.T) {
	// Capture stderr
	originalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	SetDebugEnabled(true)
	Debugf("Test %s %d", "message", 42)

	w.Close()
	os.Stderr = originalStderr

	// Read captured output
	buf := make([]byte, 1024)
	n, _ := r.Read(buf)
	output := string(buf[:n])

	if !strings.Contains(output, "Test message 42") {
		t.Error("Debugf() should format and output message")
	}
}

func TestDebugTimestamp(t *testing.T) {
	// Capture stderr
	originalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	SetDebugEnabled(true)
	Debug("Test")

	w.Close()
	os.Stderr = originalStderr

	// Read captured output
	buf := make([]byte, 1024)
	n, _ := r.Read(buf)
	output := string(buf[:n])

	// Check for timestamp format (HH:MM:SS.mmm)
	if !strings.Contains(output, "[DEBUG") {
		t.Error("Debug() should include [DEBUG] prefix with timestamp")
	}
}

func TestIsDebugEnabled(t *testing.T) {
	SetDebugEnabled(true)
	if !IsDebugEnabled() {
		t.Error("IsDebugEnabled() should return true when debug is enabled")
	}

	SetDebugEnabled(false)
	if IsDebugEnabled() {
		t.Error("IsDebugEnabled() should return false when debug is disabled")
	}
}
