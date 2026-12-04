package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Username         string     `gorm:"size:50;not null;uniqueIndex"`
	Bio              string     `gorm:"type:text"`
	Email            string     `gorm:"size:255;not null;uniqueIndex"`
	Name             string     `gorm:"size:255;not null"`
	DateOfBirth      *time.Time `gorm:"type:date"`
	Gender           string     `gorm:"size:20"`
	Password         string     `gorm:"size:255;not null"`
	ProfilePicture   string     `gorm:"size:255"`
	Banner           string     `gorm:"size:255"`
	SecurityQuestion string     `gorm:"type:varchar(255)"`
	SecurityAnswer   string     `gorm:"type:varchar(255)"`
	GoogleID         *string    `gorm:"uniqueIndex"`
	FollowerCount    int64
	FollowingCount   int64
	IsEmailVerified  bool `gorm:"not null;default:false"`
	IsVerified       bool `gorm:"not null;default:false"`
	IsPrivate        bool `gorm:"not null;default:false"`
	IsBanned         bool `gorm:"not null;default:false"`
	IsDeactivated    bool `gorm:"not null;default:false"`
	IsSubscribe      bool `gorm:"not null;default:false"`
	IsAdmin          bool `gorm:"not null;default:false"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
}
type UserRepository interface {
	Create(user *User) error
	FindByID(id uuid.UUID) (*User, error)
	FindByUsername(username string) (*User, error)
	FindByEmail(email string) (*User, error)
	FindByGoogleID(googleID string) (*User, error)
	Update(user *User) error
	Delete(id uuid.UUID) error
	FindUsersByIDs(ids []uuid.UUID) ([]*User, error)
	GetTopUsersFollowers(limit int) ([]*User, error)
	List(page, limit int, query string) ([]*User, int64, error)
	GetUsersWithPagination(page, limit int) ([]*User, int64, error)
	GetTotalUsersCount() (int64, error)
	GetSubscribedUsers() ([]*User, error)
}
