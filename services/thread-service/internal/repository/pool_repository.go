package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/internal/domain"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	pollResultCacheTTL = 5 * time.Minute
	userVoteCacheTTL   = 1 * time.Hour
)

type pollRepository struct {
	db          *gorm.DB
	redisClient *redis.Client
}

func NewPollRepository(db *gorm.DB, rdb *redis.Client) domain.PollRepository {
	if db == nil {
		log.Fatal("FATAL: Cannot create PollRepository with nil DB")
	}
	return &pollRepository{db: db, redisClient: rdb}
}

func generatePollResultCacheKey(pollID uuid.UUID) string {
	return fmt.Sprintf("poll:results:%s", pollID)
}
func generateUserVoteCacheKey(pollID, userID uuid.UUID) string {
	return fmt.Sprintf("poll:uservote:%s:%s", pollID, userID)
}

func (r *pollRepository) invalidatePollCache(ctx context.Context, pollID uuid.UUID) {
	if r.redisClient == nil {
		return
	}
	keyResult := generatePollResultCacheKey(pollID)

	log.Printf("[Cache Invalidate Poll] Deleting result key: %s", keyResult)
	err := r.redisClient.Del(ctx, keyResult).Err()
	if err != nil && err != redis.Nil {
		log.Printf("WARN [Cache Invalidate Poll] Failed delete result key %s: %v", keyResult, err)
	}
}

func (r *pollRepository) FindByID(id uuid.UUID) (*domain.Poll, error) {

	var poll domain.Poll
	err := r.db.First(&poll, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("poll tidak ditemukan")
		}
		log.Printf("ERROR [Repo]: Failed find poll by ID %s: %v", id, err)
		return nil, fmt.Errorf("gagal mengambil poll: %w", err)
	}
	return &poll, nil
}

func (r *pollRepository) FindDueActivePolls(limit int) ([]*domain.Poll, error) {
	var polls []*domain.Poll
	now := time.Now().UTC()
	err := r.db.Where("status = ? AND expires_at <= ?", domain.PollStatusActive, now).
		Order("expires_at asc").Limit(limit).Find(&polls).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return polls, nil
		}
		log.Printf("ERROR [Repo]: Failed find due active polls: %v", err)
		return nil, fmt.Errorf("gagal mencari poll aktif: %w", err)
	}
	return polls, nil
}

func (r *pollRepository) MarkPollAsClosed(pollID uuid.UUID) error {
	result := r.db.Model(&domain.Poll{}).Where("id = ? AND status = ?", pollID, domain.PollStatusActive).
		Update("status", domain.PollStatusClosed)
	if result.Error != nil {
		log.Printf("ERROR [Repo]: Failed mark poll %s closed: %v", pollID, result.Error)
		return fmt.Errorf("gagal menutup poll: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		log.Printf("WARN [Repo]: Poll %s already closed or not found.", pollID)
	} else {
		log.Printf("INFO [Repo]: Poll %s marked CLOSED.", pollID)
	}

	if result.Error == nil && result.RowsAffected > 0 && r.redisClient != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		r.invalidatePollCache(ctx, pollID)
	}
	return nil
}

func (r *pollRepository) CreateOrUpdateVote(vote *domain.PollVote) (didVoteChange bool, err error) {

	var poll domain.Poll
	errPoll := r.db.Select("status").First(&poll, "id = ?", vote.PollID).Error
	if errPoll != nil {
		if errors.Is(errPoll, gorm.ErrRecordNotFound) {
			return false, errors.New("poll tidak ditemukan")
		}
		return false, fmt.Errorf("gagal memeriksa status poll: %w", errPoll)
	}
	if poll.Status == domain.PollStatusClosed {
		return false, errors.New("poll sudah ditutup")
	}

	err = r.db.Transaction(func(tx *gorm.DB) error {
		var existingVote domain.PollVote
		found := false
		errTx := tx.Where("poll_id = ? AND user_id = ?", vote.PollID, vote.UserID).First(&existingVote).Error
		if errTx != nil && !errors.Is(errTx, gorm.ErrRecordNotFound) {
			return fmt.Errorf("gagal cek vote: %w", errTx)
		}
		found = !errors.Is(errTx, gorm.ErrRecordNotFound)

		if found {
			if existingVote.OptionIndex == vote.OptionIndex {
				didVoteChange = false
				return nil
			}
			errUpd := tx.Model(&existingVote).Where("poll_id = ? AND user_id = ?", vote.PollID, vote.UserID).
				Updates(map[string]interface{}{"option_index": vote.OptionIndex, "voted_at": time.Now()}).Error
			if errUpd != nil {
				return fmt.Errorf("gagal update vote: %w", errUpd)
			}
			didVoteChange = true
		} else {
			errCre := tx.Create(vote).Error
			if errCre != nil {
				return fmt.Errorf("gagal simpan vote: %w", errCre)
			}
			didVoteChange = true
		}
		return nil
	})

	if err == nil && didVoteChange && r.redisClient != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		r.invalidatePollCache(ctx, vote.PollID)
		userVoteKey := generateUserVoteCacheKey(vote.PollID, vote.UserID)
		errDel := r.redisClient.Del(ctx, userVoteKey).Err()
		if errDel != nil {
			log.Printf("WARN [Cache Invalidate Vote] Failed delete user vote key %s: %v", userVoteKey, errDel)
		}
	}

	return didVoteChange, err
}

func (r *pollRepository) GetUserVoteForPoll(pollID, userID uuid.UUID) (*domain.PollVote, error) {

	cacheKey := generateUserVoteCacheKey(pollID, userID)
	canUseCache := r.redisClient != nil
	if canUseCache {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		cachedVoteData, errGet := r.redisClient.Get(ctx, cacheKey).Result()
		if errGet == nil {
			var vote domain.PollVote
			if json.Unmarshal([]byte(cachedVoteData), &vote) == nil {
				log.Printf("[Cache UserVote] HIT for key: %s", cacheKey)
				return &vote, nil
			}
			log.Printf("WARN [Cache UserVote] Failed unmarshal cached data (Key: %s)", cacheKey)
		} else if errGet != redis.Nil {
			log.Printf("WARN [Cache UserVote] Redis GET error (Key: %s): %v", cacheKey, errGet)
			canUseCache = false
		} else {
			log.Printf("[Cache UserVote] MISS for key: %s", cacheKey)
		}
	}

	var vote domain.PollVote
	err := r.db.Where("poll_id = ? AND user_id = ?", pollID, userID).First(&vote).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		log.Printf("ERROR [Repo]: Failed get user vote for poll %s user %s: %v", pollID, userID, err)
		return nil, fmt.Errorf("gagal mengambil vote pengguna: %w", err)
	}

	if canUseCache && err == nil {
		if serialized, errM := json.Marshal(vote); errM == nil {
			ctxSet, cancelSet := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancelSet()
			errS := r.redisClient.Set(ctxSet, cacheKey, serialized, userVoteCacheTTL).Err()
			if errS == nil {
				log.Printf("[Cache UserVote] Stored DB result in cache (Key: %s)", cacheKey)
			} else {
				log.Printf("WARN [Cache UserVote] Failed SET cache (Key: %s): %v", cacheKey, errS)
			}
		} else {
			log.Printf("WARN [Cache UserVote] Failed marshal vote (Key: %s): %v", cacheKey, errM)
		}
	}

	return &vote, nil
}

func (r *pollRepository) GetPollResults(pollID uuid.UUID) (results map[int]int64, totalVotes int64, err error) {

	cacheKey := generatePollResultCacheKey(pollID)
	canUseCache := r.redisClient != nil
	if canUseCache {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		cachedResultData, errGet := r.redisClient.Get(ctx, cacheKey).Result()
		if errGet == nil {
			var cachedResults struct {
				Results    map[int]int64 `json:"results"`
				TotalVotes int64         `json:"totalVotes"`
			}
			if json.Unmarshal([]byte(cachedResultData), &cachedResults) == nil {
				log.Printf("[Cache PollResult] HIT for key: %s", cacheKey)
				return cachedResults.Results, cachedResults.TotalVotes, nil
			}
			log.Printf("WARN [Cache PollResult] Failed unmarshal cached data (Key: %s)", cacheKey)
		} else if errGet != redis.Nil {
			log.Printf("WARN [Cache PollResult] Redis GET error (Key: %s): %v", cacheKey, errGet)
			canUseCache = false
		} else {
			log.Printf("[Cache PollResult] MISS for key: %s", cacheKey)
		}
	}

	results = make(map[int]int64)
	var voteCounts []struct {
		OptionIndex int
		Count       int64
	}
	dbResult := r.db.Model(&domain.PollVote{}).Select("option_index, COUNT(*) as count").
		Where("poll_id = ?", pollID).Group("option_index").Find(&voteCounts)
	if dbResult.Error != nil {
		log.Printf("ERROR [Repo]: Failed get poll results for poll %s: %v", pollID, dbResult.Error)
		return nil, 0, fmt.Errorf("gagal menghitung hasil poll: %w", dbResult.Error)
	}

	totalVotes = 0
	for _, vc := range voteCounts {
		results[vc.OptionIndex] = vc.Count
		totalVotes += vc.Count
	}

	if canUseCache && dbResult.Error == nil {
		resultsToCache := struct {
			Results    map[int]int64 `json:"results"`
			TotalVotes int64         `json:"totalVotes"`
		}{results, totalVotes}
		if serialized, errM := json.Marshal(resultsToCache); errM == nil {
			ctxSet, cancelSet := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancelSet()
			errS := r.redisClient.Set(ctxSet, cacheKey, serialized, pollResultCacheTTL).Err()
			if errS == nil {
				log.Printf("[Cache PollResult] Stored DB result in cache (Key: %s)", cacheKey)
			} else {
				log.Printf("WARN [Cache PollResult] Failed SET cache (Key: %s): %v", cacheKey, errS)
			}
		} else {
			log.Printf("WARN [Cache PollResult] Failed marshal results (Key: %s): %v", cacheKey, errM)
		}
	}

	return results, totalVotes, nil
}
