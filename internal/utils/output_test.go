package utils

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetOutputFile(t *testing.T) {
	// Reset to stdout first
	ResetOutput()

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test_output.txt")

	err := SetOutputFile(testFile)
	if err != nil {
		t.Fatalf("SetOutputFile() failed: %v", err)
	}

	// Write something
	GetOutputWriter().Write([]byte("test output"))

	// Close and verify
	err = CloseOutputFile()
	if err != nil {
		t.Fatalf("CloseOutputFile() failed: %v", err)
	}

	// Read back
	data, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	if string(data) != "test output" {
		t.Errorf("Output file content = %q, want %q", string(data), "test output")
	}

	// Verify reset to stdout
	if outputWriter != os.Stdout {
		t.Error("Output should be reset to stdout after CloseOutputFile")
	}
}

func TestGetOutputWriter(t *testing.T) {
	ResetOutput()

	writer := GetOutputWriter()
	if writer != os.Stdout {
		t.Errorf("GetOutputWriter() = %v, want os.Stdout", writer)
	}

	// Set to file and check
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	err := SetOutputFile(testFile)
	if err != nil {
		t.Fatalf("SetOutputFile() failed: %v", err)
	}

	writer = GetOutputWriter()
	if writer == os.Stdout {
		t.Error("GetOutputWriter() should return file writer after SetOutputFile")
	}

	CloseOutputFile()
}

func TestCloseOutputFile(t *testing.T) {
	ResetOutput()

	// Close when no file is open (should not error)
	err := CloseOutputFile()
	if err != nil {
		t.Errorf("CloseOutputFile() with no file should not error, got: %v", err)
	}

	// Open a file and close it
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	err = SetOutputFile(testFile)
	if err != nil {
		t.Fatalf("SetOutputFile() failed: %v", err)
	}

	err = CloseOutputFile()
	if err != nil {
		t.Errorf("CloseOutputFile() failed: %v", err)
	}

	// Verify file was closed
	if outputFile != nil {
		t.Error("outputFile should be nil after CloseOutputFile")
	}

	if outputWriter != os.Stdout {
		t.Error("outputWriter should be os.Stdout after CloseOutputFile")
	}
}

func TestResetOutput(t *testing.T) {
	ResetOutput()

	// Set to file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	err := SetOutputFile(testFile)
	if err != nil {
		t.Fatalf("SetOutputFile() failed: %v", err)
	}

	// Reset
	ResetOutput()

	if outputFile != nil {
		t.Error("outputFile should be nil after ResetOutput")
	}

	if outputWriter != os.Stdout {
		t.Error("outputWriter should be os.Stdout after ResetOutput")
	}
}

func TestSetOutputFileError(t *testing.T) {
	ResetOutput()

	// Try to write to a non-existent directory (should fail)
	invalidPath := "/nonexistent/directory/file.txt"
	err := SetOutputFile(invalidPath)
	if err == nil {
		t.Error("SetOutputFile() should fail for invalid path")
		// Clean up if it somehow succeeded
		CloseOutputFile()
	}

	// Verify still using stdout
	if outputWriter != os.Stdout {
		t.Error("Output should remain stdout after failed SetOutputFile")
	}
}

func TestMultipleFileOperations(t *testing.T) {
	ResetOutput()

	tmpDir := t.TempDir()

	// Open first file
	file1 := filepath.Join(tmpDir, "file1.txt")
	err := SetOutputFile(file1)
	if err != nil {
		t.Fatalf("SetOutputFile(file1) failed: %v", err)
	}
	GetOutputWriter().Write([]byte("file1 content"))
	CloseOutputFile()

	// Open second file
	file2 := filepath.Join(tmpDir, "file2.txt")
	err = SetOutputFile(file2)
	if err != nil {
		t.Fatalf("SetOutputFile(file2) failed: %v", err)
	}
	GetOutputWriter().Write([]byte("file2 content"))
	CloseOutputFile()

	// Verify both files
	data1, _ := os.ReadFile(file1)
	data2, _ := os.ReadFile(file2)

	if string(data1) != "file1 content" {
		t.Errorf("file1 content = %q, want %q", string(data1), "file1 content")
	}
	if string(data2) != "file2 content" {
		t.Errorf("file2 content = %q, want %q", string(data2), "file2 content")
	}
}

func TestOutputFileWithFormatting(t *testing.T) {
	ResetOutput()

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "formatted.txt")
	err := SetOutputFile(testFile)
	if err != nil {
		t.Fatalf("SetOutputFile() failed: %v", err)
	}
	defer CloseOutputFile()

	// Use formatting functions
	Header("Test Header")
	KeyValue("Key", "Value")
	Success("Done")

	CloseOutputFile()

	// Read and verify
	data, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "TEST HEADER") {
		t.Error("Output file should contain header")
	}
	if !strings.Contains(content, "Key") || !strings.Contains(content, "Value") {
		t.Error("Output file should contain key-value pair")
	}
	if !strings.Contains(content, "Done") {
		t.Error("Output file should contain success message")
	}
}
