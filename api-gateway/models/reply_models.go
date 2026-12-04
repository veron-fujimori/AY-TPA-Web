package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ReplyApiResponse struct {
	ID        string           `json:"id"`
	Author    ThreadAuthorInfo `json:"author"`
	Content   string           `json:"content"`
	MediaUrls []string         `json:"mediaUrls"`
	CreatedAt time.Time        `json:"createdAt"`
	ThreadId  string           `json:"threadId"`
	LikeCount int32            `json:"likeCount"`
	IsLiked   bool             `json:"isLiked"`
}

type CreateReplyApiResponse = ReplyApiResponse

type GetRepliesApiResponse struct {
	Replies []ReplyApiResponse `json:"replies"`
	HasMore bool               `json:"hasMore"`
}

type InteractionApiResponse struct {
	LikeCount     int32  `json:"likeCount"`
	RepostCount   int32  `json:"repostCount"`
	BookmarkCount int32  `json:"bookmarkCount"`
	IsLiked       bool   `json:"isLiked"`
	IsBookmarked  bool   `json:"isBookmarked"`
	IsReposted    bool   `json:"isReposted"`
	Message       string `json:"message,omitempty"`
}

type InteractionApiRequest struct {
	Action      string `json:"action" validate:"required,oneof=LIKE UNLIKE REPOST UNREPOST BOOKMARK UNBOOKMARK VOTE"`
	OptionIndex *int   `json:"optionIndex,omitempty" validate:"omitempty,min=0,max=3"`
}

type Reply struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID      `gorm:"type:uuid;not null;index"`
	ThreadID  uuid.UUID      `gorm:"type:uuid;not null;index"`
	Content   string         `gorm:"type:text;not null"`
	MediaURLs datatypes.JSON `gorm:"type:jsonb"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	LikeCount int            `gorm:"not null;default:0"`
}

type ReplyInteraction struct {
	ReplyID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	InteractionType string    `gorm:"size:20;primaryKey"`
	CreatedAt       time.Time
}

type CreateReplyApiRequest struct {
	Content        string   `json:"content" validate:"required,min=1,max=1000"`
	MediaUrls      []string `json:"mediaUrls" validate:"max=1,dive,omitempty,url"`
	ParentThreadId string   `json:"parentThreadId,omitempty" validate:"omitempty,uuid"`
}
type ThreadRepliesResponse struct {
	Replies []ThreadFeedItemApiResponse `json:"replies"`
	HasMore bool                        `json:"hasMore"`
	Total   int64                       `json:"total"`
}

type ReplyRepository interface {
	CreateReply(reply *Reply) error
	FindReplyByID(id uuid.UUID) (*Reply, error)
	ListRepliesByThreadID(threadID uuid.UUID, page, pageSize int) ([]*Reply, int64, error)
	DeleteReply(replyID, userID uuid.UUID) error
	IncrementLikeCount(replyID uuid.UUID) error
	DecrementLikeCount(replyID uuid.UUID) error
	CreateInteraction(interaction *ReplyInteraction) error
	DeleteInteraction(replyID, userID uuid.UUID, interactionType string) error
	CheckInteraction(replyID, userID uuid.UUID, interactionType string) (bool, error)
	GetLikeCount(replyID uuid.UUID) (int64, error)
}
