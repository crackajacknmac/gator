package config

import (
	"fmt"
	"encoding/json"
	"path/filepath"
	"os"
)

type Config struct {
	DbUrl string			`json:"db_url"`
	CurrentUserName string	`json:"current_user_name"`
}

func getConfigFilePath() (string, error) {
        homeDir, err := os.UserHomeDir()
        if err != nil {
                return "", fmt.Errorf("directory not found: %w", err)
                }
        path := filepath.Join(homeDir, ".gatorconfig.json")
	return path, nil
}


func Read() (fig Config, err error) {
	path, err := getConfigFilePath()
	if err != nil {
		return Config{}, fmt.Errorf("filepath not found: %w", err)
		}
	body, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("unable to read data: %w", err)
		}
	homeData := Config{}
	err = json.Unmarshal(body, &homeData)
		if err != nil {
			return Config{}, fmt.Errorf("unable to decode config JSON: %w", err)
			}
	return homeData, nil
}

func (c *Config) SetUser(username string) error {
	c.CurrentUserName = username
	configFile, configError := getConfigFilePath()
	if configError != nil {
		return fmt.Errorf("directory not found: %w", configError)
		}
	updatedConfig, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("unable to update file: %w", err)
		}
	writeError := os.WriteFile(configFile, updatedConfig, 0600)
		if writeError != nil {
			return fmt.Errorf("unable to update config: %w", writeError)
		}
	return nil
}
