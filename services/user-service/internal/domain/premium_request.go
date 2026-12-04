package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PremiumVerificationStatus string

const (
	StatusPendingReview     PremiumVerificationStatus = "pending_review"
	StatusApproved          PremiumVerificationStatus = "approved"
	StatusRejected          PremiumVerificationStatus = "rejected"
	StatusNeedsResubmission PremiumVerificationStatus = "needs_resubmission"
)

type PremiumVerificationRequest struct {
	ID                              uuid.UUID                 `gorm:"type:uuid;primary_key;"`
	UserID                          uuid.UUID                 `gorm:"type:uuid;not null;index"`
	User                            User                      `gorm:"foreignKey:UserID"`
	NationalIdentityNumberEncrypted []byte                    `gorm:"type:bytes;not null"`
	Reason                          string                    `gorm:"type:text;not null"`
	FacePictureURL                  string                    `gorm:"type:varchar(2048);not null"`
	Status                          PremiumVerificationStatus `gorm:"type:varchar(50);not null;default:'pending'"`
	RequestedAt                     time.Time                 `gorm:"autoCreateTime"`
	ReviewedAt                      *time.Time
}

func (pvr *PremiumVerificationRequest) BeforeCreate(tx *gorm.DB) (err error) {
	if pvr.ID == uuid.Nil {
		pvr.ID = uuid.New()
	}
	return
}

type PremiumRequestRepository interface {
	Create(request *PremiumVerificationRequest) error
	FindByID(id uuid.UUID) (*PremiumVerificationRequest, error)
	FindByUserID(userID uuid.UUID) ([]*PremiumVerificationRequest, error)
	FindByUserIDAndStatus(userID uuid.UUID, status PremiumVerificationStatus) (*PremiumVerificationRequest, error)
	ListByStatus(status PremiumVerificationStatus, page, limit int) ([]*PremiumVerificationRequest, int64, error)
	ListAll(page, limit int) ([]*PremiumVerificationRequest, int64, error)
	Update(request *PremiumVerificationRequest) error
	ProcessVerification(requestID uuid.UUID, reviewerID uuid.UUID, newStatus PremiumVerificationStatus, adminNotes string, shouldUserBeVerified bool) error
}
