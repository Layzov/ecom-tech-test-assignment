package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

type Config struct {
	Env         string `json:"env" env-default:"local"`
	StoragePath string `json:"storage_path" env-required:"true"`
	HTTPServer  `json:"http_server"`
}

type HTTPServer struct {
	Address         string `json:"address"`
	Timeout         string `json:"timeout"`
	IdleTimeout     string `json:"idle_timeout"`
	ShutdownTimeout string `json:"shutdown_timeout"`
}

func MustLoad() *Config {
	var cfg Config

	configPath := filepath.Join("cmd", "app", "config", "config.json")

	file, err := os.Open(configPath)
	if err != nil {
		log.Fatalf("Failed to open config file %s: %v", configPath, err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)

	if err := decoder.Decode(&cfg); err != nil {
		log.Fatalf("Failed to decode config: %v", err)
	}

	return &cfg
}