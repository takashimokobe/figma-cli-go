package utils

import (
	"io"
	"os"
)

var outputWriter io.Writer = os.Stdout
var statusWriter io.Writer = os.Stderr
var outputFile *os.File

// SetOutputFile sets the output destination to a file
func SetOutputFile(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	outputFile = file
	outputWriter = file
	return nil
}

// GetOutputWriter returns the current output writer
func GetOutputWriter() io.Writer {
	return outputWriter
}

// CloseOutputFile closes the output file if one was opened
func CloseOutputFile() error {
	if outputFile != nil {
		err := outputFile.Close()
		outputFile = nil
		outputWriter = os.Stdout
		return err
	}
	return nil
}

// ResetOutput resets output to stdout
func ResetOutput() {
	if outputFile != nil {
		outputFile.Close()
		outputFile = nil
	}
	outputWriter = os.Stdout
}
