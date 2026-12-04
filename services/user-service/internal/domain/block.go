package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserBlock struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	BlockerID uuid.UUID `gorm:"type:uuid;not null;index:idx_blocker_blocked,unique"`
	BlockedID uuid.UUID `gorm:"type:uuid;not null;index:idx_blocker_blocked,unique"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Blocker     User `gorm:"foreignKey:BlockerID"`
	BlockedUser User `gorm:"foreignKey:BlockedID"`
}

type UserBlockRepository interface {
	BlockUser(blockerID, blockedID uuid.UUID) error
	UnblockUser(blockerID, blockedID uuid.UUID) error
	IsBlocked(blockerID, blockedID uuid.UUID) (bool, error)
	GetBlockedUsers(userID uuid.UUID, page, limit int) ([]*User, int64, error)
	GetBlockingUsers(userID uuid.UUID, page, limit int) ([]*User, int64, error)
}
