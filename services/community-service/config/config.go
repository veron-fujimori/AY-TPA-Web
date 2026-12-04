package config

import (
	"log"
	"os"
	"strconv"
)

type Config struct {
	ServerPort  string
	DatabaseDSN string
	AppLogLevel string
}

func NewConfig() *Config {
	log.Println("[Config - CommunitySvc] Loading configuration...")
	cfg := &Config{}
	cfg.ServerPort = getEnv("GRPC_PORT", "9004")
	cfg.DatabaseDSN = getEnvOrFatal("DATABASE_DSN")
	cfg.AppLogLevel = getEnv("APP_LOG_LEVEL", "INFO")

	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvOrFatal(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("FATAL: Required environment variable %s is not set", key)
	}
	return value
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("WARNING: Invalid integer value for %s: %s. Using default: %d", key, valueStr, defaultValue)
		return defaultValue
	}
	return value
}
