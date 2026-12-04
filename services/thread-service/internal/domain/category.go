// File: thread-service/internal/domain/category.go
package domain

import (
	"github.com/google/uuid"
)

type Category struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name        string    `gorm:"size:100;not null;uniqueIndex"`
	Description string    `gorm:"size:255"`
}

type CategoryRepository interface {
	Create(category *Category) error
	FindByID(id uuid.UUID) (*Category, error)
	FindByName(name string) (*Category, error)
	ListCategories() ([]*Category, error)
	Update(category *Category) error
	Delete(id uuid.UUID) error
}
