package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Follow struct {
	FollowerID uuid.UUID `gorm:"type:uuid;primary_key"`
	FollowedID uuid.UUID `gorm:"type:uuid;primary_key"`
	CreatedAt  time.Time
}

func (Follow) TableName() string {
	return "follows"
}

func (f *Follow) BeforeCreate(tx *gorm.DB) (err error) {
	return nil
}

type FollowRepository interface {
	Follow(followerID, followedID uuid.UUID) error
	Unfollow(followerID, followedID uuid.UUID) error
	IsFollowing(followerID, followedID uuid.UUID) (bool, error)
	CountFollowers(userID uuid.UUID) (int, error)
	CountFollowing(userID uuid.UUID) (int, error)
	FindFollowerIDs(userID uuid.UUID) ([]uuid.UUID, error)
	FindFollowingIDs(userID uuid.UUID) ([]uuid.UUID, error)
	GetFollowers(userID uuid.UUID, page, limit int) ([]uuid.UUID, bool, error)
	GetFollowing(userID uuid.UUID, page, limit int) ([]uuid.UUID, bool, error)
}
