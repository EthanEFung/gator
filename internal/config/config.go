package config

import (
	"encoding/json"
	"os"
	"path"
)

type Config struct {
	URL             string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func Read() (Config, error) {
	cfgPath, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, err
}

func (cfg *Config) SetUser(username string) error {
	cfgPath, err := getConfigFilePath()
	if err != nil {
		return err
	}
	cfg.CurrentUserName = username
	data, err := json.Marshal(*cfg)
	if err != nil {
		return err
	}
	os.WriteFile(cfgPath, data, 0644)
	return nil
}

func getConfigFilePath() (string, error) {
	home_path, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return path.Join(home_path, ".gatorconfig.json"), nil
}
