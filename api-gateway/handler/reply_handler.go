package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/lib/utils"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/models"
	pbThread "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/thread"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func enrichRepliesWithAuthorDetails(ctx context.Context, repliesProto []*pbThread.ReplyProto) ([]models.ReplyApiResponse, error) {
	handlerName := "enrichRepliesWithDetails"
	if len(repliesProto) == 0 {
		return []models.ReplyApiResponse{}, nil
	}
	log.Printf("[%s] Starting enrichment for %d replies...", handlerName, len(repliesProto))

	authorIDs := make(map[string]bool)
	for _, r := range repliesProto {
		if r.GetUserId() != "" {
			authorIDs[r.GetUserId()] = true
		}
	}
	authorIDList := []string{}
	for id := range authorIDs {
		authorIDList = append(authorIDList, id)
	}

	authorDataMap, err := FetchUserBatchData(ctx, authorIDList)
	if err != nil {
		log.Printf("ERROR [%s]: Failed fetching author data: %v", handlerName, err)
		return nil, err
	}
	if authorDataMap == nil {
		authorDataMap = make(map[string]models.ThreadAuthorInfo)
	}

	apiReplies := make([]models.ReplyApiResponse, 0, len(repliesProto))
	for _, rProto := range repliesProto {
		authorInfo, okA := authorDataMap[rProto.GetUserId()]
		if !okA {
			authorInfo = models.ThreadAuthorInfo{
				ID:             rProto.GetUserId(),
				Name:           "Unknown User",
				Username:       "unknown",
				ProfilePicture: "/default-avatar.png",
				IsVerified:     false,
			}
		}

		apiItem := models.ReplyApiResponse{
			ID:        rProto.GetId(),
			Author:    authorInfo,
			Content:   rProto.GetContent(),
			MediaUrls: rProto.GetMediaUrls(),
			CreatedAt: rProto.GetCreatedAt().AsTime(),
			ThreadId:  rProto.GetThreadId(),
			LikeCount: rProto.GetLikeCount(),
			IsLiked:   rProto.GetIsLiked(),
		}
		apiReplies = append(apiReplies, apiItem)
	}

	log.Printf("[%s] Enrichment mapping completed for %d replies.", handlerName, len(apiReplies))
	return apiReplies, nil
}

func CreateReplyHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "CreateReplyHandler"

	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	parentThreadId := vars["parentThreadId"]
	if _, err := uuid.Parse(parentThreadId); err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid parent ID format.")
		return
	}

	var req models.CreateReplyApiRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	defer r.Body.Close()
	grpcReq := &pbThread.CreateThreadRequest{
		UserId:         userID,
		Content:        req.Content,
		MediaUrls:      req.MediaUrls,
		ParentThreadId: parentThreadId,
		ReplySetting:   pbThread.ReplySetting_EVERYONE,
	}

	ctx, cancel := utils.WithTimeoutFromContext(r.Context(), utils.DefaultTimeout)
	defer cancel()

	_, err := config.ThreadServiceClient.CreateThread(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Failed to create reply.") {
		return
	}

	utils.SendSuccessResponse(w, http.StatusCreated, struct {
		Success bool `json:"success"`
	}{
		Success: true,
	})
	log.Printf("[%s] Reply created successfully", handlerName)
}
