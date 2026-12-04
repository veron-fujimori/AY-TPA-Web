package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/lib/utils"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/models"
	pbCommunity "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/community"
	pbThread "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/thread"
	pbUser "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/user"
	"github.com/google/uuid"
)

func ExploreSearchUsersHandler(w http.ResponseWriter, r *http.Request) {
	_, exists := utils.GetFromContextString(r, utils.UserIDKey)
	if !exists {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "User ID not found in context")
		return
	}

	// Get query parameters
	query := r.URL.Query().Get("q")
	if query == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}

	page, limit := utils.GetPaginationParams(r, 1, 25, 100)
	peopleFilter := r.URL.Query().Get("people_filter")
	if peopleFilter == "" {
		peopleFilter = "everyone"
	}

	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()
	req := &pbUser.SearchUsersRequest{
		Query: query,
		Page:  int32(page),
		Limit: int32(limit),
	}

	resp, err := config.UserServiceClient.SearchUsers(ctx, req)
	if err != nil {
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to search users")
		return
	}

	users := make([]models.UserProfileApiResponse, 0, len(resp.Users))
	for _, u := range resp.Users {
		users = append(users, mapUserInfoToApiResponse(u))
	}
	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"data": map[string]interface{}{
			"users":   users,
			"total":   resp.Total,
			"hasMore": resp.HasMore,
		},
	})
}

// ExploreSearchThreadsHandler handles /explore/threads
func ExploreSearchThreadsHandler(w http.ResponseWriter, r *http.Request) {
	// Extract user ID from context using the proper context utility
	userIDStr, exists := utils.GetFromContextString(r, utils.UserIDKey)
	if !exists {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "User ID not found in context")
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	// Get query parameters
	query := r.URL.Query().Get("q")
	if query == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}

	page, limit := utils.GetPaginationParams(r, 1, 15, 100)
	sortBy := r.URL.Query().Get("sort")
	if sortBy == "" {
		sortBy = "relevance"
	}

	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()

	req := &pbThread.SearchThreadsRequest{
		Query:       query,
		Page:        int32(page),
		Limit:       int32(limit),
		SortBy:      sortBy,
		RequesterId: userID.String(),
	}

	resp, err := config.ThreadServiceClient.SearchThreads(ctx, req)
	if err != nil {
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to search threads")
		return
	}

	// Enrich threads with user details and block filtering
	ctxEnrich, cancelEnrich := utils.WithTimeoutFromContext(r.Context(), 10*time.Second)
	defer cancelEnrich()

	apiThreads, errEnrich := EnrichThreadsWithDetailsAndBlockFilter(ctxEnrich, resp.Threads, userID.String())
	if errEnrich != nil {
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process thread data")
		return
	}
	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"data": map[string]interface{}{
			"threads": apiThreads,
			"total":   resp.Total,
			"hasMore": resp.HasMore,
		},
	})
}

// ExploreSearchMediaHandler handles /explore/media
func ExploreSearchMediaHandler(w http.ResponseWriter, r *http.Request) {
	// Extract user ID from context using the proper context utility
	userIDStr, exists := utils.GetFromContextString(r, utils.UserIDKey)
	if !exists {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "User ID not found in context")
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	// Get query parameters
	query := r.URL.Query().Get("q")
	if query == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}

	page, limit := utils.GetPaginationParams(r, 1, 15, 100)

	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()

	req := &pbThread.SearchMediaRequest{
		Query:       query,
		Page:        int32(page),
		Limit:       int32(limit),
		RequesterId: userID.String(),
	}

	resp, err := config.ThreadServiceClient.SearchMedia(ctx, req)
	if err != nil {
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to search media")
		return
	}
	// Convert to media items format
	mediaItems := make([]map[string]interface{}, 0, len(resp.Threads))

	// Fetch user information for all thread authors in one batch
	ctxEnrich, cancelEnrich := utils.WithTimeoutFromContext(r.Context(), 5*time.Second)
	defer cancelEnrich()

	userIDs := make([]string, 0, len(resp.Threads))
	for _, thread := range resp.Threads {
		userIDs = append(userIDs, thread.UserId)
	}

	userDataMap, err := FetchUserBatchData(ctxEnrich, userIDs)
	if err != nil {
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to fetch user data")
		return
	}

	for _, thread := range resp.Threads {
		authorInfo, ok := userDataMap[thread.UserId]
		authorData := map[string]interface{}{
			"username": "unknown",
			"name":     "Unknown User",
		}

		if ok {
			authorData["username"] = authorInfo.Username
			authorData["name"] = authorInfo.Name
		}

		if len(thread.MediaUrls) > 0 {
			for _, mediaUrl := range thread.MediaUrls {
				mediaItem := map[string]interface{}{
					"id":       thread.Id + "-" + mediaUrl[strings.LastIndex(mediaUrl, "/")+1:],
					"type":     getMediaType(mediaUrl),
					"url":      mediaUrl,
					"threadId": thread.Id,
					"author":   authorData,
				}
				mediaItems = append(mediaItems, mediaItem)
			}
		}
	}
	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"data": map[string]interface{}{
			"media":   mediaItems,
			"total":   resp.Total,
			"hasMore": resp.HasMore,
		},
	})
}

// ExploreSearchCommunitiesHandler handles /explore/communities
func ExploreSearchCommunitiesHandler(w http.ResponseWriter, r *http.Request) {
	// Extract user ID from context using the proper context utility
	userIDStr, exists := utils.GetFromContextString(r, utils.UserIDKey)
	if !exists {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "User ID not found in context")
		return
	}

	// Get query parameters
	query := r.URL.Query().Get("q")
	if query == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}

	page, limit := utils.GetPaginationParams(r, 1, 25, 100)

	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()

	req := &pbCommunity.SearchCommunitiesRequest{
		Query:  query,
		Page:   int32(page),
		Limit:  int32(limit),
		UserId: userIDStr,
	}

	resp, err := config.CommunityServiceClient.SearchCommunities(ctx, req)
	if err != nil {
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to search communities")
		return
	}

	communities := make([]map[string]interface{}, 0, len(resp.Communities))
	for _, c := range resp.Communities {
		community := map[string]interface{}{
			"id":          c.Id,
			"name":        c.Name,
			"description": c.Description,
			"icon":        c.Icon,
			"memberCount": c.MemberCount,
			"joinStatus":  c.JoinStatus,
		}
		communities = append(communities, community)
	}
	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"data": map[string]interface{}{
			"communities": communities,
			"total":       resp.Total,
			"hasMore":     resp.HasMore,
		},
	})
}

// ExploreTrendingHashtagsHandler handles /explore/trending/hashtags
func ExploreTrendingHashtagsHandler(w http.ResponseWriter, r *http.Request) {
	// This can delegate to the existing GetTrendingHashtagsHandler
	GetTrendingHashtagsHandler(w, r)
}

// ExploreHashtagThreadsHandler handles /explore/hashtag/threads
func ExploreHashtagThreadsHandler(w http.ResponseWriter, r *http.Request) {
	// Extract user ID from context using the proper context utility
	userIDStr, exists := utils.GetFromContextString(r, utils.UserIDKey)
	if !exists {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "User ID not found in context")
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	// Get query parameters
	hashtag := r.URL.Query().Get("hashtag")
	if hashtag == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Hashtag parameter is required")
		return
	}
	// Remove # prefix if present
	hashtag = strings.TrimPrefix(hashtag, "#")

	page, limit := utils.GetPaginationParams(r, 1, 20, 100)

	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()

	req := &pbThread.GetThreadsByHashtagRequest{
		Hashtag:     hashtag,
		Page:        int32(page),
		Limit:       int32(limit),
		RequesterId: userID.String(),
	}

	resp, err := config.ThreadServiceClient.GetThreadsByHashtag(ctx, req)
	if err != nil {
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to get threads by hashtag")
		return
	}

	// Enrich threads with user details and block filtering
	ctxEnrich, cancelEnrich := utils.WithTimeoutFromContext(r.Context(), 10*time.Second)
	defer cancelEnrich()

	apiThreads, errEnrich := EnrichThreadsWithDetailsAndBlockFilter(ctxEnrich, resp.Threads, userID.String())
	if errEnrich != nil {
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to process thread data")
		return
	}
	utils.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"data": map[string]interface{}{
			"threads": apiThreads,
			"hashtag": "#" + hashtag,
			"total":   resp.Total,
		},
	})
}

// Helper function to determine media type from URL
func getMediaType(url string) string {
	url = strings.ToLower(url)
	if strings.HasSuffix(url, ".mp4") || strings.HasSuffix(url, ".webm") || strings.HasSuffix(url, ".mov") {
		return "video"
	} else if strings.HasSuffix(url, ".gif") {
		return "gif"
	} else {
		return "image"
	}
}
