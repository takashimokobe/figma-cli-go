package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Aliases struct {
	Aliases map[string]string `json:"aliases"`
}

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

	data, err := os.ReadFile(aliasesPath)
	if err != nil {
		if os.IsNotExist(err) {
			return &Aliases{Aliases: make(map[string]string)}, nil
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
	return SaveAliases(aliases)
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
	return SaveAliases(aliases)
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
