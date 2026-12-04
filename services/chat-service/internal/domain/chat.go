package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Chat struct {
	ID            uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name          string         `gorm:"size:255"`
	IsGroup       bool           `gorm:"not null;default:false"`
	CreatedBy     uuid.UUID      `gorm:"type:uuid;not null"`
	Participants  datatypes.JSON `gorm:"type:jsonb"`
	LastMessage   string         `gorm:"type:text"`
	LastMessageAt *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type Message struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ChatID    uuid.UUID `gorm:"type:uuid;not null;index"`
	SenderID  uuid.UUID `gorm:"type:uuid;not null"`
	Content   string    `gorm:"type:text"`
	Type      string    `gorm:"size:20;not null;default:'text'"`
	MediaURL  string    `gorm:"size:500"`
	IsDeleted bool      `gorm:"not null;default:false"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Chat      Chat `gorm:"foreignKey:ChatID"`
}

type ChatParticipant struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ChatID   uuid.UUID `gorm:"type:uuid;not null"`
	UserID   uuid.UUID `gorm:"type:uuid;not null"`
	JoinedAt time.Time
	Chat     Chat `gorm:"foreignKey:ChatID"`
}

type ChatRepository interface {
	CreateChat(chat *Chat) error
	GetChatByID(id uuid.UUID) (*Chat, error)
	GetChatsByUserID(userID uuid.UUID, page, limit int) ([]*Chat, int64, error)
	UpdateChat(chat *Chat) error
	DeleteChat(id uuid.UUID) error
	AddParticipant(chatID, userID uuid.UUID) error
	RemoveParticipant(chatID, userID uuid.UUID) error
	IsParticipant(chatID, userID uuid.UUID) bool
	GetParticipants(chatID uuid.UUID) ([]uuid.UUID, error)
}

type MessageRepository interface {
	CreateMessage(message *Message) error
	GetMessageByID(id uuid.UUID) (*Message, error)
	GetMessagesByChatID(chatID uuid.UUID, page, limit int) ([]*Message, int64, error)
	UpdateMessage(message *Message) error
	DeleteMessage(id uuid.UUID) error
	SearchMessages(userID uuid.UUID, query string, chatID *uuid.UUID, page, limit int) ([]*Message, int64, error)
	CanUnsendMessage(messageID, userID uuid.UUID) bool
}
