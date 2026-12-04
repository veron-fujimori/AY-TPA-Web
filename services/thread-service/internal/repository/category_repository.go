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
	categoryListCacheTTL = 1 * time.Hour
	categoryListCacheKey = "categories:all"
)

type categoryRepository struct {
	db          *gorm.DB
	redisClient *redis.Client
}

func NewCategoryRepository(db *gorm.DB, rdb *redis.Client) domain.CategoryRepository {
	if db == nil {
		log.Fatal("FATAL: Cannot create CategoryRepository with nil DB")
	}
	return &categoryRepository{db: db, redisClient: rdb}
}

func (r *categoryRepository) invalidateCategoryCache(ctx context.Context) {
	if r.redisClient == nil {
		return
	}
	log.Printf("[Cache Invalidate Category] Deleting list key: %s", categoryListCacheKey)
	r.redisClient.Del(ctx, categoryListCacheKey).Err()
}

func (r *categoryRepository) Create(category *domain.Category) error {

	repoName := "CategoryRepo Create"
	var existing domain.Category
	if err := r.db.Where("name = ?", category.Name).First(&existing).Error; err == nil {
		return errors.New("category name already exists")
	}

	if category.ID == uuid.Nil {
		category.ID = uuid.New()
	}
	err := r.db.Create(category).Error
	if err != nil {
		log.Printf("ERROR [%s]: %v", repoName, err)
		return fmt.Errorf("failed save category: %w", err)
	}

	if r.redisClient != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		r.invalidateCategoryCache(ctx)
	}
	return nil
}

func (r *categoryRepository) FindByID(id uuid.UUID) (*domain.Category, error) {

	var category domain.Category
	err := r.db.First(&category, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}
	return &category, nil
}

func (r *categoryRepository) FindByName(name string) (*domain.Category, error) {

	var category domain.Category
	err := r.db.First(&category, "name = ?", name).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &category, nil
}

func (r *categoryRepository) ListCategories() ([]*domain.Category, error) {
	repoName := "CategoryRepo ListCategories"

	cacheKey := categoryListCacheKey
	canUseCache := r.redisClient != nil
	if canUseCache {
		ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
		defer cancel()
		cachedResult, errGet := r.redisClient.Get(ctx, cacheKey).Result()
		if errGet == nil {
			var categories []*domain.Category
			if json.Unmarshal([]byte(cachedResult), &categories) == nil {
				log.Printf("[Cache %s] HIT Key: %s", repoName, cacheKey)
				return categories, nil
			}
			log.Printf("WARN [Cache %s] Failed unmarshal key %s", repoName, cacheKey)
		} else if errGet != redis.Nil {
			log.Printf("WARN [Cache %s] Redis GET error key %s: %v", repoName, cacheKey, errGet)
			canUseCache = false
		} else {
			log.Printf("[Cache %s] MISS Key: %s", repoName, cacheKey)
		}
	}

	log.Printf("[DB %s] Fetching all categories from DB", repoName)
	var categories []*domain.Category
	err := r.db.Order("name asc").Find(&categories).Error
	if err != nil {
		log.Printf("ERROR [DB %s]: %v", repoName, err)
		return nil, err
	}

	if canUseCache && err == nil {
		if serialized, errM := json.Marshal(categories); errM == nil {
			ctxSet, cancelSet := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancelSet()
			errS := r.redisClient.Set(ctxSet, cacheKey, serialized, categoryListCacheTTL).Err()
			if errS == nil {
				log.Printf("[Cache %s] Stored list in cache (Key: %s)", repoName, cacheKey)
			} else {
				log.Printf("WARN [Cache %s] Failed SET cache (Key: %s): %v", repoName, cacheKey, errS)
			}
		} else {
			log.Printf("WARN [Cache %s] Failed marshal list (Key: %s): %v", repoName, cacheKey, errM)
		}
	}
	return categories, nil
}

func (r *categoryRepository) Update(category *domain.Category) error {

	repoName := "CategoryRepo Update"
	var conflicting domain.Category
	err := r.db.Where("name = ? AND id != ?", category.Name, category.ID).First(&conflicting).Error
	if err == nil {
		return errors.New("category name already used")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("failed check name: %w", err)
	}
	result := r.db.Save(category)
	if result.Error != nil {
		log.Printf("ERROR [%s]: %v", repoName, result.Error)
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("category not found")
	}
	if r.redisClient != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		r.invalidateCategoryCache(ctx)
	}
	return nil
}

func (r *categoryRepository) Delete(id uuid.UUID) error {
	repoName := "CategoryRepo Delete"

	
	tx := r.db.Begin()
	if tx.Error != nil {
		log.Printf("ERROR [%s]: Failed to start transaction: %v", repoName, tx.Error)
		return tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	
	
	err := tx.Exec("DELETE FROM thread_categories WHERE category_id = ?", id).Error
	if err != nil {
		tx.Rollback()
		log.Printf("ERROR [%s]: Failed to remove category references from threads: %v", repoName, err)
		return err
	}

	
	err = tx.Delete(&domain.Category{}, id).Error
	if err != nil {
		tx.Rollback()
		log.Printf("ERROR [%s]: Failed to delete category: %v", repoName, err)
		return err
	}

	
	if err := tx.Commit().Error; err != nil {
		log.Printf("ERROR [%s]: Failed to commit transaction: %v", repoName, err)
		return err
	}

	if r.redisClient != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		r.invalidateCategoryCache(ctx)
	}

	log.Printf("[%s] Successfully deleted category %s and removed all thread references", repoName, id)
	return nil
}
