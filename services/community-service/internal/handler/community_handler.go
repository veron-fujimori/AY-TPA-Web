package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/community-service/internal/domain"
	pb "github.com/Acad600-TPA/WEB-VM-242/services/community-service/proto"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type CommunityHandler struct {
	pb.UnimplementedCommunityServiceServer
	communityRepo         domain.CommunityRepository
	communityMemberRepo   domain.CommunityMemberRepository
	communityCategoryRepo domain.CommunityCategoryRepository
}

func NewCommunityHandler(
	communityRepo domain.CommunityRepository,
	communityMemberRepo domain.CommunityMemberRepository,
	communityCategoryRepo domain.CommunityCategoryRepository,
) *CommunityHandler {
	return &CommunityHandler{
		communityRepo:         communityRepo,
		communityMemberRepo:   communityMemberRepo,
		communityCategoryRepo: communityCategoryRepo,
	}
}

func (h *CommunityHandler) GetJoinedCommunities(ctx context.Context, req *pb.GetJoinedCommunitiesRequest) (*pb.GetJoinedCommunitiesResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.GetJoinedCommunitiesResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}

	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	limit := int(req.Limit)
	if limit <= 0 || limit > 35 {
		limit = 25
	}

	communities, total, err := h.communityRepo.GetJoinedCommunities(userID, page, limit)
	if err != nil {
		log.Printf("GetJoinedCommunities error: %v", err)
		return &pb.GetJoinedCommunitiesResponse{
			Success: false,
			Message: "Failed to fetch joined communities",
		}, nil
	}
	pbCommunities := make([]*pb.Community, len(communities))
	for i, community := range communities {
		pbCommunity := h.convertToPbCommunity(community)

		pbCommunity.IsJoined = true
		pbCommunity.JoinStatus = "approved"
		pbCommunities[i] = pbCommunity
	}
	hasMore := int32(page*limit) < int32(total)
	totalPages := int32((total + int64(limit) - 1) / int64(limit))
	if totalPages == 0 {
		totalPages = 1
	}

	return &pb.GetJoinedCommunitiesResponse{
		Success:     true,
		Message:     "Joined communities fetched successfully",
		Communities: pbCommunities,
		Total:       int32(total),
		HasMore:     hasMore,
		TotalPages:  totalPages,
		CurrentPage: int32(page),
	}, nil
}

func (h *CommunityHandler) GetPendingJoinRequests(ctx context.Context, req *pb.GetPendingJoinRequestsRequest) (*pb.GetPendingJoinRequestsResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.GetPendingJoinRequestsResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}

	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	limit := int(req.Limit)
	if limit <= 0 || limit > 35 {
		limit = 25
	}

	communities, total, err := h.communityRepo.GetPendingJoinRequests(userID, page, limit)
	if err != nil {
		log.Printf("GetPendingJoinRequests error: %v", err)
		return &pb.GetPendingJoinRequestsResponse{
			Success: false,
			Message: "Failed to fetch pending join requests",
		}, nil
	}
	pbCommunities := make([]*pb.Community, len(communities))
	for i, community := range communities {
		pbCommunity := h.convertToPbCommunity(community)

		pbCommunity.IsJoined = false
		pbCommunity.JoinStatus = "pending"
		pbCommunities[i] = pbCommunity
	}
	hasMore := int32(page*limit) < int32(total)
	totalPages := int32((total + int64(limit) - 1) / int64(limit))
	if totalPages == 0 {
		totalPages = 1
	}

	return &pb.GetPendingJoinRequestsResponse{
		Success:     true,
		Message:     "Pending join requests fetched successfully",
		Communities: pbCommunities,
		Total:       int32(total),
		HasMore:     hasMore,
		TotalPages:  totalPages,
		CurrentPage: int32(page),
	}, nil
}

func (h *CommunityHandler) GetAvailableCommunities(ctx context.Context, req *pb.GetAvailableCommunitiesRequest) (*pb.GetAvailableCommunitiesResponse, error) {
	log.Printf("GetAvailableCommunities called with UserID: %s, Page: %d, Limit: %d, Query: '%s', Categories: %v", req.UserId, req.Page, req.Limit, req.Query, req.Categories)

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		log.Printf("GetAvailableCommunities: Invalid user ID: %v", err)
		return &pb.GetAvailableCommunitiesResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}

	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	limit := int(req.Limit)
	if limit <= 0 || limit > 35 {
		limit = 25
	}

	log.Printf("GetAvailableCommunities: Calling repository with userID=%s, page=%d, limit=%d", userID, page, limit)
	communities, total, err := h.communityRepo.GetAvailableCommunities(userID, page, limit, req.Query, req.Categories)
	if err != nil {
		log.Printf("GetAvailableCommunities error: %v", err)
		return &pb.GetAvailableCommunitiesResponse{
			Success: false,
			Message: "Failed to fetch available communities",
		}, nil
	}

	log.Printf("GetAvailableCommunities: Repository returned %d communities, total=%d", len(communities), total)
	pbCommunities := make([]*pb.Community, len(communities))
	for i, community := range communities {
		pbCommunity := h.convertToPbCommunity(community)

		if member, err := h.communityMemberRepo.GetMembershipStatus(userID, community.ID); err == nil {

			if member.Status == "approved" {
				pbCommunity.IsJoined = true
				pbCommunity.JoinStatus = "approved"
			} else if member.Status == "pending" {
				pbCommunity.IsJoined = false
				pbCommunity.JoinStatus = "pending"
			} else if member.Status == "rejected" {
				pbCommunity.IsJoined = false
				pbCommunity.JoinStatus = "rejected"
			} else {

				pbCommunity.IsJoined = false
				pbCommunity.JoinStatus = ""
			}
		} else {

			pbCommunity.IsJoined = false
			pbCommunity.JoinStatus = ""
		}

		pbCommunities[i] = pbCommunity
	}
	hasMore := int32(page*limit) < int32(total)
	totalPages := int32((total + int64(limit) - 1) / int64(limit))
	if totalPages == 0 {
		totalPages = 1
	}

	return &pb.GetAvailableCommunitiesResponse{
		Success:     true,
		Message:     "Available communities fetched successfully",
		Communities: pbCommunities,
		Total:       int32(total),
		HasMore:     hasMore,
		TotalPages:  totalPages,
		CurrentPage: int32(page),
	}, nil
}

func (h *CommunityHandler) CreateCommunity(ctx context.Context, req *pb.CreateCommunityRequest) (*pb.CreateCommunityResponse, error) {
	log.Printf("CreateCommunity called with request: %+v", req)

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		log.Printf("Invalid user ID: %s, error: %v", req.UserId, err)
		return &pb.CreateCommunityResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}
	if req.Name == "" {
		log.Printf("Community name is empty")
		return &pb.CreateCommunityResponse{
			Success: false,
			Message: "Community name is required",
		}, nil
	}

	// Parse and validate category ID if provided
	var categoryID *uuid.UUID
	if req.CategoryId != "" {
		catID, err := uuid.Parse(req.CategoryId)
		if err != nil {
			log.Printf("Invalid category ID: %s, error: %v", req.CategoryId, err)
			return &pb.CreateCommunityResponse{
				Success: false,
				Message: "Invalid category ID",
			}, nil
		}

		// Verify category exists
		_, err = h.communityCategoryRepo.FindByID(catID)
		if err != nil {
			log.Printf("Category not found: %s, error: %v", req.CategoryId, err)
			return &pb.CreateCommunityResponse{
				Success: false,
				Message: "Category not found",
			}, nil
		}
		categoryID = &catID
	}

	log.Printf("Attempting to marshal rules: %+v", req.Rules)
	rulesJSON, err := json.Marshal(req.Rules)
	if err != nil {
		log.Printf("Failed to marshal rules: %v", err)
		return &pb.CreateCommunityResponse{
			Success: false,
			Message: "Invalid rules format",
		}, nil
	}

	log.Printf("Rules JSON: %s", string(rulesJSON))
	community := &domain.Community{
		Name:        req.Name,
		Description: req.Description,
		Icon:        req.Icon,
		CategoryID:  categoryID,
		Banner:      req.Banner,
		Rules:       rulesJSON,
		CreatorID:   userID,
		Status:      "pending",
		MemberCount: 0,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	log.Printf("Creating community: %+v", community)
	if err := h.communityRepo.CreateCommunity(community); err != nil {
		log.Printf("CreateCommunity repository error: %v", err)
		return &pb.CreateCommunityResponse{
			Success: false,
			Message: "Failed to create community",
		}, nil
	}

	return &pb.CreateCommunityResponse{
		Success:   true,
		Message:   "Community created successfully and is pending approval",
		Community: h.convertToPbCommunity(community),
	}, nil
}

func (h *CommunityHandler) RequestToJoinCommunity(ctx context.Context, req *pb.RequestToJoinCommunityRequest) (*pb.RequestToJoinCommunityResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.RequestToJoinCommunityResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}

	communityID, err := uuid.Parse(req.CommunityId)
	if err != nil {
		return &pb.RequestToJoinCommunityResponse{
			Success: false,
			Message: "Invalid community ID",
		}, nil
	}

	if h.communityMemberRepo.IsMember(userID, communityID) {
		return &pb.RequestToJoinCommunityResponse{
			Success: false,
			Message: "User is already a member of this community",
		}, nil
	}

	if h.communityMemberRepo.HasPendingRequest(userID, communityID) {
		return &pb.RequestToJoinCommunityResponse{
			Success: false,
			Message: "User already has a pending request for this community",
		}, nil
	}

	member := &domain.CommunityMember{
		CommunityID: communityID,
		UserID:      userID,
		Status:      "pending",
		JoinedAt:    time.Now(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := h.communityMemberRepo.CreateMemberRequest(member); err != nil {
		log.Printf("RequestToJoinCommunity error: %v", err)
		return &pb.RequestToJoinCommunityResponse{
			Success: false,
			Message: "Failed to create join request",
		}, nil
	}

	return &pb.RequestToJoinCommunityResponse{
		Success: true,
		Message: "Join request sent successfully",
	}, nil
}
func (h *CommunityHandler) SearchCommunities(ctx context.Context, req *pb.SearchCommunitiesRequest) (*pb.SearchCommunitiesResponse, error) {
	log.Printf("SearchCommunities called with request: %+v", req)

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		log.Printf("Invalid user ID: %s, error: %v", req.UserId, err)
		return &pb.SearchCommunitiesResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}
	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	limit := int(req.Limit)
	if limit <= 0 || limit > 35 {
		limit = 25
	}

	log.Printf("SearchCommunities - calling repository with userID: %s, query: '%s', categories: %v, page: %d, limit: %d", userID, req.Query, req.Categories, page, limit)
	communities, total, err := h.communityRepo.SearchCommunities(userID, req.Query, req.Categories, page, limit)
	if err != nil {
		log.Printf("SearchCommunities repository error: %v", err)
		return &pb.SearchCommunitiesResponse{
			Success: false,
			Message: "Failed to search communities",
		}, nil
	}
	log.Printf("SearchCommunities - repository returned %d communities, total: %d", len(communities), total)

	pbCommunities := make([]*pb.Community, len(communities))
	for i, community := range communities {
		pbCommunity := h.convertToPbCommunity(community)

		if member, err := h.communityMemberRepo.GetMembershipStatus(userID, community.ID); err == nil {

			if member.Status == "approved" {
				pbCommunity.IsJoined = true
				pbCommunity.JoinStatus = "approved"
			} else if member.Status == "pending" {
				pbCommunity.IsJoined = false
				pbCommunity.JoinStatus = "pending"
			} else if member.Status == "rejected" {
				pbCommunity.IsJoined = false
				pbCommunity.JoinStatus = "rejected"
			} else {

				pbCommunity.IsJoined = false
				pbCommunity.JoinStatus = ""
			}
		} else {

			pbCommunity.IsJoined = false
			pbCommunity.JoinStatus = ""
		}

		pbCommunities[i] = pbCommunity
	}
	hasMore := int32(page*limit) < int32(total)
	totalPages := int32((total + int64(limit) - 1) / int64(limit))
	if totalPages == 0 {
		totalPages = 1
	}

	return &pb.SearchCommunitiesResponse{
		Success:     true,
		Message:     "Communities search completed successfully",
		Communities: pbCommunities,
		Total:       int32(total),
		HasMore:     hasMore,
		TotalPages:  totalPages,
		CurrentPage: int32(page),
	}, nil
}

func (h *CommunityHandler) GetCommunityDetails(ctx context.Context, req *pb.GetCommunityDetailsRequest) (*pb.GetCommunityDetailsResponse, error) {
	communityID, err := uuid.Parse(req.CommunityId)
	if err != nil {
		return &pb.GetCommunityDetailsResponse{
			Success: false,
			Message: "Invalid community ID",
		}, nil
	}

	community, err := h.communityRepo.GetCommunityByID(communityID)
	if err != nil {
		log.Printf("GetCommunityDetails error: %v", err)
		return &pb.GetCommunityDetailsResponse{
			Success: false,
			Message: "Community not found",
		}, nil
	}

	moderators, err := h.communityMemberRepo.GetCommunityModerators(communityID)
	if err != nil {
		log.Printf("GetCommunityModerators error: %v", err)

	}
	pbCommunity := h.convertToPbCommunity(community)

	if req.UserId != "" {
		if userID, err := uuid.Parse(req.UserId); err == nil {
			if member, err := h.communityMemberRepo.GetMembershipStatus(userID, community.ID); err == nil {

				if member.Status == "approved" {
					pbCommunity.IsJoined = true
					pbCommunity.JoinStatus = "approved"
				} else if member.Status == "pending" {
					pbCommunity.IsJoined = false
					pbCommunity.JoinStatus = "pending"
				} else if member.Status == "rejected" {
					pbCommunity.IsJoined = false
					pbCommunity.JoinStatus = "rejected"
				} else {

					pbCommunity.IsJoined = false
					pbCommunity.JoinStatus = ""
				}
			} else {

				pbCommunity.IsJoined = false
				pbCommunity.JoinStatus = ""
			}
		}
	}

	if moderators != nil && len(moderators) > 0 {
		pbModerators := make([]*pb.CommunityMember, len(moderators))
		for i, moderator := range moderators {
			userID := moderator.UserID.String()

			pbModerators[i] = &pb.CommunityMember{
				Id:          moderator.ID.String(),
				UserId:      userID,
				CommunityId: moderator.CommunityID.String(),
				Status:      moderator.Status,
				Role:        moderator.Role,
				JoinedAt:    timestamppb.New(moderator.JoinedAt),
				User:        nil,
			}
		}
		pbCommunity.Moderators = pbModerators
	}

	return &pb.GetCommunityDetailsResponse{
		Success:   true,
		Message:   "Community details fetched successfully",
		Community: pbCommunity,
	}, nil
}

func (h *CommunityHandler) ApproveCommunity(ctx context.Context, req *pb.ApproveCommunityRequest) (*pb.ApproveCommunityResponse, error) {
	communityID, err := uuid.Parse(req.CommunityId)
	if err != nil {
		return &pb.ApproveCommunityResponse{
			Success: false,
			Message: "Invalid community ID",
		}, nil
	}

	status := "approved"
	if !req.Approved {
		status = "rejected"
	}

	if err := h.communityRepo.ApproveCommunity(communityID, status); err != nil {
		log.Printf("ApproveCommunity error: %v", err)
		return &pb.ApproveCommunityResponse{
			Success: false,
			Message: "Failed to update community status",
		}, nil
	}

	return &pb.ApproveCommunityResponse{
		Success: true,
		Message: "Community status updated successfully",
	}, nil
}

func (h *CommunityHandler) GetPendingCommunities(ctx context.Context, req *pb.GetPendingCommunitiesRequest) (*pb.GetPendingCommunitiesResponse, error) {
	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	limit := int(req.Limit)
	if limit <= 0 || limit > 35 {
		limit = 25
	}

	communities, total, err := h.communityRepo.GetPendingCommunities(page, limit)
	if err != nil {
		log.Printf("GetPendingCommunities error: %v", err)
		return &pb.GetPendingCommunitiesResponse{
			Success: false,
			Message: "Failed to fetch pending communities",
		}, nil
	}

	pbCommunities := make([]*pb.Community, len(communities))
	for i, community := range communities {
		pbCommunities[i] = h.convertToPbCommunity(community)
	}
	hasMore := int32(page*limit) < int32(total)
	totalPages := int32((total + int64(limit) - 1) / int64(limit))
	if totalPages == 0 {
		totalPages = 1
	}

	return &pb.GetPendingCommunitiesResponse{
		Success:     true,
		Message:     "Pending communities fetched successfully",
		Communities: pbCommunities,
		Total:       int32(total),
		HasMore:     hasMore,
		TotalPages:  totalPages,
		CurrentPage: int32(page),
	}, nil
}

func (h *CommunityHandler) GetCommunityThreads(ctx context.Context, req *pb.GetCommunityThreadsRequest) (*pb.GetCommunityThreadsResponse, error) {
	log.Printf("GetCommunityThreads called with request: %+v", req)

	communityID, err := uuid.Parse(req.CommunityId)
	if err != nil {
		return &pb.GetCommunityThreadsResponse{
			Success: false,
			Message: "Invalid community ID",
		}, nil
	}

	_, err = h.communityRepo.GetCommunityByID(communityID)
	if err != nil {
		return &pb.GetCommunityThreadsResponse{
			Success: false,
			Message: "Community not found",
		}, nil
	}

	page := int(req.Page)
	if page <= 0 {
		page = 1
	}

	limit := int(req.Limit)
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	sortBy := req.Sort
	if sortBy != "top" && sortBy != "latest" {
		sortBy = "latest"
	}

	return &pb.GetCommunityThreadsResponse{
		Success: true,
		Message: "Community threads retrieved successfully",
		Threads: []*pb.Thread{},
		HasMore: false,
	}, nil
}

func (h *CommunityHandler) GetCommunityMedia(ctx context.Context, req *pb.GetCommunityMediaRequest) (*pb.GetCommunityMediaResponse, error) {
	log.Printf("GetCommunityMedia called with request: %+v", req)

	communityID, err := uuid.Parse(req.CommunityId)
	if err != nil {
		return &pb.GetCommunityMediaResponse{
			Success: false,
			Message: "Invalid community ID",
		}, nil
	}

	_, err = h.communityRepo.GetCommunityByID(communityID)
	if err != nil {
		return &pb.GetCommunityMediaResponse{
			Success: false,
			Message: "Community not found",
		}, nil
	}

	page := int(req.Page)
	if page <= 0 {
		page = 1
	}

	limit := int(req.Limit)
	if limit <= 0 || limit > 50 {
		limit = 12
	}

	return &pb.GetCommunityMediaResponse{
		Success: true,
		Message: "Community media retrieved successfully",
		Media:   []*pb.Media{},
		HasMore: false,
		Page:    int32(page),
	}, nil
}

func (h *CommunityHandler) GetCommunityJoinRequests(ctx context.Context, req *pb.GetCommunityJoinRequestsRequest) (*pb.GetCommunityJoinRequestsResponse, error) {
	log.Printf("GetCommunityJoinRequests called with request: %+v", req)

	communityID, err := uuid.Parse(req.CommunityId)
	if err != nil {
		return &pb.GetCommunityJoinRequestsResponse{
			Success: false,
			Message: "Invalid community ID",
		}, nil
	}

	page := int(req.Page)
	if page <= 0 {
		page = 1
	}

	limit := int(req.Limit)
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	joinRequests, total, err := h.communityMemberRepo.GetJoinRequests(communityID, page, limit)
	if err != nil {
		log.Printf("GetJoinRequests error: %v", err)
		return &pb.GetCommunityJoinRequestsResponse{
			Success: false,
			Message: "Failed to fetch join requests",
		}, nil
	}

	pbJoinRequests := make([]*pb.JoinRequest, len(joinRequests))
	for i, request := range joinRequests {
		pbUser := &pb.User{
			Id: request.UserID.String(),
		}

		pbJoinRequests[i] = &pb.JoinRequest{
			Id:          request.ID.String(),
			UserId:      request.UserID.String(),
			CommunityId: request.CommunityID.String(),
			Status:      request.Status,
			RequestedAt: timestamppb.New(request.CreatedAt),
			User:        pbUser,
		}
	}

	hasMore := int32(page*limit) < int32(total)

	return &pb.GetCommunityJoinRequestsResponse{
		Success:  true,
		Message:  "Join requests retrieved successfully",
		Requests: pbJoinRequests,
		Total:    int32(total),
		Page:     int32(page),
		Limit:    int32(limit),
		HasMore:  hasMore,
	}, nil
}

func (h *CommunityHandler) HandleJoinRequest(ctx context.Context, req *pb.HandleJoinRequestRequest) (*pb.HandleJoinRequestResponse, error) {
	log.Printf("HandleJoinRequest called with request: %+v", req)

	requestID, err := uuid.Parse(req.RequestId)
	if err != nil {
		return &pb.HandleJoinRequestResponse{
			Success: false,
			Message: "Invalid request ID",
		}, nil
	}

	requesterID, err := uuid.Parse(req.RequesterId)
	if err != nil {
		return &pb.HandleJoinRequestResponse{
			Success: false,
			Message: "Invalid requester ID",
		}, nil
	}

	action := req.Action
	if action != "approve" && action != "reject" {
		return &pb.HandleJoinRequestResponse{
			Success: false,
			Message: "Invalid action. Must be 'approve' or 'reject'",
		}, nil
	}

	joinRequest, err := h.communityMemberRepo.GetJoinRequestByID(requestID)
	if err != nil {
		return &pb.HandleJoinRequestResponse{
			Success: false,
			Message: "Join request not found",
		}, nil
	}

	requesterMembership, err := h.communityMemberRepo.GetMembershipStatus(requesterID, joinRequest.CommunityID)
	if err != nil {
		return &pb.HandleJoinRequestResponse{
			Success: false,
			Message: "You are not a member of this community",
		}, nil
	}

	community, err := h.communityRepo.GetCommunityByID(joinRequest.CommunityID)
	if err != nil {
		return &pb.HandleJoinRequestResponse{
			Success: false,
			Message: "Community not found",
		}, nil
	}

	if community.CreatorID != requesterID && requesterMembership.Role != "moderator" {
		return &pb.HandleJoinRequestResponse{
			Success: false,
			Message: "You don't have permission to handle join requests",
		}, nil
	}

	if action == "approve" {

		err = h.communityMemberRepo.ApproveJoinRequest(requestID)
		if err != nil {
			log.Printf("ApproveJoinRequest error: %v", err)
			return &pb.HandleJoinRequestResponse{
				Success: false,
				Message: "Failed to approve join request",
			}, nil
		}

		h.communityMemberRepo.UpdateCommunityMemberCount(joinRequest.CommunityID)

		return &pb.HandleJoinRequestResponse{
			Success: true,
			Message: "Join request approved successfully",
		}, nil
	} else {

		err = h.communityMemberRepo.RejectJoinRequest(requestID)
		if err != nil {
			log.Printf("RejectJoinRequest error: %v", err)
			return &pb.HandleJoinRequestResponse{
				Success: false,
				Message: "Failed to reject join request",
			}, nil
		}

		return &pb.HandleJoinRequestResponse{
			Success: true,
			Message: "Join request rejected successfully",
		}, nil
	}
}

func (h *CommunityHandler) convertToPbCommunity(community *domain.Community) *pb.Community {
	var rules []string
	if len(community.Rules) > 0 {
		json.Unmarshal(community.Rules, &rules)
	}

	// Get category name if category is assigned
	var categoryID, categoryName string
	if community.CategoryID != nil {
		categoryID = community.CategoryID.String()
		if community.Category != nil {
			categoryName = community.Category.Name
		} else {
			// Fetch category name if not preloaded
			if category, err := h.communityCategoryRepo.FindByID(*community.CategoryID); err == nil {
				categoryName = category.Name
			}
		}
	}

	// Create creator object with basic info
	// In a real implementation, this would be fetched from user service
	creator := &pb.User{
		Id:       community.CreatorID.String(),
		Username: "user_" + community.CreatorID.String()[:8], // Generate username from ID
		Name:     "User " + community.CreatorID.String()[:8], // Generate name from ID
	}

	return &pb.Community{
		Id:           community.ID.String(),
		Name:         community.Name,
		Description:  community.Description,
		Icon:         community.Icon,
		CategoryId:   categoryID,
		CategoryName: categoryName,
		Banner:       community.Banner,
		Rules:        rules,
		CreatorId:    community.CreatorID.String(),
		Status:       community.Status,
		MemberCount:  int32(community.MemberCount),
		CreatedAt:    timestamppb.New(community.CreatedAt),
		UpdatedAt:    timestamppb.New(community.UpdatedAt),
		Creator:      creator,
	}
}

func (h *CommunityHandler) GetCommunityMembers(ctx context.Context, req *pb.GetCommunityMembersRequest) (*pb.GetCommunityMembersResponse, error) {
	log.Printf("GetCommunityMembers called with request: %+v", req)

	communityID, err := uuid.Parse(req.CommunityId)
	if err != nil {
		return &pb.GetCommunityMembersResponse{
			Success: false,
			Message: "Invalid community ID",
		}, nil
	}

	page := int(req.Page)
	if page <= 0 {
		page = 1
	}

	limit := int(req.Limit)
	if limit <= 0 || limit > 35 {
		limit = 25
	}

	members, total, err := h.communityMemberRepo.GetCommunityMembers(communityID, page, limit, req.Role)
	if err != nil {
		log.Printf("GetCommunityMembers error: %v", err)
		return &pb.GetCommunityMembersResponse{
			Success: false,
			Message: "Failed to fetch community members",
		}, nil
	}

	moderators, err := h.communityMemberRepo.GetCommunityModerators(communityID)
	if err != nil {
		log.Printf("GetCommunityModerators error: %v", err)
		return &pb.GetCommunityMembersResponse{
			Success: false,
			Message: "Failed to fetch community moderators",
		}, nil
	}

	pbMembers := make([]*pb.CommunityMember, len(members))
	for i, member := range members {
		userID := member.UserID.String()

		pbUser := &pb.User{
			Id: userID,
		}

		pbMembers[i] = &pb.CommunityMember{
			Id:          member.ID.String(),
			UserId:      userID,
			CommunityId: member.CommunityID.String(),
			Status:      member.Status,
			Role:        member.Role,
			JoinedAt:    timestamppb.New(member.JoinedAt),
			User:        pbUser,
		}
	}
	pbModerators := make([]*pb.CommunityMember, len(moderators))
	for i, moderator := range moderators {
		userID := moderator.UserID.String()

		pbUser := &pb.User{
			Id: userID,
		}

		pbModerators[i] = &pb.CommunityMember{
			Id:          moderator.ID.String(),
			UserId:      userID,
			CommunityId: moderator.CommunityID.String(),
			Status:      moderator.Status,
			Role:        moderator.Role,
			JoinedAt:    timestamppb.New(moderator.JoinedAt),
			User:        pbUser,
		}
	}

	hasMore := int32(page*limit) < int32(total)

	return &pb.GetCommunityMembersResponse{
		Success:    true,
		Message:    "Community members fetched successfully",
		Members:    pbMembers,
		Moderators: pbModerators,
		Total:      int32(total),
		Page:       int32(page),
		Limit:      int32(limit),
		HasMore:    hasMore,
	}, nil
}

func (h *CommunityHandler) ManageMember(ctx context.Context, req *pb.ManageMemberRequest) (*pb.ManageMemberResponse, error) {
	log.Printf("ManageMember called with request: %+v", req)

	communityID, err := uuid.Parse(req.CommunityId)
	if err != nil {
		return &pb.ManageMemberResponse{
			Success: false,
			Message: "Invalid community ID",
		}, nil
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.ManageMemberResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}

	requesterID, err := uuid.Parse(req.RequesterId)
	if err != nil {
		return &pb.ManageMemberResponse{
			Success: false,
			Message: "Invalid requester ID",
		}, nil
	}

	requesterMembership, err := h.communityMemberRepo.GetMembershipStatus(requesterID, communityID)
	if err != nil {
		return &pb.ManageMemberResponse{
			Success: false,
			Message: "You are not a member of this community",
		}, nil
	}

	community, err := h.communityRepo.GetCommunityByID(communityID)
	if err != nil {
		return &pb.ManageMemberResponse{
			Success: false,
			Message: "Community not found",
		}, nil
	}

	switch req.Action {
	case "promote":

		if community.CreatorID != requesterID {
			return &pb.ManageMemberResponse{
				Success: false,
				Message: "Only community creators can promote members",
			}, nil
		}

		targetMembership, err := h.communityMemberRepo.GetMembershipStatus(userID, communityID)
		if err != nil {
			return &pb.ManageMemberResponse{
				Success: false,
				Message: "Target user is not a member of this community",
			}, nil
		}

		if targetMembership.Role == "creator" || targetMembership.Role == "moderator" {
			return &pb.ManageMemberResponse{
				Success: false,
				Message: "User is already a moderator or creator",
			}, nil
		}

		err = h.communityMemberRepo.PromoteMember(userID, communityID)
		if err != nil {
			log.Printf("PromoteMember error: %v", err)
			return &pb.ManageMemberResponse{
				Success: false,
				Message: "Failed to promote member",
			}, nil
		}

		return &pb.ManageMemberResponse{
			Success: true,
			Message: "Member promoted to moderator successfully",
		}, nil

	case "demote":

		if community.CreatorID != requesterID {
			return &pb.ManageMemberResponse{
				Success: false,
				Message: "Only community creators can demote moderators",
			}, nil
		}

		targetMembership, err := h.communityMemberRepo.GetMembershipStatus(userID, communityID)
		if err != nil {
			return &pb.ManageMemberResponse{
				Success: false,
				Message: "Target user is not a member of this community",
			}, nil
		}

		if targetMembership.Role == "creator" {
			return &pb.ManageMemberResponse{
				Success: false,
				Message: "Cannot demote community creator",
			}, nil
		}

		if targetMembership.Role != "moderator" {
			return &pb.ManageMemberResponse{
				Success: false,
				Message: "User is not a moderator",
			}, nil
		}

		err = h.communityMemberRepo.DemoteMember(userID, communityID)
		if err != nil {
			log.Printf("DemoteMember error: %v", err)
			return &pb.ManageMemberResponse{
				Success: false,
				Message: "Failed to demote member",
			}, nil
		}

		return &pb.ManageMemberResponse{
			Success: true,
			Message: "Moderator demoted to regular member successfully",
		}, nil

	case "remove":

		if community.CreatorID == requesterID {

			if userID == requesterID {
				return &pb.ManageMemberResponse{
					Success: false,
					Message: "Community creators cannot remove themselves",
				}, nil
			}
		} else if requesterMembership.Role == "moderator" {

			targetMembership, err := h.communityMemberRepo.GetMembershipStatus(userID, communityID)
			if err != nil {
				return &pb.ManageMemberResponse{
					Success: false,
					Message: "Target user is not a member of this community",
				}, nil
			}

			if targetMembership.Role != "member" {
				return &pb.ManageMemberResponse{
					Success: false,
					Message: "Moderators can only remove regular members",
				}, nil
			}
		} else {
			return &pb.ManageMemberResponse{
				Success: false,
				Message: "You don't have permission to remove members",
			}, nil
		}

		err = h.communityMemberRepo.RemoveMember(userID, communityID)
		if err != nil {
			log.Printf("RemoveMember error: %v", err)
			return &pb.ManageMemberResponse{
				Success: false,
				Message: "Failed to remove member",
			}, nil
		}

		h.communityMemberRepo.UpdateCommunityMemberCount(communityID)

		return &pb.ManageMemberResponse{
			Success: true,
			Message: "Member removed successfully",
		}, nil

	default:
		return &pb.ManageMemberResponse{
			Success: false,
			Message: "Invalid action. Supported actions: promote, demote, remove",
		}, nil
	}
}

// Community Category management methods

// ListCommunityCategories lists all community categories
func (h *CommunityHandler) ListCommunityCategories(ctx context.Context, req *pb.ListCommunityCategoriesRequest) (*pb.ListCommunityCategoriesResponse, error) {
	log.Printf("[ListCommunityCategories] Fetching all community categories")

	categories, err := h.communityCategoryRepo.ListCategories()
	if err != nil {
		log.Printf("ERROR [ListCommunityCategories]: %v", err)
		return &pb.ListCommunityCategoriesResponse{
			Categories: []*pb.CommunityCategoryInfo{},
		}, nil
	}

	// Convert to proto response
	categoriesProto := make([]*pb.CommunityCategoryInfo, len(categories))
	for i, cat := range categories {
		categoriesProto[i] = &pb.CommunityCategoryInfo{
			Id:             cat.ID.String(),
			Name:           cat.Name,
			Description:    cat.Description,
			CommunityCount: 0, // TODO: Count communities using this category
		}
	}

	log.Printf("[ListCommunityCategories] Successfully fetched %d categories", len(categories))
	return &pb.ListCommunityCategoriesResponse{
		Categories: categoriesProto,
	}, nil
}

// CreateCommunityCategory creates a new community category (admin only)
func (h *CommunityHandler) CreateCommunityCategory(ctx context.Context, req *pb.CreateCommunityCategoryRequest) (*pb.CreateCommunityCategoryResponse, error) {
	log.Printf("[CreateCommunityCategory] Creating category: %s", req.Name)

	// Validate required fields
	if req.Name == "" {
		log.Printf("ERROR [CreateCommunityCategory] Category name is required")
		return nil, errors.New("category name is required")
	}

	// Create category
	category := &domain.CommunityCategory{
		Name:        req.Name,
		Description: req.Description,
	}

	err := h.communityCategoryRepo.Create(category)
	if err != nil {
		log.Printf("ERROR [CreateCommunityCategory]: %v", err)
		if strings.Contains(err.Error(), "already exists") {
			return nil, errors.New("category name already exists")
		}
		return nil, errors.New("failed to create category")
	}

	// Convert to proto response
	categoryInfo := &pb.CommunityCategoryInfo{
		Id:             category.ID.String(),
		Name:           category.Name,
		Description:    category.Description,
		CommunityCount: 0, // New category has no communities
	}

	log.Printf("[CreateCommunityCategory] Successfully created category: %s", category.Name)
	return &pb.CreateCommunityCategoryResponse{
		Category: categoryInfo,
	}, nil
}

// UpdateCommunityCategory updates an existing community category (admin only)
func (h *CommunityHandler) UpdateCommunityCategory(ctx context.Context, req *pb.UpdateCommunityCategoryRequest) (*pb.UpdateCommunityCategoryResponse, error) {
	log.Printf("[UpdateCommunityCategory] Updating category: %s", req.Id)

	// Parse category ID
	categoryID, err := uuid.Parse(req.Id)
	if err != nil {
		log.Printf("ERROR [UpdateCommunityCategory] Invalid category ID: %v", err)
		return nil, errors.New("invalid category ID")
	}

	// Validate required fields
	if req.Name == "" {
		log.Printf("ERROR [UpdateCommunityCategory] Category name is required")
		return nil, errors.New("category name is required")
	}

	// Find existing category
	category, err := h.communityCategoryRepo.FindByID(categoryID)
	if err != nil {
		log.Printf("ERROR [UpdateCommunityCategory] Finding category: %v", err)
		return nil, errors.New("category not found")
	}

	// Update fields
	category.Name = req.Name
	category.Description = req.Description

	err = h.communityCategoryRepo.Update(category)
	if err != nil {
		log.Printf("ERROR [UpdateCommunityCategory]: %v", err)
		if strings.Contains(err.Error(), "already used") {
			return nil, errors.New("category name already exists")
		}
		return nil, errors.New("failed to update category")
	}

	// Convert to proto response
	categoryInfo := &pb.CommunityCategoryInfo{
		Id:             category.ID.String(),
		Name:           category.Name,
		Description:    category.Description,
		CommunityCount: 0, // TODO: Count communities using this category
	}

	log.Printf("[UpdateCommunityCategory] Successfully updated category: %s", category.Name)
	return &pb.UpdateCommunityCategoryResponse{
		Category: categoryInfo,
	}, nil
}

// DeleteCommunityCategory deletes a community category (admin only)
func (h *CommunityHandler) DeleteCommunityCategory(ctx context.Context, req *pb.DeleteCommunityCategoryRequest) (*emptypb.Empty, error) {
	log.Printf("[DeleteCommunityCategory] Deleting category: %s", req.Id)

	// Parse category ID
	categoryID, err := uuid.Parse(req.Id)
	if err != nil {
		log.Printf("ERROR [DeleteCommunityCategory] Invalid category ID: %v", err)
		return nil, errors.New("invalid category ID")
	}

	// Check if category exists
	_, err = h.communityCategoryRepo.FindByID(categoryID)
	if err != nil {
		log.Printf("ERROR [DeleteCommunityCategory] Finding category: %v", err)
		return nil, errors.New("category not found")
	}

	// TODO: In a full implementation, you might want to:
	// 1. Check if category has associated communities
	// 2. Either prevent deletion or reassign communities to another category

	err = h.communityCategoryRepo.Delete(categoryID)
	if err != nil {
		log.Printf("ERROR [DeleteCommunityCategory]: %v", err)
		return nil, errors.New("failed to delete category")
	}

	log.Printf("[DeleteCommunityCategory] Successfully deleted category: %s", req.Id)
	return &emptypb.Empty{}, nil
}

// GetCommunityCategory gets a single community category by ID
func (h *CommunityHandler) GetCommunityCategory(ctx context.Context, req *pb.GetCommunityCategoryRequest) (*pb.GetCommunityCategoryResponse, error) {
	log.Printf("[GetCommunityCategory] Getting category: %s", req.Id)

	// Parse category ID
	categoryID, err := uuid.Parse(req.Id)
	if err != nil {
		log.Printf("ERROR [GetCommunityCategory] Invalid category ID: %v", err)
		return nil, errors.New("invalid category ID")
	}

	// Find category
	category, err := h.communityCategoryRepo.FindByID(categoryID)
	if err != nil {
		log.Printf("ERROR [GetCommunityCategory] Finding category: %v", err)
		return nil, errors.New("category not found")
	}

	// Convert to proto response
	categoryInfo := &pb.CommunityCategoryInfo{
		Id:             category.ID.String(),
		Name:           category.Name,
		Description:    category.Description,
		CommunityCount: 0, // TODO: Count communities using this category
	}

	return &pb.GetCommunityCategoryResponse{
		Category: categoryInfo,
	}, nil
}
