package utils

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"golang.org/x/term"
)

var (
	spinnerEnabled = true
	colorEnabled   = true
	spinnerContext = context.Background()
)

func SetSpinnerContext(ctx context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	spinnerContext = ctx
}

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
	stopChan chan struct{}
	doneChan chan struct{}
	stopOnce sync.Once
}

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}

func IsStderrTerminal() bool {
	return isTerminal(os.Stderr)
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
		stopChan: make(chan struct{}),
		doneChan: make(chan struct{}),
	}
}

// Start starts the spinner animation
func (s *Spinner) Start() {
	if s == nil {
		return
	}

	go func() {
		defer close(s.doneChan)
		i := 0
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-s.stopChan:
				fmt.Fprint(os.Stderr, "\r\033[K")
				return
			case <-spinnerContext.Done():
				fmt.Fprint(os.Stderr, "\r\033[K")
				return
			case <-ticker.C:
				frame := s.frames[i%len(s.frames)]
				if colorEnabled {
					fmt.Fprintf(os.Stderr, "\r%s %s%s%s", frame, ColorCyan, s.message, ColorReset)
				} else {
					fmt.Fprintf(os.Stderr, "\r%s %s", frame, s.message)
				}
				i++
			}
		}
	}()
}

func (s *Spinner) stop() {
	s.stopOnce.Do(func() {
		close(s.stopChan)
	})
}

// Stop stops the spinner and prints a completion message
func (s *Spinner) Stop() {
	if s == nil {
		return
	}
	s.stop()
	<-s.doneChan
}

func (s *Spinner) StopWithError(message string) {
	if s == nil {
		return
	}

	s.stop()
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
