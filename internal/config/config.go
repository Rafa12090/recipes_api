package config

import "os"

type Config struct {
	Port    string
	AppName string
	AppEnv  string
	APIKey  string
}

func Load() *Config {
	return &Config{
		Port:    getEnv("PORT", "3000"),
		AppName: getEnv("APP_NAME", "Recipes API"),
		AppEnv:  getEnv("APP_ENV", "development"),
		APIKey:  getEnv("API_KEY", "default-api-key"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
