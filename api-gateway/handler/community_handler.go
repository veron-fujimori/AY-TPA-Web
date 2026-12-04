package handler

import (
	"log"
	"net/http"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
	utils "github.com/Acad600-TPA/WEB-VM-242/api-gateway/lib/utils"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/models"
	pbCommunity "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/community"
	pbThread "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/thread"
	"github.com/gorilla/mux"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var communityServiceClient pbCommunity.CommunityServiceClient

func InitCommunityService() {
	communityServiceClient = config.CommunityServiceClient
	log.Println("Community service client initialized")
}

// GetJoinedCommunities retrieves communities user has joined
func GetJoinedCommunities(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	page := int32(1)
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = int32(parsed)
		}
	}

	pageSize := int32(25)
	if ps := r.URL.Query().Get("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil {
			// Only allow 25, 30, or 35 communities per page
			if parsed == 25 || parsed == 30 || parsed == 35 {
				pageSize = int32(parsed)
			}
		}
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbCommunity.GetJoinedCommunitiesRequest{
		UserId: userID,
		Page:   page,
		Limit:  pageSize,
	}

	resp, err := communityServiceClient.GetJoinedCommunities(ctx, req)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "No communities found")
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get joined communities")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get joined communities")
		}
		return
	}

	communities := make([]models.CommunityResponse, len(resp.Communities))
	for i, community := range resp.Communities {
		categories := []string{}
		if community.CategoryName != "" {
			categories = append(categories, community.CategoryName)
		}
		communities[i] = models.CommunityResponse{
			ID:          community.Id,
			Name:        community.Name,
			Description: community.Description,
			Categories:  categories,
			Icon:        community.Icon,
			Banner:      community.Banner,
			Rules:       community.Rules,
			MemberCount: community.MemberCount,
			IsJoined:    true,
			Status:      community.Status,
		}
	}

	totalPages := (resp.Total + pageSize - 1) / pageSize
	response := models.PaginatedCommunitiesResponse{
		Communities: communities,
		TotalCount:  resp.Total,
		Page:        page,
		PageSize:    pageSize,
		TotalPages:  totalPages,
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

func GetPendingJoinRequests(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	page := int32(1)
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = int32(parsed)
		}
	}

	pageSize := int32(30)
	if ps := r.URL.Query().Get("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil {
			// Only allow 25, 30, or 35 communities per page
			if parsed == 25 || parsed == 30 || parsed == 35 {
				pageSize = int32(parsed)
			}
		}
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbCommunity.GetPendingJoinRequestsRequest{
		UserId: userID,
		Page:   page,
		Limit:  pageSize,
	}

	resp, err := communityServiceClient.GetPendingJoinRequests(ctx, req)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "No pending requests found")
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get pending requests")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get pending requests")
		}
		return
	}

	communities := make([]models.CommunityResponse, len(resp.Communities))
	for i, community := range resp.Communities {
		categories := []string{}
		if community.CategoryName != "" {
			categories = append(categories, community.CategoryName)
		}
		communities[i] = models.CommunityResponse{
			ID:          community.Id,
			Name:        community.Name,
			Description: community.Description,
			Categories:  categories,
			Icon:        community.Icon,
			Banner:      community.Banner,
			Rules:       community.Rules,
			MemberCount: community.MemberCount,
			IsJoined:    community.IsJoined,   // Use the value from the service (should be false for pending)
			JoinStatus:  community.JoinStatus, // Use the value from the service (should be "pending")
			Status:      community.Status,
		}
	}

	totalPages := (resp.Total + pageSize - 1) / pageSize
	response := models.PaginatedCommunitiesResponse{
		Communities: communities,
		TotalCount:  resp.Total,
		Page:        page,
		PageSize:    pageSize,
		TotalPages:  totalPages,
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

func GetAvailableCommunities(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	log.Printf("GetAvailableCommunities called by user: %s", userID)

	page := int32(1)
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = int32(parsed)
		}
	}

	pageSize := int32(35)
	if ps := r.URL.Query().Get("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil {
			// Only allow 25, 30, or 35 communities per page
			if parsed == 25 || parsed == 30 || parsed == 35 {
				pageSize = int32(parsed)
			}
		}
	}

	query := r.URL.Query().Get("query")
	categories := r.URL.Query()["categories"]

	log.Printf("GetAvailableCommunities params: page=%d, pageSize=%d, query='%s', categories=%v", page, pageSize, query, categories)

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbCommunity.GetAvailableCommunitiesRequest{
		UserId:     userID,
		Page:       page,
		Limit:      pageSize,
		Query:      query,
		Categories: categories,
	}

	log.Printf("Calling community service GetAvailableCommunities...")
	resp, err := communityServiceClient.GetAvailableCommunities(ctx, req)
	if err != nil {
		log.Printf("GetAvailableCommunities error: %v", err)
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "No available communities found")
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get available communities")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get available communities")
		}
		return
	}

	log.Printf("GetAvailableCommunities response: success=%t, communities_count=%d, total=%d", resp.Success, len(resp.Communities), resp.Total)

	communities := make([]models.CommunityResponse, len(resp.Communities))
	for i, community := range resp.Communities {
		categories := []string{}
		if community.CategoryName != "" {
			categories = append(categories, community.CategoryName)
		}
		communities[i] = models.CommunityResponse{
			ID:          community.Id,
			Name:        community.Name,
			Description: community.Description,
			Categories:  categories,
			Icon:        community.Icon,
			Banner:      community.Banner,
			Rules:       community.Rules,
			MemberCount: community.MemberCount,
			IsJoined:    community.IsJoined,   // Use the value from the service
			JoinStatus:  community.JoinStatus, // Use the value from the service
			Status:      community.Status,
		}
	}

	totalPages := (resp.Total + pageSize - 1) / pageSize
	response := models.PaginatedCommunitiesResponse{
		Communities: communities,
		TotalCount:  resp.Total,
		Page:        page,
		PageSize:    pageSize,
		TotalPages:  totalPages,
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

// CreateCommunity handles POST /communities
func CreateCommunity(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.CreateCommunityRequest
	if !utils.HandleRequestBody(w, r, &req) {
		return
	}

	log.Printf("CreateCommunity API Gateway - UserID: %s, Request: %+v", userID, req)

	// Validate required fields manually since we're not using Gin binding
	if req.Name == "" {
		log.Printf("CreateCommunity validation failed: Name is empty")
		utils.SendErrorResponse(w, http.StatusBadRequest, "Community name is required")
		return
	}
	if req.Description == "" {
		log.Printf("CreateCommunity validation failed: Description is empty")
		utils.SendErrorResponse(w, http.StatusBadRequest, "Community description is required")
		return
	}
	if len(req.Categories) == 0 {
		log.Printf("CreateCommunity validation failed: Categories is empty")
		utils.SendErrorResponse(w, http.StatusBadRequest, "At least one category is required")
		return
	}
	if req.Icon == "" {
		log.Printf("CreateCommunity validation failed: Icon is empty")
		utils.SendErrorResponse(w, http.StatusBadRequest, "Community icon is required")
		return
	}
	if req.Banner == "" {
		log.Printf("CreateCommunity validation failed: Banner is empty")
		utils.SendErrorResponse(w, http.StatusBadRequest, "Community banner is required")
		return
	}
	if len(req.Rules) == 0 {
		log.Printf("CreateCommunity validation failed: Rules is empty")
		utils.SendErrorResponse(w, http.StatusBadRequest, "Community rules are required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	log.Printf("CreateCommunity API Gateway - Creating gRPC request with categories: %v", req.Categories)

	// Use the first category as category_id (assuming frontend sends category IDs)
	categoryID := ""
	if len(req.Categories) > 0 {
		categoryID = req.Categories[0]
	}

	grpcReq := &pbCommunity.CreateCommunityRequest{
		UserId:      userID,
		Name:        req.Name,
		Description: req.Description,
		Icon:        req.Icon,
		CategoryId:  categoryID,
		Banner:      req.Banner,
		Rules:       req.Rules,
	}

	log.Printf("CreateCommunity API Gateway - gRPC Request: %+v", grpcReq)

	resp, err := communityServiceClient.CreateCommunity(ctx, grpcReq)
	if err != nil {
		log.Printf("CreateCommunity API Gateway - gRPC call failed: %v", err)
		if st, ok := status.FromError(err); ok {
			log.Printf("CreateCommunity API Gateway - gRPC status code: %v, message: %s", st.Code(), st.Message())
			switch st.Code() {
			case codes.InvalidArgument:
				utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid community data: "+st.Message())
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to create community: "+st.Message())
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to create community")
		}
		return
	}

	log.Printf("CreateCommunity API Gateway - gRPC response: %+v", resp)

	if resp.Community != nil {
		categories := []string{}
		if resp.Community.CategoryName != "" {
			categories = append(categories, resp.Community.CategoryName)
		}
		response := models.CommunityResponse{
			ID:          resp.Community.Id,
			Name:        resp.Community.Name,
			Description: resp.Community.Description,
			Categories:  categories,
			Icon:        resp.Community.Icon,
			Banner:      resp.Community.Banner,
			Rules:       resp.Community.Rules,
			MemberCount: resp.Community.MemberCount,
			IsJoined:    true,
			Status:      resp.Community.Status,
		}
		utils.SendSuccessResponse(w, http.StatusCreated, response)
	} else {
		utils.SendSuccessResponse(w, http.StatusCreated, map[string]string{"message": "Community created successfully"})
	}
}

// RequestToJoinCommunity handles POST /communities/join
func RequestToJoinCommunity(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.JoinCommunityRequest
	if !utils.HandleRequestBody(w, r, &req) {
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	grpcReq := &pbCommunity.RequestToJoinCommunityRequest{
		UserId:      userID,
		CommunityId: req.CommunityID,
	}

	resp, err := communityServiceClient.RequestToJoinCommunity(ctx, grpcReq)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "Community not found")
			case codes.AlreadyExists:
				utils.SendErrorResponse(w, http.StatusConflict, "Join request already exists")
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to submit join request")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to submit join request")
		}
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]string{"message": resp.Message})
}

// SearchCommunities handles POST /communities/search
func SearchCommunities(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.SearchCommunitiesRequest
	if !utils.HandleRequestBody(w, r, &req) {
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}

	// Validate pagination options: only allow 25, 30, or 35
	validPageSizes := []int32{25, 30, 35}
	isValidPageSize := false
	for _, size := range validPageSizes {
		if req.PageSize == size {
			isValidPageSize = true
			break
		}
	}
	if !isValidPageSize {
		req.PageSize = 25 // Default to 25 if invalid
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	grpcReq := &pbCommunity.SearchCommunitiesRequest{
		UserId:     userID,
		Query:      req.Query,
		Categories: req.Categories,
		Page:       req.Page,
		Limit:      req.PageSize,
	}

	resp, err := communityServiceClient.SearchCommunities(ctx, grpcReq)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.InvalidArgument:
				utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid search parameters")
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to search communities")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to search communities")
		}
		return
	}

	communities := make([]models.CommunityResponse, len(resp.Communities))
	for i, community := range resp.Communities {
		categories := []string{}
		if community.CategoryName != "" {
			categories = append(categories, community.CategoryName)
		}
		communities[i] = models.CommunityResponse{
			ID:          community.Id,
			Name:        community.Name,
			Description: community.Description,
			Categories:  categories,
			Icon:        community.Icon,
			Banner:      community.Banner,
			Rules:       community.Rules,
			MemberCount: community.MemberCount,
			IsJoined:    community.IsJoined,   // Use the value from the service
			JoinStatus:  community.JoinStatus, // Use the value from the service
			Status:      community.Status,
		}
	}

	totalPages := (resp.Total + req.PageSize - 1) / req.PageSize
	response := models.PaginatedCommunitiesResponse{
		Communities: communities,
		TotalCount:  resp.Total,
		Page:        req.Page,
		PageSize:    req.PageSize,
		TotalPages:  totalPages,
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

func GetCommunityDetails(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	communityIDStr := vars["id"]

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbCommunity.GetCommunityDetailsRequest{
		UserId:      userID,
		CommunityId: communityIDStr,
	}

	resp, err := communityServiceClient.GetCommunityDetails(ctx, req)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "Community not found")
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get community details")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get community details")
		}
		return
	}
	if resp.Community != nil {
		// Collect moderator user IDs for enrichment
		moderatorUserIDs := make([]string, 0)
		if resp.Community.Moderators != nil {
			for _, mod := range resp.Community.Moderators {
				moderatorUserIDs = append(moderatorUserIDs, mod.UserId)
			}
		}
		// Also fetch data for creator if not already in Creator field
		var creatorID string
		var creatorInfo *models.UserBasicInfo
		var moderatorsWithUserInfo []models.CommunityMemberResponse

		// First check if Creator is already populated from service
		if resp.Community.Creator != nil {
			// Creator info already available from service
			creatorInfo = &models.UserBasicInfo{
				ID:             resp.Community.Creator.Id,
				Username:       resp.Community.Creator.Username,
				Name:           resp.Community.Creator.Name,
				ProfilePicture: resp.Community.Creator.ProfilePicture,
				IsVerified:     resp.Community.Creator.IsVerified,
			}
		} else if resp.Community.CreatorId != "" {
			// Use CreatorId field if Creator object not available
			creatorID = resp.Community.CreatorId
			if !utils.StringInSlice(creatorID, moderatorUserIDs) {
				moderatorUserIDs = append(moderatorUserIDs, creatorID)
			}
		}

		// Log for debugging
		log.Printf("INFO [GetCommunityDetails]: Community: %s, CreatorID: %s, Has Creator Object: %v",
			resp.Community.Id,
			creatorID,
			resp.Community.Creator != nil)
		log.Printf("INFO [GetCommunityDetails]: Fetching user data for %d users", len(moderatorUserIDs))

		if len(moderatorUserIDs) > 0 {
			userDataMap, err := FetchUserBatchData(ctx, moderatorUserIDs)
			if err != nil {
				log.Printf("WARNING: Failed to fetch user data for community moderators: %v", err)
				// Continue with partial data
			}

			// Create enriched moderators list
			moderatorsWithUserInfo = make([]models.CommunityMemberResponse, len(resp.Community.Moderators))
			for i, mod := range resp.Community.Moderators {
				// Initialize with default values
				userInfo := models.UserBasicInfo{
					ID: mod.UserId,
				}

				// Enrich with user data if available
				if userData, exists := userDataMap[mod.UserId]; exists {
					userInfo = models.UserBasicInfo{
						ID:             userData.ID,
						Username:       userData.Username,
						Name:           userData.Name,
						ProfilePicture: userData.ProfilePicture,
						IsVerified:     userData.IsVerified,
					}
				}

				moderatorsWithUserInfo[i] = models.CommunityMemberResponse{
					ID:     mod.Id,
					UserID: mod.UserId,
					Status: mod.Status,
					Role:   mod.Role,
					User:   userInfo,
				}
			}
			// If creator info not already set from Creator object, try to get it from userDataMap
			if creatorInfo == nil && creatorID != "" {
				if userData, exists := userDataMap[creatorID]; exists {
					creatorInfo = &models.UserBasicInfo{
						ID:             userData.ID,
						Username:       userData.Username,
						Name:           userData.Name,
						ProfilePicture: userData.ProfilePicture,
						IsVerified:     userData.IsVerified,
					}
				}
			}
		}
		categories := []string{}
		if resp.Community.CategoryName != "" {
			categories = append(categories, resp.Community.CategoryName)
		}
		response := models.CommunityResponse{
			ID:          resp.Community.Id,
			Name:        resp.Community.Name,
			Description: resp.Community.Description,
			Categories:  categories,
			Icon:        resp.Community.Icon,
			Banner:      resp.Community.Banner,
			Rules:       resp.Community.Rules,
			MemberCount: resp.Community.MemberCount,
			IsJoined:    resp.Community.IsJoined,   // Use the value from the service
			JoinStatus:  resp.Community.JoinStatus, // Add join status as well
			Status:      resp.Community.Status,
			Moderators:  moderatorsWithUserInfo,
		}

		// Set the creation date properly
		if resp.Community.CreatedAt != nil {
			// Format timestamp from proto to string
			response.CreatedAt = resp.Community.CreatedAt.AsTime().Format(time.RFC3339)
			log.Printf("INFO [GetCommunityDetails]: Creation date set to %s", response.CreatedAt)
		}
		// Add creator info if available
		if creatorInfo != nil {
			response.Creator = *creatorInfo
			log.Printf("INFO [GetCommunityDetails]: Added creator info for %s", creatorInfo.Username)
		} else if creatorID != "" {
			// If creator data couldn't be fetched but ID is known, at least include ID
			response.Creator = models.UserBasicInfo{
				ID: creatorID,
			}
			log.Printf("INFO [GetCommunityDetails]: Added minimal creator info (ID only)")
		} else {
			log.Printf("WARNING [GetCommunityDetails]: No creator info available for community %s", resp.Community.Id)
		}
		// --- Set canManageMembers ---
		// User can manage members if they are the creator or a moderator
		response.CanManageMembers = false
		if userID != "" {
			// Check if user is creator
			if (creatorInfo != nil && creatorInfo.ID == userID) || (creatorID != "" && creatorID == userID) {
				response.CanManageMembers = true
			} else {
				// Check if user is a moderator
				for _, mod := range resp.Community.Moderators {
					if mod.UserId == userID && (mod.Role == "moderator" || mod.Role == "creator") {
						response.CanManageMembers = true
						break
					}
				}
			}
		}
		// --- End canManageMembers logic ---
		utils.SendSuccessResponse(w, http.StatusOK, response)
	} else {
		utils.SendErrorResponse(w, http.StatusNotFound, "Community not found")
	}
}

// ApproveCommunity handles POST /communities/approve (Admin only)
func ApproveCommunity(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.ApproveCommunityRequest
	if !utils.HandleRequestBody(w, r, &req) {
		return
	}

	// For now, we'll assume approval is true. In a real implementation,
	// you might want to add an "approved" field to the request model
	approved := true

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	grpcReq := &pbCommunity.ApproveCommunityRequest{
		AdminId:     userID,
		CommunityId: req.CommunityID,
		Approved:    approved,
	}

	resp, err := communityServiceClient.ApproveCommunity(ctx, grpcReq)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "Community not found")
			case codes.PermissionDenied:
				utils.SendErrorResponse(w, http.StatusForbidden, "Admin permission required")
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to approve community")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to approve community")
		}
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]string{"message": resp.Message})
}

func GetPendingCommunities(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	page := int32(1)
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = int32(parsed)
		}
	}

	pageSize := int32(25)
	if ps := r.URL.Query().Get("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 && parsed <= 50 {
			pageSize = int32(parsed)
		}
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbCommunity.GetPendingCommunitiesRequest{
		AdminId: userID,
		Page:    page,
		Limit:   pageSize,
	}

	resp, err := communityServiceClient.GetPendingCommunities(ctx, req)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "No pending communities found")
			case codes.PermissionDenied:
				utils.SendErrorResponse(w, http.StatusForbidden, "Admin permission required")
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get pending communities")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get pending communities")
		}
		return
	}

	communities := make([]models.CommunityResponse, len(resp.Communities))
	for i, community := range resp.Communities {
		categories := []string{}
		if community.CategoryName != "" {
			categories = append(categories, community.CategoryName)
		}
		communities[i] = models.CommunityResponse{
			ID:          community.Id,
			Name:        community.Name,
			Description: community.Description,
			Categories:  categories,
			Icon:        community.Icon,
			Banner:      community.Banner,
			Rules:       community.Rules,
			MemberCount: community.MemberCount,
			IsJoined:    false,
			Status:      community.Status,
		}
	}

	totalPages := (resp.Total + pageSize - 1) / pageSize
	response := models.PaginatedCommunitiesResponse{
		Communities: communities,
		TotalCount:  resp.Total,
		Page:        page,
		PageSize:    pageSize,
		TotalPages:  totalPages,
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

func GetCommunityTopMembers(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	communityID := vars["id"]
	if communityID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Community ID is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbCommunity.GetCommunityMembersRequest{
		CommunityId: communityID,
		Page:        1,
		Limit:       1000,
		Role:        "all",
	}

	resp, err := communityServiceClient.GetCommunityMembers(ctx, req)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "Community not found")
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get community members")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get community members")
		}
		return
	}
	// Collect all user IDs for batch fetching, avoiding duplicates
	userIDMap := make(map[string]*pbCommunity.CommunityMember)

	// Add all members first
	for _, member := range resp.Members {
		userIDMap[member.UserId] = member
	}

	// Add moderators, they will overwrite any existing entries (preferred since moderator role is more specific)
	for _, moderator := range resp.Moderators {
		userIDMap[moderator.UserId] = moderator
	}

	// Convert map to slice for batch fetching
	allMembers := make([]*pbCommunity.CommunityMember, 0, len(userIDMap))
	userIDs := make([]string, 0, len(userIDMap))

	for userID, member := range userIDMap {
		userIDs = append(userIDs, userID)
		allMembers = append(allMembers, member)
	}

	if len(userIDs) == 0 {
		// Return empty response if no members
		response := models.TopMembersResponse{
			Members: []models.TopMember{},
		}
		utils.SendSuccessResponse(w, http.StatusOK, response)
		return
	}

	// Fetch user data with follower counts
	userDataMap, err := FetchUserBatchData(ctx, userIDs)
	if err != nil {
		log.Printf("WARNING: Failed to fetch user data for top members: %v", err)
		// Continue with empty response rather than failing completely
		response := models.TopMembersResponse{
			Members: []models.TopMember{},
		}
		utils.SendSuccessResponse(w, http.StatusOK, response)
		return
	} // Create top members list with user data
	topMembers := make([]models.TopMember, 0, len(allMembers))
	for _, member := range allMembers {
		if userData, exists := userDataMap[member.UserId]; exists {
			topMember := models.TopMember{
				ID:             userData.ID,
				Username:       userData.Username,
				Name:           userData.Name,
				ProfilePicture: userData.ProfilePicture,
				IsVerified:     userData.IsVerified,
				FollowerCount:  int32(userData.FollowerCount),
			}
			topMembers = append(topMembers, topMember)
		}
	}

	// Sort by follower count (descending)
	sort.Slice(topMembers, func(i, j int) bool {
		return topMembers[i].FollowerCount > topMembers[j].FollowerCount
	})

	// Limit to top 10 members and add rank
	if len(topMembers) > 10 {
		topMembers = topMembers[:10]
	}

	for i := range topMembers {
		topMembers[i].Rank = i + 1
	}

	response := models.TopMembersResponse{
		Members: topMembers,
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

func GetCommunityThreads(w http.ResponseWriter, r *http.Request) {
	handlerName := "GetCommunityThreads"
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	communityID := vars["id"]
	if communityID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Community ID is required")
		return
	}

	page, limit := utils.GetPaginationParams(r, 1, 10, 50)
	sortBy := r.URL.Query().Get("sortBy")
	if sortBy != "top" && sortBy != "latest" {
		sortBy = "latest" // default to latest
	}

	log.Printf("[%s] Request: communityID=%s, page=%d, limit=%d, sortBy=%s, userID=%s",
		handlerName, communityID, page, limit, sortBy, userID)

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	// First, verify that the community exists and user has access
	communityReq := &pbCommunity.GetCommunityDetailsRequest{
		UserId:      userID,
		CommunityId: communityID,
	}

	_, err := communityServiceClient.GetCommunityDetails(ctx, communityReq)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "Community not found")
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to verify community access")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to verify community access")
		}
		return
	}
	// Call thread service directly to get community threads
	feedType := "community"
	grpcReq := &pbThread.GetThreadsRequest{
		Page:        int32(page),
		PageSize:    int32(limit),
		FeedType:    feedType,
		UserId:      userID,
		CommunityId: communityID,
	}

	ctxGrpc, cancelGrpc := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelGrpc()

	log.Printf("[%s] Calling ThreadServiceClient.GetThreads (feedType=community, communityID=%s, sortBy=%s)",
		handlerName, communityID, sortBy)
	grpcResp, err := config.ThreadServiceClient.GetThreads(ctxGrpc, grpcReq)
	if err != nil {
		log.Printf("ERROR [%s]: Failed to get community threads: %v", handlerName, err)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get community threads")
		return
	}

	log.Printf("[%s] ThreadServiceClient.GetThreads successful. Received %d threads.",
		handlerName, len(grpcResp.GetThreads()))

	// Enrich threads with user details and apply block filtering
	ctxEnrich, cancelEnrich := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelEnrich()

	apiThreads, errEnrich := EnrichThreadsWithDetailsAndBlockFilter(ctxEnrich, grpcResp.GetThreads(), userID)
	if errEnrich != nil {
		log.Printf("ERROR [%s]: Failed enrichment: %v", handlerName, errEnrich)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process thread data")
		return
	}

	response := models.ThreadFeedApiResponse{
		Threads: apiThreads,
		HasMore: grpcResp.GetHasMore(),
		Total:   int64(grpcResp.GetTotalCount()),
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
	log.Printf("[%s] OK: Returned %d threads for community %s (sortBy: %s)",
		handlerName, len(apiThreads), communityID, sortBy)
}

func GetCommunityMedia(w http.ResponseWriter, r *http.Request) {
	handlerName := "GetCommunityMedia"
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	communityID := vars["id"]
	if communityID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Community ID is required")
		return
	}

	page, limit := utils.GetPaginationParams(r, 1, 12, 50)
	log.Printf("[%s] Request: communityID=%s, page=%d, limit=%d, userID=%s",
		handlerName, communityID, page, limit, userID)

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	// First, verify that the community exists and user has access
	communityReq := &pbCommunity.GetCommunityDetailsRequest{
		UserId:      userID,
		CommunityId: communityID,
	}

	_, err := communityServiceClient.GetCommunityDetails(ctx, communityReq)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "Community not found")
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to verify community access")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to verify community access")
		}
		return
	}

	// Call thread service directly to get community media
	grpcReq := &pbThread.GetThreadsRequest{
		Page:         int32(page),
		PageSize:     int32(limit),
		FeedType:     "media",
		UserId:       userID,
		TargetUserId: userID, // <-- Fix: set TargetUserId for media feed
		CommunityId:  communityID,
	}

	ctxGrpc, cancelGrpc := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelGrpc()

	log.Printf("[%s] Calling ThreadServiceClient.GetThreads (feedType=media, communityID=%s)",
		handlerName, communityID)
	grpcResp, err := config.ThreadServiceClient.GetThreads(ctxGrpc, grpcReq)
	if err != nil {
		log.Printf("ERROR [%s]: Failed to get community media: %v", handlerName, err)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get community media")
		return
	}

	log.Printf("[%s] ThreadServiceClient.GetThreads successful. Received %d media threads.",
		handlerName, len(grpcResp.GetThreads()))

	// Enrich threads with user details and apply block filtering
	ctxEnrich, cancelEnrich := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelEnrich()

	apiThreads, errEnrich := EnrichThreadsWithDetailsAndBlockFilter(ctxEnrich, grpcResp.GetThreads(), userID)
	if errEnrich != nil {
		log.Printf("ERROR [%s]: Failed enrichment: %v", handlerName, errEnrich)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process thread data")
		return
	}

	defer func() {
		if r := recover(); r != nil {
			log.Printf("PANIC in GetCommunityMedia media transformation: %v", r)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Internal server error (media transformation)")
		}
	}()
	log.Printf("[DEBUG] apiThreads for media: %+v", apiThreads)

	// For Media API, we need to transform the thread data to match the expected media format
	// Transform ThreadFeedItemApiResponse to CommunityMedia format
	mediaItems := make([]models.CommunityMedia, 0)
	for _, thread := range apiThreads {
		// Only include threads that have media
		if len(thread.MediaUrls) == 0 {
			continue
		}

		// Create a media item for each media URL in the thread
		for _, mediaUrl := range thread.MediaUrls {
			// Determine media type based on URL extension
			mediaType := "image" // Default to image
			if strings.Contains(strings.ToLower(mediaUrl), ".mp4") ||
				strings.Contains(strings.ToLower(mediaUrl), ".mov") {
				mediaType = "video"
			} else if strings.Contains(strings.ToLower(mediaUrl), ".gif") {
				mediaType = "gif"
			}

			mediaItem := models.CommunityMedia{
				ID:        thread.ID + "-" + path.Base(mediaUrl),
				URL:       mediaUrl,
				Type:      mediaType,
				ThreadID:  thread.ID,
				CreatedAt: thread.CreatedAt.Format(time.RFC3339),
				Author: models.MediaAuthorInfo{
					ID:             thread.Author.ID,
					Username:       thread.Author.Username,
					Name:           thread.Author.Name,
					ProfilePicture: thread.Author.ProfilePicture,
				},
			}
			mediaItems = append(mediaItems, mediaItem)
		}
	}

	log.Printf("[%s] Transformed %d threads into %d media items",
		handlerName, len(apiThreads), len(mediaItems))

	// Send the response in the format expected by the frontend
	response := map[string]interface{}{
		"media":   mediaItems,
		"hasMore": grpcResp.GetHasMore(),
		"total":   int64(grpcResp.GetTotalCount()),
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
	log.Printf("[%s] OK: Returned %d media threads for community %s",
		handlerName, len(apiThreads), communityID)
}

func GetCommunityJoinRequests(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	communityID := vars["id"]
	if communityID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Community ID is required")
		return
	}

	// --- Only allow moderators/creators to access join requests ---
	ctx, cancelPerm := utils.WithTimeout(utils.DefaultTimeout)
	defer cancelPerm()
	permReq := &pbCommunity.GetCommunityDetailsRequest{
		UserId:      userID,
		CommunityId: communityID,
	}
	permResp, err := communityServiceClient.GetCommunityDetails(ctx, permReq)
	if err != nil || permResp.Community == nil {
		utils.SendErrorResponse(w, http.StatusForbidden, "You do not have permission to manage join requests")
		return
	}
	canManage := false
	if permResp.Community.CreatorId == userID {
		canManage = true
	} else {
		for _, mod := range permResp.Community.Moderators {
			if mod.UserId == userID && (mod.Role == "moderator" || mod.Role == "creator") {
				canManage = true
				break
			}
		}
	}
	if !canManage {
		utils.SendErrorResponse(w, http.StatusForbidden, "You do not have permission to manage join requests")
		return
	}
	// --- End permission check ---

	page := int32(1)
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = int32(parsed)
		}
	}
	limit := int32(30)
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 50 {
			limit = int32(parsed)
		}
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbCommunity.GetCommunityJoinRequestsRequest{
		CommunityId: communityID,
		Page:        page,
		Limit:       limit,
	}

	resp, err := communityServiceClient.GetCommunityJoinRequests(ctx, req)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "No join requests found")
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get join requests")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get join requests")
		}
		return
	}

	// Map proto response to API response WITH user enrichment, but without RequestedAt
	userIDSet := make(map[string]struct{})
	for _, req := range resp.Requests {
		if req.UserId != "" {
			userIDSet[req.UserId] = struct{}{}
		}
	}
	userIDs := make([]string, 0, len(userIDSet))
	for id := range userIDSet {
		userIDs = append(userIDs, id)
	}

	userDataMap, err := FetchUserBatchData(ctx, userIDs)
	if err != nil {
		log.Printf("[GetCommunityJoinRequests] Failed to enrich user info: %v", err)
	}

	joinRequests := make([]models.CommunityJoinRequestResponse, len(resp.Requests))
	for i, req := range resp.Requests {
		userInfo := models.ThreadAuthorInfo{}
		if userDataMap != nil {
			if info, ok := userDataMap[req.UserId]; ok {
				userInfo = info
			}
		}
		joinRequests[i] = models.CommunityJoinRequestResponse{
			ID:          req.Id,
			UserID:      req.UserId,
			CommunityID: req.CommunityId,
			Status:      req.Status,
			User: models.UserBasicInfo{
				ID:             userInfo.ID,
				Username:       userInfo.Username,
				Name:           userInfo.Name,
				ProfilePicture: userInfo.ProfilePicture,
				IsVerified:     userInfo.IsVerified,
			},
		}
	}

	response := models.PaginatedCommunityJoinRequestsResponse{
		Requests: joinRequests,
		Total:    resp.Total,
		Page:     resp.Page,
		Limit:    resp.Limit,
		HasMore:  resp.HasMore,
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

// HandleJoinRequest handles POST /communities/{id}/join-requests/handle
func HandleJoinRequest(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	communityID := vars["id"]
	if communityID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Community ID is required")
		return
	}

	var req models.HandleJoinRequestRequest
	if !utils.HandleRequestBody(w, r, &req) {
		return
	}

	// Validate action
	if req.Action != "approve" && req.Action != "reject" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid action. Must be 'approve' or 'reject'")
		return
	}

	if req.RequestID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Request ID is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	grpcReq := &pbCommunity.HandleJoinRequestRequest{
		RequestId:   req.RequestID,
		Action:      req.Action,
		RequesterId: userID,
	}

	resp, err := communityServiceClient.HandleJoinRequest(ctx, grpcReq)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "Join request not found")
			case codes.PermissionDenied:
				utils.SendErrorResponse(w, http.StatusForbidden, "You don't have permission to handle join requests")
			case codes.InvalidArgument:
				utils.SendErrorResponse(w, http.StatusBadRequest, st.Message())
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to handle join request")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to handle join request")
		}
		return
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]string{
		"message": resp.Message,
	})
}

// GetCommunityMembers handles GET /communities/{id}/members
func GetCommunityMembers(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	communityID := vars["id"]
	if communityID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Community ID is required")
		return
	}

	page := int32(1)
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = int32(parsed)
		}
	}

	pageSize := int32(25)
	if ps := r.URL.Query().Get("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil {
			// Only allow 25, 30, or 35 members per page
			if parsed == 25 || parsed == 30 || parsed == 35 {
				pageSize = int32(parsed)
			}
		}
	}

	// Get the role filter from query params if provided
	role := r.URL.Query().Get("role")
	if role == "" {
		role = "all" // Default to showing all members
	}

	// Get the search parameter from query params if provided
	search := r.URL.Query().Get("search")

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbCommunity.GetCommunityMembersRequest{
		CommunityId: communityID,
		Page:        page,
		Limit:       pageSize,
		Role:        role,
		Search:      search,
	}

	resp, err := config.CommunityServiceClient.GetCommunityMembers(ctx, req)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "Community not found")
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get community members")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get community members")
		}
		return
	}

	// Collect all user IDs for batch fetching
	userIDs := make([]string, 0, len(resp.Members)+len(resp.Moderators))
	for _, member := range resp.Members {
		userIDs = append(userIDs, member.UserId)
	}
	for _, mod := range resp.Moderators {
		userIDs = append(userIDs, mod.UserId)
	}

	// Fetch user data
	userDataMap, err := FetchUserBatchData(ctx, userIDs)
	if err != nil {
		// Log error but continue with what we have
		// API will show placeholder data if needed
		// Don't fail the entire request just because user data enrichment failed
		// This is part of the decoupling approach
		log.Printf("WARNING: Failed to fetch user data for community members: %v", err)
	}

	// Convert members to response model
	members := make([]models.CommunityMemberResponse, len(resp.Members))
	for i, member := range resp.Members {
		// Initialize with default values
		userInfo := models.UserBasicInfo{
			ID: member.UserId,
		}

		// Enrich with user data if available
		if userData, exists := userDataMap[member.UserId]; exists {
			userInfo = models.UserBasicInfo{
				ID:             userData.ID,
				Username:       userData.Username,
				Name:           userData.Name,
				ProfilePicture: userData.ProfilePicture,
				IsVerified:     userData.IsVerified,
			}
		}

		members[i] = models.CommunityMemberResponse{
			ID:     member.Id,
			UserID: member.UserId,
			Status: member.Status,
			Role:   member.Role,
			User:   userInfo,
		}
	}

	// Convert moderators to response model
	moderators := make([]models.CommunityMemberResponse, len(resp.Moderators))
	for i, mod := range resp.Moderators {
		// Initialize with default values
		userInfo := models.UserBasicInfo{
			ID: mod.UserId,
		}

		// Enrich with user data if available
		if userData, exists := userDataMap[mod.UserId]; exists {
			userInfo = models.UserBasicInfo{
				ID:             userData.ID,
				Username:       userData.Username,
				Name:           userData.Name,
				ProfilePicture: userData.ProfilePicture,
				IsVerified:     userData.IsVerified,
			}
		}

		moderators[i] = models.CommunityMemberResponse{
			ID:     mod.Id,
			UserID: mod.UserId,
			Status: mod.Status,
			Role:   mod.Role,
			User:   userInfo,
		}
	}

	// Build response
	response := models.CommunityMembersResponse{
		Members:    members,
		Moderators: moderators,
		Total:      resp.Total,
		Page:       resp.Page,
		Limit:      resp.Limit,
		HasMore:    resp.HasMore,
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

// ManageCommunityMember handles POST /communities/{id}/manage-member
func ManageCommunityMember(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	communityID := vars["id"]
	if communityID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Community ID is required")
		return
	}

	var req models.ManageMemberRequest
	if !utils.HandleRequestBody(w, r, &req) {
		return
	}

	// Validate action
	if req.Action != "promote" && req.Action != "demote" && req.Action != "remove" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid action. Must be 'promote', 'demote', or 'remove'")
		return
	}

	if req.UserID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "User ID is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	grpcReq := &pbCommunity.ManageMemberRequest{
		CommunityId: communityID,
		UserId:      req.UserID,
		Action:      req.Action,
		RequesterId: userID,
	}

	resp, err := communityServiceClient.ManageMember(ctx, grpcReq)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "Community or member not found")
			case codes.PermissionDenied:
				utils.SendErrorResponse(w, http.StatusForbidden, "You don't have permission to perform this action")
			case codes.InvalidArgument:
				utils.SendErrorResponse(w, http.StatusBadRequest, st.Message())
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to manage member")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to manage member")
		}
		return
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]string{
		"message": resp.Message,
	})
}
