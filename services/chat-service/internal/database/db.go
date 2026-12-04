package database

import (
	"log"

	"github.com/Acad600-TPA/WEB-VM-242/services/chat-service/config"
	"github.com/Acad600-TPA/WEB-VM-242/services/chat-service/internal/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	var err error
	DB, err = gorm.Open(postgres.Open(config.DatabaseDSN), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connected successfully")

	if err := Migrate(DB); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
}

func AutoMigrate() error {
	return DB.AutoMigrate(
		&domain.Chat{},
		&domain.Message{},
		&domain.ChatParticipant{},
	)
}
