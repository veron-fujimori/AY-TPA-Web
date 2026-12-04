package database

import (
	"log"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/internal/domain"
	"gorm.io/gorm"
)

func seedTrendingHashtags(db *gorm.DB) {

	hashtags := []domain.Hashtag{
		{
			Tag:         "technology",
			ThreadCount: 0,
			LastUsedAt:  time.Now().Add(-1 * time.Hour),
		},
		{
			Tag:         "Programming",
			ThreadCount: 0,
			LastUsedAt:  time.Now().Add(-2 * time.Hour),
		},
		{
			Tag:         "WebDev",
			ThreadCount: 0,
			LastUsedAt:  time.Now().Add(-3 * time.Hour),
		},
		{
			Tag:         "Innovation",
			ThreadCount: 0,
			LastUsedAt:  time.Now().Add(-4 * time.Hour),
		},
		{
			Tag:         "AI",
			ThreadCount: 0,
			LastUsedAt:  time.Now().Add(-5 * time.Hour),
		},
		{
			Tag:         "MachineLearning",
			ThreadCount: 0,
			LastUsedAt:  time.Now().Add(-6 * time.Hour),
		},
		{
			Tag:         "CloudComputing",
			ThreadCount: 0,
			LastUsedAt:  time.Now().Add(-7 * time.Hour),
		},
		{
			Tag:         "DataScience",
			ThreadCount: 0,
			LastUsedAt:  time.Now().Add(-8 * time.Hour),
		},
		{
			Tag:         "Cybersecurity",
			ThreadCount: 0,
			LastUsedAt:  time.Now().Add(-9 * time.Hour),
		}, {
			Tag:         "IoT",
			ThreadCount: 0,
			LastUsedAt:  time.Now().Add(-10 * time.Hour),
		},
		{
			Tag:         "TechTalk",
			ThreadCount: 0,
			LastUsedAt:  time.Now().Add(-3 * time.Hour),
		},
		{
			Tag:         "SocialMedia",
			ThreadCount: 0,
			LastUsedAt:  time.Now().Add(-5 * time.Hour),
		},
		{
			Tag:         "DigitalMarketing",
			ThreadCount: 0,
			LastUsedAt:  time.Now().Add(-4 * time.Hour),
		},
		{
			Tag:         "BusinessTips",
			ThreadCount: 0,
			LastUsedAt:  time.Now().Add(-6 * time.Hour),
		},
	}

	for _, hashtag := range hashtags {
		result := db.FirstOrCreate(&hashtag, domain.Hashtag{Tag: hashtag.Tag})
		if result.Error != nil {
			log.Printf("Error creating hashtag %s: %v", hashtag.Tag, result.Error)
		} else {

			db.Model(&domain.Hashtag{}).
				Where("tag = ?", hashtag.Tag).
				Updates(map[string]interface{}{
					"thread_count": hashtag.ThreadCount,
					"last_used_at": hashtag.LastUsedAt,
				})
		}
	}

	log.Printf("Successfully seeded %d trending hashtags", len(hashtags))
}
