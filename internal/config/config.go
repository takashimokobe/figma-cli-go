package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Config struct {
	APIKey string `json:"api_key"`
}

var (
	configCache     *Config
	configCacheLock sync.RWMutex
	configCachePath string
)

func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	configDir := filepath.Join(homeDir, ".config", "fig")
	return filepath.Join(configDir, "config.json"), nil
}

func Load() (*Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return nil, err
	}

	// Check cache first
	configCacheLock.RLock()
	if configCache != nil && configCachePath == configPath {
		cached := configCache
		configCacheLock.RUnlock()
		return cached, nil
	}
	configCacheLock.RUnlock()

	// Load from disk
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("config file not found. Run 'fig auth' to set your API key")
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if config.APIKey == "" {
		return nil, fmt.Errorf("API key not set. Run 'fig auth' to set your API key")
	}

	// Update cache
	configCacheLock.Lock()
	configCache = &config
	configCachePath = configPath
	configCacheLock.Unlock()

	return &config, nil
}

func Save(apiKey string) error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	config := Config{
		APIKey: apiKey,
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	// Update cache
	configCacheLock.Lock()
	configCache = &config
	configCachePath = configPath
	configCacheLock.Unlock()

	return nil
}

func Remove() error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	if err := os.Remove(configPath); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("no saved API key found")
		}
		return fmt.Errorf("failed to remove config file: %w", err)
	}

	// Clear cache
	configCacheLock.Lock()
	configCache = nil
	configCachePath = ""
	configCacheLock.Unlock()

	return nil
}

// ClearCache clears the config cache (useful for testing)
func ClearCache() {
	configCacheLock.Lock()
	configCache = nil
	configCachePath = ""
	configCacheLock.Unlock()
}

func Exists() bool {
	configPath, err := getConfigPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(configPath)
	return err == nil
}
