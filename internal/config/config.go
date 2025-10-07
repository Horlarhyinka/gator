package config

import (
	"os"
	"fmt"
	"encoding/json"
	"path"
)

type Config struct{
	DbURL string `json:"db_url"`
	CurrentUsername string `json:"current_username"`
}

const configFileName = ".gatorconfig.json"

func Read()(Config, error){
	home, err := os.UserHomeDir(); if err != nil{
		return Config{}, fmt.Errorf("unable to get home directory:%w", err)
	}
	absPath := path.Join(home, configFileName)

	data, err := os.ReadFile(absPath); if err != nil{
		return Config{}, fmt.Errorf("error occured: %w", err)
	}
	var cfg Config
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return Config{}, fmt.Errorf("error occured: %w", err)
	}
	return cfg, nil
}

func (c Config)SetUser() error{
	data, err := json.Marshal(c); if err != nil{
		return fmt.Errorf("error getting json: %w", err)
	}
	home, err := os.UserHomeDir(); if err != nil{
		return fmt.Errorf("unable to get home directory:%w", err)
	}
	absPath := path.Join(home, configFileName)
	err = os.WriteFile(absPath, data, 0644); if err != nil{
		return fmt.Errorf("error writing to file path %s: %w", absPath, err)
	}
	return nil
}