package repository

import (
	"errors"
	"fmt"
	"log"

	"github.com/Acad600-TPA/WEB-VM-242/services/community-service/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type communityCategoryRepository struct {
	db *gorm.DB
}

func NewCommunityCategoryRepository(db *gorm.DB) domain.CommunityCategoryRepository {
	if db == nil {
		log.Fatal("FATAL: Cannot create CommunityCategoryRepository with nil DB")
	}
	return &communityCategoryRepository{db: db}
}

func (r *communityCategoryRepository) Create(category *domain.CommunityCategory) error {
	repoName := "CommunityCategoryRepo Create"
	var existing domain.CommunityCategory
	if err := r.db.Where("name = ?", category.Name).First(&existing).Error; err == nil {
		return errors.New("community category name already exists")
	}
	if category.ID == uuid.Nil {
		category.ID = uuid.New()
	}

	err := r.db.Create(category).Error
	if err != nil {
		log.Printf("ERROR [%s]: %v", repoName, err)
		return err
	}

	log.Printf("[%s] Created community category: %s", repoName, category.Name)
	return nil
}

func (r *communityCategoryRepository) FindByID(id uuid.UUID) (*domain.CommunityCategory, error) {
	repoName := "CommunityCategoryRepo FindByID"
	var category domain.CommunityCategory
	err := r.db.Where("id = ?", id).First(&category).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("WARN [%s]: Community category not found with ID %s", repoName, id)
			return nil, errors.New("community category not found")
		}
		log.Printf("ERROR [%s]: %v", repoName, err)
		return nil, err
	}
	return &category, nil
}

func (r *communityCategoryRepository) FindByName(name string) (*domain.CommunityCategory, error) {
	repoName := "CommunityCategoryRepo FindByName"
	var category domain.CommunityCategory
	err := r.db.Where("name = ?", name).First(&category).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("WARN [%s]: Community category not found with name %s", repoName, name)
			return nil, errors.New("community category not found")
		}
		log.Printf("ERROR [%s]: %v", repoName, err)
		return nil, err
	}
	return &category, nil
}

func (r *communityCategoryRepository) ListCategories() ([]*domain.CommunityCategory, error) {
	repoName := "CommunityCategoryRepo ListCategories"

	log.Printf("[DB %s] Fetching all community categories from DB", repoName)
	var categories []*domain.CommunityCategory
	err := r.db.Order("name asc").Find(&categories).Error
	if err != nil {
		log.Printf("ERROR [DB %s]: %v", repoName, err)
		return nil, err
	}

	return categories, nil
}

func (r *communityCategoryRepository) Update(category *domain.CommunityCategory) error {
	repoName := "CommunityCategoryRepo Update"
	var conflicting domain.CommunityCategory
	err := r.db.Where("name = ? AND id != ?", category.Name, category.ID).First(&conflicting).Error
	if err == nil {
		return errors.New("community category name already used")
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
		return errors.New("community category not found")
	}

	log.Printf("[%s] Updated community category: %s", repoName, category.Name)
	return nil
}

func (r *communityCategoryRepository) Delete(id uuid.UUID) error {
	repoName := "CommunityCategoryRepo Delete"

	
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

	
	err := tx.Model(&domain.Community{}).Where("category_id = ?", id).Update("category_id", nil).Error
	if err != nil {
		tx.Rollback()
		log.Printf("ERROR [%s]: Failed to remove category references from communities: %v", repoName, err)
		return err
	}

	
	err = tx.Delete(&domain.CommunityCategory{}, id).Error
	if err != nil {
		tx.Rollback()
		log.Printf("ERROR [%s]: Failed to delete category: %v", repoName, err)
		return err
	}

	
	if err := tx.Commit().Error; err != nil {
		log.Printf("ERROR [%s]: Failed to commit transaction: %v", repoName, err)
		return err
	}

	log.Printf("[%s] Successfully deleted community category %s and removed all community references", repoName, id)
	return nil
}
