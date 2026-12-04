package repository

import (
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/chat-service/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type chatRepository struct {
	db *gorm.DB
}

func NewChatRepository(db *gorm.DB) domain.ChatRepository {
	return &chatRepository{db: db}
}

func (r *chatRepository) CreateChat(chat *domain.Chat) error {
	return r.db.Create(chat).Error
}

func (r *chatRepository) GetChatByID(id uuid.UUID) (*domain.Chat, error) {
	var chat domain.Chat
	err := r.db.Where("id = ?", id).First(&chat).Error
	if err != nil {
		return nil, err
	}
	return &chat, nil
}

func (r *chatRepository) GetChatsByUserID(userID uuid.UUID, page, limit int) ([]*domain.Chat, int64, error) {
	var chats []*domain.Chat
	var total int64

	offset := (page - 1) * limit

	query := r.db.Table("chats").
		Select("DISTINCT ON (chats.id) chats.*").
		Joins("JOIN chat_participants ON chats.id = chat_participants.chat_id").
		Where("chat_participants.user_id = ?", userID).
		Order("chats.id, chats.created_at ASC")

	countQuery := r.db.Table("chats").
		Select("COUNT(DISTINCT chats.id)").
		Joins("JOIN chat_participants ON chats.id = chat_participants.chat_id").
		Where("chat_participants.user_id = ?", userID)

	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Find(&chats).Error; err != nil {
		return nil, 0, err
	}

	return chats, total, nil
}

func (r *chatRepository) UpdateChat(chat *domain.Chat) error {
	return r.db.Save(chat).Error
}

func (r *chatRepository) DeleteChat(id uuid.UUID) error {

	tx := r.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	if err := tx.Where("chat_id = ?", id).Delete(&domain.Message{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Where("chat_id = ?", id).Delete(&domain.ChatParticipant{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Where("id = ?", id).Delete(&domain.Chat{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (r *chatRepository) AddParticipant(chatID, userID uuid.UUID) error {
	participant := &domain.ChatParticipant{
		ChatID:   chatID,
		UserID:   userID,
		JoinedAt: time.Now(),
	}
	return r.db.Create(participant).Error
}

func (r *chatRepository) RemoveParticipant(chatID, userID uuid.UUID) error {
	return r.db.Where("chat_id = ? AND user_id = ?", chatID, userID).Delete(&domain.ChatParticipant{}).Error
}

func (r *chatRepository) IsParticipant(chatID, userID uuid.UUID) bool {
	var count int64
	r.db.Model(&domain.ChatParticipant{}).Where("chat_id = ? AND user_id = ?", chatID, userID).Count(&count)
	return count > 0
}

func (r *chatRepository) GetParticipants(chatID uuid.UUID) ([]uuid.UUID, error) {
	var participants []domain.ChatParticipant
	var userIDs []uuid.UUID

	err := r.db.Where("chat_id = ?", chatID).Find(&participants).Error
	if err != nil {
		return nil, err
	}

	for _, p := range participants {
		userIDs = append(userIDs, p.UserID)
	}

	return userIDs, nil
}

type messageRepository struct {
	db *gorm.DB
}

func NewMessageRepository(db *gorm.DB) domain.MessageRepository {
	return &messageRepository{db: db}
}

func (r *messageRepository) CreateMessage(message *domain.Message) error {

	if message.ID == uuid.Nil {
		message.ID = uuid.New()
	}
	return r.db.Create(message).Error
}

func (r *messageRepository) GetMessageByID(id uuid.UUID) (*domain.Message, error) {
	var message domain.Message
	err := r.db.Where("id = ?", id).First(&message).Error
	if err != nil {
		return nil, err
	}
	return &message, nil
}

func (r *messageRepository) GetMessagesByChatID(chatID uuid.UUID, page, limit int) ([]*domain.Message, int64, error) {
	var messages []*domain.Message
	var total int64
	offset := (page - 1) * limit

	query := r.db.Model(&domain.Message{}).Where("chat_id = ? AND is_deleted = false", chatID).Order("created_at DESC")
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Offset(offset).Limit(limit).Find(&messages).Error; err != nil {
		return nil, 0, err
	}
	return messages, total, nil
}

func (r *messageRepository) UpdateMessage(message *domain.Message) error {
	return r.db.Save(message).Error
}

func (r *messageRepository) DeleteMessage(id uuid.UUID) error {
	return r.db.Model(&domain.Message{}).Where("id = ?", id).Update("is_deleted", true).Error
}

func (r *messageRepository) SearchMessages(userID uuid.UUID, query string, chatID *uuid.UUID, page, limit int) ([]*domain.Message, int64, error) {
	var messages []*domain.Message
	var total int64

	offset := (page - 1) * limit

	dbQuery := r.db.Table("messages").
		Joins("JOIN chat_participants ON messages.chat_id = chat_participants.chat_id").
		Where("chat_participants.user_id = ? AND messages.is_deleted = false AND messages.content ILIKE ?", userID, "%"+query+"%")

	if chatID != nil {
		dbQuery = dbQuery.Where("messages.chat_id = ?", *chatID)
	}

	dbQuery = dbQuery.Order("messages.created_at DESC")

	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := dbQuery.Offset(offset).Limit(limit).Find(&messages).Error; err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}

func (r *messageRepository) CanUnsendMessage(messageID, userID uuid.UUID) bool {
	var message domain.Message
	err := r.db.Where("id = ? AND sender_id = ? AND is_deleted = false", messageID, userID).First(&message).Error
	if err != nil {
		return false
	}

	return time.Since(message.CreatedAt) <= time.Minute
}
