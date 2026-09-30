package utils

import (
	"fmt"
	"os"
	"time"

	"golang.org/x/term"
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

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}

// NewSpinner creates a new spinner with a message
func NewSpinner(message string) *Spinner {
	if !spinnerEnabled {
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
		return
	}

	s.stopChan <- true
	<-s.doneChan
}

func (s *Spinner) StopWithError(message string) {
	if s == nil {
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

// CheckColorSupport checks if colors should be enabled for the current output writer
func CheckColorSupport() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	f, ok := outputWriter.(*os.File)
	if !ok {
		return false
	}
	return isTerminal(f)
}

func outputTerminalWidth() int {
	f, ok := outputWriter.(*os.File)
	if !ok || !isTerminal(f) {
		return 0
	}
	w, _, err := term.GetSize(int(f.Fd()))
	if err != nil || w <= 0 {
		return 80
	}
	return w
}

// CheckSpinnerSupport reports whether stderr is a TTY that can show a spinner
func CheckSpinnerSupport() bool {
	return isTerminal(os.Stderr)
}
