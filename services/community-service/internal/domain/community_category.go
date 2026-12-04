package domain

import (
	"github.com/google/uuid"
)

type CommunityCategory struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name        string    `gorm:"size:100;not null;uniqueIndex"`
	Description string    `gorm:"size:255"`
}

type CommunityCategoryRepository interface {
	Create(category *CommunityCategory) error
	FindByID(id uuid.UUID) (*CommunityCategory, error)
	FindByName(name string) (*CommunityCategory, error)
	ListCategories() ([]*CommunityCategory, error)
	Update(category *CommunityCategory) error
	Delete(id uuid.UUID) error
}
