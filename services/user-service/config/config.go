package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServerPort       string
	JWTSecret        string
	AccessTokenExp   time.Duration
	RefreshTokenExp  time.Duration
	AppName          string
	DatabaseDSN      string
	Email            EmailConfig
	Redis            RedisConfig
	Frontend         FrontendConfig
	NIKEncryptionKey string
	AppLogLevel      string
}

type EmailConfig struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SenderEmail  string
	SenderName   string
}
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}
type FrontendConfig struct {
	BaseURL  string
	LoginURL string
}

func NewConfig() *Config {
	log.Println("[Config - UserSvc] Loading configuration...")
	cfg := &Config{}

	cfg.ServerPort = getEnv("GRPC_PORT", "9002")
	cfg.AppName = getEnv("APP_NAME", "AY Platform")

	cfg.JWTSecret = getEnvOrFatal("JWT_SECRET")
	cfg.AccessTokenExp = time.Duration(getEnvAsInt("ACCESS_TOKEN_EXP_SECONDS", 36000)) * time.Second
	cfg.RefreshTokenExp = time.Duration(getEnvAsInt("REFRESH_TOKEN_EXP_SECONDS", 604800)) * time.Second

	cfg.DatabaseDSN = getEnvOrFatal("DATABASE_DSN")

	cfg.Email.SMTPHost = getEnv("EMAIL_SMTP_HOST", "")
	cfg.Email.SMTPPort = getEnvAsInt("EMAIL_SMTP_PORT", 587)
	cfg.Email.SMTPUsername = getEnv("EMAIL_SMTP_USERNAME", "")
	cfg.Email.SMTPPassword = getEnv("EMAIL_SMTP_PASSWORD", "")
	cfg.Email.SenderEmail = getEnv("EMAIL_SENDER_EMAIL", cfg.Email.SMTPUsername)
	cfg.Email.SenderName = getEnv("EMAIL_SENDER_NAME", cfg.AppName)

	if cfg.Email.SMTPHost == "" {
		log.Println("INFO: Email service potentially disabled (EMAIL_SMTP_HOST not set).")
	} else if cfg.Email.SMTPUsername != "" && cfg.Email.SMTPPassword == "" {
		log.Println("WARNING: Email SMTP username is set, but EMAIL_SMTP_PASSWORD is not. Authentication might fail.")
	}

	redisHost := getEnv("REDIS_HOST", "localhost")
	redisPort := getEnv("REDIS_PORT", "6379")
	cfg.Redis.Addr = redisHost + ":" + redisPort
	cfg.Redis.Password = getEnv("REDIS_PASSWORD", "")
	cfg.Redis.DB = getEnvAsInt("REDIS_DB", 0)

	cfg.Frontend.BaseURL = getEnv("FRONTEND_BASE_URL", "http://localhost:80")
	cfg.Frontend.LoginURL = getEnv("FRONTEND_LOGIN_URL", "/login")

	cfg.NIKEncryptionKey = os.Getenv("NIK_ENCRYPTION_KEY")
	cfg.AppLogLevel = os.Getenv("APP_LOG_LEVEL")

	return cfg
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
