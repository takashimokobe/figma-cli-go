package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func isolatedHome(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv(TokenEnv, "")
	return tmpDir
}

func TestConfigSaveAndLoad(t *testing.T) {
	isolatedHome(t)
	apiKey := "test_api_key_12345"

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

	if config.Source != SourceFile {
		t.Errorf("Load() Source = %q, want %q", config.Source, SourceFile)
	}

	config2, err := Load()
	if err != nil {
		t.Fatalf("Second Load() failed: %v", err)
	}

	if config2.APIKey != apiKey {
		t.Errorf("Second Load() returned APIKey = %q, want %q", config2.APIKey, apiKey)
	}
}

func TestConfigLoadNotFound(t *testing.T) {
	isolatedHome(t)

	// Try to load non-existent config
	_, err := Load()
	if err == nil {
		t.Error("Load() should fail when config file doesn't exist")
	}
	if !errors.Is(err, ErrNotAuthenticated) {
		t.Errorf("Load() error = %v, want ErrNotAuthenticated", err)
	}
}

func TestConfigRemove(t *testing.T) {
	isolatedHome(t)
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
	isolatedHome(t)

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

func TestDirAndPath(t *testing.T) {
	tmpDir := isolatedHome(t)

	dir, err := Dir()
	if err != nil {
		t.Fatalf("Dir() failed: %v", err)
	}
	wantDir := filepath.Join(tmpDir, ".config", "fig")
	if dir != wantDir {
		t.Errorf("Dir() = %q, want %q", dir, wantDir)
	}

	path, err := Path()
	if err != nil {
		t.Fatalf("Path() failed: %v", err)
	}
	wantPath := filepath.Join(wantDir, "config.json")
	if path != wantPath {
		t.Errorf("Path() = %q, want %q", path, wantPath)
	}
}

func TestCacheDirUsesXDG(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", xdg)

	dir, err := CacheDir()
	if err != nil {
		t.Fatalf("CacheDir() failed: %v", err)
	}
	want := filepath.Join(xdg, "fig")
	if dir != want {
		t.Errorf("CacheDir() = %q, want %q", dir, want)
	}
}

func TestGetConfigPath(t *testing.T) {
	tmpDir := isolatedHome(t)

	path, err := getConfigPath()
	if err != nil {
		t.Fatalf("getConfigPath() failed: %v", err)
	}

	expectedPath := filepath.Join(tmpDir, ".config", "fig", "config.json")
	if path != expectedPath {
		t.Errorf("getConfigPath() = %q, want %q", path, expectedPath)
	}
}

func TestLoadPrefersEnvOverFile(t *testing.T) {
	isolatedHome(t)
	if err := Save("file_token_12345"); err != nil {
		t.Fatal(err)
	}
	t.Setenv(TokenEnv, "env_token_12345")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	if cfg.APIKey != "env_token_12345" {
		t.Errorf("APIKey = %q, want env token", cfg.APIKey)
	}
	if cfg.Source != SourceEnv {
		t.Errorf("Source = %q, want %q", cfg.Source, SourceEnv)
	}
}

func TestLoadUsesXDGConfigHome(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv(TokenEnv, "")

	if err := Save("xdg_token_12345"); err != nil {
		t.Fatal(err)
	}

	want := filepath.Join(xdg, "fig", "config.json")
	if _, err := os.Stat(want); err != nil {
		t.Fatalf("expected config at %s: %v", want, err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	if cfg.APIKey != "xdg_token_12345" {
		t.Errorf("APIKey = %q, want xdg token", cfg.APIKey)
	}
	if cfg.Path != want {
		t.Errorf("Path = %q, want %q", cfg.Path, want)
	}
}
