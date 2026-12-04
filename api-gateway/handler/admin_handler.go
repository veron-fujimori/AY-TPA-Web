package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/lib/utils"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/models"
	pbCommunity "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/community"
	pbThread "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/thread"
	pbUser "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/user"
	"github.com/gorilla/mux"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func AdminGetUsersHandler(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	limit := 10
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	searchQuery := r.URL.Query().Get("search")
	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	md := metadata.New(map[string]string{"user_id": userID})
	ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

	grpcReq := &pbUser.AdminGetUsersRequest{
		Page:   int32(page),
		Limit:  int32(limit),
		Search: searchQuery,
	}

	resp, err := config.UserServiceClient.AdminGetUsers(ctxWithMetadata, grpcReq)
	if err != nil {
		log.Printf("ERROR: AdminGetUsersHandler failed: %v", err)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get users")
		return
	}
	var users []models.AdminUserResponse
	for _, user := range resp.Users {
		users = append(users, models.AdminUserResponse{
			ID:             user.Id,
			Name:           user.Name,
			Username:       user.Username,
			Email:          user.Email,
			IsVerified:     user.IsVerified,
			IsAdmin:        user.IsAdmin,
			IsBanned:       user.IsBanned,
			ProfilePicture: user.ProfilePicture,
			CreatedAt:      user.CreatedAt.AsTime().Format("2006-01-02T15:04:05Z"),
			FollowerCount:  int(user.FollowerCount),
			FollowingCount: int(user.FollowingCount),
		})
	}

	response := models.AdminUsersListResponse{
		Users:      users,
		TotalCount: int(resp.TotalCount),
		Page:       page,
		Limit:      limit,
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

func AdminBanUserHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	targetUserID := vars["userId"]
	if targetUserID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "User ID is required")
		return
	}
	var req models.AdminBanUserRequest
	reason := "Banned by admin"

	if r.ContentLength > 0 {
		if utils.HandleRequestBody(w, r, &req) && req.Reason != "" {
			reason = req.Reason
		}
	}
	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	md := metadata.New(map[string]string{"user_id": adminID})
	ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

	grpcReq := &pbUser.AdminBanUserRequest{
		AdminId:      adminID,
		TargetUserId: targetUserID,
		Reason:       reason,
	}

	resp, err := config.UserServiceClient.AdminBanUser(ctxWithMetadata, grpcReq)
	if err != nil {
		utils.HandleGrpcError(w, err, "Failed to ban user")
		return
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"message": resp.Message,
	})
}

// AdminUnbanUserHandler handles POST /api/admin/users/{userId}/unban
func AdminUnbanUserHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	targetUserID := vars["userId"]
	if targetUserID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "User ID is required")
		return
	}
	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	md := metadata.New(map[string]string{"user_id": adminID})
	ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

	grpcReq := &pbUser.AdminUnbanUserRequest{
		AdminId:      adminID,
		TargetUserId: targetUserID,
	}

	resp, err := config.UserServiceClient.AdminUnbanUser(ctxWithMetadata, grpcReq)
	if err != nil {
		utils.HandleGrpcError(w, err, "Failed to unban user")
		return
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"message": resp.Message,
	})
}

// AdminPromoteUserHandler handles POST /api/admin/users/{userId}/promote
func AdminPromoteUserHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	targetUserID := vars["userId"]
	if targetUserID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "User ID is required")
		return
	}
	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	md := metadata.New(map[string]string{"user_id": adminID})
	ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

	grpcReq := &pbUser.AdminPromoteUserRequest{
		AdminId:      adminID,
		TargetUserId: targetUserID,
	}

	resp, err := config.UserServiceClient.AdminPromoteUser(ctxWithMetadata, grpcReq)
	if err != nil {
		utils.HandleGrpcError(w, err, "Failed to promote user")
		return
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"message": resp.Message,
	})
}

// AdminGetPremiumRequestsHandler handles GET /api/admin/premium/requests
func AdminGetPremiumRequestsHandler(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse query parameters
	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	limit := 20
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	status := r.URL.Query().Get("status")
	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	md := metadata.New(map[string]string{"user_id": userID})
	ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

	grpcReq := &pbUser.AdminGetPremiumRequestsRequest{
		Page:   int32(page),
		Limit:  int32(limit),
		Status: status,
	}

	resp, err := config.UserServiceClient.AdminGetPremiumRequests(ctxWithMetadata, grpcReq)
	if err != nil {
		log.Printf("ERROR [AdminGetPremiumRequestsHandler]: gRPC call failed: %v", err)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get premium requests")
		return
	}

	// Convert protobuf response to API response
	requests := make([]models.AdminPremiumRequestResponse, 0, len(resp.Requests))
	for _, req := range resp.Requests {
		user := models.UserInfo{
			ID:       req.User.Id,
			Name:     req.User.Name,
			Username: req.User.Username,
			Email:    req.User.Email,
		}

		var reviewer *models.UserInfo
		if req.Reviewer != nil {
			reviewer = &models.UserInfo{
				ID:       req.Reviewer.Id,
				Name:     req.Reviewer.Name,
				Username: req.Reviewer.Username,
				Email:    req.Reviewer.Email,
			}
		}

		request := models.AdminPremiumRequestResponse{
			ID:                     req.Id,
			Status:                 req.Status,
			User:                   user,
			NationalIdentityNumber: req.NationalIdentityNumber,
			Reason:                 req.Reason,
			FacePictureURL:         req.FacePictureUrl,
			AdminNotes:             req.AdminNotes,
			CreatedAt:              req.RequestedAt.AsTime().Format("2006-01-02T15:04:05Z"),
			Reviewer:               reviewer,
		}
		if req.ReviewedAt != nil {
			reviewedAt := req.ReviewedAt.AsTime().Format("2006-01-02T15:04:05Z")
			request.ReviewedAt = &reviewedAt
		}

		requests = append(requests, request)
	}

	response := models.AdminPremiumRequestsListResponse{
		Requests:   requests,
		TotalCount: int(resp.TotalCount),
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

// AdminUpdatePremiumRequestStatusHandler handles POST /api/admin/premium/requests/{requestId}/status
func AdminUpdatePremiumRequestStatusHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	requestID := vars["requestId"]
	if requestID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Request ID is required")
		return
	}

	var req models.AdminUpdatePremiumRequestStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate status
	if req.Status != "approved" && req.Status != "rejected" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid status. Must be 'approved' or 'rejected'")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()
	md := metadata.New(map[string]string{"user_id": adminID})
	ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

	grpcReq := &pbUser.AdminUpdatePremiumRequestStatusRequest{
		AdminId:   adminID,
		RequestId: requestID,
		Status:    req.Status,
		Reason:    req.Reason,
	}

	resp, err := config.UserServiceClient.AdminUpdatePremiumRequestStatus(ctxWithMetadata, grpcReq)
	if err != nil {
		log.Printf("ERROR [AdminUpdatePremiumRequestStatusHandler]: gRPC call failed: %v", err)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to update premium request status")
		return
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	response := models.AdminActionResponse{
		Success: resp.Success,
		Message: resp.Message,
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

// AdminGetReportsHandler handles GET /api/admin/reports
func AdminGetReportsHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse query parameters
	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	limit := 10
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	status := r.URL.Query().Get("status")
	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	md := metadata.New(map[string]string{"user_id": adminID})
	ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

	grpcReq := &pbUser.AdminGetReportsRequest{
		Page:   int32(page),
		Limit:  int32(limit),
		Status: status,
	}

	resp, err := config.UserServiceClient.AdminGetReports(ctxWithMetadata, grpcReq)
	if err != nil {
		utils.HandleGrpcError(w, err, "Failed to get reports")
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, resp)
}

// AdminGetUserReportsHandler retrieves reports for a specific user (admin only)
func AdminGetUserReportsHandler(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	vars := mux.Vars(r)
	targetUserID := vars["userID"]
	if targetUserID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "User ID is required")
		return
	}

	page, _ := utils.GetPaginationParams(r, 1, 20, 100)
	limit := 20 // Default limit
	status := r.URL.Query().Get("status")

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()
	md := metadata.New(map[string]string{"user_id": userID})
	ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

	req := &pbUser.GetUserReportsRequest{
		UserId: targetUserID,
		Page:   int32(page),
		Limit:  int32(limit),
		Status: status,
	}

	resp, err := config.UserServiceClient.GetUserReports(ctxWithMetadata, req)
	if err != nil {
		utils.HandleGrpcError(w, err, "Failed to get user reports")
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"reports": resp.Reports,
		"hasMore": resp.HasMore,
		"total":   resp.Total,
	})
}

// AdminGetAllReportsHandler retrieves all reports (admin only)
func AdminGetAllReportsHandler(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	page, _ := utils.GetPaginationParams(r, 1, 20, 100)
	limit := 20 // Default limit
	status := r.URL.Query().Get("status")
	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	md := metadata.New(map[string]string{"user_id": userID})
	ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

	req := &pbUser.GetAllReportsRequest{
		AdminId: userID,
		Page:    int32(page),
		Limit:   int32(limit),
		Status:  status,
	}

	resp, err := config.UserServiceClient.GetAllReports(ctxWithMetadata, req)
	if err != nil {
		utils.HandleGrpcError(w, err, "Failed to get all reports")
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"reports": resp.Reports,
		"hasMore": resp.HasMore,
		"total":   resp.Total,
	})
}

// Enhanced AdminUpdateReportStatusHandler that properly handles report acceptance/rejection and user banning
func AdminUpdateReportStatusHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	reportID := vars["reportId"]
	if reportID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Report ID is required")
		return
	}

	var req models.AdminUpdateReportStatusRequest
	if !utils.HandleRequestBody(w, r, &req) {
		return
	}

	// Validate status
	validStatuses := []string{"reviewed", "accepted", "rejected", "dismissed"}
	isValidStatus := false
	for _, status := range validStatuses {
		if req.Status == status {
			isValidStatus = true
			break
		}
	}
	if !isValidStatus {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid status. Must be one of: reviewed, accepted, rejected, dismissed")
		return
	}
	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	md := metadata.New(map[string]string{"user_id": adminID})
	ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)
	// Map frontend status to backend status
	backendStatus := req.Status
	if req.Status == "accepted" {
		backendStatus = "actioned"
	} else if req.Status == "rejected" {
		backendStatus = "dismissed"
	}

	grpcReq := &pbUser.UpdateReportStatusRequest{
		AdminId:    adminID,
		ReportId:   reportID,
		Status:     backendStatus,
		AdminNotes: req.AdminNotes,
	}

	resp, err := config.UserServiceClient.UpdateReportStatus(ctxWithMetadata, grpcReq)
	if err != nil {
		utils.HandleGrpcError(w, err, "Failed to update report status")
		return
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	// If report is accepted, the user service should handle the banning and email notification
	// The gRPC service should already handle this logic
	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"message": resp.Message,
	})
}

// AdminGetDashboardStatsHandler handles GET /api/admin/stats
func AdminGetDashboardStatsHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	md := metadata.New(map[string]string{"user_id": adminID})
	ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

	grpcReq := &pbUser.AdminGetDashboardStatsRequest{}

	resp, err := config.UserServiceClient.AdminGetDashboardStats(ctxWithMetadata, grpcReq)
	if err != nil {
		utils.HandleGrpcError(w, err, "Failed to get dashboard stats")
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, resp)
}

// Newsletter handlers would need their own service
// For now, we'll create placeholder handlers

// AdminGetNewsletterSubscribersHandler handles GET /api/admin/newsletter/subscribers
func AdminGetNewsletterSubscribersHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	// Parse query parameters
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	limit := 20

	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
		limit = l
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	// Get newsletter subscribers from user service
	if config.UserServiceClient == nil {
		log.Println("ERROR: AdminGetNewsletterSubscribersHandler - UserServiceClient is nil")
		utils.SendErrorResponse(w, http.StatusInternalServerError, "User service not available")
		return
	}

	grpcReq := &pbUser.AdminGetNewsletterSubscribersRequest{
		AdminId: adminID,
		Page:    int32(page),
		Limit:   int32(limit),
	}

	grpcResp, err := config.UserServiceClient.AdminGetNewsletterSubscribers(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to get newsletter subscribers") {
		return
	}
	// Convert proto users to API format
	users := make([]models.AdminUserResponse, 0, len(grpcResp.GetUsers()))
	for _, user := range grpcResp.GetUsers() {
		users = append(users, models.AdminUserResponse{
			ID:             user.GetId(),
			Name:           user.GetName(),
			Username:       user.GetUsername(),
			Email:          user.GetEmail(),
			IsVerified:     user.GetIsVerified(),
			IsAdmin:        user.GetIsAdmin(),
			IsBanned:       user.GetIsBanned(),
			ProfilePicture: user.GetProfilePicture(),
			CreatedAt:      user.GetCreatedAt().AsTime().Format("2006-01-02T15:04:05Z"),
			FollowerCount:  int(user.GetFollowerCount()),
			FollowingCount: int(user.GetFollowingCount()),
		})
	}

	response := models.AdminUsersListResponse{
		Users:      users,
		TotalCount: int(grpcResp.GetTotalCount()),
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

// AdminSendNewsletterHandler handles POST /api/admin/newsletter/send
func AdminSendNewsletterHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.AdminSendNewsletterRequest
	if !utils.HandleRequestBody(w, r, &req) {
		return
	}

	// Validate required fields
	if req.Subject == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Subject is required")
		return
	}
	if req.Content == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Content is required")
		return
	}

	log.Printf("Admin %s sending newsletter: Subject='%s', IsHTML=%v", adminID, req.Subject, req.IsHtml)

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	// Send newsletter request to user service
	if config.UserServiceClient == nil {
		log.Println("ERROR: AdminSendNewsletterHandler - UserServiceClient is nil")
		utils.SendErrorResponse(w, http.StatusInternalServerError, "User service not available")
		return
	}

	grpcReq := &pbUser.AdminSendNewsletterRequest{
		AdminId:        adminID,
		Subject:        req.Subject,
		Content:        req.Content,
		SendToAllUsers: false, // Only send to subscribed users
	}

	grpcResp, err := config.UserServiceClient.AdminSendNewsletter(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to send newsletter") {
		return
	}
	response := models.AdminSendNewsletterResponse{
		Success:   grpcResp.Success,
		Message:   grpcResp.Message,
		SentCount: int(grpcResp.RecipientsCount),
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

// Category management handlers would integrate with category service
// For now, we'll use existing category endpoints or create placeholders

// AdminGetCategoriesHandler handles GET /api/admin/categories
// @Summary Get all thread categories
// @Description Get list of all thread categories (admin only)
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.AdminCategoriesListResponse "List of thread categories"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 403 {object} models.ErrorResponse "Admin access required"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /api/admin/categories/threads [get]
func AdminGetCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	// Call thread service to get categories
	if config.ThreadServiceClient == nil {
		log.Println("ERROR: AdminGetCategoriesHandler - ThreadServiceClient is nil")
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Thread service not available")
		return
	}

	grpcReq := &pbThread.ListCategoriesRequest{}
	grpcResp, err := config.ThreadServiceClient.ListCategories(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to get categories") {
		return
	}
	// Convert to admin response format
	categories := make([]models.AdminCategoryResponse, 0, len(grpcResp.GetCategories()))
	for _, cat := range grpcResp.GetCategories() {
		categories = append(categories, models.AdminCategoryResponse{
			ID:          cat.GetId(),
			Name:        cat.GetName(),
			Description: cat.GetDescription(),
			ThreadCount: int64(cat.GetThreadCount()),
		})
	}

	response := models.AdminCategoriesListResponse{
		Categories: categories,
		Total:      len(categories),
	}

	log.Printf("Admin %s successfully retrieved %d categories", adminID, len(categories))
	utils.SendSuccessResponse(w, http.StatusOK, response)
}

// AdminCreateCategoryHandler handles POST /api/admin/categories
func AdminCreateCategoryHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.AdminCreateCategoryRequest
	if !utils.HandleRequestBody(w, r, &req) {
		return
	}

	// Validate required fields
	if req.Name == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Category name is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	// Call thread service to create category
	if config.ThreadServiceClient == nil {
		log.Println("ERROR: AdminCreateCategoryHandler - ThreadServiceClient is nil")
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Thread service not available")
		return
	}
	grpcReq := &pbThread.CreateCategoryRequest{
		Name:        req.Name,
		Description: req.Description,
	}

	grpcResp, err := config.ThreadServiceClient.CreateCategory(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to create category") {
		return
	}
	// Convert to response format
	newCategory := models.AdminCategoryResponse{
		ID:          grpcResp.GetCategory().GetId(),
		Name:        grpcResp.GetCategory().GetName(),
		Description: grpcResp.GetCategory().GetDescription(),
		ThreadCount: int64(grpcResp.GetCategory().GetThreadCount()),
	}

	response := models.AdminCreateCategoryResponse{
		Success:  true,
		Message:  "Category created successfully",
		Category: newCategory,
	}

	log.Printf("Admin %s successfully created category: %s", adminID, req.Name)
	utils.SendSuccessResponse(w, http.StatusCreated, response)
}

// AdminUpdateThreadCategoryHandler handles PUT /api/admin/categories/threads/{categoryId}
// @Summary Update thread category
// @Description Update thread category name and description (admin only)
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param categoryId path string true "Category ID"
// @Param request body models.AdminUpdateCategoryRequest true "Category update details"
// @Success 200 {object} models.AdminUpdateCategoryResponse "Category updated successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request data"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /api/admin/categories/threads/{categoryId} [put]
func AdminUpdateThreadCategoryHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	categoryID := vars["categoryId"]
	if categoryID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Category ID is required")
		return
	}

	var req models.AdminUpdateCategoryRequest
	if !utils.HandleRequestBody(w, r, &req) {
		return
	}

	// Validate required fields
	if req.Name == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Category name is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	// Call thread service to update category
	if config.ThreadServiceClient == nil {
		log.Println("ERROR: AdminUpdateCategoryHandler - ThreadServiceClient is nil")
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Thread service not available")
		return
	}
	grpcReq := &pbThread.UpdateCategoryRequest{
		Id:          categoryID,
		Name:        req.Name,
		Description: req.Description,
	}

	grpcResp, err := config.ThreadServiceClient.UpdateCategory(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to update category") {
		return
	}
	// Convert to response format
	updatedCategory := models.AdminCategoryResponse{
		ID:          grpcResp.GetCategory().GetId(),
		Name:        grpcResp.GetCategory().GetName(),
		Description: grpcResp.GetCategory().GetDescription(),
		ThreadCount: int64(grpcResp.GetCategory().GetThreadCount()),
	}

	response := models.AdminUpdateCategoryResponse{
		Success:  true,
		Message:  "Category updated successfully",
		Category: updatedCategory,
	}

	log.Printf("Admin %s successfully updated category: %s", adminID, req.Name)
	utils.SendSuccessResponse(w, http.StatusOK, response)
}

// AdminDeleteThreadCategoryHandler handles DELETE /api/admin/categories/threads/{categoryId}
// @Summary Delete a thread category
// @Description Delete a thread category by ID (admin only)
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param categoryId path string true "Thread Category ID"
// @Success 200 {object} models.ApiResponse "Thread category deleted successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid category ID"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /api/admin/categories/threads/{categoryId} [delete]
func AdminDeleteThreadCategoryHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	categoryID := vars["categoryId"]
	if categoryID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Category ID is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	// Call thread service to delete category
	if config.ThreadServiceClient == nil {
		log.Println("ERROR: AdminDeleteCategoryHandler - ThreadServiceClient is nil")
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Thread service not available")
		return
	}

	grpcReq := &pbThread.DeleteCategoryRequest{
		Id: categoryID,
	}

	_, err := config.ThreadServiceClient.DeleteCategory(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to delete category") {
		return
	}
	log.Printf("Admin %s successfully deleted thread category: %s", adminID, categoryID)
	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Thread category deleted successfully",
	})
}

// Community approval handlers (reuse existing ones with admin checks)

// AdminGetPendingCommunitiesHandler handles GET /api/admin/communities/pending
func AdminGetPendingCommunitiesHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse query parameters
	page := int32(1)
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = int32(parsed)
		}
	}

	limit := int32(20)
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = int32(parsed)
		}
	}

	// Call community service to get pending communities
	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbCommunity.GetPendingCommunitiesRequest{
		AdminId: adminID,
		Page:    page,
		Limit:   limit,
	}

	resp, err := config.CommunityServiceClient.GetPendingCommunities(ctx, req)
	if err != nil {
		log.Printf("Error getting pending communities: %v", err)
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

	if !resp.Success {
		log.Printf("GetPendingCommunities failed: %s", resp.Message)
		utils.SendErrorResponse(w, http.StatusInternalServerError, resp.Message)
		return
	}
	// Convert to admin community response format
	communities := make([]models.AdminCommunityResponse, len(resp.Communities))
	for i, community := range resp.Communities {
		var creator models.UserInfo
		if community.Creator != nil {
			creator = models.UserInfo{
				ID:       community.Creator.Id,
				Name:     community.Creator.Name,
				Username: community.Creator.Username,
				Email:    "", // Email might not be available in the Creator object
			}
		} else {
			// Fallback if creator is not populated
			creator = models.UserInfo{
				ID:       community.CreatorId,
				Name:     "Unknown",
				Username: "unknown",
				Email:    "",
			}
		}

		communities[i] = models.AdminCommunityResponse{
			ID:          community.Id,
			Name:        community.Name,
			Description: community.Description,
			Status:      community.Status,
			Creator:     creator,
			CreatedAt:   community.CreatedAt.AsTime().Format("2006-01-02T15:04:05Z"),
		}
	}

	response := map[string]interface{}{
		"success":      true,
		"message":      "Pending communities retrieved successfully",
		"communities":  communities,
		"total":        resp.Total,
		"current_page": resp.CurrentPage,
		"total_pages":  resp.TotalPages,
		"has_more":     resp.HasMore,
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

// AdminApproveCommunityHandler handles POST /api/admin/communities/{communityId}/approve
func AdminApproveCommunityHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	communityID := vars["communityId"]
	if communityID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Community ID is required")
		return
	}

	// Call community service to approve the community
	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	grpcReq := &pbCommunity.ApproveCommunityRequest{
		AdminId:     adminID,
		CommunityId: communityID,
		Approved:    true,
	}

	resp, err := config.CommunityServiceClient.ApproveCommunity(ctx, grpcReq)
	if err != nil {
		log.Printf("Error approving community %s: %v", communityID, err)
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

	log.Printf("Admin %s successfully approved community %s", adminID, communityID)
	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": resp.Message,
	})
}

// AdminRejectCommunityHandler handles POST /api/admin/communities/{communityId}/reject
func AdminRejectCommunityHandler(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	communityID := vars["communityId"]
	if communityID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Community ID is required")
		return
	}

	// Call community service to reject the community
	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	grpcReq := &pbCommunity.ApproveCommunityRequest{
		AdminId:     adminID,
		CommunityId: communityID,
		Approved:    false, // false for rejection
	}

	resp, err := config.CommunityServiceClient.ApproveCommunity(ctx, grpcReq)
	if err != nil {
		log.Printf("Error rejecting community %s: %v", communityID, err)
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "Community not found")
			case codes.PermissionDenied:
				utils.SendErrorResponse(w, http.StatusForbidden, "Admin permission required")
			case codes.Unauthenticated:
				utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
			default:
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to reject community")
			}
		} else {
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to reject community")
		}
		return
	}

	log.Printf("Admin %s successfully rejected community %s", adminID, communityID)
	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": resp.Message,
	})
}

// Community Category Management Handlers

// AdminGetCommunityCategories handles GET /api/admin/categories/communities
func AdminGetCommunityCategories(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	// Call community service to get categories
	if config.CommunityServiceClient == nil {
		log.Println("ERROR: AdminGetCommunityCategories - CommunityServiceClient is nil")
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Community service not available")
		return
	}

	grpcReq := &pbCommunity.ListCommunityCategoriesRequest{}
	grpcResp, err := config.CommunityServiceClient.ListCommunityCategories(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to get community categories") {
		return
	}

	// Convert to admin response format
	categories := make([]models.AdminCategoryResponse, 0, len(grpcResp.GetCategories()))
	for _, cat := range grpcResp.GetCategories() {
		categories = append(categories, models.AdminCategoryResponse{
			ID:          cat.GetId(),
			Name:        cat.GetName(),
			Description: cat.GetDescription(),
			ThreadCount: int64(cat.GetCommunityCount()),
		})
	}

	response := models.AdminCategoriesListResponse{
		Categories: categories,
		Total:      len(categories),
	}

	log.Printf("Admin %s successfully retrieved %d community categories", adminID, len(categories))
	utils.SendSuccessResponse(w, http.StatusOK, response)
}

// AdminCreateCommunityCategory handles POST /api/admin/categories/communities
func AdminCreateCommunityCategory(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.AdminCreateCategoryRequest
	if !utils.HandleRequestBody(w, r, &req) {
		return
	}

	// Validate required fields
	if req.Name == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Category name is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	// Call community service to create category
	if config.CommunityServiceClient == nil {
		log.Println("ERROR: AdminCreateCommunityCategory - CommunityServiceClient is nil")
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Community service not available")
		return
	}
	grpcReq := &pbCommunity.CreateCommunityCategoryRequest{
		Name:        req.Name,
		Description: req.Description,
	}

	grpcResp, err := config.CommunityServiceClient.CreateCommunityCategory(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to create community category") {
		return
	}
	// Convert to response format
	newCategory := models.AdminCategoryResponse{
		ID:          grpcResp.GetCategory().GetId(),
		Name:        grpcResp.GetCategory().GetName(),
		Description: grpcResp.GetCategory().GetDescription(),
		ThreadCount: int64(grpcResp.GetCategory().GetCommunityCount()),
	}

	response := models.AdminCreateCategoryResponse{
		Success:  true,
		Message:  "Community category created successfully",
		Category: newCategory,
	}

	log.Printf("Admin %s successfully created community category: %s", adminID, req.Name)
	utils.SendSuccessResponse(w, http.StatusCreated, response)
}

// AdminUpdateCommunityCategory handles PUT /api/admin/categories/communities/{categoryId}
func AdminUpdateCommunityCategory(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	categoryID := vars["categoryId"]
	if categoryID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Category ID is required")
		return
	}

	var req models.AdminUpdateCategoryRequest
	if !utils.HandleRequestBody(w, r, &req) {
		return
	}

	// Validate required fields
	if req.Name == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Category name is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	// Call community service to update category
	if config.CommunityServiceClient == nil {
		log.Println("ERROR: AdminUpdateCommunityCategory - CommunityServiceClient is nil")
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Community service not available")
		return
	}
	grpcReq := &pbCommunity.UpdateCommunityCategoryRequest{
		Id:          categoryID,
		Name:        req.Name,
		Description: req.Description,
	}

	grpcResp, err := config.CommunityServiceClient.UpdateCommunityCategory(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to update community category") {
		return
	}
	// Convert to response format
	updatedCategory := models.AdminCategoryResponse{
		ID:          grpcResp.GetCategory().GetId(),
		Name:        grpcResp.GetCategory().GetName(),
		Description: grpcResp.GetCategory().GetDescription(),
		ThreadCount: int64(grpcResp.GetCategory().GetCommunityCount()),
	}

	response := models.AdminUpdateCategoryResponse{
		Success:  true,
		Message:  "Community category updated successfully",
		Category: updatedCategory,
	}

	log.Printf("Admin %s successfully updated community category: %s", adminID, req.Name)
	utils.SendSuccessResponse(w, http.StatusOK, response)
}

// AdminDeleteCommunityCategory handles DELETE /api/admin/categories/communities/{categoryId}
func AdminDeleteCommunityCategory(w http.ResponseWriter, r *http.Request) {
	adminID := utils.GetUserIDFromContext(r.Context())
	if adminID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	categoryID := vars["categoryId"]
	if categoryID == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Category ID is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	// Call community service to delete category
	if config.CommunityServiceClient == nil {
		log.Println("ERROR: AdminDeleteCommunityCategory - CommunityServiceClient is nil")
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Community service not available")
		return
	}

	grpcReq := &pbCommunity.DeleteCommunityCategoryRequest{
		Id: categoryID,
	}

	_, err := config.CommunityServiceClient.DeleteCommunityCategory(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to delete community category") {
		return
	}

	log.Printf("Admin %s successfully deleted community category: %s", adminID, categoryID)
	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Community category deleted successfully",
	})
}
