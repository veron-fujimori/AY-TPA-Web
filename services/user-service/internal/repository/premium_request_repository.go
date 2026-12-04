package repository

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const premiumRequestRepoName = "PremiumRequestRepo"

type premiumRequestRepository struct {
	db *gorm.DB
}

func NewPremiumRequestRepository(db *gorm.DB) domain.PremiumRequestRepository {
	return &premiumRequestRepository{db: db}
}

func (r *premiumRequestRepository) Create(request *domain.PremiumVerificationRequest) error {
	log.Printf("[%s Create] Creating premium verification request for UserID: %s", premiumRequestRepoName, request.UserID)

	err := r.db.Create(request).Error
	if err != nil {
		log.Printf("ERROR [%s Create] Failed to create request for UserID %s: %v", premiumRequestRepoName, request.UserID, err)
		return fmt.Errorf("failed to create premium request: %w", err)
	}
	log.Printf("[%s Create] Successfully created premium verification request ID: %s for UserID: %s", premiumRequestRepoName, request.ID, request.UserID)
	return nil
}

func (r *premiumRequestRepository) FindByID(id uuid.UUID) (*domain.PremiumVerificationRequest, error) {
	log.Printf("[%s FindByID] Finding premium verification request with ID: %s", premiumRequestRepoName, id)
	var request domain.PremiumVerificationRequest

	err := r.db.Preload("User").First(&request, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("[%s FindByID] Request not found with ID: %s", premiumRequestRepoName, id)
		return nil, err
	}
	if err != nil {
		log.Printf("ERROR [%s FindByID] Database error for ID %s: %v", premiumRequestRepoName, id, err)
		return nil, fmt.Errorf("database error finding premium request by ID: %w", err)
	}
	log.Printf("[%s FindByID] Successfully found request ID: %s", premiumRequestRepoName, id)
	return &request, nil
}

func (r *premiumRequestRepository) FindByUserID(userID uuid.UUID) ([]*domain.PremiumVerificationRequest, error) {
	log.Printf("[%s FindByUserID] Finding premium verification requests for UserID: %s", premiumRequestRepoName, userID)
	var requests []*domain.PremiumVerificationRequest
	err := r.db.Preload("User").Where("user_id = ?", userID).Order("requested_at DESC").Find(&requests).Error
	if err != nil {
		log.Printf("ERROR [%s FindByUserID] Database error for UserID %s: %v", premiumRequestRepoName, userID, err)
		return nil, fmt.Errorf("database error finding premium requests by UserID: %w", err)
	}
	log.Printf("[%s FindByUserID] Found %d requests for UserID %s", premiumRequestRepoName, len(requests), userID)
	return requests, nil
}

func (r *premiumRequestRepository) FindByUserIDAndStatus(userID uuid.UUID, status domain.PremiumVerificationStatus) (*domain.PremiumVerificationRequest, error) {
	log.Printf("[%s FindByUserIDAndStatus] Finding request for UserID: %s with Status: %s", premiumRequestRepoName, userID, status)
	var request domain.PremiumVerificationRequest
	err := r.db.Where("user_id = ? AND status = ?", userID, status).First(&request).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		log.Printf("ERROR [%s FindByUserIDAndStatus] Database error for UserID %s, Status %s: %v", premiumRequestRepoName, userID, status, err)
		return nil, fmt.Errorf("database error finding premium request by UserID and status: %w", err)
	}
	return &request, nil
}

func (r *premiumRequestRepository) ListByStatus(status domain.PremiumVerificationStatus, page, limit int) ([]*domain.PremiumVerificationRequest, int64, error) {
	log.Printf("[%s ListByStatus] Listing requests with status %s, page %d, limit %d", premiumRequestRepoName, status, page, limit)
	var requests []*domain.PremiumVerificationRequest
	var total int64

	query := r.db.Model(&domain.PremiumVerificationRequest{}).Where("status = ?", status)

	err := query.Count(&total).Error
	if err != nil {
		log.Printf("ERROR [%s ListByStatus] Failed to count requests: %v", premiumRequestRepoName, err)
		return nil, 0, fmt.Errorf("failed to count premium requests: %w", err)
	}

	offset := (page - 1) * limit
	err = query.Preload("User").Order("requested_at asc").Offset(offset).Limit(limit).Find(&requests).Error
	if err != nil {
		log.Printf("ERROR [%s ListByStatus] Failed to list requests: %v", premiumRequestRepoName, err)
		return nil, 0, fmt.Errorf("failed to list premium requests: %w", err)
	}
	log.Printf("[%s ListByStatus] Listed %d requests, total %d", premiumRequestRepoName, len(requests), total)
	return requests, total, nil
}

func (r *premiumRequestRepository) Update(request *domain.PremiumVerificationRequest) error {
	log.Printf("[%s Update] Updating premium verification request ID: %s for UserID: %s", premiumRequestRepoName, request.ID, request.UserID)
	err := r.db.Save(request).Error
	if err != nil {
		log.Printf("ERROR [%s Update] Failed to update request ID %s: %v", premiumRequestRepoName, request.ID, err)
		return fmt.Errorf("failed to update premium request: %w", err)
	}
	log.Printf("[%s Update] Successfully updated request ID: %s", premiumRequestRepoName, request.ID)
	return nil
}

func (r *premiumRequestRepository) ProcessVerification(requestID uuid.UUID, reviewerID uuid.UUID, newStatus domain.PremiumVerificationStatus, adminNotes string, shouldUserBeVerified bool) error {
	log.Printf("[%s ProcessVerification] Processing request ID %s: ReviewerID=%s, NewStatus=%s, AdminNotes='%s', ShouldUserBeVerified=%t",
		premiumRequestRepoName, requestID, reviewerID, newStatus, adminNotes, shouldUserBeVerified)

	// Start transaction
	tx := r.db.Begin()
	if tx.Error != nil {
		log.Printf("ERROR [%s ProcessVerification] Failed to begin transaction: %v", premiumRequestRepoName, tx.Error)
		return fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Printf("ERROR [%s ProcessVerification] Transaction rolled back due to panic: %v", premiumRequestRepoName, r)
		}
	}()

	var request domain.PremiumVerificationRequest
	if err := tx.First(&request, "id = ?", requestID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("ERROR [%s ProcessVerification] Request ID %s not found for processing.", premiumRequestRepoName, requestID)
			return fmt.Errorf("premium request with ID %s not found: %w", requestID, err)
		}
		log.Printf("ERROR [%s ProcessVerification] Failed to find request ID %s: %v", premiumRequestRepoName, requestID, err)
		return fmt.Errorf("failed to find premium request %s: %w", requestID, err)
	}

	updateFields := map[string]interface{}{
		"status":      newStatus,
		"reviewed_at": time.Now(),
	}
	if err := tx.Model(&domain.PremiumVerificationRequest{}).Where("id = ?", requestID).Updates(updateFields).Error; err != nil {
		tx.Rollback()
		log.Printf("ERROR [%s ProcessVerification] Failed to update premium request %s status: %v", premiumRequestRepoName, requestID, err)
		return fmt.Errorf("failed to update premium request status: %w", err)
	}
	log.Printf("[%s ProcessVerification] Updated premium request %s status to %s", premiumRequestRepoName, requestID, newStatus)

	if newStatus == domain.StatusApproved && shouldUserBeVerified {
		if err := tx.Model(&domain.User{}).Where("id = ?", request.UserID).Update("is_verified", true).Error; err != nil {
			tx.Rollback()
			log.Printf("ERROR [%s ProcessVerification] Failed to update user %s verification status to true: %v", premiumRequestRepoName, request.UserID, err)
			return fmt.Errorf("failed to update user verification status: %w", err)
		}
		log.Printf("[%s ProcessVerification] User %s IsVerified status updated to true", premiumRequestRepoName, request.UserID)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		log.Printf("ERROR [%s ProcessVerification] Failed to commit transaction: %v", premiumRequestRepoName, err)
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	log.Printf("[%s ProcessVerification] Successfully processed request %s", premiumRequestRepoName, requestID)
	return nil
}

// ListAll returns all premium requests with pagination (regardless of status)
func (r *premiumRequestRepository) ListAll(page, limit int) ([]*domain.PremiumVerificationRequest, int64, error) {
	log.Printf("[%s ListAll] Listing all requests, page %d, limit %d", premiumRequestRepoName, page, limit)
	var requests []*domain.PremiumVerificationRequest
	var total int64

	query := r.db.Model(&domain.PremiumVerificationRequest{})

	err := query.Count(&total).Error
	if err != nil {
		log.Printf("ERROR [%s ListAll] Failed to count requests: %v", premiumRequestRepoName, err)
		return nil, 0, fmt.Errorf("failed to count premium requests: %w", err)
	}

	offset := (page - 1) * limit
	err = query.Preload("User").Order("requested_at desc").Offset(offset).Limit(limit).Find(&requests).Error
	if err != nil {
		log.Printf("ERROR [%s ListAll] Failed to list requests: %v", premiumRequestRepoName, err)
		return nil, 0, fmt.Errorf("failed to list premium requests: %w", err)
	}
	log.Printf("[%s ListAll] Listed %d requests, total %d", premiumRequestRepoName, len(requests), total)
	return requests, total, nil
}
