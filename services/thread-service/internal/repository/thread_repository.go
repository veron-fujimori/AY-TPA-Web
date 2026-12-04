package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/internal/domain"
	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/internal/logger"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	feedCacheTTL = 30 * time.Second
)

type threadRepository struct {
	db          *gorm.DB
	redisClient *redis.Client
}

func NewThreadRepository(db *gorm.DB, rdb *redis.Client) domain.ThreadRepository {
	if db == nil {
		log.Fatal("FATAL: Cannot create ThreadRepository with nil DB")
	}
	log.Println("[Repo Init] ThreadRepository initialized.")
	return &threadRepository{db: db, redisClient: rdb}
}

func generateFeedCacheKey(feedType string, page int, pageSize int, targetUserID, communityID uuid.UUID, followingIDs []uuid.UUID, joinedCommunityIDs []uuid.UUID) string {
	key := fmt.Sprintf("threads:feed:%s:p%d:s%d", feedType, page, pageSize)
	if targetUserID != uuid.Nil {
		key += fmt.Sprintf(":u%s", targetUserID)
	}
	if communityID != uuid.Nil {
		key += fmt.Sprintf(":c%s", communityID)
	}

	if len(followingIDs) > 0 {
		key += ":following"
	}
	if len(joinedCommunityIDs) > 0 {
		key += ":foryoucomm"
	}
	return key
}

func (r *threadRepository) invalidateRelevantFeedCaches(ctx context.Context, thread *domain.Thread) {
	if r.redisClient == nil || thread == nil {
		return
	}

	repoName := "ThreadRepo InvalidateCache"
	log.Printf("[%s] Invalidating feed caches for thread %s (User: %s, Comm: %v)", repoName, thread.ID, thread.UserID, thread.CommunityID)

	keysToDelete := []string{
		generateFeedCacheKey("for-you", 1, 10, uuid.Nil, uuid.Nil, nil, nil),
		generateFeedCacheKey("user", 1, 10, thread.UserID, uuid.Nil, nil, nil),
	}

	for _, threadType := range []string{"", "threads_only", "replies_only", "all"} {
		baseKey := generateFeedCacheKey("user", 1, 10, thread.UserID, uuid.Nil, nil, nil)
		if threadType != "" {
			keysToDelete = append(keysToDelete, baseKey+":"+threadType)
		}
	}
	if thread.CommunityID != nil && *thread.CommunityID != uuid.Nil {
		communityKey := generateFeedCacheKey("community", 1, 10, uuid.Nil, *thread.CommunityID, nil, nil)
		keysToDelete = append(keysToDelete, communityKey)
		for _, threadType := range []string{"threads_only", "replies_only", "all"} {
			keysToDelete = append(keysToDelete, communityKey+":"+threadType)
		}
	}
	if len(keysToDelete) > 0 {
		deletedCount, err := r.redisClient.Del(ctx, keysToDelete...).Result()
		if err != nil && err != redis.Nil {
			log.Printf("WARN [%s] Failed deleting keys for thread %s: %v", repoName, thread.ID, err)
		} else {
			log.Printf("[%s] Deleted %d potential cache keys for thread %s.", repoName, deletedCount, thread.ID)
		}
	}
}

func (r *threadRepository) CreateThread(thread *domain.Thread, categoryIDs []uuid.UUID) error {
	logger.Info("Creating new thread for user: %s", thread.UserID)

	tx := r.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Create(thread).Error; err != nil {
		tx.Rollback()
		return err
	}

	if len(categoryIDs) > 0 {

		for _, catID := range categoryIDs {
			if err := tx.Exec("INSERT INTO thread_categories (thread_id, category_id) VALUES (?, ?)",
				thread.ID, catID).Error; err != nil {
				tx.Rollback()
				return err
			}
		}
	}

	if thread.ParentThreadID != nil {
		if err := tx.Model(&domain.Thread{}).
			Where("id = ?", thread.ParentThreadID).
			UpdateColumn("reply_count", gorm.Expr("reply_count + 1")).
			Error; err != nil {
			tx.Rollback()
			return err
		}
		logger.Info("Incremented reply count for parent thread %s", thread.ParentThreadID)
	}

	return tx.Commit().Error
}
func (r *threadRepository) FindThreadByID(id uuid.UUID) (*domain.Thread, error) {
	repoName := "ThreadRepo FindThreadByID"
	var thread domain.Thread

	err := r.db.
		Preload("Categories").
		Preload("Poll").
		First(&thread, "id = ?", id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[INFO %s] Thread %s not found.", repoName, id)
			return nil, errors.New("thread tidak ditemukan")
		}
		log.Printf("ERROR [%s] Failed find thread %s: %v", repoName, id, err)
		return nil, fmt.Errorf("gagal mengambil thread: %w", err)
	}
	return &thread, nil
}
func (r *threadRepository) GetThreads(
	page, pageSize int, feedType string, requesterUserID, targetUserID, communityID uuid.UUID, followingIDs, joinedCommunityIDs []uuid.UUID,
	threadType string,
) ([]*domain.Thread, int64, error) {
	repoName := "ThreadRepo"
	logPrefix := fmt.Sprintf("[%s ListThreads Feed:%s Pg:%d]", repoName, feedType, page)

	cacheKey := generateFeedCacheKey(feedType, page, pageSize, targetUserID, communityID, followingIDs, joinedCommunityIDs)
	if threadType != "" {
		cacheKey = cacheKey + ":" + threadType
	}
	canUseCache := r.redisClient != nil

	if canUseCache {
		ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
		cachedResult, errGet := r.redisClient.Get(ctx, cacheKey).Result()
		cancel()
		if errGet == nil {
			log.Printf("%s [Cache] HIT: %s", logPrefix, cacheKey)
			var cachedFeed struct {
				Threads    []*domain.Thread `json:"threads"`
				TotalCount int64            `json:"totalCount"`
			}
			if json.Unmarshal([]byte(cachedResult), &cachedFeed) == nil {
				return cachedFeed.Threads, cachedFeed.TotalCount, nil
			}
			log.Printf("WARN %s [Cache] Failed unmarshal key %s", logPrefix, cacheKey)
		} else if errGet != redis.Nil {
			log.Printf("WARN %s [Cache] Redis GET error key %s: %v", logPrefix, cacheKey, errGet)
			canUseCache = false
		} else {
			log.Printf("%s [Cache] MISS: %s", logPrefix, cacheKey)
		}
	}
	fmt.Println("Masuk fetching")
	log.Printf("%s [DB] Fetching with advertisement interleaving...", logPrefix)

	if feedType == "for-you" && threadType != "replies_only" {
		return r.getThreadsWithAdvertisements(page, pageSize, feedType, requesterUserID, targetUserID, communityID, followingIDs, joinedCommunityIDs, threadType, logPrefix)
	}

	var threads []*domain.Thread
	var totalCount int64
	offset := (page - 1) * pageSize
	query := r.db.Model(&domain.Thread{}).Where("status = ?", domain.StatusPosted).Order("posted_at desc")

	if threadType == "threads_only" {
		query = query.Where("parent_thread_id IS NULL")
	} else if threadType == "replies_only" {
		log.Print("masuk filter")
		query = query.Where("parent_thread_id IS NOT NULL")
	}
	validFilterApplied := false
	switch feedType {
	case "following":
		if len(followingIDs) > 0 {
			query = query.Where("user_id IN ?", followingIDs)
			validFilterApplied = true
		} else {
			log.Printf("%s No following IDs provided, returning empty.", logPrefix)
			return threads, 0, nil
		}
	case "user":
		if targetUserID != uuid.Nil {
			query = query.Where("user_id = ?", targetUserID)
			validFilterApplied = true
		} else {
			return nil, 0, errors.New("target UserID required for 'user' feed")
		}
	case "community":
		if communityID != uuid.Nil {
			query = query.Where("community_id = ?", communityID)
			validFilterApplied = true
		} else {
			return nil, 0, errors.New("communityID required for 'community' feed")
		}
	case "likes":
		if targetUserID != uuid.Nil {

			query = query.
				Joins("INNER JOIN thread_interactions ON threads.id = thread_interactions.thread_id").
				Where("thread_interactions.user_id = ? AND thread_interactions.interaction_type = ?", targetUserID, "LIKE").
				Distinct()
			validFilterApplied = true

			log.Printf("%s [DEBUG LIKES] Query for targetUserID: %s", logPrefix, targetUserID)
		} else {
			return nil, 0, errors.New("target UserID required for 'likes' feed")
		}
	case "media":
		if targetUserID != uuid.Nil {
			// Handle both JSON array and scalar cases for media_urls
			query = query.Where("user_id = ? AND media_urls IS NOT NULL AND ("+
				"(jsonb_typeof(media_urls) = 'array' AND jsonb_array_length(media_urls) > 0) OR "+
				"(jsonb_typeof(media_urls) = 'string' AND media_urls::text != '\"\"' AND media_urls::text != 'null')"+
				")", targetUserID)
			validFilterApplied = true
		} else {
			return nil, 0, errors.New("target UserID required for 'media' feed")
		}
	case "for-you":
		if len(joinedCommunityIDs) > 0 {
			query = query.Where("community_id IS NULL OR community_id IN ?", joinedCommunityIDs)
		} else {
			query = query.Where("community_id IS NULL")
		}
		validFilterApplied = true
	default:
		log.Printf("WARN %s Unknown feedType '%s'. Applying default public filter.", logPrefix, feedType)
		query = query.Where("community_id IS NULL")
		validFilterApplied = true
	}
	if !validFilterApplied && feedType != "" {
		log.Printf("ERROR %s No valid filter applied for known feedType '%s'. Returning empty.", logPrefix, feedType)
		return threads, 0, fmt.Errorf("invalid filter state for feed type %s", feedType)
	}
	err := query.Count(&totalCount).Error
	if err != nil {
		log.Printf("ERROR %s [DB] Failed count: %v", logPrefix, err)
		return nil, 0, err
	}
	if totalCount == 0 {
		log.Printf("%s [DB] No matching threads found.", logPrefix)
		return threads, 0, nil
	}

	if feedType == "likes" {
		err = query.Select("threads.*").Offset(offset).Limit(pageSize).Preload("Categories").Preload("Poll").Find(&threads).Error
	} else {
		err = query.Offset(offset).Limit(pageSize).Preload("Categories").Preload("Poll").Find(&threads).Error
	}
	if err != nil {
		log.Printf("ERROR %s [DB] Failed fetch: %v", logPrefix, err)
		return nil, 0, err
	}
	log.Printf("%s [DB] Fetched %d threads (Total: %d)", logPrefix, len(threads), totalCount)
	if canUseCache {
		feedToCache := struct {
			Threads    []*domain.Thread `json:"threads"`
			TotalCount int64            `json:"totalCount"`
		}{threads, totalCount}
		if serializedData, errMarshal := json.Marshal(feedToCache); errMarshal == nil {
			ctxSet, cancelSet := context.WithTimeout(context.Background(), 200*time.Millisecond)
			errSet := r.redisClient.Set(ctxSet, cacheKey, serializedData, feedCacheTTL).Err()
			cancelSet()
			if errSet == nil {
				log.Printf("%s [Cache] Stored DB result (Key: %s)", logPrefix, cacheKey)
			} else {
				log.Printf("WARN %s [Cache] Failed SET (Key: %s): %v", logPrefix, cacheKey, errSet)
			}
		} else {
			log.Printf("WARN %s [Cache] Failed marshal feed data (Key: %s): %v", logPrefix, cacheKey, errMarshal)
		}
	}
	fmt.Println(threads, totalCount, "wow")

	return threads, totalCount, nil
}

func (r *threadRepository) getThreadsWithAdvertisements(
	page, pageSize int, _ string, _ uuid.UUID, _ uuid.UUID, _ uuid.UUID, _ []uuid.UUID, joinedCommunityIDs []uuid.UUID,
	threadType string, logPrefix string,
) ([]*domain.Thread, int64, error) {
	log.Printf("%s [Advertisement Logic] Implementing strict 5:1 interleaving pattern for page %d, pageSize %d", logPrefix, page, pageSize)

	const regularThreadsPerAd = 5
	expectedAdsInBatch := pageSize / (regularThreadsPerAd + 1)
	expectedRegularInBatch := pageSize - expectedAdsInBatch

	previousPages := page - 1

	previousRegularThreads := previousPages * expectedRegularInBatch

	adOffset := (previousPages * expectedAdsInBatch) % 50

	log.Printf("%s [Advertisement Logic] Page %d: expecting %d regular + %d ads (total %d)",
		logPrefix, page, expectedRegularInBatch, expectedAdsInBatch, expectedRegularInBatch+expectedAdsInBatch)
	log.Printf("%s [Advertisement Logic] Offsets - Regular: %d, Advertisement: %d",
		logPrefix, previousRegularThreads, adOffset)

	regularQuery := r.db.Model(&domain.Thread{}).
		Where("status = ? AND is_advertisement = ?", domain.StatusPosted, false).
		Order("posted_at desc")

	if threadType == "threads_only" {
		regularQuery = regularQuery.Where("parent_thread_id IS NULL")
	}

	if len(joinedCommunityIDs) > 0 {
		regularQuery = regularQuery.Where("community_id IS NULL OR community_id IN ?", joinedCommunityIDs)
	} else {
		regularQuery = regularQuery.Where("community_id IS NULL")
	}

	var regularThreads []*domain.Thread
	var totalRegularCount int64

	err := regularQuery.Count(&totalRegularCount).Error
	if err != nil {
		log.Printf("ERROR %s Failed to count regular threads: %v", logPrefix, err)
		return nil, 0, err
	}

	regularLimit := expectedRegularInBatch + 5
	err = regularQuery.Offset(previousRegularThreads).Limit(regularLimit).
		Preload("Categories").Preload("Poll").Find(&regularThreads).Error
	if err != nil {
		log.Printf("ERROR %s Failed to fetch regular threads: %v", logPrefix, err)
		return nil, 0, err
	}

	adQuery := r.db.Model(&domain.Thread{}).
		Where("status = ? AND is_advertisement = ?", domain.StatusPosted, true).
		Order("RANDOM()")

	if threadType == "threads_only" {
		adQuery = adQuery.Where("parent_thread_id IS NULL")
	}

	if len(joinedCommunityIDs) > 0 {
		adQuery = adQuery.Where("community_id IS NULL OR community_id IN ?", joinedCommunityIDs)
	} else {
		adQuery = adQuery.Where("community_id IS NULL")
	}

	var adThreads []*domain.Thread
	var totalAdCount int64
	err = adQuery.Count(&totalAdCount).Error
	if err != nil {
		log.Printf("ERROR %s Failed to count advertisement threads: %v", logPrefix, err)
		return nil, 0, err
	}

	log.Printf("%s [Advertisement Logic] Total advertisement threads available: %d", logPrefix, totalAdCount)

	if totalAdCount == 0 {
		log.Printf("WARN %s No advertisement threads available, falling back to regular threads only", logPrefix)
		var regularThreadsOnly []*domain.Thread
		err = regularQuery.Offset(previousRegularThreads).Limit(pageSize).
			Preload("Categories").Preload("Poll").Find(&regularThreadsOnly).Error
		if err != nil {
			return nil, 0, err
		}
		return regularThreadsOnly, totalRegularCount, nil
	}

	adLimit := expectedAdsInBatch * 3
	if adLimit > int(totalAdCount) {
		adLimit = int(totalAdCount)
	}

	effectiveAdOffset := adOffset % int(totalAdCount)

	err = adQuery.Offset(effectiveAdOffset).Limit(adLimit).
		Preload("Categories").Preload("Poll").Find(&adThreads).Error
	if err != nil {
		log.Printf("ERROR %s Failed to fetch advertisement threads: %v", logPrefix, err)
		return nil, 0, err
	}

	if len(adThreads) > 0 {
		rand.Seed(time.Now().UnixNano())
		for i := len(adThreads) - 1; i > 0; i-- {
			j := rand.Intn(i + 1)
			adThreads[i], adThreads[j] = adThreads[j], adThreads[i]
		}

		if len(adThreads) > expectedAdsInBatch {
			adThreads = adThreads[:expectedAdsInBatch]
		}
	}
	log.Printf("%s [Advertisement Logic] Fetched %d regular and %d ad threads",
		logPrefix, len(regularThreads), len(adThreads))

	var interleavedThreads []*domain.Thread
	regularIndex := 0
	adIndex := 0
	threadsInCurrentGroup := 0

	log.Printf("%s [Advertisement Logic] Starting interleaving: target pageSize=%d", logPrefix, pageSize)

	for len(interleavedThreads) < pageSize {

		if threadsInCurrentGroup < regularThreadsPerAd && regularIndex < len(regularThreads) {
			interleavedThreads = append(interleavedThreads, regularThreads[regularIndex])
			regularIndex++
			threadsInCurrentGroup++
			log.Printf("%s [Advertisement Logic] Added regular thread %d (group position %d/%d)",
				logPrefix, regularIndex, threadsInCurrentGroup, regularThreadsPerAd)
			continue
		}

		if threadsInCurrentGroup == regularThreadsPerAd && adIndex < len(adThreads) {
			interleavedThreads = append(interleavedThreads, adThreads[adIndex])
			adIndex++
			threadsInCurrentGroup = 0
			log.Printf("%s [Advertisement Logic] Added advertisement thread %d, resetting group", logPrefix, adIndex)
			continue
		}

		if adIndex >= len(adThreads) && regularIndex < len(regularThreads) {
			interleavedThreads = append(interleavedThreads, regularThreads[regularIndex])
			regularIndex++
			log.Printf("%s [Advertisement Logic] No ads left, added regular thread %d", logPrefix, regularIndex)
			continue
		}

		if regularIndex >= len(regularThreads) {
			log.Printf("%s [Advertisement Logic] No more regular threads available, breaking", logPrefix)
			break
		}
	}

	estimatedTotalAds := totalRegularCount / regularThreadsPerAd
	if estimatedTotalAds > totalAdCount {
		estimatedTotalAds = totalAdCount
	}
	estimatedTotalWithAds := totalRegularCount + estimatedTotalAds

	actualRegularCount := 0
	actualAdCount := 0
	for _, thread := range interleavedThreads {
		if thread.IsAdvertisement {
			actualAdCount++
		} else {
			actualRegularCount++
		}
	}

	log.Printf("%s [Advertisement Logic] Final result: %d threads total (%d regular, %d ads)",
		logPrefix, len(interleavedThreads), actualRegularCount, actualAdCount)
	log.Printf("%s [Advertisement Logic] Pattern verification: Expected ratio 5:1, Actual ratio %d:%d",
		logPrefix, actualRegularCount, actualAdCount)

	return interleavedThreads, estimatedTotalWithAds, nil
}

func (r *threadRepository) FindDueScheduledThreads(limit int) ([]*domain.Thread, error) {
	repoName := "ThreadRepo"
	log.Printf("[%s FindDueScheduled] Checking for due threads...", repoName)
	var threads []*domain.Thread
	now := time.Now().UTC()
	err := r.db.Where("status = ? AND scheduled_at <= ?", domain.StatusScheduled, now).
		Order("scheduled_at asc").Limit(limit).Find(&threads).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[%s FindDueScheduled] No due threads found.", repoName)
			return threads, nil
		}
		log.Printf("ERROR [%s FindDueScheduled] Failed query: %v", repoName, err)
		return nil, fmt.Errorf("gagal mencari thread terjadwal: %w", err)
	}
	log.Printf("[%s FindDueScheduled] Found %d due threads.", repoName, len(threads))
	return threads, nil
}

func (r *threadRepository) MarkThreadAsPosted(threadID uuid.UUID, postedTime time.Time) error {
	repoName := "ThreadRepo"
	log.Printf("[%s MarkAsPosted] Marking thread %s as POSTED at %v", repoName, threadID, postedTime)
	var thread domain.Thread
	err := r.db.Select("id", "user_id", "community_id").First(&thread, "id = ?", threadID).Error
	if err != nil {
		log.Printf("WARN [%s MarkAsPosted] Cannot find thread %s for cache invalidation: %v", repoName, threadID, err)
	}

	result := r.db.Model(&domain.Thread{}).
		Where("id = ? AND status = ?", threadID, domain.StatusScheduled).
		Updates(map[string]interface{}{"status": domain.StatusPosted, "posted_at": postedTime.UTC(), "scheduled_at": nil, "updated_at": time.Now().UTC()})

	if result.Error != nil {
		log.Printf("ERROR [%s MarkAsPosted] Failed update thread %s: %v", repoName, threadID, result.Error)
		return fmt.Errorf("gagal update status thread %s: %w", threadID, result.Error)
	}
	if result.RowsAffected == 0 {
		log.Printf("WARN [%s MarkAsPosted] No rows affected for thread %s.", repoName, threadID)
		return errors.New("thread not found or status already changed")
	}

	log.Printf("INFO [%s MarkAsPosted] Thread %s marked as POSTED", repoName, threadID)
	if err == nil {
		ctxInv, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		r.invalidateRelevantFeedCaches(ctxInv, &thread)
	}
	return nil
}

func (r *threadRepository) DeleteThread(threadID, userID uuid.UUID) error {
	repoName := "ThreadRepo DeleteThread"
	var threadToDelete domain.Thread
	if err := r.db.Select("id", "user_id", "community_id").First(&threadToDelete, "id = ?", threadID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("thread tidak ditemukan")
		}
		return fmt.Errorf("gagal mencari thread: %w", err)
	}
	if threadToDelete.UserID != userID {
		return errors.New("permission denied")
	}

	tx := r.db.Begin()

	if err := tx.Exec("DELETE FROM thread_categories WHERE thread_id = ?", threadID).Error; err != nil {
		tx.Rollback()
		log.Printf("ERROR [%s]: Delete thread categories failed: %v", repoName, err)
		return fmt.Errorf("gagal hapus kategori thread: %w", err)
	}

	if err := tx.Delete(&domain.Thread{}, threadID).Error; err != nil {
		tx.Rollback()
		log.Printf("ERROR [%s]: Soft delete failed: %v", repoName, err)
		return fmt.Errorf("gagal hapus thread: %w", err)
	}

	if err := tx.Where("thread_id = ?", threadID).Delete(&domain.ThreadInteraction{}).Error; err != nil {
		tx.Rollback()
		log.Printf("ERROR [%s]: Delete interactions failed: %v", repoName, err)
		return fmt.Errorf("gagal hapus interaksi thread: %w", err)
	}

	if err := tx.Where("thread_id = ?", threadID).Delete(&domain.UserPinnedThread{}).Error; err != nil {
		tx.Rollback()
		log.Printf("ERROR [%s]: Delete pins failed: %v", repoName, err)
		return fmt.Errorf("gagal hapus pin thread: %w", err)
	}

	var poll domain.Poll
	tx.Select("id").Where("thread_id = ?", threadID).First(&poll)
	if poll.ID != uuid.Nil {
		if err := tx.Where("poll_id = ?", poll.ID).Delete(&domain.PollVote{}).Error; err != nil {
			tx.Rollback()
			log.Printf("ERROR [%s]: Delete poll votes failed: %v", repoName, err)
			return fmt.Errorf("gagal hapus vote poll: %w", err)
		}
	}

	errCommit := tx.Commit().Error
	if errCommit != nil {
		log.Printf("ERROR [%s]: Commit delete failed: %v", repoName, errCommit)
		return fmt.Errorf("gagal commit hapus thread: %w", errCommit)
	}

	if r.redisClient != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		r.invalidateRelevantFeedCaches(ctx, &threadToDelete)
	}
	log.Printf("INFO [%s]: Thread %s soft deleted by user %s", repoName, threadID, userID)
	return nil
}

func (r *threadRepository) CreateInteraction(interaction *domain.ThreadInteraction) error {
	repoName := "ThreadRepo CreateInteraction"

	result := r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(interaction)
	if result.Error != nil {
		log.Printf("ERROR [%s] DB Create Failed: %v", repoName, result.Error)
		return result.Error
	}

	return nil
}

func (r *threadRepository) DeleteInteraction(threadID, userID uuid.UUID, interactionType string) error {
	repoName := "ThreadRepo DeleteInteraction"

	result := r.db.Where("thread_id = ? AND user_id = ? AND interaction_type = ?", threadID, userID, interactionType).Delete(&domain.ThreadInteraction{})
	if result.Error != nil {
		log.Printf("ERROR [%s] DB Delete Failed: %v", repoName, result.Error)
		return result.Error
	}

	return nil
}

func (r *threadRepository) CheckInteraction(threadID, userID uuid.UUID, interactionType string) (bool, error) {
	var count int64
	err := r.db.Model(&domain.ThreadInteraction{}).Where("thread_id = ? AND user_id = ? AND interaction_type = ?", threadID, userID, interactionType).Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("failed check interaction: %w", err)
	}
	return count > 0, nil
}

func (r *threadRepository) CheckUserHasReplied(threadID, userID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.Model(&domain.Thread{}).Where("parent_thread_id = ? AND user_id = ? AND status = ?", threadID, userID, domain.StatusPosted).Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("failed to check user replied: %w", err)
	}
	return count > 0, nil
}

func (r *threadRepository) getInteractionCount(threadID uuid.UUID, interactionType string) (int64, error) {
	var count int64
	err := r.db.Model(&domain.ThreadInteraction{}).Where("thread_id = ? AND interaction_type = ?", threadID, interactionType).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *threadRepository) GetLikeCount(threadID uuid.UUID) (int64, error) {
	return r.getInteractionCount(threadID, "LIKE")
}
func (r *threadRepository) GetRepostCount(threadID uuid.UUID) (int64, error) {
	return r.getInteractionCount(threadID, "REPOST")
}
func (r *threadRepository) GetBookmarkCount(threadID uuid.UUID) (int64, error) {
	return r.getInteractionCount(threadID, "BOOKMARK")
}
func (r *threadRepository) GetReplyCount(threadID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&domain.Thread{}).Where("parent_thread_id = ? AND status = ?", threadID, domain.StatusPosted).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *threadRepository) PinThread(userID, threadID uuid.UUID) error {
	repoName := "ThreadRepo PinThread"

	var thread domain.Thread
	err := r.db.Select("user_id").First(&thread, "id = ?", threadID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("thread not found")
		}
		return err
	}
	if thread.UserID != userID {
		return errors.New("permission denied: not thread owner")
	}

	var existingPin domain.UserPinnedThread
	err = r.db.Where("user_id = ? AND thread_id = ?", userID, threadID).First(&existingPin).Error
	if err == nil {
		log.Printf("INFO [%s] Thread %s already pinned by User %s", repoName, threadID, userID)
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("failed to check existing pin: %w", err)
	}

	pinRecord := domain.UserPinnedThread{UserID: userID, ThreadID: threadID, PinnedAt: time.Now()}
	err = r.db.Create(&pinRecord).Error

	if err != nil {
		log.Printf("ERROR [%s] Failed to create pin: %v", repoName, err)
		return fmt.Errorf("failed to pin: %w", err)
	}
	log.Printf("INFO [%s] User %s pinned thread %s", repoName, userID, threadID)

	return nil
}

func (r *threadRepository) UnpinThread(userID, threadID uuid.UUID) error {
	repoName := "ThreadRepo UnpinThread"

	result := r.db.Where("user_id = ? AND thread_id = ?", userID, threadID).Delete(&domain.UserPinnedThread{})
	if result.Error != nil {
		log.Printf("ERROR [%s] Failed delete: %v", repoName, result.Error)
		return fmt.Errorf("failed to unpin: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		log.Printf("WARN [%s] No matching pin found for User %s / Thread %s", repoName, userID, threadID)
	} else {
		log.Printf("INFO [%s] Pin removed for User %s / Thread %s", repoName, userID, threadID)
	}

	return nil
}

func (r *threadRepository) IsThreadPinnedByUser(threadID, userID uuid.UUID) (bool, error) {

	var pinned domain.UserPinnedThread
	err := r.db.Select("thread_id").Where("user_id = ? AND thread_id = ?", userID, threadID).First(&pinned).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, fmt.Errorf("failed check pin status: %w", err)
	}
	return true, nil
}

func (r *threadRepository) UpdateReplyCount(threadID uuid.UUID, change int) error {
	repoName := "ThreadRepo"
	log.Printf("[%s UpdateReplyCount] Updating count for Thread %s by %d", repoName, threadID, change)

	expr := gorm.Expr("GREATEST(0, reply_count + ?)", change)
	result := r.db.Model(&domain.Thread{}).Where("id = ?", threadID).UpdateColumn("reply_count", expr)
	if result.Error != nil {
		log.Printf("ERROR [%s UpdateReplyCount] Failed for Thread %s: %v", repoName, threadID, result.Error)
		return fmt.Errorf("failed to update reply count: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		log.Printf("WARN [%s UpdateReplyCount] Thread %s not found for count update.", repoName, threadID)

	}

	return nil
}

func (r *threadRepository) GetTrendingHashtags(limit int) ([]*domain.Hashtag, error) {
	log.Printf("🔍 [GetTrendingHashtags] Querying database for %d trending hashtags", limit)

	var hashtags []*domain.Hashtag

	result := r.db.Table("hashtags").Order("thread_count DESC, last_used_at DESC").Limit(limit).Find(&hashtags)

	if result.Error != nil {
		log.Printf("❌ [GetTrendingHashtags] Database error: %v", result.Error)
		return hashtags, result.Error
	}

	log.Printf("✅ [GetTrendingHashtags] Successfully retrieved %d hashtags from database", len(hashtags))
	log.Printf("🔢 [GetTrendingHashtags] Raw result count: %d", result.RowsAffected)

	for i, h := range hashtags {
		log.Printf("🏷️ [GetTrendingHashtags] Hashtag %d: Tag='%s', ThreadCount=%d, LastUsedAt=%v",
			i+1, h.Tag, h.ThreadCount, h.LastUsedAt)
	}

	return hashtags, result.Error
}

func (r *threadRepository) IncrementHashtagCount(tag string) error {
	return r.db.Exec(`
		INSERT INTO hashtags (tag, thread_count, last_used_at)
		VALUES (?, 1, NOW())
		ON CONFLICT (tag) 
		DO UPDATE SET 
			thread_count = hashtags.thread_count + 1,
			last_used_at = NOW()
	`, tag).Error
}

func (r *threadRepository) AddThreadHashtags(threadID uuid.UUID, tags []string) error {
	if len(tags) == 0 {
		return nil
	}

	tx := r.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, tag := range tags {
		threadHashtag := &domain.ThreadHashtag{
			ThreadID:  threadID,
			Tag:       tag,
			CreatedAt: time.Now(),
		}
		if err := tx.Create(threadHashtag).Error; err != nil {
			tx.Rollback()
			return err
		}

		if err := r.IncrementHashtagCount(tag); err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

func (r *threadRepository) GetUserBookmarks(userID uuid.UUID, page, pageSize int) ([]*domain.Thread, int64, error) {
	var threads []*domain.Thread
	var totalCount int64

	err := r.db.Model(&domain.ThreadInteraction{}).
		Where("user_id = ? AND interaction_type = ?", userID, "BOOKMARK").
		Count(&totalCount).Error
	if err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total bookmark: %w", err)
	}

	offset := (page - 1) * pageSize
	err = r.db.Table("threads").
		Joins("INNER JOIN thread_interactions ON threads.id = thread_interactions.thread_id").
		Where("thread_interactions.user_id = ? AND thread_interactions.interaction_type = ? AND threads.status = ?",
			userID, "BOOKMARK", domain.StatusPosted).
		Preload("Categories").
		Preload("Poll").
		Order("thread_interactions.created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&threads).Error

	if err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil thread bookmark: %w", err)
	}

	return threads, totalCount, nil
}

func (r *threadRepository) IsThreadBookmarked(userID, threadID uuid.UUID) (bool, error) {
	return r.CheckInteraction(threadID, userID, "BOOKMARK")
}

func (r *threadRepository) GetThreadReplies(threadID uuid.UUID, page, pageSize int) ([]*domain.Thread, int64, error) {
	repoName := "ThreadRepo"
	log.Printf("[%s GetThreadReplies] Getting replies for thread %s (page %d)", repoName, threadID, page)

	offset := (page - 1) * pageSize
	var replies []*domain.Thread
	var totalCount int64

	err := r.db.Model(&domain.Thread{}).
		Where("parent_thread_id = ? AND status = ?", threadID, domain.StatusPosted).
		Count(&totalCount).Error

	if err != nil {
		log.Printf("ERROR [%s GetThreadReplies] Failed to count replies: %v", repoName, err)
		return nil, 0, err
	}

	err = r.db.
		Where("parent_thread_id = ? AND status = ?", threadID, domain.StatusPosted).
		Order("created_at asc").
		Offset(offset).
		Limit(pageSize).
		Preload("Categories").
		Preload("Poll").
		Find(&replies).Error

	if err != nil {
		log.Printf("ERROR [%s GetThreadReplies] Failed to fetch replies: %v", repoName, err)
		return nil, 0, err
	}

	log.Printf("[%s GetThreadReplies] Found %d replies for thread %s (total: %d)",
		repoName, len(replies), threadID, totalCount)

	return replies, totalCount, nil
}

func (r *threadRepository) FindThreadRepost(originalThreadID uuid.UUID, userID uuid.UUID) (*domain.Thread, error) {
	repoName := "ThreadRepo FindThreadRepost"
	log.Printf("[%s] Finding repost of thread %s by user %s", repoName, originalThreadID, userID)

	var repostThread domain.Thread
	err := r.db.Where("original_thread_id = ? AND user_id = ?", originalThreadID, userID).First(&repostThread).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[%s] No repost found for thread %s by user %s", repoName, originalThreadID, userID)
			return nil, nil
		}
		log.Printf("ERROR [%s] Failed to find repost: %v", repoName, err)
		return nil, fmt.Errorf("gagal mencari repost: %w", err)
	}

	return &repostThread, nil
}

func (r *threadRepository) SearchThreads(query string, page, limit int, sortBy string, requesterID uuid.UUID) ([]*domain.Thread, int64, error) {
	repoName := "ThreadRepo SearchThreads"
	log.Printf("[%s] Searching threads with query: '%s', page: %d, limit: %d, sortBy: %s",
		repoName, query, page, limit, sortBy)

	var threads []*domain.Thread
	var totalCount int64
	offset := (page - 1) * limit

	baseQuery := r.db.Model(&domain.Thread{}).
		Where("status = ?", domain.StatusPosted)

	if query != "" {

		searchCondition := "content ILIKE ? OR EXISTS (SELECT 1 FROM thread_hashtags WHERE thread_hashtags.thread_id = threads.id AND tag ILIKE ?)"
		searchPattern := "%" + query + "%"
		baseQuery = baseQuery.Where(searchCondition, searchPattern, searchPattern)
	}

	switch sortBy {
	case "latest":
		baseQuery = baseQuery.Order("posted_at DESC")
	case "popularity":
		baseQuery = baseQuery.Order("like_count DESC, repost_count DESC, reply_count DESC")
	default:
		baseQuery = baseQuery.Order("posted_at DESC")
	}

	err := baseQuery.Count(&totalCount).Error
	if err != nil {
		log.Printf("ERROR [%s] Failed to count threads: %v", repoName, err)
		return nil, 0, fmt.Errorf("failed to count search results: %w", err)
	}

	err = baseQuery.Offset(offset).Limit(limit).
		Preload("Categories").
		Preload("Poll").
		Find(&threads).Error

	if err != nil {
		log.Printf("ERROR [%s] Failed to fetch threads: %v", repoName, err)
		return nil, 0, fmt.Errorf("failed to fetch search results: %w", err)
	}

	log.Printf("[%s] Found %d threads (total: %d) for query: '%s'",
		repoName, len(threads), totalCount, query)

	return threads, totalCount, nil
}

func (r *threadRepository) SearchMedia(query string, page, limit int, requesterID uuid.UUID) ([]*domain.Thread, int64, error) {
	repoName := "ThreadRepo SearchMedia"
	log.Printf("[%s] Searching media threads with query: '%s', page: %d, limit: %d",
		repoName, query, page, limit)

	var threads []*domain.Thread
	var totalCount int64
	offset := (page - 1) * limit

	baseQuery := r.db.Model(&domain.Thread{}).
		Where("status = ? AND media_urls IS NOT NULL AND ("+
			"(jsonb_typeof(media_urls) = 'array' AND jsonb_array_length(media_urls) > 0) OR "+
			"(jsonb_typeof(media_urls) = 'string' AND media_urls::text != '\"\"' AND media_urls::text != 'null')"+
			")", domain.StatusPosted)

	if query != "" {
		searchCondition := "content ILIKE ? OR EXISTS (SELECT 1 FROM thread_hashtags WHERE thread_hashtags.thread_id = threads.id AND tag ILIKE ?)"
		searchPattern := "%" + query + "%"
		baseQuery = baseQuery.Where(searchCondition, searchPattern, searchPattern)
	}

	baseQuery = baseQuery.Order("posted_at DESC")

	err := baseQuery.Count(&totalCount).Error
	if err != nil {
		log.Printf("ERROR [%s] Failed to count media threads: %v", repoName, err)
		return nil, 0, fmt.Errorf("failed to count media search results: %w", err)
	}

	err = baseQuery.Offset(offset).Limit(limit).
		Preload("Categories").
		Preload("Poll").
		Find(&threads).Error

	if err != nil {
		log.Printf("ERROR [%s] Failed to fetch media threads: %v", repoName, err)
		return nil, 0, fmt.Errorf("failed to fetch media search results: %w", err)
	}

	log.Printf("[%s] Found %d media threads (total: %d) for query: '%s'",
		repoName, len(threads), totalCount, query)

	return threads, totalCount, nil
}

func (r *threadRepository) GetThreadsByHashtag(hashtag string, page, limit int, requesterID uuid.UUID) ([]*domain.Thread, int64, error) {
	repoName := "ThreadRepo GetThreadsByHashtag"
	log.Printf("[%s] Getting threads for hashtag: '%s', page: %d, limit: %d",
		repoName, hashtag, page, limit)

	var threads []*domain.Thread
	var totalCount int64
	offset := (page - 1) * limit

	baseQuery := r.db.Model(&domain.Thread{}).
		Where("status = ? AND EXISTS (SELECT 1 FROM thread_hashtags WHERE thread_hashtags.thread_id = threads.id AND thread_hashtags.tag = ?)",
			domain.StatusPosted, hashtag).
		Order("posted_at DESC")

	err := baseQuery.Count(&totalCount).Error
	if err != nil {
		log.Printf("ERROR [%s] Failed to count threads for hashtag: %v", repoName, err)
		return nil, 0, fmt.Errorf("failed to count hashtag threads: %w", err)
	}

	err = baseQuery.Offset(offset).Limit(limit).
		Preload("Categories").
		Preload("Poll").
		Find(&threads).Error

	if err != nil {
		log.Printf("ERROR [%s] Failed to fetch threads for hashtag: %v", repoName, err)
		return nil, 0, fmt.Errorf("failed to fetch hashtag threads: %w", err)
	}

	log.Printf("[%s] Found %d threads (total: %d) for hashtag: '%s'",
		repoName, len(threads), totalCount, hashtag)

	return threads, totalCount, nil
}
