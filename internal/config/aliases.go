package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Aliases struct {
	Aliases map[string]string `json:"aliases"`
}

var (
	aliasesCache     *Aliases
	aliasesCacheLock sync.RWMutex
	aliasesCachePath string
)

func getAliasesPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	configDir := filepath.Join(homeDir, ".config", "fig")
	return filepath.Join(configDir, "aliases.json"), nil
}

func LoadAliases() (*Aliases, error) {
	aliasesPath, err := getAliasesPath()
	if err != nil {
		return nil, err
	}

	// Check cache first
	aliasesCacheLock.RLock()
	if aliasesCache != nil && aliasesCachePath == aliasesPath {
		cached := aliasesCache
		aliasesCacheLock.RUnlock()
		return cached, nil
	}
	aliasesCacheLock.RUnlock()

	// Load from disk
	data, err := os.ReadFile(aliasesPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return empty aliases if file doesn't exist
			empty := &Aliases{Aliases: make(map[string]string)}
			// Cache empty aliases
			aliasesCacheLock.Lock()
			aliasesCache = empty
			aliasesCachePath = aliasesPath
			aliasesCacheLock.Unlock()
			return empty, nil
		}
		return nil, fmt.Errorf("failed to read aliases file: %w", err)
	}

	var aliases Aliases
	if err := json.Unmarshal(data, &aliases); err != nil {
		return nil, fmt.Errorf("failed to parse aliases file: %w", err)
	}

	if aliases.Aliases == nil {
		aliases.Aliases = make(map[string]string)
	}

	// Update cache
	aliasesCacheLock.Lock()
	aliasesCache = &aliases
	aliasesCachePath = aliasesPath
	aliasesCacheLock.Unlock()

	return &aliases, nil
}

func SaveAliases(aliases *Aliases) error {
	aliasesPath, err := getAliasesPath()
	if err != nil {
		return err
	}

	configDir := filepath.Dir(aliasesPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := json.MarshalIndent(aliases, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal aliases: %w", err)
	}

	if err := os.WriteFile(aliasesPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write aliases file: %w", err)
	}

	return nil
}

func SetAlias(name, url string) error {
	aliases, err := LoadAliases()
	if err != nil {
		return err
	}

	if aliases.Aliases == nil {
		aliases.Aliases = make(map[string]string)
	}

	aliases.Aliases[name] = url
	err = SaveAliases(aliases)
	if err == nil {
		// Invalidate cache to force reload
		aliasesCacheLock.Lock()
		aliasesCache = nil
		aliasesCacheLock.Unlock()
	}
	return err
}

func GetAlias(name string) (string, bool) {
	aliases, err := LoadAliases()
	if err != nil {
		return "", false
	}

	url, exists := aliases.Aliases[name]
	return url, exists
}

func DeleteAlias(name string) error {
	aliases, err := LoadAliases()
	if err != nil {
		return err
	}

	if aliases.Aliases == nil {
		return fmt.Errorf("alias '%s' not found", name)
	}

	if _, exists := aliases.Aliases[name]; !exists {
		return fmt.Errorf("alias '%s' not found", name)
	}

	delete(aliases.Aliases, name)
	err = SaveAliases(aliases)
	if err == nil {
		// Invalidate cache to force reload
		aliasesCacheLock.Lock()
		aliasesCache = nil
		aliasesCacheLock.Unlock()
	}
	return err
}

func ListAliases() (map[string]string, error) {
	aliases, err := LoadAliases()
	if err != nil {
		return nil, err
	}

	if aliases.Aliases == nil {
		return make(map[string]string), nil
	}

	return aliases.Aliases, nil
}
