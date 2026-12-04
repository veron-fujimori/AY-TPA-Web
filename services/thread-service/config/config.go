package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseDSN   string
	ServerPort    string
	AppName       string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
}

func NewConfig() *Config {
	_ = godotenv.Load()

	redisAddr := getEnv("REDIS_ADDR", "")

	if redisAddr == "" {
		redisHost := getEnv("REDIS_HOST", "localhost")
		redisPort := getEnv("REDIS_PORT", "6379")
		redisAddr = redisHost + ":" + redisPort
	}

	return &Config{
		DatabaseDSN:   getEnvOrFatal("THREAD_DB_DSN"),
		ServerPort:    getEnv("GRPC_PORT", "50052"),
		AppName:       getEnv("APP_NAME", "AY Platform Thread Service"),
		RedisAddr:     redisAddr,
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvAsInt("REDIS_DB", 0),
	}
}

func getEnv(key, defaultValue string) string {
	value, exists := os.LookupEnv(key)
	if exists && value != "" {
		return value
	}
	log.Printf("INFO: Environment variable %s not set or empty, using default value: %s", key, defaultValue)
	return defaultValue
}

func getEnvOrFatal(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("FATAL: Required environment variable %s is not set.", key)
	}
	return value
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	valueInt, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("WARNING: Environment variable %s ('%s') is not a valid integer. Using default value %d. Error: %v", key, valueStr, defaultValue, err)
		return defaultValue
	}
	return valueInt
}
