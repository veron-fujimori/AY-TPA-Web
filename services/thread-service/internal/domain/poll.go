package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type PollStatus string

const (
	PollStatusActive PollStatus = "ACTIVE"
	PollStatusClosed PollStatus = "CLOSED"
)

type Poll struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ThreadID        uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex"`
	Question        string         `gorm:"not null;size:255"`
	Options         datatypes.JSON `gorm:"type:jsonb;not null"`
	DurationMinutes int32          `gorm:"not null"`
	ExpiresAt       time.Time      `gorm:"index"`
	Status          PollStatus     `gorm:"size:10;not null;default:'ACTIVE';index"`
	CreatedAt       time.Time      `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt       time.Time      `gorm:"default:CURRENT_TIMESTAMP"`
}

type PollVote struct {
	PollID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	OptionIndex int       `gorm:"not null"`
	VotedAt     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

type PollRepository interface {
	FindByID(id uuid.UUID) (*Poll, error)
	FindDueActivePolls(limit int) ([]*Poll, error)
	MarkPollAsClosed(pollID uuid.UUID) error
	CreateOrUpdateVote(vote *PollVote) (didVoteChange bool, err error)
	GetUserVoteForPoll(pollID, userID uuid.UUID) (*PollVote, error)
	GetPollResults(pollID uuid.UUID) (results map[int]int64, totalVotes int64, err error)
}
