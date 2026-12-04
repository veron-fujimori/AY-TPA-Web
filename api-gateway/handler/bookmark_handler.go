package handler

import (
	"log"
	"net/http"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/lib/utils"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/models"
	pbThread "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/thread"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func GetBookmarkedThreadsHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "GetBookmarkedThreadsHandler"
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	page, limit := utils.GetPaginationParams(r, 1, 10, 50)
	log.Printf("[%s] Request - Page: %d, Limit: %d, UserID: %s", handlerName, page, limit, userID)

	grpcReq := &pbThread.GetBookmarkedThreadsRequest{
		UserId:   userID,
		Page:     int32(page),
		PageSize: int32(limit),
	}

	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()

	log.Printf("[%s] Calling ThreadServiceClient.GetBookmarkedThreads", handlerName)
	grpcResp, err := config.ThreadServiceClient.GetBookmarkedThreads(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to get bookmarked threads") {
		return
	}

	ctxEnrich, cancelEnrich := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancelEnrich()

	enrichedThreads, errEnrich := EnrichThreadsWithDetailsAndBlockFilter(ctxEnrich, grpcResp.GetThreads(), userID)
	if errEnrich != nil {
		log.Printf("ERROR [%s]: Failed enrichment: %v", handlerName, errEnrich)
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process thread data")
		return
	}

	apiResp := models.ThreadFeedApiResponse{
		Threads: enrichedThreads,
		HasMore: grpcResp.GetHasMore(),
	}

	utils.SendSuccessResponse(w, http.StatusOK, apiResp)
	log.Printf("[%s] OK: Returned %d bookmarked threads", handlerName, len(enrichedThreads))
}

// BookmarkThreadHandler bookmarks or unbookmarks a thread
// BookmarkThreadHandler handles bookmarking/unbookmarking threads
func BookmarkThreadHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "BookmarkThreadHandler"

	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	threadID := vars["threadId"]
	if _, err := uuid.Parse(threadID); err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid ThreadID format")
		return
	}

	log.Printf("[%s] Request - UserID: %s, ThreadID: %s", handlerName, userID, threadID)

	grpcReq := &pbThread.InteractRequest{
		TargetId:   threadID,
		UserId:     userID,
		Action:     pbThread.InteractionAction_BOOKMARK,
		TargetType: pbThread.InteractionTargetType_THREAD,
	}

	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()

	log.Printf("[%s] Calling ThreadServiceClient.InteractThread with BOOKMARK action", handlerName)
	grpcResp, err := config.ThreadServiceClient.InteractThread(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to bookmark thread") {
		return
	}

	apiResp := models.InteractionApiResponse{
		IsBookmarked:  grpcResp.GetIsBookmarked(),
		BookmarkCount: grpcResp.GetBookmarkCount(),
		Message:       "Thread bookmarked successfully",
	}

	utils.SendSuccessResponse(w, http.StatusOK, apiResp)
	log.Printf("[%s] OK: Thread %s bookmarked by user %s", handlerName, threadID, userID)
}

func UnbookmarkThreadHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "UnbookmarkThreadHandler"

	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	threadID := vars["threadId"]
	if _, err := uuid.Parse(threadID); err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid ThreadID format")
		return
	}

	log.Printf("[%s] Request - UserID: %s, ThreadID: %s", handlerName, userID, threadID)

	grpcReq := &pbThread.InteractRequest{
		TargetId:   threadID,
		UserId:     userID,
		Action:     pbThread.InteractionAction_UNBOOKMARK,
		TargetType: pbThread.InteractionTargetType_THREAD,
	}

	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()

	log.Printf("[%s] Calling ThreadServiceClient.InteractThread with UNBOOKMARK action", handlerName)
	grpcResp, err := config.ThreadServiceClient.InteractThread(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to unbookmark thread") {
		return
	}

	apiResp := models.InteractionApiResponse{
		IsBookmarked:  grpcResp.GetIsBookmarked(),
		BookmarkCount: grpcResp.GetBookmarkCount(),
		Message:       "Thread unbookmarked successfully",
	}

	utils.SendSuccessResponse(w, http.StatusOK, apiResp)
	log.Printf("[%s] OK: Thread %s unbookmarked by user %s", handlerName, threadID, userID)
}
