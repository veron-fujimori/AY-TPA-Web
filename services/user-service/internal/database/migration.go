package database

import (
	"errors"
	"fmt"
	"log"

	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/domain"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	log.Println("Starting user-service database migration...")
	if db == nil {
		return errors.New("cannot migrate nil database connection")
	}

	err := db.Migrator().DropTable(
		&domain.UserReport{},
		&domain.UserBlock{},
		&domain.Follow{},
		&domain.PremiumVerificationRequest{},
		&domain.User{},
	)
	if err != nil {
		log.Printf("Drop tables failed: %v", err)
		return err
	}
	log.Println("Successfully dropped all user-service tables")

	err = db.AutoMigrate(
		&domain.User{},
		&domain.PremiumVerificationRequest{},
		&domain.Follow{},
		&domain.UserBlock{},
		&domain.UserReport{},
	)

	if err != nil {
		log.Printf("ERROR: Database auto-migration failed: %v", err)
		return fmt.Errorf("database migration failed: %w", err)
	}
	log.Println("Database auto-migration completed.")
	return nil
}
