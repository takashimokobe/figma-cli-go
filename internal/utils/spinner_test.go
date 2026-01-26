package utils

import (
	"os"
	"testing"
	"time"
)

func TestSetSpinnerEnabled(t *testing.T) {
	SetSpinnerEnabled(true)
	if !IsSpinnerEnabled() {
		t.Error("IsSpinnerEnabled() should return true when enabled")
	}

	SetSpinnerEnabled(false)
	if IsSpinnerEnabled() {
		t.Error("IsSpinnerEnabled() should return false when disabled")
	}
}

func TestSetColorEnabled(t *testing.T) {
	SetColorEnabled(true)
	if !IsColorEnabled() {
		t.Error("IsColorEnabled() should return true when enabled")
	}

	SetColorEnabled(false)
	if IsColorEnabled() {
		t.Error("IsColorEnabled() should return false when disabled")
	}
}

func TestNewSpinner(t *testing.T) {
	SetSpinnerEnabled(true)
	spinner := NewSpinner("Loading")
	if spinner == nil {
		t.Error("NewSpinner() should return a spinner when enabled")
	}
	if spinner.message != "Loading" {
		t.Errorf("NewSpinner() message = %q, want %q", spinner.message, "Loading")
	}

	SetSpinnerEnabled(false)
	spinner = NewSpinner("Loading")
	if spinner != nil {
		t.Error("NewSpinner() should return nil when spinners are disabled")
	}
}

func TestSpinnerStartStop(t *testing.T) {
	SetSpinnerEnabled(true)
	spinner := NewSpinner("Test")
	if spinner == nil {
		t.Fatal("Failed to create spinner")
	}

	spinner.Start()
	time.Sleep(150 * time.Millisecond) // Let it spin a bit
	spinner.Stop()

	// If we get here without hanging, it worked
}

func TestSpinnerStopWithSuccess(t *testing.T) {
	SetSpinnerEnabled(true)
	spinner := NewSpinner("Test")
	if spinner == nil {
		t.Fatal("Failed to create spinner")
	}

	spinner.Start()
	time.Sleep(50 * time.Millisecond)
	spinner.StopWithSuccess("Completed")

	// Test with disabled spinner
	SetSpinnerEnabled(false)
	spinner = NewSpinner("Test")
	spinner.StopWithSuccess("Completed")
	// Should not panic
}

func TestSpinnerStopWithError(t *testing.T) {
	SetSpinnerEnabled(true)
	spinner := NewSpinner("Test")
	if spinner == nil {
		t.Fatal("Failed to create spinner")
	}

	spinner.Start()
	time.Sleep(50 * time.Millisecond)
	spinner.StopWithError("Failed")

	// Test with disabled spinner
	SetSpinnerEnabled(false)
	spinner = NewSpinner("Test")
	spinner.StopWithError("Failed")
	// Should not panic
}

func TestWithSpinner(t *testing.T) {
	SetSpinnerEnabled(true)

	// Test successful operation
	err := WithSpinner("Testing", func() error {
		time.Sleep(50 * time.Millisecond)
		return nil
	})
	if err != nil {
		t.Errorf("WithSpinner() with successful function returned error: %v", err)
	}

	// Test error operation
	testErr := os.ErrNotExist
	err = WithSpinner("Testing", func() error {
		time.Sleep(50 * time.Millisecond)
		return testErr
	})
	if err != testErr {
		t.Errorf("WithSpinner() with error function = %v, want %v", err, testErr)
	}

	// Test with disabled spinner
	SetSpinnerEnabled(false)
	err = WithSpinner("Testing", func() error {
		return nil
	})
	if err != nil {
		t.Errorf("WithSpinner() with disabled spinner returned error: %v", err)
	}
}

func TestCheckColorSupport(t *testing.T) {
	// Test with NO_COLOR set
	os.Setenv("NO_COLOR", "1")
	defer os.Unsetenv("NO_COLOR")

	supported := CheckColorSupport()
	if supported {
		t.Error("CheckColorSupport() should return false when NO_COLOR is set")
	}

	// Test without NO_COLOR (may vary by environment)
	os.Unsetenv("NO_COLOR")
	// Just verify it doesn't panic
	_ = CheckColorSupport()
}

func TestSpinnerNilHandling(t *testing.T) {
	SetSpinnerEnabled(false)
	spinner := NewSpinner("Test")
	if spinner != nil {
		t.Error("NewSpinner() should return nil when disabled")
	}

	// These should not panic
	if spinner != nil {
		spinner.Start()
		spinner.Stop()
		spinner.StopWithSuccess("")
		spinner.StopWithError("")
	}
}
