package database

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var userIDs = []uuid.UUID{
	uuid.MustParse("550e8400-e29b-41d4-a716-446655440008"),
	uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
	uuid.MustParse("550e8400-e29b-41d4-a716-446655440001"),
	uuid.MustParse("550e8400-e29b-41d4-a716-446655440002"),
	uuid.MustParse("550e8400-e29b-41d4-a716-446655440003"),
	uuid.MustParse("550e8400-e29b-41d4-a716-446655440004"),
	uuid.MustParse("550e8400-e29b-41d4-a716-446655440005"),
	uuid.MustParse("550e8400-e29b-41d4-a716-446655440006"),
	uuid.MustParse("550e8400-e29b-41d4-a716-446655440007"),
	uuid.MustParse("550e8400-e29b-41d4-a716-446655440020"),
}

func Seed(db *gorm.DB) {

	categories := seedCategories(db)

	threads := seedThreads(db, categories)

	seedPolls(db, threads)

	seedThreadInteractions(db, threads)

	seedAdvertisementThreads(db, categories)

	seedTrendingHashtags(db)

	log.Println("Thread service seeder completed successfully!")
}

func seedCategories(db *gorm.DB) []*domain.Category {
	categories := []*domain.Category{
		{
			ID:          uuid.MustParse("11111111-1111-1111-1111-111111111111"), // Technology
			Name:        "Technology",
			Description: "Discussions about technology, programming, and innovation",
		},
		{
			ID:          uuid.MustParse("22222222-2222-2222-2222-222222222222"), // Gaming
			Name:        "Gaming",
			Description: "Gaming news, reviews, and community discussions",
		},
		{
			ID:          uuid.MustParse("33333333-3333-3333-3333-333333333333"), // Photography
			Name:        "Photography",
			Description: "Photo sharing, techniques, and equipment discussions",
		},
		{
			ID:          uuid.MustParse("44444444-4444-4444-4444-444444444444"), // Fitness
			Name:        "Fitness",
			Description: "Health, fitness, and wellness discussions",
		},
		{
			ID:          uuid.MustParse("55555555-5555-5555-5555-555555555555"), // Books
			Name:        "Books",
			Description: "Book recommendations, reviews, and literary discussions",
		},
		{
			ID:          uuid.MustParse("66666666-6666-6666-6666-666666666666"), // Business
			Name:        "Business",
			Description: "Entrepreneurship, startups, and business strategies",
		},
		{
			ID:          uuid.MustParse("77777777-7777-7777-7777-777777777777"), // Music
			Name:        "Music",
			Description: "Music production, sharing, and discussion",
		},
		{
			ID:          uuid.MustParse("88888888-8888-8888-8888-888888888888"), // Travel
			Name:        "Travel",
			Description: "Travel experiences, tips, and destination guides",
		},
		{
			ID:          uuid.MustParse("99999999-9999-9999-9999-999999999999"), // Lifestyle
			Name:        "Lifestyle",
			Description: "General lifestyle, food, and everyday discussions",
		},
		{
			ID:          uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"), // News
			Name:        "News",
			Description: "Current events and news discussions",
		},
	}
	for _, category := range categories {
		result := db.FirstOrCreate(category, domain.Category{Name: category.Name})
		if result.Error != nil {
			log.Printf("Error creating category %s: %v", category.Name, result.Error)
		}
	}

	var dbCategories []*domain.Category
	err := db.Find(&dbCategories).Error
	if err != nil {
		log.Printf("Error fetching categories from database: %v", err)
		return categories
	}

	categoryMap := make(map[string]*domain.Category)
	for _, dbCat := range dbCategories {
		categoryMap[dbCat.Name] = dbCat
	}

	for i, category := range categories {
		if dbCat, exists := categoryMap[category.Name]; exists {
			categories[i] = dbCat
		}
	}

	return categories
}

func seedThreads(db *gorm.DB, categories []*domain.Category) []*domain.Thread {
	var threads []*domain.Thread

	threadData := []struct {
		content    string
		hasMedia   bool
		category   int
		user       int
		hoursAgo   int
		engagement [4]int64
	}{
		{"Just finished setting up my new development environment with VS Code! 🚀 #coding", true, 0, 1, 2, [4]int64{15, 42, 8, 12}},
		{"New game review is live! 40+ hours in Baldur's Gate 3 - absolutely phenomenal! 🎮", true, 1, 2, 4, [4]int64{23, 67, 15, 28}},
		{"Golden hour magic at the beach today! Camera: f/2.8, 1/500s, ISO 100 📸✨", true, 2, 3, 6, [4]int64{31, 89, 22, 45}},
		{"Morning workout complete! 💪 Consistency beats perfection every time.", false, 3, 4, 8, [4]int64{18, 54, 11, 19}},
		{"Currently reading 'The Seven Husbands of Evelyn Hugo' - absolutely captivated! 📚", true, 4, 5, 12, [4]int64{27, 73, 19, 38}},
		{"Exciting news! Our startup just secured Series A funding! 🎉 #startup", false, 5, 6, 16, [4]int64{45, 156, 34, 67}},
		{"Working on a new ambient track. Music transports us to different worlds 🎵🎧", true, 6, 7, 20, [4]int64{12, 38, 7, 15}},
		{"Just got back from an incredible trip to Japan! 🇯🇵 Hidden gems everywhere!", true, 7, 8, 24, [4]int64{52, 124, 28, 89}},
		{"Hot take: CSS Grid is still underutilized in 2024. Who else is team CSS Grid? 💻", false, 0, 9, 28, [4]int64{34, 78, 21, 43}},
		{"AI and machine learning continue to blow my mind 🤖 Exciting times!", false, 0, 1, 36, [4]int64{41, 92, 25, 56}},
		{"Retro gaming night! SNES classics have such charm 🕹️👾", true, 1, 2, 40, [4]int64{28, 63, 14, 22}},
		{"Street photography in the city. Urban landscapes tell incredible stories 🏙️📷", true, 2, 3, 44, [4]int64{37, 81, 18, 39}},
		{"Rest day reminder: Muscles grow during recovery! Listen to your body 🧘‍♀️💪", false, 3, 4, 48, [4]int64{22, 67, 16, 31}},
		{"Book club tonight! Discussing 'Project Hail Mary' - science fiction at its finest 🚀📖", true, 4, 5, 52, [4]int64{16, 44, 9, 18}},
	}

	for i, data := range threadData {
		thread := createThread(data, categories, i < 3)

		if err := db.Create(thread).Error; err != nil {
			log.Printf("Error creating thread %d: %v", i, err)
			continue
		}

		if data.category < len(categories) {
			associateThreadWithCategory(db, thread.ID, categories[data.category].ID)
		}

		threads = append(threads, thread)
	}

	createRepostThreads(db, threads, categories)
	createReplyThreads(db, threads)

	return threads
}

func createThread(data struct {
	content    string
	hasMedia   bool
	category   int
	user       int
	hoursAgo   int
	engagement [4]int64
}, _ []*domain.Category, isPinned bool) *domain.Thread {

	postedAt := time.Now().Add(-time.Duration(data.hoursAgo) * time.Hour)

	var mediaJSON []byte
	if data.hasMedia {
		mediaURL := fmt.Sprintf("https://picsum.photos/seed/thread%d/800/600", rand.Intn(100))
		mediaJSON, _ = json.Marshal([]string{mediaURL})
	} else {
		mediaJSON, _ = json.Marshal([]string{})
	}

	return &domain.Thread{
		ID:            uuid.New(),
		UserID:        userIDs[data.user],
		Content:       data.content,
		MediaURLs:     mediaJSON,
		ReplySetting:  "EVERYONE",
		PostedAt:      postedAt,
		Status:        domain.StatusPosted,
		CreatedAt:     postedAt,
		UpdatedAt:     postedAt,
		ReplyCount:    data.engagement[0],
		LikeCount:     data.engagement[1],
		RepostCount:   data.engagement[2],
		BookmarkCount: data.engagement[3],
		IsPinned:      isPinned,
	}
}

func createRepostThreads(db *gorm.DB, existingThreads []*domain.Thread, _ []*domain.Category) {
	if len(existingThreads) < 3 {
		return
	}

	reposts := []struct {
		original int
		user     int
		text     string
		hours    int
	}{
		{3, 0, "This game looks amazing! Adding to my wishlist 🎮", 1},
		{2, 1, "Incredible shot! The lighting is perfect ✨", 3},
		{4, 3, "Adding this to my reading list! Thanks 📚", 5},
	}

	for _, r := range reposts {
		if r.original >= len(existingThreads) || r.user >= len(userIDs) {
			continue
		}

		thread := createRepostThread(r, existingThreads[r.original].ID)
		if err := db.Create(thread).Error; err != nil {
			log.Printf("Error creating repost thread: %v", err)
		}
	}
}

func createRepostThread(data struct {
	original int
	user     int
	text     string
	hours    int
}, originalID uuid.UUID) *domain.Thread {

	postedAt := time.Now().Add(-time.Duration(data.hours) * time.Hour)
	emptyMediaJSON, _ := json.Marshal([]string{})

	return &domain.Thread{
		ID:               uuid.New(),
		UserID:           userIDs[data.user],
		Content:          data.text,
		MediaURLs:        emptyMediaJSON,
		ReplySetting:     "EVERYONE",
		PostedAt:         postedAt,
		Status:           domain.StatusPosted,
		OriginalThreadID: &originalID,
		CreatedAt:        postedAt,
		UpdatedAt:        postedAt,
		ReplyCount:       int64(rand.Intn(5) + 1),
		LikeCount:        int64(rand.Intn(25) + 5),
		RepostCount:      int64(rand.Intn(5) + 1),
		BookmarkCount:    int64(rand.Intn(10) + 2),
	}
}

func seedPolls(db *gorm.DB, threads []*domain.Thread) {
	if len(threads) < 2 {
		return
	}

	pollData := []struct {
		threadIndex     int
		question        string
		options         []string
		durationMinutes int32
	}{
		{
			threadIndex:     1,
			question:        "What's your favorite gaming genre?",
			options:         []string{"RPG", "FPS", "Strategy", "Puzzle", "Racing"},
			durationMinutes: 1440,
		},
		{
			threadIndex:     3,
			question:        "What time do you prefer to work out?",
			options:         []string{"Early morning", "Late morning", "Afternoon", "Evening"},
			durationMinutes: 720,
		},
	}

	for _, data := range pollData {
		if data.threadIndex >= len(threads) {
			continue
		}

		thread := threads[data.threadIndex]

		optionsJSON, _ := json.Marshal(data.options)
		expiresAt := thread.PostedAt.Add(time.Duration(data.durationMinutes) * time.Minute)

		poll := &domain.Poll{
			ID:              uuid.New(),
			ThreadID:        thread.ID,
			Question:        data.question,
			Options:         optionsJSON,
			DurationMinutes: data.durationMinutes,
			ExpiresAt:       expiresAt,
			Status:          domain.PollStatusActive,
			CreatedAt:       thread.PostedAt,
			UpdatedAt:       thread.PostedAt,
		}

		result := db.Create(poll)
		if result.Error != nil {
			log.Printf("Error creating poll: %v", result.Error)
			continue
		}

		createPollVotes(db, poll.ID, data.options)
	}
}

func createPollVotes(db *gorm.DB, pollID uuid.UUID, options []string) {

	voteCount := rand.Intn(20) + 10

	for i := 0; i < voteCount; i++ {
		userIndex := rand.Intn(len(userIDs))
		optionIndex := rand.Intn(len(options))

		vote := &domain.PollVote{
			PollID:      pollID,
			UserID:      userIDs[userIndex],
			OptionIndex: optionIndex,
			VotedAt:     time.Now().Add(-time.Duration(rand.Intn(1440)) * time.Minute),
		}

		result := db.Where("poll_id = ? AND user_id = ?", pollID, userIDs[userIndex]).FirstOrCreate(vote)
		if result.Error != nil {
			log.Printf("Error creating poll vote: %v", result.Error)
		}
	}
}

func seedThreadInteractions(db *gorm.DB, threads []*domain.Thread) {
	interactionTypes := []string{"LIKE", "BOOKMARK", "REPOST"}

	for _, thread := range threads {

		numInteractions := rand.Intn(15) + 5

		for i := 0; i < numInteractions; i++ {
			userIndex := rand.Intn(len(userIDs))
			interactionType := interactionTypes[rand.Intn(len(interactionTypes))]

			interaction := &domain.ThreadInteraction{
				ThreadID:        thread.ID,
				UserID:          userIDs[userIndex],
				InteractionType: interactionType,
				CreatedAt:       time.Now().Add(-time.Duration(rand.Intn(1440)) * time.Minute),
			}

			result := db.Where("thread_id = ? AND user_id = ? AND interaction_type = ?",
				thread.ID, userIDs[userIndex], interactionType).FirstOrCreate(interaction)
			if result.Error != nil {
				log.Printf("Error creating thread interaction: %v", result.Error)
			}
		}
	}
}

func seedAdvertisementThreads(db *gorm.DB, categories []*domain.Category) {

	ads := []struct {
		content  string
		category int
	}{
		{"🚀 Boost productivity with our project management tool! 30-day free trial. #productivity", 0},
		{"🍕 FREE delivery on first order! Best restaurants in your area. #food", 8},
		{"💪 Transform your fitness with personalized workout plans! #fitness", 3},
		{"📚 Unlimited learning platform! Master new skills today. #education", 4},
		{"✈️ Book flights 50% off! Limited time travel deals. #travel", 7},
		{"🎮 New gaming gear arrived! Upgrade your setup now. #gaming", 1},
	}

	for i, ad := range ads {

		thread := createAdvertisementThread(ad.content, userIDs[0], time.Duration((i+1)*4))

		if err := db.Create(thread).Error; err != nil {
			log.Printf("Error creating ad thread %d: %v", i, err)
			continue
		}

		if ad.category < len(categories) {
			associateThreadWithCategory(db, thread.ID, categories[ad.category].ID)
		}
	}
}

func createAdvertisementThread(content string, userID uuid.UUID, hoursAgo time.Duration) *domain.Thread {
	postedAt := time.Now().Add(-hoursAgo * time.Hour)
	mediaJSON, _ := json.Marshal([]string{fmt.Sprintf("https://picsum.photos/seed/ad%d/800/600", rand.Intn(100))})

	return &domain.Thread{
		ID:              uuid.New(),
		UserID:          userID,
		Content:         content,
		MediaURLs:       mediaJSON,
		ReplySetting:    "EVERYONE",
		PostedAt:        postedAt,
		Status:          domain.StatusPosted,
		IsAdvertisement: true,
		CreatedAt:       postedAt,
		UpdatedAt:       postedAt,
		ReplyCount:      int64(rand.Intn(3) + 1),
		LikeCount:       int64(rand.Intn(15) + 5),
		RepostCount:     int64(rand.Intn(3) + 1),
		BookmarkCount:   int64(rand.Intn(5) + 1),
	}
}

func associateThreadWithCategory(db *gorm.DB, threadID, categoryID uuid.UUID) {
	association := map[string]interface{}{
		"thread_id":   threadID,
		"category_id": categoryID,
	}
	if err := db.Table("thread_categories").Create(association).Error; err != nil {
		log.Printf("Error associating thread with category: %v", err)
	}
}

func createReplyThreads(db *gorm.DB, parentThreads []*domain.Thread) {
	if len(parentThreads) < 3 {
		return
	}

	replies := []struct {
		parent int
		user   int
		text   string
		hours  int
	}{
		{0, 9, "Great choice on the extensions! I'd also recommend GitLens 🔧", 1},
		{0, 6, "VS Code is a game changer! What's your favorite extension?", 2},
		{4, 0, "BG3 is incredible! Which character did you romance? 😄", 3},
		{2, 8, "Stunning shot! What camera and lens did you use?", 4},
		{2, 0, "Love this mindset! My go-to is deadlifts 💪", 6},
		{4, 1, "Taylor Jenkins Reid is amazing! Have you read 'Daisy Jones'?", 10},
	}

	for _, r := range replies {
		if r.parent >= len(parentThreads) || r.user >= len(userIDs) {
			continue
		}

		thread := createReplyThread(r, parentThreads[r.parent].ID)
		if err := db.Create(thread).Error; err != nil {
			log.Printf("Error creating reply thread: %v", err)
		}
	}
}

func createReplyThread(data struct {
	parent int
	user   int
	text   string
	hours  int
}, parentID uuid.UUID) *domain.Thread {

	postedAt := time.Now().Add(-time.Duration(data.hours) * time.Hour)
	emptyMediaJSON, _ := json.Marshal([]string{})

	return &domain.Thread{
		ID:             uuid.New(),
		UserID:         userIDs[data.user],
		Content:        data.text,
		MediaURLs:      emptyMediaJSON,
		ReplySetting:   "EVERYONE",
		PostedAt:       postedAt,
		Status:         domain.StatusPosted,
		ParentThreadID: &parentID,
		CreatedAt:      postedAt,
		UpdatedAt:      postedAt,
		ReplyCount:     int64(rand.Intn(3) + 1),
		LikeCount:      int64(rand.Intn(15) + 5),
		RepostCount:    int64(rand.Intn(2) + 1),
		BookmarkCount:  int64(rand.Intn(5) + 2),
	}
}
