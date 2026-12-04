package database

import (
	"log"
	"os"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func seedPopularUsers(db *gorm.DB) {
	password := os.Getenv("AY_DEMO_PASSWORD")
	if password == "" {
		return
	}
	passwordHash := mustHashPassword(password)

	popularUsers := []domain.User{
		{
			ID:               uuid.New(),
			Username:         "techinfluencer",
			Bio:              "Tech influencer and startup advisor. Passionate about innovation and emerging technologies.",
			Email:            "tech.influencer@example.com",
			Name:             "Alex Tech",
			DateOfBirth:      &[]time.Time{time.Date(1988, 6, 15, 0, 0, 0, 0, time.UTC)}[0],
			Gender:           "Male",
			Password:         passwordHash,
			ProfilePicture:   "https://sucqtpsleoifqjpuwgok.supabase.co/storage/v1/object/public/users/alex_tech.jpg",
			Banner:           "https://picsum.photos/seed/alextech/800/200",
			SecurityQuestion: "What was your first pet's name?",
			SecurityAnswer:   "spike",
			FollowerCount:    985000,
			IsEmailVerified:  true,
			IsVerified:       true,
			IsPrivate:        false,
			IsBanned:         false,
			IsDeactivated:    false,
			IsSubscribe:      true,
			IsAdmin:          false,
			CreatedAt:        time.Now().AddDate(-3, -2, -5),
			UpdatedAt:        time.Now(),
		},
		{
			ID:               uuid.New(),
			Username:         "fitnesscoach24",
			Bio:              "Certified fitness trainer and nutritionist. Helping you achieve your health goals one step at a time.",
			Email:            "fitness.coach@example.com",
			Name:             "Sophia Fit",
			DateOfBirth:      &[]time.Time{time.Date(1992, 3, 10, 0, 0, 0, 0, time.UTC)}[0],
			Gender:           "Female",
			Password:         passwordHash,
			ProfilePicture:   "https://sucqtpsleoifqjpuwgok.supabase.co/storage/v1/object/public/users/sophia_fit.jpg",
			Banner:           "https://picsum.photos/seed/sophiafit/800/200",
			SecurityQuestion: "In what city were you born?",
			SecurityAnswer:   "chicago",
			FollowerCount:    765000,
			IsEmailVerified:  true,
			IsVerified:       true,
			IsPrivate:        false,
			IsBanned:         false,
			IsDeactivated:    false,
			IsSubscribe:      true,
			IsAdmin:          false,
			CreatedAt:        time.Now().AddDate(-2, -7, -15),
			UpdatedAt:        time.Now(),
		},
		{
			ID:               uuid.New(),
			Username:         "travelblogger",
			Bio:              "World traveler documenting adventures from 50+ countries. Tips, photography, and travel guides.",
			Email:            "travel.blogger@example.com",
			Name:             "Marco Journey",
			DateOfBirth:      &[]time.Time{time.Date(1990, 11, 22, 0, 0, 0, 0, time.UTC)}[0],
			Gender:           "Male",
			Password:         passwordHash,
			ProfilePicture:   "https://sucqtpsleoifqjpuwgok.supabase.co/storage/v1/object/public/users/marco_journey.jpg",
			Banner:           "https://picsum.photos/seed/marcojourney/800/200",
			SecurityQuestion: "What was your first car?",
			SecurityAnswer:   "toyota",
			FollowerCount:    623000,
			IsEmailVerified:  true,
			IsVerified:       true,
			IsPrivate:        false,
			IsBanned:         false,
			IsDeactivated:    false,
			IsSubscribe:      true,
			IsAdmin:          false,
			CreatedAt:        time.Now().AddDate(-2, -5, -20),
			UpdatedAt:        time.Now(),
		},
		{
			ID:               uuid.New(),
			Username:         "foodcritic",
			Bio:              "Culinary expert and food critic. Sharing honest reviews, recipes, and cooking tips.",
			Email:            "food.critic@example.com",
			Name:             "Julia Taste",
			DateOfBirth:      &[]time.Time{time.Date(1985, 8, 7, 0, 0, 0, 0, time.UTC)}[0],
			Gender:           "Female",
			Password:         passwordHash,
			ProfilePicture:   "https://sucqtpsleoifqjpuwgok.supabase.co/storage/v1/object/public/users/julia_taste.jpg",
			Banner:           "https://picsum.photos/seed/juliataste/800/200",
			SecurityQuestion: "What is your mother's maiden name?",
			SecurityAnswer:   "smith",
			FollowerCount:    542000,
			IsEmailVerified:  true,
			IsVerified:       true,
			IsPrivate:        false,
			IsBanned:         false,
			IsDeactivated:    false,
			IsSubscribe:      true,
			IsAdmin:          false,
			CreatedAt:        time.Now().AddDate(-1, -9, -12),
			UpdatedAt:        time.Now(),
		},
	}

	for _, user := range popularUsers {
		result := db.FirstOrCreate(&user, domain.User{Username: user.Username})
		if result.Error != nil {
			log.Printf("Error creating popular user %s: %v", user.Username, result.Error)
		} else {

			db.Model(&domain.User{}).
				Where("username = ?", user.Username).
				Update("follower_count", user.FollowerCount)
		}
	}

	log.Printf("Successfully seeded %d popular users", len(popularUsers))
}
