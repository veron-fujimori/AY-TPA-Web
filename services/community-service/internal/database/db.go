package database

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB(dsn string) (*gorm.DB, error) {

	logLevel := getLogLevel()

	log.Println("Connecting to database...")
	if dsn == "" {
		return nil, errors.New("DATABASE_DSN environment variable is required but not set")
	}

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logLevel,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})

	if err != nil {
		log.Printf("ERROR: Failed to connect to database: %v", err)
		return nil, fmt.Errorf("database connection failed: %w", err)
	}

	log.Println("Database connection successful (using default pool settings).")
	return db, nil
}

func getLogLevel() logger.LogLevel {
	envLogLevel := strings.ToUpper(os.Getenv("APP_LOG_LEVEL"))

	levels := map[string]logger.LogLevel{
		"DEBUG":   logger.Info,
		"INFO":    logger.Info,
		"WARN":    logger.Warn,
		"WARNING": logger.Warn,
		"ERROR":   logger.Error,
		"SILENT":  logger.Silent,
	}

	if level, exists := levels[envLogLevel]; exists {
		log.Printf("Using log level: %s", envLogLevel)
		return level
	}

	defaultLevel := logger.Info
	log.Printf("Invalid log level: %s, using default: INFO", envLogLevel)
	return defaultLevel
}
