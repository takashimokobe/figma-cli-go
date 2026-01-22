package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigSaveAndLoad(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()
	originalHome := os.Getenv("HOME")

	// Override HOME for this test
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	// Clear cache before test
	ClearCache()

	apiKey := "test_api_key_12345"

	// Test Save
	err := Save(apiKey)
	if err != nil {
		t.Fatalf("Save() failed: %v", err)
	}

	// Verify file exists
	configPath, err := getConfigPath()
	if err != nil {
		t.Fatalf("getConfigPath() failed: %v", err)
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Fatalf("Config file was not created at %s", configPath)
	}

	// Test Load
	config, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if config.APIKey != apiKey {
		t.Errorf("Load() returned APIKey = %q, want %q", config.APIKey, apiKey)
	}

	// Test cache - second load should use cache
	config2, err := Load()
	if err != nil {
		t.Fatalf("Second Load() failed: %v", err)
	}

	if config2.APIKey != apiKey {
		t.Errorf("Cached Load() returned APIKey = %q, want %q", config2.APIKey, apiKey)
	}
}

func TestConfigLoadNotFound(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()
	originalHome := os.Getenv("HOME")

	// Override HOME for this test
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	// Clear cache before test
	ClearCache()

	// Try to load non-existent config
	_, err := Load()
	if err == nil {
		t.Error("Load() should fail when config file doesn't exist")
	}
}

func TestConfigRemove(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()
	originalHome := os.Getenv("HOME")

	// Override HOME for this test
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	// Clear cache before test
	ClearCache()

	apiKey := "test_api_key_12345"

	// Save config first
	err := Save(apiKey)
	if err != nil {
		t.Fatalf("Save() failed: %v", err)
	}

	// Verify it exists
	if !Exists() {
		t.Error("Config should exist after Save()")
	}

	// Remove config
	err = Remove()
	if err != nil {
		t.Fatalf("Remove() failed: %v", err)
	}

	// Verify it's gone
	if Exists() {
		t.Error("Config should not exist after Remove()")
	}

	// Try to remove again - should fail
	err = Remove()
	if err == nil {
		t.Error("Remove() should fail when config doesn't exist")
	}
}

func TestConfigExists(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()
	originalHome := os.Getenv("HOME")

	// Override HOME for this test
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	// Clear cache before test
	ClearCache()

	// Should not exist initially
	if Exists() {
		t.Error("Config should not exist initially")
	}

	// Save config
	err := Save("test_key")
	if err != nil {
		t.Fatalf("Save() failed: %v", err)
	}

	// Should exist now
	if !Exists() {
		t.Error("Config should exist after Save()")
	}
}

func TestGetConfigPath(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()
	originalHome := os.Getenv("HOME")

	// Override HOME for this test
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	path, err := getConfigPath()
	if err != nil {
		t.Fatalf("getConfigPath() failed: %v", err)
	}

	expectedPath := filepath.Join(tmpDir, ".config", "fig", "config.json")
	if path != expectedPath {
		t.Errorf("getConfigPath() = %q, want %q", path, expectedPath)
	}
}
