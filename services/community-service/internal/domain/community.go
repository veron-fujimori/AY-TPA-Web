package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Community struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name        string         `gorm:"size:255;not null"`
	Description string         `gorm:"type:text"`
	Icon        string         `gorm:"size:500"`
	CategoryID  *uuid.UUID     `gorm:"type:uuid"`
	Banner      string         `gorm:"size:500"`
	Rules       datatypes.JSON `gorm:"type:jsonb"`
	CreatorID   uuid.UUID      `gorm:"type:uuid;not null"`
	Status      string         `gorm:"size:50;not null;default:'pending'"`
	MemberCount int            `gorm:"default:0"`
	CreatedAt   time.Time
	UpdatedAt   time.Time

	// Relationships
	Category *CommunityCategory `gorm:"foreignKey:CategoryID"`
}

type CommunityMember struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CommunityID uuid.UUID `gorm:"type:uuid;not null"`
	UserID      uuid.UUID `gorm:"type:uuid;not null"`
	Status      string    `gorm:"size:50;not null;default:'pending'"`
	Role        string    `gorm:"size:50;not null;default:'member'"`
	JoinedAt    time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Community   Community `gorm:"foreignKey:CommunityID"`
}

type CommunityRepository interface {
	CreateCommunity(community *Community) error
	GetCommunityByID(id uuid.UUID) (*Community, error)
	UpdateCommunity(community *Community) error
	DeleteCommunity(id uuid.UUID) error
	GetJoinedCommunities(userID uuid.UUID, page, limit int) ([]*Community, int64, error)
	GetPendingJoinRequests(userID uuid.UUID, page, limit int) ([]*Community, int64, error)
	GetAvailableCommunities(userID uuid.UUID, page, limit int, query string, categories []string) ([]*Community, int64, error)
	SearchCommunities(userID uuid.UUID, query string, categories []string, page, limit int) ([]*Community, int64, error)
	GetPendingCommunities(page, limit int) ([]*Community, int64, error)
	ApproveCommunity(communityID uuid.UUID, status string) error
}

type CommunityMemberRepository interface {
	CreateMemberRequest(member *CommunityMember) error
	GetMembershipStatus(userID, communityID uuid.UUID) (*CommunityMember, error)
	UpdateMembershipStatus(userID, communityID uuid.UUID, status string) error
	IsMember(userID, communityID uuid.UUID) bool
	HasPendingRequest(userID, communityID uuid.UUID) bool
	GetCommunityMemberCount(communityID uuid.UUID) (int, error)
	UpdateCommunityMemberCount(communityID uuid.UUID) error
	GetCommunityMembers(communityID uuid.UUID, page, limit int, role string) ([]*CommunityMember, int64, error)
	GetCommunityModerators(communityID uuid.UUID) ([]*CommunityMember, error)
	PromoteMember(userID, communityID uuid.UUID) error
	DemoteMember(userID, communityID uuid.UUID) error
	RemoveMember(userID, communityID uuid.UUID) error

	GetJoinRequests(communityID uuid.UUID, page, limit int) ([]*CommunityMember, int64, error)
	GetJoinRequestByID(requestID uuid.UUID) (*CommunityMember, error)
	ApproveJoinRequest(requestID uuid.UUID) error
	RejectJoinRequest(requestID uuid.UUID) error
}
