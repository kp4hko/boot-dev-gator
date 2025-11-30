package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	DbUrl string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	fullPath := filepath.Join(homeDir, configFileName)
	return fullPath, nil
}

func Read() (Config, error) {
	var config Config
	
	pathToConfig, err := getConfigFilePath()
	if err != nil {
		return config, err
	}

	configFile, err := os.Open(pathToConfig)
	if err != nil {
		return config, err
	}
	defer configFile.Close()

	decoder := json.NewDecoder(configFile)
	err = decoder.Decode(&config)
	if err != nil {
		return config, err
	}
	return config, nil
}

func write(cfg Config) error {
	jsonData, err := json.MarshalIndent(cfg, "", "    ")
	if err != nil{
		return err
	}

	pathToConfig, err := getConfigFilePath()
	if err != nil {
		return err
	}

	err = os.WriteFile(pathToConfig, jsonData, 0600)
	if err != nil {
		return err
	}

	return nil
}

func (cfg *Config) SetUser(username string) error {
	cfg.CurrentUserName = username
	return write(*cfg)
}