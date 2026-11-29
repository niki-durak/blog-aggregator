package config

import (
	"os"
	"path/filepath"
	"encoding/json"
)

type Config struct {
	DbURL string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func Read() (Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil{
		return Config{}, err
	}
	filePath := filepath.Join(homeDir, ".gatorconfig.json")
	file, err := os.ReadFile(filePath)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	err = json.Unmarshal(file, &cfg)
	if err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (cfg *Config) SetUser(userName string) error {
	cfg.CurrentUserName = userName
	return write(*cfg)
}

func write(cfg Config) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	homeDir, err := os.UserHomeDir()
	if err != nil{
		return err
	}
	filePath := filepath.Join(homeDir, ".gatorconfig.json")
	err = os.WriteFile(filePath, data, 0600)
	if err != nil {
		return err
	} 
	return nil
}