package handler

import (
	"context"
	"log"
	"net/http"
	"strconv"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
	utils "github.com/Acad600-TPA/WEB-VM-242/api-gateway/lib/utils"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/models"
	pbChat "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/chat"
	"github.com/gorilla/mux"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var chatServiceClient pbChat.ChatServiceClient

func InitChatService() {
	chatServiceClient = config.ChatServiceClient
	log.Println("Chat service client initialized")
}

// CreateChatHandler creates a new chat
func CreateChatHandler(w http.ResponseWriter, r *http.Request) {
	var requestBody models.CreateChatRequest
	if !utils.HandleRequestBody(w, r, &requestBody) {
		return
	}

	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	participants := make([]string, len(requestBody.Participants))
	for i, p := range requestBody.Participants {
		participants[i] = p
	}
	req := &pbChat.CreateChatRequest{
		UserId:       userID,
		Name:         requestBody.Name,
		IsGroup:      requestBody.IsGroup,
		Participants: participants,
	}

	resp, err := chatServiceClient.CreateChat(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.InvalidArgument {
			utils.SendErrorResponse(w, http.StatusBadRequest, st.Message())
		} else {
			log.Printf("ERROR: CreateChatHandler - gRPC call failed: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to create chat")
		}
		return
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusCreated, resp.Chat)
}

func SendMessageHandler(w http.ResponseWriter, r *http.Request) {
	var requestBody models.SendMessageRequest
	if !utils.HandleRequestBody(w, r, &requestBody) {
		return
	}

	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()
	msgType := pbChat.MessageType_TEXT
	switch requestBody.Type {
	case "IMAGE", "image":
		msgType = pbChat.MessageType_IMAGE
	case "VIDEO", "video":
		msgType = pbChat.MessageType_VIDEO
	case "GIF", "gif":
		msgType = pbChat.MessageType_GIF
	}

	req := &pbChat.SendMessageRequest{
		UserId:   userID,
		ChatId:   requestBody.ChatID,
		Content:  requestBody.Content,
		Type:     msgType,
		MediaUrl: requestBody.MediaURL,
	}
	resp, err := chatServiceClient.SendMessage(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.InvalidArgument {
			utils.SendErrorResponse(w, http.StatusBadRequest, st.Message())
		} else {
			log.Printf("ERROR: SendMessageHandler - gRPC call failed: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to send message")
		}
		return
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, resp.MessageData)
}

func GetMessagesHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	chatID := vars["chatId"]

	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	page := 1
	limit := 50

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbChat.GetMessagesRequest{
		UserId: userID,
		ChatId: chatID,
		Page:   int32(page),
		Limit:  int32(limit),
	}

	resp, err := chatServiceClient.GetMessages(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.InvalidArgument {
			log.Printf("GetMessagesHandler: gRPC InvalidArgument: %v", st.Message())
			utils.SendErrorResponse(w, http.StatusBadRequest, st.Message())
		} else {
			log.Printf("ERROR: GetMessagesHandler - gRPC call failed: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to fetch messages")
		}
		return
	}
	if !resp.Success {
		log.Printf("GetMessagesHandler: gRPC response not successful: %v", resp.Message)
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	response := map[string]interface{}{
		"messages": resp.Messages,
		"total":    resp.Total,
		"page":     page,
		"limit":    limit,
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

func GetChatsHandler(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	page := 1
	limit := 20

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbChat.GetChatsRequest{
		UserId: userID,
		Page:   int32(page),
		Limit:  int32(limit),
	}
	resp, err := chatServiceClient.GetChats(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.InvalidArgument {
			utils.SendErrorResponse(w, http.StatusBadRequest, st.Message())
		} else {
			log.Printf("ERROR: GetChatsHandler - gRPC call failed: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to fetch chats")
		}
		return
	}
	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	enrichedChats := enrichChatsWithUserData(ctx, resp.Chats)

	response := map[string]interface{}{
		"chats": enrichedChats,
		"total": resp.Total,
		"page":  page,
		"limit": limit,
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

func DeleteChatHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	chatID := vars["chatId"]

	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()
	req := &pbChat.DeleteChatRequest{
		UserId: userID,
		ChatId: chatID,
	}

	resp, err := chatServiceClient.DeleteChat(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.InvalidArgument {
			utils.SendErrorResponse(w, http.StatusBadRequest, st.Message())
		} else {
			log.Printf("ERROR: DeleteChatHandler - gRPC call failed: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to delete chat")
		}
		return
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, nil)
}

func AddParticipantHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	chatID := vars["chatId"]

	var requestBody models.ParticipantRequest
	if !utils.HandleRequestBody(w, r, &requestBody) {
		return
	}

	log.Printf("AddParticipantHandler - ChatID: %s, RequestBody: %+v", chatID, requestBody)
	log.Printf("AddParticipantHandler - ParticipantID from request: '%s'", requestBody.ParticipantID)

	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if chatID == "" {
		log.Printf("AddParticipantHandler - ChatID is empty")
		utils.SendErrorResponse(w, http.StatusBadRequest, "Chat ID is required")
		return
	}
	if requestBody.ParticipantID == "" {
		log.Printf("AddParticipantHandler - ParticipantID is empty")
		utils.SendErrorResponse(w, http.StatusBadRequest, "Participant ID is required")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()
	req := &pbChat.AddParticipantRequest{
		UserId:        userID,
		ChatId:        chatID,
		ParticipantId: requestBody.ParticipantID,
	}

	log.Printf("AddParticipantHandler - Sending gRPC request: UserID=%s, ChatID=%s, ParticipantID=%s",
		userID, chatID, requestBody.ParticipantID)

	resp, err := chatServiceClient.AddParticipant(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.InvalidArgument {
			utils.SendErrorResponse(w, http.StatusBadRequest, st.Message())
		} else {
			log.Printf("ERROR: AddParticipantHandler - gRPC call failed: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to add participant")
		}
		return
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, nil)
}

func RemoveParticipantHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	chatID := vars["chatId"]
	participantID := vars["participantId"]

	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()
	req := &pbChat.RemoveParticipantRequest{
		UserId:        userID,
		ChatId:        chatID,
		ParticipantId: participantID,
	}

	resp, err := chatServiceClient.RemoveParticipant(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.InvalidArgument {
			utils.SendErrorResponse(w, http.StatusBadRequest, st.Message())
		} else {
			log.Printf("ERROR: RemoveParticipantHandler - gRPC call failed: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to remove participant")
		}
		return
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, nil)
}

func UnsendMessageHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	messageID := vars["messageId"]

	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbChat.UnsendMessageRequest{
		UserId:    userID,
		MessageId: messageID,
	}

	resp, err := chatServiceClient.UnsendMessage(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.InvalidArgument {
			utils.SendErrorResponse(w, http.StatusBadRequest, st.Message())
		} else {
			log.Printf("ERROR: UnsendMessageHandler - gRPC call failed: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to unsend message")
		}
		return
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	utils.SendSuccessResponse(w, http.StatusOK, nil)
}

func SearchMessagesHandler(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	query := r.URL.Query().Get("q")
	if query == "" {
		utils.SendErrorResponse(w, http.StatusBadRequest, "Search query is required")
		return
	}

	chatID := r.URL.Query().Get("chat_id")
	page := 1
	limit := 20

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbChat.SearchMessagesRequest{
		UserId: userID,
		Query:  query,
		ChatId: chatID,
		Page:   int32(page),
		Limit:  int32(limit),
	}

	resp, err := chatServiceClient.SearchMessages(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.InvalidArgument {
			utils.SendErrorResponse(w, http.StatusBadRequest, st.Message())
		} else {
			log.Printf("ERROR: SearchMessagesHandler - gRPC call failed: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to search messages")
		}
		return
	}

	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	response := map[string]interface{}{
		"messages": resp.Messages,
		"total":    resp.Total,
		"page":     page,
		"limit":    limit,
		"query":    query,
		"message":  resp.Message,
	}

	utils.SendSuccessResponse(w, http.StatusOK, response)
}

func GetChatDetailsHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	chatID := vars["chatId"]

	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	req := &pbChat.GetChatDetailsRequest{
		UserId: userID,
		ChatId: chatID,
	}

	resp, err := chatServiceClient.GetChatDetails(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.InvalidArgument {
			utils.SendErrorResponse(w, http.StatusBadRequest, st.Message())
		} else {
			log.Printf("ERROR: GetChatDetailsHandler - gRPC call failed: %v", err)
			utils.SendErrorResponse(w, http.StatusInternalServerError, "Failed to fetch chat details")
		}
		return
	}
	if !resp.Success {
		utils.SendErrorResponse(w, http.StatusBadRequest, resp.Message)
		return
	}

	enrichedChat := enrichChatWithUserData(ctx, resp.Chat)

	utils.SendSuccessResponse(w, http.StatusOK, enrichedChat)
}

func enrichChatsWithUserData(ctx context.Context, chats []*pbChat.Chat) []map[string]interface{} {
	if len(chats) == 0 {
		return []map[string]interface{}{}
	}

	participantIDs := make(map[string]bool)
	for _, chat := range chats {
		if chat.Participants != nil {
			for _, participantID := range chat.Participants {
				participantIDs[participantID] = true
			}
		}
	}

	userIDs := make([]string, 0, len(participantIDs))
	for userID := range participantIDs {
		userIDs = append(userIDs, userID)
	}

	userDataMap, err := FetchUserBatchData(ctx, userIDs)
	if err != nil {
		log.Printf("ERROR: enrichChatsWithUserData - Failed to fetch user data: %v", err)

		result := make([]map[string]interface{}, len(chats))
		for i, chat := range chats {
			result[i] = chatToMap(chat, nil)
		}
		return result
	}

	enrichedChats := make([]map[string]interface{}, len(chats))
	for i, chat := range chats {
		enrichedChats[i] = chatToMap(chat, userDataMap)
	}

	return enrichedChats
}

func enrichChatWithUserData(ctx context.Context, chat *pbChat.Chat) map[string]interface{} {
	if chat == nil {
		return nil
	}

	var userIDs []string
	if chat.Participants != nil {
		userIDs = chat.Participants
	}

	userDataMap, err := FetchUserBatchData(ctx, userIDs)
	if err != nil {
		log.Printf("ERROR: enrichChatWithUserData - Failed to fetch user data: %v", err)

		return chatToMap(chat, nil)
	}

	return chatToMap(chat, userDataMap)
}

func chatToMap(chat *pbChat.Chat, userDataMap map[string]models.ThreadAuthorInfo) map[string]interface{} {
	if chat == nil {
		return nil
	}

	result := map[string]interface{}{
		"id":              chat.Id,
		"name":            chat.Name,
		"is_group":        chat.IsGroup,
		"created_at":      chat.CreatedAt,
		"updated_at":      chat.UpdatedAt,
		"last_message":    chat.LastMessage,
		"last_message_at": chat.LastMessageAt,
	}

	var participants []interface{}
	if chat.Participants != nil {
		participants = make([]interface{}, len(chat.Participants))
		for i, participantID := range chat.Participants {
			if userDataMap != nil {
				if userInfo, exists := userDataMap[participantID]; exists {
					participants[i] = map[string]interface{}{
						"user_id":         userInfo.ID,
						"username":        userInfo.Username,
						"name":            userInfo.Name,
						"profile_picture": userInfo.ProfilePicture,
						"is_verified":     userInfo.IsVerified,
					}
				} else {

					participants[i] = map[string]interface{}{
						"user_id":         participantID,
						"username":        "",
						"name":            "",
						"profile_picture": "",
						"is_verified":     false,
					}
				}
			} else {

				participants[i] = participantID
			}
		}
	}
	result["participants"] = participants

	return result
}
