package database

import (
	"encoding/json"
	"log"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/community-service/internal/domain"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) {
	log.Println("Starting Community Service seeding...")

	// Seed community categories first
	seedCommunityCategories(db)

	// Seed communities with category references
	seedCommunitiesWithCategories(db)

	// Seed community members
	seedCommunityMembers(db)

	log.Println("Community Service seeding completed!")
}

// seedCommunitiesWithCategories creates initial communities with proper category references
func seedCommunitiesWithCategories(db *gorm.DB) {
	log.Println("Seeding communities...")

	rulesStringToJSON := func(rules string) datatypes.JSON {
		ruleSlice := []string{}
		if rules != "" {
			parts := []string{}
			current := ""
			for _, char := range rules {
				if char == '.' {
					if current != "" {
						parts = append(parts, current+".")
						current = ""
					}
				} else {
					current += string(char)
				}
			}
			if current != "" {
				parts = append(parts, current)
			}

			for _, part := range parts {
				rule := ""
				for _, char := range part {
					if char != ' ' || rule != "" {
						rule += string(char)
					}
				}
				if rule != "" && rule != "." {
					ruleSlice = append(ruleSlice, rule)
				}
			}
		}
		b, _ := json.Marshal(ruleSlice)
		return datatypes.JSON(b)
	}

	// Get categories for reference
	var techCategory, gamingCategory, artCategory, sportsCategory domain.CommunityCategory
	db.Where("name = ?", "Technology").First(&techCategory)
	db.Where("name = ?", "Gaming").First(&gamingCategory)
	db.Where("name = ?", "Art & Design").First(&artCategory)
	db.Where("name = ?", "Sports").First(&sportsCategory)

	communities := []domain.Community{
		{
			ID:          uuid.New(),
			Name:        "Tech Enthusiasts",
			Description: "A community for technology lovers, developers, and innovators. Share the latest tech news, discuss programming languages, and collaborate on projects.",
			Icon:        "https://robohash.org/tech?set=set3&size=150x150",
			Banner:      "https://picsum.photos/seed/tech/800/200",
			CategoryID:  &techCategory.ID,
			Rules:       rulesStringToJSON("Be respectful to all members. No spam or self-promotion. Stay on topic. Help others learn and grow."),
			CreatorID:   uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
			Status:      "approved",
			MemberCount: 0,
			CreatedAt:   time.Now().AddDate(0, -3, -15),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          uuid.New(),
			Name:        "Gaming Community",
			Description: "Connect with fellow gamers, discuss the latest games, share gameplay tips, and find teammates for multiplayer games.",
			Icon:        "https://robohash.org/gaming?set=set2&size=150x150",
			Banner:      "https://picsum.photos/seed/gaming/800/200",
			CategoryID:  &gamingCategory.ID,
			Rules:       rulesStringToJSON("No toxic behavior. Share your gaming experiences. Help newcomers. Respect different gaming preferences."),
			CreatorID:   uuid.MustParse("550e8400-e29b-41d4-a716-446655440001"),
			Status:      "approved",
			MemberCount: 0,
			CreatedAt:   time.Now().AddDate(0, -2, -20),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          uuid.New(),
			Name:        "Photography Club",
			Description: "A space for photography enthusiasts to share their work, get feedback, learn new techniques, and discuss equipment.",
			Icon:        "https://robohash.org/photography?set=set4&size=150x150",
			Banner:      "https://picsum.photos/seed/photography/800/200",
			CategoryID:  &artCategory.ID,
			Rules:       rulesStringToJSON("Only original photos. Provide constructive feedback. Credit your work properly. Respect copyright."),
			CreatorID:   uuid.MustParse("550e8400-e29b-41d4-a716-446655440002"),
			Status:      "pending",
			MemberCount: 0,
			CreatedAt:   time.Now().AddDate(0, -1, -10),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          uuid.New(),
			Name:        "Fitness & Health",
			Description: "Join discussions about fitness, health, nutrition, and wellness. Share your workout routines and motivate others.",
			Icon:        "https://robohash.org/fitness?set=set1&size=150x150",
			Banner:      "https://picsum.photos/seed/fitness/800/200",
			CategoryID:  &sportsCategory.ID,
			Rules:       rulesStringToJSON("Promote healthy lifestyles. No medical advice. Support and encourage others. Share evidence-based information."),
			CreatorID:   uuid.MustParse("550e8400-e29b-41d4-a716-446655440003"),
			Status:      "approved",
			MemberCount: 0,
			CreatedAt:   time.Now().AddDate(0, -2, -5),
			UpdatedAt:   time.Now(),
		},
	}

	for _, community := range communities {
		var existing domain.Community
		if err := db.Where("name = ?", community.Name).First(&existing).Error; err != nil {
			if err := db.Create(&community).Error; err != nil {
				log.Printf("Failed to create community %s: %v", community.Name, err)
			} else {
				log.Printf("Created community: %s", community.Name)
			}
		} else {
			log.Printf("Community %s already exists, skipping", community.Name)
		}
	}

	log.Println("Communities seeding completed!")
}

// seedCommunityMembers creates initial community memberships
func seedCommunityMembers(db *gorm.DB) {
	log.Println("Seeding community members...")

	// Get all communities
	var communities []domain.Community
	db.Find(&communities)

	// List of user IDs from user service seeder
	userIDs := []string{
		"550e8400-e29b-41d4-a716-446655440000",
		"550e8400-e29b-41d4-a716-446655440001",
		"550e8400-e29b-41d4-a716-446655440002",
		"550e8400-e29b-41d4-a716-446655440003",
		"550e8400-e29b-41d4-a716-446655440004",
		"550e8400-e29b-41d4-a716-446655440005",
	}

	// Create memberships for each community
	for i, community := range communities {
		// Skip the pending community for some users
		if community.Status == "pending" {
			continue
		}

		// Add some users to each community
		for j, userIDStr := range userIDs {
			// Not every user joins every community
			if (i+j)%3 == 0 {
				userID, err := uuid.Parse(userIDStr)
				if err != nil {
					log.Printf("Invalid user ID: %s", userIDStr)
					continue
				}

				// Check if membership already exists
				var existing domain.CommunityMember
				if err := db.Where("user_id = ? AND community_id = ?", userID, community.ID).First(&existing).Error; err != nil {
					// Create new membership
					member := domain.CommunityMember{
						UserID:      userID,
						CommunityID: community.ID,
						Status:      "approved",
						Role:        "member",
						JoinedAt:    time.Now().AddDate(0, 0, -j-1), // Joined at different times
					}

					if err := db.Create(&member).Error; err != nil {
						log.Printf("Failed to create community member: %v", err)
					} else {
						log.Printf("Added user %s to community %s", userIDStr, community.Name)
					}
				}
			}
		}
	}

	// Update member counts after members are seeded
	for _, community := range communities {
		var approvedCount int64
		db.Model(&domain.CommunityMember{}).
			Where("community_id = ? AND status = ?", community.ID, "approved").
			Count(&approvedCount)

		db.Model(&domain.Community{}).
			Where("id = ?", community.ID).
			Update("member_count", approvedCount)

		log.Printf("Updated member count for community %s: %d members", community.Name, approvedCount)
	}

	log.Println("Community members seeding completed!")
}

// seedCommunityCategories creates initial community categories
func seedCommunityCategories(db *gorm.DB) {
	log.Println("Seeding community categories...")
	categories := []domain.CommunityCategory{
		{
			Name:        "Technology",
			Description: "Discussions about technology, programming, and innovation",
		},
		{
			Name:        "Gaming",
			Description: "Video games, esports, and gaming culture",
		},
		{
			Name:        "Art & Design",
			Description: "Creative arts, design, photography, and visual content",
		},
		{
			Name:        "Sports",
			Description: "Sports discussions, fitness, and athletic activities",
		},
		{
			Name:        "Entertainment",
			Description: "Movies, TV shows, music, and entertainment content",
		},
		{
			Name:        "Education",
			Description: "Learning, academic discussions, and educational content",
		},
		{
			Name:        "Science",
			Description: "Scientific discussions, research, and discoveries",
		},
		{
			Name:        "Business",
			Description: "Business discussions, entrepreneurship, and finance",
		},
	}

	for _, category := range categories {
		var existing domain.CommunityCategory
		if err := db.Where("name = ?", category.Name).First(&existing).Error; err != nil {
			if err := db.Create(&category).Error; err != nil {
				log.Printf("Failed to create category %s: %v", category.Name, err)
			} else {
				log.Printf("Created category: %s", category.Name)
			}
		} else {
			log.Printf("Category %s already exists, skipping", category.Name)
		}
	}

	log.Println("Community categories seeding completed!")
}
