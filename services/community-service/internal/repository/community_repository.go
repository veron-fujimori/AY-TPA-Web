package repository

import (
	"fmt"
	"strings"

	"github.com/Acad600-TPA/WEB-VM-242/services/community-service/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type communityRepository struct {
	db *gorm.DB
}

func NewCommunityRepository(db *gorm.DB) domain.CommunityRepository {
	return &communityRepository{db: db}
}

func (r *communityRepository) CreateCommunity(community *domain.Community) error {
	fmt.Printf("CreateCommunity repository - attempting to create: %+v\n", community)
	err := r.db.Create(community).Error
	if err != nil {
		fmt.Printf("CreateCommunity repository - database error: %v\n", err)
		return err
	}
	fmt.Printf("CreateCommunity repository - community created successfully with ID: %s\n", community.ID)
	return nil
}

func (r *communityRepository) GetCommunityByID(id uuid.UUID) (*domain.Community, error) {
	var community domain.Community
	err := r.db.Where("id = ?", id).First(&community).Error
	if err != nil {
		return nil, err
	}
	return &community, nil
}

func (r *communityRepository) UpdateCommunity(community *domain.Community) error {
	return r.db.Save(community).Error
}

func (r *communityRepository) DeleteCommunity(id uuid.UUID) error {
	return r.db.Where("id = ?", id).Delete(&domain.Community{}).Error
}

func (r *communityRepository) GetJoinedCommunities(userID uuid.UUID, page, limit int) ([]*domain.Community, int64, error) {
	var communities []*domain.Community
	var total int64

	offset := (page - 1) * limit

	baseQuery := r.db.Table("communities").
		Joins("INNER JOIN community_members ON communities.id = community_members.community_id").
		Where("community_members.user_id = ? AND community_members.status = ? AND communities.status = ?", userID, "approved", "approved")

	countQuery := r.db.Table("communities").
		Joins("INNER JOIN community_members ON communities.id = community_members.community_id").
		Where("community_members.user_id = ? AND community_members.status = ? AND communities.status = ?", userID, "approved", "approved")

	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := baseQuery.Offset(offset).Limit(limit).Find(&communities).Error; err != nil {
		return nil, 0, err
	}

	return communities, total, nil
}

func (r *communityRepository) GetPendingJoinRequests(userID uuid.UUID, page, limit int) ([]*domain.Community, int64, error) {
	var communities []*domain.Community
	var total int64

	offset := (page - 1) * limit

	baseConditions := "community_members.user_id = ? AND community_members.status = ? AND communities.status = ?"
	args := []interface{}{userID, "pending", "approved"}

	countQuery := r.db.Table("communities").
		Joins("INNER JOIN community_members ON communities.id = community_members.community_id").
		Where(baseConditions, args...)

	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	dataQuery := r.db.Table("communities").
		Joins("INNER JOIN community_members ON communities.id = community_members.community_id").
		Where(baseConditions, args...)

	if err := dataQuery.Offset(offset).Limit(limit).Find(&communities).Error; err != nil {
		return nil, 0, err
	}

	return communities, total, nil
}

func (r *communityRepository) GetAvailableCommunities(userID uuid.UUID, page, limit int, query string, categories []string) ([]*domain.Community, int64, error) {
	fmt.Printf("GetAvailableCommunities called with userID: %s, page: %d, limit: %d, query: '%s', categories: %v\n", userID, page, limit, query, categories)

	var communities []*domain.Community
	var total int64

	offset := (page - 1) * limit

	baseConditions := "communities.status = ?"
	args := []interface{}{"approved"}
	fmt.Printf("Base conditions: %s, args: %v\n", baseConditions, args)

	countQuery := r.db.Table("communities").Where(baseConditions, args...)

	dataQuery := r.db.Table("communities").Where(baseConditions, args...)

	if query != "" {
		searchCondition := "LOWER(communities.name) LIKE ? OR LOWER(communities.description) LIKE ?"
		searchArgs := []interface{}{"%" + strings.ToLower(query) + "%", "%" + strings.ToLower(query) + "%"}
		fmt.Printf("Adding search condition: %s, search args: %v\n", searchCondition, searchArgs)

		countQuery = countQuery.Where(searchCondition, searchArgs...)
		dataQuery = dataQuery.Where(searchCondition, searchArgs...)
	}

	if len(categories) > 0 {
		fmt.Printf("Adding category filters for %d categories\n", len(categories))
		for _, category := range categories {
			categoryCondition := "communities.categories::text LIKE ?"
			categoryArg := "%" + category + "%"
			fmt.Printf("Adding category condition: %s, arg: %s\n", categoryCondition, categoryArg)

			countQuery = countQuery.Where(categoryCondition, categoryArg)
			dataQuery = dataQuery.Where(categoryCondition, categoryArg)
		}
	}

	fmt.Printf("Executing count query...\n")
	if err := countQuery.Count(&total).Error; err != nil {
		fmt.Printf("Count query error: %v\n", err)
		return nil, 0, err
	}
	fmt.Printf("Count query result: %d total records\n", total)

	fmt.Printf("Executing data query with offset: %d, limit: %d\n", offset, limit)
	if err := dataQuery.Offset(offset).Limit(limit).Find(&communities).Error; err != nil {
		fmt.Printf("Data query error: %v\n", err)
		return nil, 0, err
	}
	fmt.Printf("Data query result: %d communities found\n", len(communities))

	return communities, total, nil
}

func (r *communityRepository) SearchCommunities(userID uuid.UUID, query string, categories []string, page, limit int) ([]*domain.Community, int64, error) {
	return r.GetAvailableCommunities(userID, page, limit, query, categories)
}

func (r *communityRepository) GetPendingCommunities(page, limit int) ([]*domain.Community, int64, error) {
	var communities []*domain.Community
	var total int64

	offset := (page - 1) * limit

	// Count total pending communities
	if err := r.db.Model(&domain.Community{}).Where("status = ?", "pending").Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated pending communities
	if err := r.db.Model(&domain.Community{}).Where("status = ?", "pending").
		Offset(offset).Limit(limit).Find(&communities).Error; err != nil {
		return nil, 0, err
	}

	return communities, total, nil
}

func (r *communityRepository) ApproveCommunity(communityID uuid.UUID, status string) error {
	return r.db.Model(&domain.Community{}).
		Where("id = ?", communityID).
		Update("status", status).Error
}

type communityMemberRepository struct {
	db *gorm.DB
}

func NewCommunityMemberRepository(db *gorm.DB) domain.CommunityMemberRepository {
	return &communityMemberRepository{db: db}
}

func (r *communityMemberRepository) CreateMemberRequest(member *domain.CommunityMember) error {
	return r.db.Create(member).Error
}

func (r *communityMemberRepository) GetMembershipStatus(userID, communityID uuid.UUID) (*domain.CommunityMember, error) {
	var member domain.CommunityMember
	err := r.db.Where("user_id = ? AND community_id = ?", userID, communityID).First(&member).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *communityMemberRepository) UpdateMembershipStatus(userID, communityID uuid.UUID, status string) error {
	return r.db.Model(&domain.CommunityMember{}).
		Where("user_id = ? AND community_id = ?", userID, communityID).
		Update("status", status).Error
}

func (r *communityMemberRepository) IsMember(userID, communityID uuid.UUID) bool {
	var count int64
	r.db.Model(&domain.CommunityMember{}).
		Where("user_id = ? AND community_id = ? AND status = ?", userID, communityID, "approved").
		Count(&count)
	return count > 0
}

func (r *communityMemberRepository) HasPendingRequest(userID, communityID uuid.UUID) bool {
	var count int64
	r.db.Model(&domain.CommunityMember{}).
		Where("user_id = ? AND community_id = ? AND status = ?", userID, communityID, "pending").
		Count(&count)
	return count > 0
}

func (r *communityMemberRepository) GetCommunityMemberCount(communityID uuid.UUID) (int, error) {
	var count int64
	err := r.db.Model(&domain.CommunityMember{}).
		Where("community_id = ? AND status = ?", communityID, "approved").
		Count(&count).Error
	return int(count), err
}

func (r *communityMemberRepository) UpdateCommunityMemberCount(communityID uuid.UUID) error {
	count, err := r.GetCommunityMemberCount(communityID)
	if err != nil {
		return err
	}

	return r.db.Model(&domain.Community{}).
		Where("id = ?", communityID).
		Update("member_count", count).Error
}

func (r *communityMemberRepository) GetCommunityMembers(communityID uuid.UUID, page, limit int, role string) ([]*domain.CommunityMember, int64, error) {
	var members []*domain.CommunityMember
	var total int64

	offset := (page - 1) * limit

	query := r.db.Where("community_id = ? AND status = ?", communityID, "approved")

	if role != "" && role != "all" {
		query = query.Where("role = ?", role)
	}

	if err := query.Model(&domain.CommunityMember{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Find(&members).Error; err != nil {
		return nil, 0, err
	}

	return members, total, nil
}

func (r *communityMemberRepository) GetCommunityModerators(communityID uuid.UUID) ([]*domain.CommunityMember, error) {
	var moderators []*domain.CommunityMember

	if err := r.db.Where("community_id = ? AND status = ? AND (role = ? OR role = ?)",
		communityID, "approved", "moderator", "creator").Find(&moderators).Error; err != nil {
		return nil, err
	}

	return moderators, nil
}

func (r *communityMemberRepository) PromoteMember(userID, communityID uuid.UUID) error {
	return r.db.Model(&domain.CommunityMember{}).
		Where("user_id = ? AND community_id = ?", userID, communityID).
		Update("role", "moderator").Error
}

func (r *communityMemberRepository) DemoteMember(userID, communityID uuid.UUID) error {
	return r.db.Model(&domain.CommunityMember{}).
		Where("user_id = ? AND community_id = ?", userID, communityID).
		Update("role", "member").Error
}

func (r *communityMemberRepository) RemoveMember(userID, communityID uuid.UUID) error {
	return r.db.Where("user_id = ? AND community_id = ?", userID, communityID).
		Delete(&domain.CommunityMember{}).Error
}

func (r *communityMemberRepository) GetJoinRequests(communityID uuid.UUID, page, limit int) ([]*domain.CommunityMember, int64, error) {
	var requests []*domain.CommunityMember
	var total int64

	offset := (page - 1) * limit

	query := r.db.Where("community_id = ? AND status = ?", communityID, "pending")

	if err := query.Model(&domain.CommunityMember{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&requests).Error; err != nil {
		return nil, 0, err
	}

	return requests, total, nil
}

func (r *communityMemberRepository) GetJoinRequestByID(requestID uuid.UUID) (*domain.CommunityMember, error) {
	var request domain.CommunityMember

	err := r.db.Where("id = ? AND status = ?", requestID, "pending").First(&request).Error
	if err != nil {
		return nil, err
	}

	return &request, nil
}

func (r *communityMemberRepository) ApproveJoinRequest(requestID uuid.UUID) error {
	return r.db.Model(&domain.CommunityMember{}).
		Where("id = ? AND status = ?", requestID, "pending").
		Update("status", "approved").Error
}

func (r *communityMemberRepository) RejectJoinRequest(requestID uuid.UUID) error {
	return r.db.Where("id = ? AND status = ?", requestID, "pending").
		Delete(&domain.CommunityMember{}).Error
}
