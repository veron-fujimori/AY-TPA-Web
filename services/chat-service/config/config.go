package config

import (
	"log"
	"os"
)

var (
	GRPCPort      string
	DatabaseDSN   string
	RedisHost     string
	RedisPort     string
	AppName       string
	WebSocketPort string
)

func LoadConfig() {
	GRPCPort = getEnv("GRPC_PORT", "50053")
	DatabaseDSN = getEnv("CHAT_DB_DSN", "host=localhost user=postgres password=password dbname=chat_db port=5432 sslmode=disable TimeZone=Asia/Jakarta")
	RedisHost = getEnv("REDIS_HOST", "localhost")
	RedisPort = getEnv("REDIS_PORT", "6379")
	AppName = getEnv("APP_NAME", "Chat Service")
	WebSocketPort = getEnv("WEBSOCKET_PORT", "8080")

	log.Printf("Config loaded: GRPC_PORT=%s, WEBSOCKET_PORT=%s", GRPCPort, WebSocketPort)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
