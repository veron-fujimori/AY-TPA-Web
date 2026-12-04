package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type ThreadStatus string

const (
	StatusPosted    ThreadStatus = "POSTED"
	StatusScheduled ThreadStatus = "SCHEDULED"
	StatusDeleted   ThreadStatus = "DELETED"
)

type ThreadInteraction struct {
	ThreadID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	InteractionType string    `gorm:"size:20;primaryKey"`
	CreatedAt       time.Time
}

func (ThreadInteraction) TableName() string {
	return "thread_interactions"
}

type Thread struct {
	ID               uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID           uuid.UUID      `gorm:"type:uuid;not null;index"`
	Content          string         `gorm:"type:text"`
	MediaURLs        datatypes.JSON `gorm:"type:jsonb"`
	ReplySetting     string         `gorm:"size:50;not null;default:'EVERYONE'"`
	PostedAt         time.Time      `gorm:"index"`
	ScheduledAt      *time.Time     `gorm:"index"`
	CommunityID      *uuid.UUID     `gorm:"type:uuid;index"`
	IsAdvertisement  bool           `gorm:"not null;default:false"`
	OriginalThreadID *uuid.UUID     `gorm:"type:uuid;index"`
	Status           ThreadStatus   `gorm:"size:20;not null;default:'POSTED';index"`
	CreatedAt        time.Time      `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt        time.Time      `gorm:"default:CURRENT_TIMESTAMP"`
	ReplyCount       int64          `gorm:"default:0"`
	LikeCount        int64          `gorm:"default:0"`
	RepostCount      int64          `gorm:"default:0"`
	BookmarkCount    int64          `gorm:"default:0"`
	IsPinned         bool           `gorm:"default:false"`
	Categories       []*Category    `gorm:"many2many:thread_categories;"`
	Poll             *Poll          `gorm:"foreignKey:ThreadID;constraint:OnDelete:CASCADE;"`
	ParentThreadID   *uuid.UUID     `gorm:"type:uuid;index" json:"parent_thread_id"`
}

func (Thread) TableName() string {
	return "threads"
}

type Hashtag struct {
	Tag         string    `gorm:"type:varchar(100);primaryKey"`
	ThreadCount int64     `gorm:"not null;default:0"`
	LastUsedAt  time.Time `gorm:"not null;index"`
}

func (Hashtag) TableName() string {
	return "hashtags"
}

type ThreadHashtag struct {
	ThreadID  uuid.UUID `gorm:"type:uuid;primaryKey"`
	Tag       string    `gorm:"type:varchar(100);primaryKey"`
	CreatedAt time.Time `gorm:"not null"`
}

type UserPinnedThread struct {
	UserID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	ThreadID uuid.UUID `gorm:"type:uuid;primaryKey"`
	PinnedAt time.Time `gorm:"autoCreateTime"`
}

type ThreadRepository interface {
	CreateThread(thread *Thread, categoryIDs []uuid.UUID) error
	FindThreadByID(id uuid.UUID) (*Thread, error)
	GetThreads(page, pageSize int, feedType string, requesterUserID, targetUserID, communityID uuid.UUID, followingIDs, joinedCommunityIDs []uuid.UUID, threadType string) ([]*Thread, int64, error)
	FindDueScheduledThreads(limit int) ([]*Thread, error)
	MarkThreadAsPosted(threadID uuid.UUID, postedTime time.Time) error
	DeleteThread(threadID, userID uuid.UUID) error
	CreateInteraction(interaction *ThreadInteraction) error
	DeleteInteraction(threadID, userID uuid.UUID, interactionType string) error
	CheckInteraction(threadID, userID uuid.UUID, interactionType string) (bool, error)
	CheckUserHasReplied(threadID, userID uuid.UUID) (bool, error)
	GetLikeCount(threadID uuid.UUID) (int64, error)
	GetRepostCount(threadID uuid.UUID) (int64, error)
	GetBookmarkCount(threadID uuid.UUID) (int64, error)
	GetReplyCount(threadID uuid.UUID) (int64, error)
	PinThread(userID, threadID uuid.UUID) error
	UnpinThread(userID, threadID uuid.UUID) error
	IsThreadPinnedByUser(threadID, userID uuid.UUID) (bool, error)
	GetTrendingHashtags(limit int) ([]*Hashtag, error)
	IncrementHashtagCount(tag string) error
	AddThreadHashtags(threadID uuid.UUID, tags []string) error
	GetUserBookmarks(userID uuid.UUID, page, pageSize int) ([]*Thread, int64, error)
	IsThreadBookmarked(userID, threadID uuid.UUID) (bool, error)
	GetThreadReplies(threadID uuid.UUID, page, pageSize int) ([]*Thread, int64, error)
	FindThreadRepost(originalThreadID uuid.UUID, userID uuid.UUID) (*Thread, error)
	SearchThreads(query string, page, limit int, sortBy string, requesterID uuid.UUID) ([]*Thread, int64, error)
	SearchMedia(query string, page, limit int, requesterID uuid.UUID) ([]*Thread, int64, error)
	GetThreadsByHashtag(hashtag string, page, limit int, requesterID uuid.UUID) ([]*Thread, int64, error)
}
