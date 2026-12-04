package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/lib/utils"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/models"
	pbThread "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/thread"
	pbUser "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/user"
	"google.golang.org/grpc/metadata"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// CreateThreadHandler creates a new thread
func CreateThreadHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "CreateThreadHandler"
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	log.Printf("[%s] Received request from UserID: %s", handlerName, userID)

	var req models.CreateThreadApiRequest
	if !utils.HandleRequestBody(w, r, &req) {
		return
	}

	// Check if user is admin by calling user service
	ctxUser, cancelUser := utils.WithTimeout(utils.DefaultTimeout)
	defer cancelUser()

	md := metadata.New(map[string]string{"user_id": userID})
	ctxWithMetadata := metadata.NewOutgoingContext(ctxUser, md)

	userResp, err := config.UserServiceClient.GetMe(ctxWithMetadata, &pbUser.GetMeRequest{})
	if err != nil {
		log.Printf("ERROR [%s]: Failed to get user data for admin check: %v", handlerName, err)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to verify user permissions")
		return
	}

	isAdmin := userResp.GetUser() != nil && userResp.GetUser().GetIsAdmin()
	log.Printf("[%s] User %s admin status: %v", handlerName, userID, isAdmin)

	// For admin users, all threads must be advertisements
	// For non-admin users, threads cannot be advertisements
	if isAdmin {
		log.Printf("[%s] Admin user detected - thread will be created as advertisement", handlerName)
	}

	grpcReq := &pbThread.CreateThreadRequest{
		UserId:           userID,
		Content:          req.Content,
		MediaUrls:        req.MediaUrls,
		CategoryIds:      req.CategoryIds,
		ParentThreadId:   req.ParentThreadID,
		IsInitiatorAdmin: isAdmin,
	}
	if setting, ok := pbThread.ReplySetting_value[req.ReplySetting]; ok {
		grpcReq.ReplySetting = pbThread.ReplySetting(setting)
	} else {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid ReplySetting")
		return
	}
	if req.CommunityId != nil {
		grpcReq.CommunityId = *req.CommunityId
	}
	if req.ScheduledAt != nil {
		grpcReq.ScheduledAt = timestamppb.New(*req.ScheduledAt)
	}
	if req.Poll != nil {
		grpcReq.Poll = &pbThread.PollInput{Question: req.Poll.Question, Options: req.Poll.Options, DurationMinutes: req.Poll.DurationMinutes}
	}

	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()
	log.Printf("[%s] Calling ThreadServiceClient.CreateThread", handlerName)
	grpcResp, err := config.ThreadServiceClient.CreateThread(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to create thread.") {
		return
	}

	apiResp := models.CreateThreadApiResponse{ThreadId: grpcResp.GetThreadId(), Message: grpcResp.GetMessage()}
	utils.SendSuccessResponse(w, http.StatusCreated, apiResp)
	log.Printf("[%s] Thread created successfully: %s", handlerName, grpcResp.GetThreadId())
}

// GetThreadsHandler retrieves threads feed
func GetThreadsHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "GetThreadsHandler"
	requesterUserID := utils.GetUserIDFromContext(r.Context())

	feedType := "for-you"
	if r.URL.Path == "/threads/following" {
		feedType = "following"
		if requesterUserID == "" {
			utils.SendErrorResponse(w, http.StatusUnauthorized, "Login required.")
			return
		}
	}
	page, limit := utils.GetPaginationParams(r, 1, 10, 50)
	log.Printf("[%s] Request - Feed: %s, Page: %d, Limit: %d, Requester: %s", handlerName, feedType, page, limit, requesterUserID)

	var wg sync.WaitGroup
	var followingIDsForGrpc []string
	var joinedCommunityIDsForGrpc []string
	var fetchCtxErr error

	ctxUserCalls, cancelUserCalls := utils.WithTimeoutFromContext(r.Context(), 5*time.Second)
	defer cancelUserCalls()

	if feedType == "following" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ids, err := FetchFollowingIDs(ctxUserCalls, requesterUserID)
			if err != nil {
				fetchCtxErr = err
				return
			}
			followingIDsForGrpc = ids
		}()
	}

	if feedType == "for-you" && requesterUserID != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ids, err := FetchJoinedCommunityIDs(ctxUserCalls, requesterUserID)
			if err != nil {
				fetchCtxErr = err
				return
			}
			joinedCommunityIDsForGrpc = ids
		}()
	}

	wg.Wait()
	if fetchCtxErr != nil {
		log.Printf("ERROR [%s]: Failed context fetch: %v", handlerName, fetchCtxErr)
		utils.SendErrorResponse(w, http.StatusFailedDependency, "Failed to load prerequisite data")
		return
	}

	grpcReq := &pbThread.GetThreadsRequest{
		Page: int32(page), PageSize: int32(limit), FeedType: feedType, UserId: requesterUserID,
		FollowingIds: followingIDsForGrpc, JoinedCommunityIds: joinedCommunityIDsForGrpc,
	}
	ctxGrpc, cancelGrpc := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelGrpc()
	log.Printf("[%s] Calling ThreadServiceClient.GetThreads (%s)", handlerName, feedType)
	grpcResp, err := config.ThreadServiceClient.GetThreads(ctxGrpc, grpcReq)
	log.Printf("[%s] ThreadServiceClient.GetThreads (%s) response: %v", handlerName, feedType, grpcResp)
	if utils.HandleGrpcError(w, err, "Failed to get thread feed.") {
		return
	}
	log.Printf("[%s] ThreadServiceClient.GetThreads (%s) successful. Received %d threads.", handlerName, feedType, len(grpcResp.GetThreads()))
	ctxEnrich, cancelEnrich := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelEnrich()
	apiThreads, errEnrich := EnrichThreadsWithDetailsAndBlockFilter(ctxEnrich, grpcResp.GetThreads(), requesterUserID)
	if errEnrich != nil {
		log.Printf("ERROR [%s]: Failed enrichment: %v", handlerName, errEnrich)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process thread data.")
		return
	}

	apiResp := models.ThreadFeedApiResponse{Threads: apiThreads, HasMore: grpcResp.GetHasMore()}
	utils.SendSuccessResponse(w, http.StatusOK, apiResp)
	log.Printf("[%s] OK: Returned %d enriched threads for %s feed", handlerName, len(apiThreads), feedType)
}

func GetUserThreadsByUsernameHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "GetUserThreadsByUsernameHandler"

	vars := mux.Vars(r)
	username := vars["username"]
	if username == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Username is required")
		return
	}

	requesterUserID := utils.GetUserIDFromContext(r.Context())
	page, limit := utils.GetPaginationParams(r, 1, 20, 50)
	log.Printf("[%s] Request: username=%s, page=%d, limit=%d, requester=%s",
		handlerName, username, page, limit, requesterUserID)

	ctxUser, cancelUser := utils.WithTimeout(utils.DefaultTimeout)
	defer cancelUser()

	userReq := &pbUser.GetUserByUsernameRequest{
		Username: username,
	}

	userResp, err := config.UserServiceClient.GetUserByUsername(ctxUser, userReq)
	if err != nil {
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "User not found")
				return
			default:
				log.Printf("ERROR [%s]: Failed to get user by username: %v", handlerName, err)
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process user data")
				return
			}
		} else {
			log.Printf("ERROR [%s]: Failed to get user by username: %v", handlerName, err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process user data")
			return
		}
	}
	targetUserID := userResp.GetProfile().GetId()
	log.Printf("[%s] Resolved username %s to userID %s", handlerName, username, targetUserID)

	// Check if target user is private and requester is not following
	if userResp.GetProfile().GetIsPrivate() && requesterUserID != targetUserID {
		if !userResp.GetProfile().GetIsFollowing() {
			log.Printf("[%s] Access denied: Private user %s, requester %s not following",
				handlerName, targetUserID, requesterUserID)
			utils.SendErrorResponse(w, http.StatusForbidden, "This account is private. Follow to see their posts.")
			return
		}
	}

	grpcReq := &pbThread.GetThreadsRequest{
		Page:         int32(page),
		PageSize:     int32(limit),
		FeedType:     "user",
		UserId:       requesterUserID,
		TargetUserId: targetUserID,
		OnlyThreads:  true,
	}

	ctxGrpc, cancelGrpc := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelGrpc()

	log.Printf("[%s] Calling ThreadServiceClient.GetThreads (feedType=user, onlyThreads=true)", handlerName)
	grpcResp, err := config.ThreadServiceClient.GetThreads(ctxGrpc, grpcReq)
	if err != nil {
		log.Printf("ERROR [%s]: Failed to get user threads: %v", handlerName, err)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to fetch user threads")
		return
	}

	ctxEnrich, cancelEnrich := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelEnrich()

	apiThreads, errEnrich := EnrichThreadsWithDetailsAndBlockFilter(ctxEnrich, grpcResp.GetThreads(), requesterUserID)
	if errEnrich != nil {
		log.Printf("ERROR [%s]: Failed enrichment: %v", handlerName, errEnrich)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process thread data")
		return
	}

	apiResp := models.ThreadFeedApiResponse{
		Threads: apiThreads,
		HasMore: grpcResp.GetHasMore(),
		Total:   int64(grpcResp.GetTotalCount()),
	}

	utils.SendSuccessResponse(w, http.StatusOK, apiResp)
	log.Printf("[%s] OK: Returned %d threads for user %s (username: %s)",
		handlerName, len(apiThreads), targetUserID, username)
}

func GetUserRepliesByUsernameHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "GetUserRepliesByUsernameHandler"

	vars := mux.Vars(r)
	username := vars["username"]
	if username == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Username is required")
		return
	}

	requesterUserID := utils.GetUserIDFromContext(r.Context())

	page, limit := utils.GetPaginationParams(r, 1, 20, 50)
	log.Printf("[%s] Request: username=%s, page=%d, limit=%d, requester=%s",
		handlerName, username, page, limit, requesterUserID)

	ctxUser, cancelUser := utils.WithTimeout(utils.DefaultTimeout)
	defer cancelUser()

	userReq := &pbUser.GetUserByUsernameRequest{
		Username: username,
	}

	userResp, err := config.UserServiceClient.GetUserByUsername(ctxUser, userReq)
	if err != nil {
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "User not found")
				return
			default:
				log.Printf("ERROR [%s]: Failed to get user by username: %v", handlerName, err)
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process user data")
				return
			}
		} else {
			log.Printf("ERROR [%s]: Failed to get user by username: %v", handlerName, err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process user data")
			return
		}
	}
	targetUserID := userResp.GetProfile().GetId()
	log.Printf("[%s] Resolved username %s to userID %s", handlerName, username, targetUserID)

	// Check if target user is private and requester is not following
	if userResp.GetProfile().GetIsPrivate() && requesterUserID != targetUserID {
		if !userResp.GetProfile().GetIsFollowing() {
			log.Printf("[%s] Access denied: Private user %s, requester %s not following",
				handlerName, targetUserID, requesterUserID)
			utils.SendErrorResponse(w, http.StatusForbidden, "This account is private. Follow to see their replies.")
			return
		}
	}

	grpcReq := &pbThread.GetThreadsRequest{
		Page:         int32(page),
		PageSize:     int32(limit),
		FeedType:     "user",
		UserId:       requesterUserID,
		TargetUserId: targetUserID,
		OnlyReplies:  true,
	}

	ctxGrpc, cancelGrpc := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelGrpc()

	log.Printf("[%s] Calling ThreadServiceClient.GetThreads (feedType=user, onlyReplies=true)", handlerName)
	grpcResp, err := config.ThreadServiceClient.GetThreads(ctxGrpc, grpcReq)
	if err != nil {
		log.Printf("ERROR [%s]: Failed to get user replies: %v", handlerName, err)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to fetch user replies")
		return
	}

	ctxEnrich, cancelEnrich := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelEnrich()

	apiThreads, errEnrich := EnrichThreadsWithDetailsAndBlockFilter(ctxEnrich, grpcResp.GetThreads(), requesterUserID)
	if errEnrich != nil {
		log.Printf("ERROR [%s]: Failed enrichment: %v", handlerName, errEnrich)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process thread data")
		return
	}

	apiResp := models.ThreadFeedApiResponse{
		Threads: apiThreads,
		HasMore: grpcResp.GetHasMore(),
		Total:   int64(grpcResp.GetTotalCount()),
	}

	utils.SendSuccessResponse(w, http.StatusOK, apiResp)
	log.Printf("[%s] OK: Returned %d replies for user %s (username: %s)", handlerName, len(apiThreads), targetUserID, username)
}

// GetThreadDetailHandler retrieves thread details by ID
func GetThreadDetailHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "GetThreadDetailHandler"
	vars := mux.Vars(r)
	threadId := vars["threadId"]
	if _, err := uuid.Parse(threadId); err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid ThreadID format.")
		return
	}
	requesterUserID := utils.GetUserIDFromContext(r.Context())
	log.Printf("[%s] Req ThreadID: %s, Requester: %s", handlerName, threadId, requesterUserID)

	grpcReq := &pbThread.GetThreadDetailRequest{ThreadId: threadId, UserId: requesterUserID}
	ctxGrpc, cancelGrpc := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelGrpc()
	log.Printf("[%s] Calling ThreadServiceClient.GetThreadDetail", handlerName)
	grpcResp, err := config.ThreadServiceClient.GetThreadDetail(ctxGrpc, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to get thread detail.") {
		return
	}
	if grpcResp.GetThread() == nil {
		utils.SendErrorResponse(w, http.StatusNotFound, "Thread not found.")
		return
	}

	ctxEnrich, cancelEnrich := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelEnrich()
	enrichedThreads, errEnrich := EnrichThreadsWithDetailsAndBlockFilter(ctxEnrich, []*pbThread.ThreadProto{grpcResp.GetThread()}, requesterUserID)
	if errEnrich != nil || len(enrichedThreads) == 0 {
		log.Printf("ERROR [%s]: Failed enrichment: %v", handlerName, errEnrich)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed process thread data.")
		return
	}

	apiResp := enrichedThreads[0]
	utils.SendSuccessResponse(w, http.StatusOK, apiResp)
	log.Printf("[%s] OK: Returned detail for thread: %s", handlerName, threadId)
}

func DeleteThreadHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "DeleteThreadHandler"
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	vars := mux.Vars(r)
	threadId := vars["threadId"]
	if _, err := uuid.Parse(threadId); err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid ThreadID format.")
		return
	}
	log.Printf("[%s] Req UserID: %s for ThreadID: %s", handlerName, userID, threadId)
	grpcReq := &pbThread.DeleteThreadRequest{ThreadId: threadId, UserId: userID}
	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()
	log.Printf("[%s] Calling ThreadServiceClient.DeleteThread", handlerName)
	_, err := config.ThreadServiceClient.DeleteThread(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to delete thread.") {
		return
	}
	utils.SendSuccessResponse(w, http.StatusNoContent, nil)
	log.Printf("[%s] Thread %s deleted successfully by user %s", handlerName, threadId, userID)
}

func InteractThreadHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "InteractThreadHandler"
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	vars := mux.Vars(r)
	threadId := vars["threadId"]
	if _, err := uuid.Parse(threadId); err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid ThreadID format.")
		return
	}
	var req models.InteractionApiRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	defer r.Body.Close()
	actionEnum, ok := pbThread.InteractionAction_value[req.Action]
	if !ok {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid action.")
		return
	}
	log.Printf("[%s] Req UserID: %s for ThreadID: %s, Action: %s", handlerName, userID, threadId, req.Action)
	grpcReq := &pbThread.InteractRequest{TargetId: threadId, UserId: userID, Action: pbThread.InteractionAction(actionEnum), TargetType: pbThread.InteractionTargetType_THREAD}
	if req.Action == "VOTE" {
		if req.OptionIndex == nil {
			utils.SendErrorResponse(w, http.StatusBadRequest, "optionIndex required for VOTE")
			return
		}
		grpcReq.OptionIndex = int32(*req.OptionIndex)
	}
	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()
	log.Printf("[%s] Calling ThreadServiceClient.InteractThread", handlerName)
	grpcResp, err := config.ThreadServiceClient.InteractThread(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Interaction failed.") {
		return
	}
	apiResp := models.InteractionApiResponse{LikeCount: grpcResp.GetLikeCount(), RepostCount: grpcResp.GetRepostCount(), BookmarkCount: grpcResp.GetBookmarkCount(), IsLiked: grpcResp.GetIsLiked(), IsBookmarked: grpcResp.GetIsBookmarked(), IsReposted: grpcResp.GetIsReposted()}
	if grpcResp.PollResults != nil { /* ... map poll results ... */
	}
	utils.SendSuccessResponse(w, http.StatusOK, apiResp)
	log.Printf("[%s] Interaction %s OK for thread %s by user %s", handlerName, req.Action, threadId, userID)
}

func PinThreadHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "PinThreadHandler"
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	vars := mux.Vars(r)
	threadId := vars["threadId"]
	if _, err := uuid.Parse(threadId); err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid ThreadID format.")
		return
	}
	log.Printf("[%s] Req Pin UserID: %s for ThreadID: %s", handlerName, userID, threadId)
	grpcReq := &pbThread.PinRequest{ThreadId: threadId, UserId: userID}
	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()
	log.Printf("[%s] Calling ThreadServiceClient.PinThread", handlerName)
	_, err := config.ThreadServiceClient.PinThread(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to pin thread.") {
		return
	}
	utils.SendSuccessResponse(w, http.StatusNoContent, nil)
	log.Printf("[%s] Thread %s pinned successfully by user %s", handlerName, threadId, userID)
}

func UnpinThreadHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "UnpinThreadHandler"
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	vars := mux.Vars(r)
	threadId := vars["threadId"]
	if _, err := uuid.Parse(threadId); err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid ThreadID format.")
		return
	}
	log.Printf("[%s] Req Unpin UserID: %s for ThreadID: %s", handlerName, userID, threadId)
	grpcReq := &pbThread.PinRequest{ThreadId: threadId, UserId: userID}
	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()
	log.Printf("[%s] Calling ThreadServiceClient.UnpinThread", handlerName)
	_, err := config.ThreadServiceClient.UnpinThread(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to unpin thread.") {
		return
	}
	utils.SendSuccessResponse(w, http.StatusNoContent, nil)
	log.Printf("[%s] Thread %s unpinned successfully by user %s", handlerName, threadId, userID)
}

func GetTrendingHashtagsHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "GetTrendingHashtagsHandler"
	log.Printf("[%s] 🚀 REQUEST STARTED - Method: %s, URL: %s", handlerName, r.Method, r.URL.String())
	log.Printf("[%s] 🔑 Auth Header: %s", handlerName, r.Header.Get("Authorization"))

	// Parse limit parameter from query string
	limit := 10 // default value
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 50 {
			limit = parsedLimit
		}
	}

	log.Printf("[%s] 🔍 Starting request with limit %d", handlerName, limit)

	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()

	log.Printf("[%s] 📡 Calling ThreadServiceClient.GetTrendingHashtags with limit %d", handlerName, limit)
	resp, err := config.ThreadServiceClient.GetTrendingHashtags(ctx, &pbThread.GetTrendingHashtagsRequest{
		Limit: int32(limit),
	})
	if utils.HandleGrpcError(w, err, "Failed to get trending hashtags") {
		log.Printf("[%s] ❌ Error from gRPC service: %v", handlerName, err)
		return
	}

	log.Printf("[%s] ✅ Received response from gRPC service with %d hashtags", handlerName, len(resp.Hashtags))
	for i, h := range resp.Hashtags {
		log.Printf("[%s] 🏷️ Hashtag %d: Tag='%s', ThreadCount=%d", handlerName, i+1, h.Tag, h.ThreadCount)
	}

	hashtags := make([]models.HashtagInfo, 0, len(resp.Hashtags))
	for _, h := range resp.Hashtags {
		hashtags = append(hashtags, models.HashtagInfo{
			Tag:         h.Tag,
			ThreadCount: h.ThreadCount,
		})
	}

	response := models.TrendingHashtagsResponse{
		Hashtags: hashtags,
	}

	log.Printf("[%s] 📦 Sending response with %d hashtags", handlerName, len(hashtags))
	utils.SendSuccessResponse(w, http.StatusOK, response)
	log.Printf("[%s] ✅ Returned %d trending hashtags successfully", handlerName, len(hashtags))
}

func GetUserLikesByUsernameHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "GetUserLikesByUsernameHandler"

	vars := mux.Vars(r)
	username := vars["username"]
	if username == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Username is required")
		return
	}

	requesterUserID := utils.GetUserIDFromContext(r.Context())
	page, limit := utils.GetPaginationParams(r, 1, 20, 50)
	log.Printf("[%s] Request: username=%s, page=%d, limit=%d, requester=%s",
		handlerName, username, page, limit, requesterUserID)

	ctxUser, cancelUser := utils.WithTimeout(utils.DefaultTimeout)
	defer cancelUser()

	userReq := &pbUser.GetUserByUsernameRequest{
		Username: username,
	}

	userResp, err := config.UserServiceClient.GetUserByUsername(ctxUser, userReq)
	if err != nil {
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "User not found")
				return
			default:
				log.Printf("ERROR [%s]: Failed to get user by username: %v", handlerName, err)
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process user data")
				return
			}
		} else {
			log.Printf("ERROR [%s]: Failed to get user by username: %v", handlerName, err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process user data")
			return
		}
	}
	targetUserID := userResp.GetProfile().GetId()
	log.Printf("[%s] Resolved username %s to userID %s", handlerName, username, targetUserID)

	// Check if target user is private and requester is not following
	if userResp.GetProfile().GetIsPrivate() && requesterUserID != targetUserID {
		if !userResp.GetProfile().GetIsFollowing() {
			log.Printf("[%s] Access denied: Private user %s, requester %s not following",
				handlerName, targetUserID, requesterUserID)
			utils.SendErrorResponse(w, http.StatusForbidden, "This account is private. Follow to see their likes.")
			return
		}
	}

	grpcReq := &pbThread.GetThreadsRequest{
		Page:         int32(page),
		PageSize:     int32(limit),
		FeedType:     "likes",
		UserId:       requesterUserID,
		TargetUserId: targetUserID,
	}

	ctxGrpc, cancelGrpc := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelGrpc()

	log.Printf("[%s] Calling ThreadServiceClient.GetThreads (feedType=likes)", handlerName)
	grpcResp, err := config.ThreadServiceClient.GetThreads(ctxGrpc, grpcReq)
	if err != nil {
		log.Printf("ERROR [%s]: Failed to get user likes: %v", handlerName, err)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to fetch user likes")
		return
	}

	ctxEnrich, cancelEnrich := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelEnrich()

	apiThreads, errEnrich := EnrichThreadsWithDetailsAndBlockFilter(ctxEnrich, grpcResp.GetThreads(), requesterUserID)
	if errEnrich != nil {
		log.Printf("ERROR [%s]: Failed enrichment: %v", handlerName, errEnrich)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process thread data")
		return
	}

	apiResp := models.ThreadFeedApiResponse{
		Threads: apiThreads,
		HasMore: grpcResp.GetHasMore(),
		Total:   int64(grpcResp.GetTotalCount()),
	}

	utils.SendSuccessResponse(w, http.StatusOK, apiResp)
	log.Printf("[%s] OK: Returned %d liked threads for user %s (username: %s)",
		handlerName, len(apiThreads), targetUserID, username)
}

func GetUserMediaByUsernameHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "GetUserMediaByUsernameHandler"

	vars := mux.Vars(r)
	username := vars["username"]
	if username == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Username is required")
		return
	}

	requesterUserID := utils.GetUserIDFromContext(r.Context())
	page, limit := utils.GetPaginationParams(r, 1, 20, 50)
	log.Printf("[%s] Request: username=%s, page=%d, limit=%d, requester=%s",
		handlerName, username, page, limit, requesterUserID)

	ctxUser, cancelUser := utils.WithTimeout(utils.DefaultTimeout)
	defer cancelUser()

	userReq := &pbUser.GetUserByUsernameRequest{
		Username: username,
	}

	userResp, err := config.UserServiceClient.GetUserByUsername(ctxUser, userReq)
	if err != nil {
		if s, ok := status.FromError(err); ok {
			switch s.Code() {
			case codes.NotFound:
				utils.SendErrorResponse(w, http.StatusNotFound, "User not found")
				return
			default:
				log.Printf("ERROR [%s]: Failed to get user by username: %v", handlerName, err)
				utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process user data")
				return
			}
		} else {
			log.Printf("ERROR [%s]: Failed to get user by username: %v", handlerName, err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process user data")
			return
		}
	}
	targetUserID := userResp.GetProfile().GetId()
	log.Printf("[%s] Resolved username %s to userID %s", handlerName, username, targetUserID)

	// Check if target user is private and requester is not following
	if userResp.GetProfile().GetIsPrivate() && requesterUserID != targetUserID {
		if !userResp.GetProfile().GetIsFollowing() {
			log.Printf("[%s] Access denied: Private user %s, requester %s not following",
				handlerName, targetUserID, requesterUserID)
			utils.SendErrorResponse(w, http.StatusForbidden, "This account is private. Follow to see their media.")
			return
		}
	}

	grpcReq := &pbThread.GetThreadsRequest{
		Page:         int32(page),
		PageSize:     int32(limit),
		FeedType:     "media",
		UserId:       requesterUserID,
		TargetUserId: targetUserID,
	}

	ctxGrpc, cancelGrpc := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelGrpc()

	log.Printf("[%s] Calling ThreadServiceClient.GetThreads (feedType=media)", handlerName)
	grpcResp, err := config.ThreadServiceClient.GetThreads(ctxGrpc, grpcReq)
	if err != nil {
		log.Printf("ERROR [%s]: Failed to get user media: %v", handlerName, err)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to fetch user media")
		return
	}

	ctxEnrich, cancelEnrich := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelEnrich()

	apiThreads, errEnrich := EnrichThreadsWithDetailsAndBlockFilter(ctxEnrich, grpcResp.GetThreads(), requesterUserID)
	if errEnrich != nil {
		log.Printf("ERROR [%s]: Failed enrichment: %v", handlerName, errEnrich)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process thread data")
		return
	}

	apiResp := models.ThreadFeedApiResponse{
		Threads: apiThreads,
		HasMore: grpcResp.GetHasMore(),
		Total:   int64(grpcResp.GetTotalCount()),
	}

	utils.SendSuccessResponse(w, http.StatusOK, apiResp)
	log.Printf("[%s] OK: Returned %d media threads for user %s (username: %s)",
		handlerName, len(apiThreads), targetUserID, username)
}

func GetRepliesHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "GetRepliesHandler"
	vars := mux.Vars(r)
	threadId := vars["threadId"]
	if _, err := uuid.Parse(threadId); err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid thread ID format")
		return
	}

	requesterUserID := utils.GetUserIDFromContext(r.Context())
	page, limit := utils.GetPaginationParams(r, 1, 20, 50)

	log.Printf("[%s] Request for replies to thread %s (page %d, limit %d)",
		handlerName, threadId, page, limit)

	grpcReq := &pbThread.GetThreadRepliesRequest{
		ThreadId: threadId,
		UserId:   requesterUserID,
		Page:     int32(page),
		PageSize: int32(limit),
	}

	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()

	grpcResp, err := config.ThreadServiceClient.GetThreadReplies(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to get thread replies") {
		return
	}
	enrichedReplies, errEnrich := EnrichThreadsWithDetailsAndBlockFilter(ctx, grpcResp.GetReplies(), requesterUserID)
	if errEnrich != nil {
		log.Printf("ERROR [%s] Failed to enrich replies: %v", handlerName, errEnrich)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process reply data")
		return
	}

	apiResp := models.ThreadRepliesResponse{
		Replies: enrichedReplies,
		HasMore: grpcResp.GetHasMore(),
		Total:   grpcResp.GetTotal(),
	}

	utils.SendSuccessResponse(w, http.StatusOK, apiResp)
	log.Printf("[%s] Returned %d replies for thread %s",
		handlerName, len(enrichedReplies), threadId)
}
