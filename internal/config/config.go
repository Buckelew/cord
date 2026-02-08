package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	Token string `json:"token"`
}

func getConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cord", "config.json")
}

func LoadConfig() (*Config, error) {
	data, err := os.ReadFile(getConfigPath())
	if os.IsNotExist(err) {
		return &Config{}, nil
	}
	if err != nil {
		return &Config{}, err
	}
	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return &Config{}, err
	}
	return &config, nil
}

func SaveConfig(config *Config) error {
	path := getConfigPath()
	os.MkdirAll(filepath.Dir(path), 0755)
	configStr, err := json.Marshal(config)
	if err != nil {
		return err
	}
	err = os.WriteFile(path, configStr, 0600)
	if err != nil {
		return err
	}
	return nil
}

func SaveToken(token string) error {
	config, err := LoadConfig()
	if err != nil {
		return err
	}

	config.Token = token
	err = SaveConfig(config)

	return err
}

func GetToken() (string, error) {
	config, err := LoadConfig()
	if err != nil {
		return "", err
	}

	return config.Token, nil
}
