package repository

import (
	"log"

	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type blockRepository struct {
	db *gorm.DB
}

func NewBlockRepository(db *gorm.DB) domain.UserBlockRepository {
	return &blockRepository{
		db: db,
	}
}

func (r *blockRepository) BlockUser(blockerID, blockedID uuid.UUID) error {
	log.Printf("[BlockRepo] User %s blocking user %s", blockerID, blockedID)

	var exists bool
	err := r.db.Model(&domain.UserBlock{}).
		Select("count(*) > 0").
		Where("blocker_id = ? AND blocked_id = ?", blockerID, blockedID).
		Find(&exists).Error

	if err != nil {
		log.Printf("ERROR [BlockRepo] Failed to check if already blocked: %v", err)
		return err
	}

	if exists {
		log.Printf("[BlockRepo] User %s has already blocked user %s", blockerID, blockedID)
		return nil
	}

	block := &domain.UserBlock{
		BlockerID: blockerID,
		BlockedID: blockedID,
	}

	err = r.db.Create(block).Error
	if err != nil {
		log.Printf("ERROR [BlockRepo] Failed to create block relationship: %v", err)
		return err
	}

	log.Printf("[BlockRepo] Successfully created block relationship: %s -> %s", blockerID, blockedID)
	return nil
}

func (r *blockRepository) UnblockUser(blockerID, blockedID uuid.UUID) error {
	log.Printf("[BlockRepo] User %s unblocking user %s", blockerID, blockedID)

	result := r.db.Where("blocker_id = ? AND blocked_id = ?", blockerID, blockedID).
		Delete(&domain.UserBlock{})

	if result.Error != nil {
		log.Printf("ERROR [BlockRepo] Failed to unblock: %v", result.Error)
		return result.Error
	}

	if result.RowsAffected == 0 {
		log.Printf("[BlockRepo] No block relationship found to delete: %s -> %s", blockerID, blockedID)
		return nil
	}

	log.Printf("[BlockRepo] Successfully unblocked: %s -> %s", blockerID, blockedID)
	return nil
}

func (r *blockRepository) IsBlocked(blockerID, blockedID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.Model(&domain.UserBlock{}).
		Select("count(*) > 0").
		Where("blocker_id = ? AND blocked_id = ?", blockerID, blockedID).
		Find(&exists).Error

	if err != nil {
		log.Printf("ERROR [BlockRepo] Failed to check block status: %v", err)
		return false, err
	}

	return exists, nil
}

func (r *blockRepository) GetBlockedUsers(userID uuid.UUID, page, limit int) ([]*domain.User, int64, error) {
	offset := (page - 1) * limit
	var users []*domain.User
	var total int64

	err := r.db.Model(&domain.UserBlock{}).
		Where("blocker_id = ?", userID).
		Count(&total).Error

	if err != nil {
		log.Printf("ERROR [BlockRepo] Failed to count blocked users: %v", err)
		return nil, 0, err
	}

	err = r.db.Table("user_blocks").
		Select("users.*").
		Joins("JOIN users ON users.id = user_blocks.blocked_id").
		Where("user_blocks.blocker_id = ?", userID).
		Offset(offset).
		Limit(limit).
		Find(&users).Error

	if err != nil {
		log.Printf("ERROR [BlockRepo] Failed to get blocked users: %v", err)
		return nil, 0, err
	}

	return users, total, nil
}

func (r *blockRepository) GetBlockingUsers(userID uuid.UUID, page, limit int) ([]*domain.User, int64, error) {
	offset := (page - 1) * limit
	var users []*domain.User
	var total int64

	err := r.db.Model(&domain.UserBlock{}).
		Where("blocked_id = ?", userID).
		Count(&total).Error

	if err != nil {
		log.Printf("ERROR [BlockRepo] Failed to count blocking users: %v", err)
		return nil, 0, err
	}

	err = r.db.Table("user_blocks").
		Select("users.*").
		Joins("JOIN users ON users.id = user_blocks.blocker_id").
		Where("user_blocks.blocked_id = ?", userID).
		Offset(offset).
		Limit(limit).
		Find(&users).Error

	if err != nil {
		log.Printf("ERROR [BlockRepo] Failed to get blocking users: %v", err)
		return nil, 0, err
	}

	return users, total, nil
}
