package config

import "os"

type Config struct {
	ServerPort   string
	DatabasePath string
	SessionKey   string
}

func Load() *Config {
	return &Config{
		ServerPort:   getEnv("SERVER_PORT", "8080"),
		DatabasePath: getEnv("DB_PATH", "./data/orchestrator.db"),
		SessionKey:   getEnv("SESSION_KEY", "container-orchestrator-secret-key-2024"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}