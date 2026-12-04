package database

import (
	"log"

	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/internal/domain"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	log.Println("Starting thread-service database migration...")

	err := db.Migrator().DropTable(
		"thread_categories",
		&domain.ThreadHashtag{},
		&domain.PollVote{},
		&domain.ThreadInteraction{},
		&domain.UserPinnedThread{},
		&domain.Poll{},
		&domain.Thread{},
		&domain.Hashtag{},
		&domain.Category{},
	)
	if err != nil {
		log.Printf("Drop tables failed: %v", err)
		return err
	}
	log.Println("Successfully dropped all thread-service tables")

	err = db.AutoMigrate(
		&domain.Category{},
		&domain.Hashtag{},
		&domain.Thread{},
		&domain.Poll{},
		&domain.ThreadInteraction{},
		&domain.UserPinnedThread{},
		&domain.PollVote{},
		&domain.ThreadHashtag{},
	)

	if err != nil {
		log.Printf("AutoMigrate failed: %v", err)
		return err
	}

	log.Println("Database migration successful.")
	return nil
}
