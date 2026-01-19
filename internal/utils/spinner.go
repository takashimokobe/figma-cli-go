package utils

import (
	"fmt"
	"os"
	"time"
)

var (
	spinnerEnabled = true
	colorEnabled   = true
)

// SetSpinnerEnabled enables or disables spinner animations
func SetSpinnerEnabled(enabled bool) {
	spinnerEnabled = enabled
}

// SetColorEnabled enables or disables color output
func SetColorEnabled(enabled bool) {
	colorEnabled = enabled
}

// IsColorEnabled returns whether colors are enabled
func IsColorEnabled() bool {
	return colorEnabled
}

// IsSpinnerEnabled returns whether spinners are enabled
func IsSpinnerEnabled() bool {
	return spinnerEnabled
}

// Spinner represents a loading spinner
type Spinner struct {
	frames   []string
	message  string
	stopChan chan bool
	doneChan chan bool
}

// NewSpinner creates a new spinner with a message
func NewSpinner(message string) *Spinner {
	if !spinnerEnabled {
		// If spinners are disabled, print to stderr (for JSON output compatibility)
		fmt.Fprint(os.Stderr, message+"... ")
		return nil
	}

	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	return &Spinner{
		frames:   frames,
		message:  message,
		stopChan: make(chan bool),
		doneChan: make(chan bool),
	}
}

// Start starts the spinner animation
func (s *Spinner) Start() {
	if s == nil {
		return
	}

	go func() {
		i := 0
		for {
			select {
			case <-s.stopChan:
				// Clear the line (output to stderr)
				fmt.Fprint(os.Stderr, "\r\033[K")
				s.doneChan <- true
				return
			default:
				frame := s.frames[i%len(s.frames)]
				if colorEnabled {
					fmt.Fprintf(os.Stderr, "\r%s %s%s%s", frame, ColorCyan, s.message, ColorReset)
				} else {
					fmt.Fprintf(os.Stderr, "\r%s %s", frame, s.message)
				}
				time.Sleep(100 * time.Millisecond)
				i++
			}
		}
	}()
}

// Stop stops the spinner and prints a completion message
func (s *Spinner) Stop() {
	if s == nil {
		// Output to stderr when spinners are disabled
		return
	}

	s.stopChan <- true
	<-s.doneChan
}

// StopWithSuccess stops the spinner and prints a success message
func (s *Spinner) StopWithSuccess(message string) {
	if s == nil {
		// Output to stderr when spinners are disabled
		if message != "" {
			fmt.Fprintln(os.Stderr, message)
		}
		return
	}

	s.stopChan <- true
	<-s.doneChan
	if message != "" {
		if colorEnabled {
			fmt.Fprintf(os.Stderr, "\r%s %s%s%s\n", "✓", ColorGreen, message, ColorReset)
		} else {
			fmt.Fprintf(os.Stderr, "\r✓ %s\n", message)
		}
	}
}

// StopWithError stops the spinner and prints an error message
func (s *Spinner) StopWithError(message string) {
	if s == nil {
		// Output to stderr when spinners are disabled
		if message != "" {
			fmt.Fprintln(os.Stderr, "error:", message)
		}
		return
	}

	s.stopChan <- true
	<-s.doneChan
	if message != "" {
		if colorEnabled {
			fmt.Fprintf(os.Stderr, "\r%s %s%s%s\n", "✗", ColorRed, message, ColorReset)
		} else {
			fmt.Fprintf(os.Stderr, "\r✗ %s\n", message)
		}
	}
}

// WithSpinner executes a function with a spinner
func WithSpinner(message string, fn func() error) error {
	spinner := NewSpinner(message)
	if spinner != nil {
		spinner.Start()
	}

	err := fn()

	if err != nil {
		if spinner != nil {
			spinner.StopWithError("")
		}
		return err
	}

	if spinner != nil {
		spinner.Stop()
	}
	return nil
}

// CheckColorSupport checks if colors should be enabled based on environment
func CheckColorSupport() bool {
	// Check NO_COLOR environment variable (standard)
	if os.Getenv("NO_COLOR") != "" {
		return false
	}

	// Check if output is a TTY
	fileInfo, err := os.Stdout.Stat()
	if err != nil {
		return false
	}

	// Check if it's a character device (terminal)
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}
