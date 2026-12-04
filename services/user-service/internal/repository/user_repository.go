package repository

import (
	"errors"
	"fmt"
	"log"
	"sort"

	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/domain"
	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

const repoName = "UserRepo"

func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) Create(user *domain.User) error {
	log.Printf("[%s Create] Creating new user with username: %s", repoName, user.Username)
	err := r.db.Create(user).Error
	if err != nil {
		log.Printf("ERROR [%s Create] Failed to create user: %v", repoName, err)
		return err
	}
	log.Printf("[%s Create] Successfully created user with ID: %s", repoName, user.ID)
	return nil
}

func (r *userRepository) FindByID(id uuid.UUID) (*domain.User, error) {
	log.Printf("[%s FindByID] Finding user with ID: %s", repoName, id)
	var user domain.User
	err := r.db.First(&user, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("[%s FindByID] User not found with ID: %s", repoName, id)
		return nil, err
	}
	if err != nil {
		log.Printf("ERROR [%s FindByID] Database error: %v", repoName, err)
		return nil, err
	}
	log.Printf("[%s FindByID] Successfully found user with ID: %s", repoName, id)
	return &user, err
}

func (r *userRepository) FindByUsername(username string) (*domain.User, error) {
	log.Printf("[%s FindByUsername] Finding user with username: %s", repoName, username)
	var user domain.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		log.Printf("ERROR [%s FindByUsername] Failed to find user: %v", repoName, err)
		return nil, err
	}
	log.Printf("[%s FindByUsername] Successfully found user: %s", repoName, username)
	return &user, nil
}

func (r *userRepository) FindByEmail(email string) (*domain.User, error) {
	log.Printf("[%s FindByEmail] Finding user with email: %s", repoName, email)
	var user domain.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		log.Printf("ERROR [%s FindByEmail] Failed to find user: %v", repoName, err)
		return nil, err
	}
	log.Printf("[%s FindByEmail] Successfully found user with email: %s", repoName, email)
	return &user, nil
}

func (r *userRepository) Update(user *domain.User) error {
	log.Printf("[%s Update] Updating user with ID: %s", repoName, user.ID)
	err := r.db.Save(user).Error
	if err != nil {
		log.Printf("ERROR [%s Update] Failed to update user: %v", repoName, err)
		return err
	}
	log.Printf("[%s Update] Successfully updated user with ID: %s", repoName, user.ID)
	return nil
}

func (r *userRepository) Delete(id uuid.UUID) error {
	log.Printf("[%s Delete] Deleting user with ID: %s", repoName, id)
	err := r.db.Delete(&domain.User{}, id).Error
	if err != nil {
		log.Printf("ERROR [%s Delete] Failed to delete user: %v", repoName, err)
		return err
	}
	log.Printf("[%s Delete] Successfully deleted user with ID: %s", repoName, id)
	return nil
}

func (r *userRepository) FindByGoogleID(googleID string) (*domain.User, error) {
	log.Printf("[%s FindByGoogleID] Finding user with Google ID: %s", repoName, googleID)
	var user domain.User
	result := r.db.Where("google_id = ?", googleID).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			log.Printf("[%s FindByGoogleID] User not found with Google ID: %s", repoName, googleID)
			return nil, nil
		}
		log.Printf("ERROR [%s FindByGoogleID] Database error: %v", repoName, result.Error)
		return nil, result.Error
	}
	log.Printf("[%s FindByGoogleID] Successfully found user with Google ID: %s", repoName, googleID)
	return &user, nil
}

func (r *userRepository) List(page, limit int, search string) ([]*domain.User, int64, error) {
	log.Printf("[%s List] Searching for: '%s' with page: %d, limit: %d", repoName, search, page, limit)

	var users []*domain.User
	var total int64

	query := r.db.Model(&domain.User{})

	if search != "" {

		var allUsers []*domain.User
		err := r.db.Find(&allUsers).Error
		if err != nil {
			log.Printf("ERROR [%s List] Failed to fetch all users for fuzzy search: %v", repoName, err)
			return nil, 0, err
		}

		log.Printf("[%s List] Found %d total users, applying fuzzy search", repoName, len(allUsers))

		type userScore struct {
			user  *domain.User
			score float64
		}

		var scoredUsers []userScore
		for _, user := range allUsers {
			maxScore := 0.0

			usernameScore := utils.GetSimilarityScore(search, user.Username)
			if usernameScore > maxScore {
				maxScore = usernameScore
			}

			nameScore := utils.GetSimilarityScore(search, user.Name)
			if nameScore > maxScore {
				maxScore = nameScore
			}

			emailScore := utils.GetSimilarityScore(search, user.Email)
			if emailScore > maxScore {
				maxScore = emailScore
			}

			if maxScore >= 0.3 {
				scoredUsers = append(scoredUsers, userScore{
					user:  user,
					score: maxScore,
				})
				log.Printf("[%s List] User '%s' matched with score: %.2f", repoName, user.Username, maxScore)
			}
		}

		sort.Slice(scoredUsers, func(i, j int) bool {
			return scoredUsers[i].score > scoredUsers[j].score
		})

		var matchedUsers []*domain.User
		for _, scored := range scoredUsers {
			matchedUsers = append(matchedUsers, scored.user)
		}

		total = int64(len(matchedUsers))
		log.Printf("[%s List] Total matched users: %d", repoName, total)

		offset := (page - 1) * limit
		end := offset + limit
		if offset >= len(matchedUsers) {
			return []*domain.User{}, total, nil
		}
		if end > len(matchedUsers) {
			end = len(matchedUsers)
		}

		users = matchedUsers[offset:end]
		log.Printf("[%s List] Returning %d users after pagination", repoName, len(users))

		return users, total, nil
	}

	err := query.Count(&total).Error
	if err != nil {
		log.Printf("ERROR [%s List] Failed to count users: %v", repoName, err)
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err = query.Offset(offset).Limit(limit).Find(&users).Error
	if err != nil {
		log.Printf("ERROR [%s List] Failed to fetch users: %v", repoName, err)
		return nil, 0, err
	}

	log.Printf("[%s List] Returning %d users (no search)", repoName, len(users))
	return users, total, nil
}

func (r *userRepository) FindUsersByIDs(ids []uuid.UUID) ([]*domain.User, error) {
	repoName := "UserRepo"
	log.Printf("[%s FindUsersByIDs] Fetching %d users", repoName, len(ids))
	if len(ids) == 0 {
		return []*domain.User{}, nil
	}

	var users []*domain.User
	err := r.db.Where("id IN ?", ids).Find(&users).Error
	if err != nil {
		log.Printf("ERROR [%s FindUsersByIDs] Failed: %v", repoName, err)
		return nil, fmt.Errorf("database error finding users by IDs: %w", err)
	}
	log.Printf("[%s FindUsersByIDs] Found %d users", repoName, len(users))
	return users, nil
}

func (r *userRepository) GetTopUsersFollowers(limit int) ([]*domain.User, error) {
	var users []*domain.User
	err := r.db.Order("follower_count DESC").Limit(limit).Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

// GetUsersWithPagination retrieves all users with pagination for admin management
func (r *userRepository) GetUsersWithPagination(page, limit int) ([]*domain.User, int64, error) {
	log.Printf("[%s GetUsersWithPagination] Fetching users - page: %d, limit: %d", repoName, page, limit)

	var users []*domain.User
	var total int64

	// Count total users
	err := r.db.Model(&domain.User{}).Count(&total).Error
	if err != nil {
		log.Printf("ERROR [%s GetUsersWithPagination] Failed to count users: %v", repoName, err)
		return nil, 0, err
	}

	// Get users with pagination
	offset := (page - 1) * limit
	err = r.db.Order("created_at DESC").Offset(offset).Limit(limit).Find(&users).Error
	if err != nil {
		log.Printf("ERROR [%s GetUsersWithPagination] Failed to fetch users: %v", repoName, err)
		return nil, 0, err
	}

	log.Printf("[%s GetUsersWithPagination] Found %d users out of %d total", repoName, len(users), total)
	return users, total, nil
}

// GetTotalUsersCount returns the total number of users
func (r *userRepository) GetTotalUsersCount() (int64, error) {
	log.Printf("[%s GetTotalUsersCount] Counting total users", repoName)

	var count int64
	err := r.db.Model(&domain.User{}).Count(&count).Error
	if err != nil {
		log.Printf("ERROR [%s GetTotalUsersCount] Failed to count users: %v", repoName, err)
		return 0, err
	}

	log.Printf("[%s GetTotalUsersCount] Total users: %d", repoName, count)
	return count, nil
}

// GetSubscribedUsers returns all users who are subscribed to newsletters
func (r *userRepository) GetSubscribedUsers() ([]*domain.User, error) {
	log.Printf("[%s GetSubscribedUsers] Fetching subscribed users", repoName)

	var users []*domain.User
	err := r.db.Where("is_subscribe = ? AND is_email_verified = ? AND is_banned = ?", true, true, false).Find(&users).Error
	if err != nil {
		log.Printf("ERROR [%s GetSubscribedUsers] Failed to fetch subscribed users: %v", repoName, err)
		return nil, err
	}

	log.Printf("[%s GetSubscribedUsers] Found %d subscribed users", repoName, len(users))
	return users, nil
}
