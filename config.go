package main

import (
	"encoding/json"
	"os"
)

// loadConfig loads configuration from file
func loadConfig() Config {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return Config{}
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}
	}
	return cfg
}

// saveConfig saves configuration to file
func saveConfig(cfg Config) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(configFile, data, 0644)
}
