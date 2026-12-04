package repository

import (
	"log"

	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type followRepository struct {
	db *gorm.DB
}

func NewFollowRepository(db *gorm.DB) domain.FollowRepository {
	return &followRepository{
		db: db,
	}
}

func (r *followRepository) Follow(followerID, followedID uuid.UUID) error {
	log.Printf("[FollowRepo] User %s following user %s", followerID, followedID)

	var exists bool
	err := r.db.Model(&domain.Follow{}).
		Select("count(*) > 0").
		Where("follower_id = ? AND followed_id = ?", followerID, followedID).
		Find(&exists).Error

	if err != nil {
		log.Printf("ERROR [FollowRepo] Failed to check if already following: %v", err)
		return err
	}

	if exists {

		log.Printf("[FollowRepo] User %s is already following user %s", followerID, followedID)
		return nil
	}

	follow := &domain.Follow{
		FollowerID: followerID,
		FollowedID: followedID,
	}

	err = r.db.Create(follow).Error
	if err != nil {
		log.Printf("ERROR [FollowRepo] Failed to create follow relationship: %v", err)
		return err
	}

	err = r.db.Model(&domain.User{}).
		Where("id = ?", followedID).
		UpdateColumn("follower_count", gorm.Expr("follower_count + ?", 1)).Error

	if err != nil {
		log.Printf("ERROR [FollowRepo] Failed to update follower count: %v", err)

	}

	log.Printf("[FollowRepo] Successfully created follow relationship: %s -> %s", followerID, followedID)
	return nil
}

func (r *followRepository) Unfollow(followerID, followedID uuid.UUID) error {
	log.Printf("[FollowRepo] User %s unfollowing user %s", followerID, followedID)

	result := r.db.Where("follower_id = ? AND followed_id = ?", followerID, followedID).
		Delete(&domain.Follow{})

	if result.Error != nil {
		log.Printf("ERROR [FollowRepo] Failed to unfollow: %v", result.Error)
		return result.Error
	}

	if result.RowsAffected == 0 {
		log.Printf("[FollowRepo] No follow relationship found to delete: %s -> %s", followerID, followedID)
		return nil
	}

	err := r.db.Model(&domain.User{}).
		Where("id = ?", followedID).
		UpdateColumn("follower_count", gorm.Expr("GREATEST(follower_count - ?, 0)", 1)).Error

	if err != nil {
		log.Printf("ERROR [FollowRepo] Failed to update follower count: %v", err)

	}

	log.Printf("[FollowRepo] Successfully unfollowed: %s -> %s", followerID, followedID)
	return nil
}

func (r *followRepository) IsFollowing(followerID, followedID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.Model(&domain.Follow{}).
		Select("count(*) > 0").
		Where("follower_id = ? AND followed_id = ?", followerID, followedID).
		Find(&exists).Error

	if err != nil {
		log.Printf("ERROR [FollowRepo] Failed to check if following: %v", err)
		return false, err
	}

	return exists, nil
}

func (r *followRepository) CountFollowers(userID uuid.UUID) (int, error) {
	var count int64
	err := r.db.Model(&domain.Follow{}).
		Where("followed_id = ?", userID).
		Count(&count).Error

	if err != nil {
		log.Printf("ERROR [FollowRepo] Failed to count followers: %v", err)
		return 0, err
	}

	return int(count), nil
}

func (r *followRepository) CountFollowing(userID uuid.UUID) (int, error) {
	var count int64
	err := r.db.Model(&domain.Follow{}).
		Where("follower_id = ?", userID).
		Count(&count).Error

	if err != nil {
		log.Printf("ERROR [FollowRepo] Failed to count following: %v", err)
		return 0, err
	}

	return int(count), nil
}

func (r *followRepository) FindFollowerIDs(userID uuid.UUID) ([]uuid.UUID, error) {
	var follows []domain.Follow
	err := r.db.Where("followed_id = ?", userID).Find(&follows).Error
	if err != nil {
		log.Printf("ERROR [FollowRepo] Failed to find followers: %v", err)
		return nil, err
	}

	followerIDs := make([]uuid.UUID, len(follows))
	for i, follow := range follows {
		followerIDs[i] = follow.FollowerID
	}

	return followerIDs, nil
}

func (r *followRepository) FindFollowingIDs(userID uuid.UUID) ([]uuid.UUID, error) {
	var follows []domain.Follow
	err := r.db.Where("follower_id = ?", userID).Find(&follows).Error
	if err != nil {
		log.Printf("ERROR [FollowRepo] Failed to find following: %v", err)
		return nil, err
	}

	followingIDs := make([]uuid.UUID, len(follows))
	for i, follow := range follows {
		followingIDs[i] = follow.FollowedID
	}

	return followingIDs, nil
}

func (r *followRepository) GetFollowers(userID uuid.UUID, page, limit int) ([]uuid.UUID, bool, error) {
	var follows []domain.Follow

	offset := (page - 1) * limit
	err := r.db.Where("followed_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit + 1).
		Find(&follows).Error

	if err != nil {
		log.Printf("ERROR [FollowRepo] Failed to get followers paginated: %v", err)
		return nil, false, err
	}

	hasMore := len(follows) > limit
	if hasMore {
		follows = follows[:limit]
	}

	followerIDs := make([]uuid.UUID, len(follows))
	for i, follow := range follows {
		followerIDs[i] = follow.FollowerID
	}

	return followerIDs, hasMore, nil
}

func (r *followRepository) GetFollowing(userID uuid.UUID, page, limit int) ([]uuid.UUID, bool, error) {
	var follows []domain.Follow

	offset := (page - 1) * limit
	err := r.db.Where("follower_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit + 1).
		Find(&follows).Error

	if err != nil {
		log.Printf("ERROR [FollowRepo] Failed to get following paginated: %v", err)
		return nil, false, err
	}

	hasMore := len(follows) > limit
	if hasMore {
		follows = follows[:limit]
	}

	followingIDs := make([]uuid.UUID, len(follows))
	for i, follow := range follows {
		followingIDs[i] = follow.FollowedID
	}

	return followingIDs, hasMore, nil
}
