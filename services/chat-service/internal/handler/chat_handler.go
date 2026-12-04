package handler

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/Acad600-TPA/WEB-VM-242/services/chat-service/internal/domain"
	pb "github.com/Acad600-TPA/WEB-VM-242/services/chat-service/proto"
)

type ChatHandler struct {
	pb.UnimplementedChatServiceServer
	chatRepo    domain.ChatRepository
	messageRepo domain.MessageRepository
	wsManager   *WebSocketManager
}

func NewChatHandler(chatRepo domain.ChatRepository, messageRepo domain.MessageRepository, wsManager *WebSocketManager) *ChatHandler {
	return &ChatHandler{
		chatRepo:    chatRepo,
		messageRepo: messageRepo,
		wsManager:   wsManager,
	}
}

func (h *ChatHandler) CreateChat(ctx context.Context, req *pb.CreateChatRequest) (*pb.CreateChatResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.CreateChatResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}

	participants := []uuid.UUID{userID}
	for _, p := range req.Participants {
		participantID, err := uuid.Parse(p)
		if err != nil {
			return &pb.CreateChatResponse{
				Success: false,
				Message: "Invalid participant ID",
			}, nil
		}
		participants = append(participants, participantID)
	}

	participantsJSON, err := json.Marshal(participants)
	if err != nil {
		return &pb.CreateChatResponse{
			Success: false,
			Message: "Failed to process participants",
		}, nil
	}

	chat := &domain.Chat{
		Name:         req.Name,
		IsGroup:      req.IsGroup,
		CreatedBy:    userID,
		Participants: participantsJSON,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := h.chatRepo.CreateChat(chat); err != nil {
		return &pb.CreateChatResponse{
			Success: false,
			Message: "Failed to create chat",
		}, nil
	}

	for _, participantID := range participants {
		if err := h.chatRepo.AddParticipant(chat.ID, participantID); err != nil {
			log.Printf("Failed to add participant %s to chat %s: %v", participantID, chat.ID, err)
		}
	}

	participantStrings := make([]string, len(participants))
	for i, p := range participants {
		participantStrings[i] = p.String()
	}

	return &pb.CreateChatResponse{
		Success: true,
		Message: "Chat created successfully",
		Chat: &pb.Chat{
			Id:           chat.ID.String(),
			Name:         chat.Name,
			IsGroup:      chat.IsGroup,
			CreatedBy:    chat.CreatedBy.String(),
			CreatedAt:    timestamppb.New(chat.CreatedAt),
			UpdatedAt:    timestamppb.New(chat.UpdatedAt),
			Participants: participantStrings,
		},
	}, nil
}

func (h *ChatHandler) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.SendMessageResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}

	chatID, err := uuid.Parse(req.ChatId)
	if err != nil {
		return &pb.SendMessageResponse{
			Success: false,
			Message: "Invalid chat ID",
		}, nil
	}

	if !h.chatRepo.IsParticipant(chatID, userID) {
		return &pb.SendMessageResponse{
			Success: false,
			Message: "User is not a participant of this chat",
		}, nil
	}

	messageType := "text"
	switch req.Type {
	case pb.MessageType_IMAGE:
		messageType = "image"
	case pb.MessageType_VIDEO:
		messageType = "video"
	case pb.MessageType_GIF:
		messageType = "gif"
	}

	message := &domain.Message{
		ChatID:    chatID,
		SenderID:  userID,
		Content:   req.Content,
		Type:      messageType,
		MediaURL:  req.MediaUrl,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := h.messageRepo.CreateMessage(message); err != nil {
		return &pb.SendMessageResponse{
			Success: false,
			Message: "Failed to send message",
		}, nil
	}

	chat, err := h.chatRepo.GetChatByID(chatID)
	if err == nil {
		chat.LastMessage = req.Content
		now := time.Now()
		chat.LastMessageAt = &now
		chat.UpdatedAt = now
		h.chatRepo.UpdateChat(chat)
	}

	participants, err := h.chatRepo.GetParticipants(chatID)
	if err != nil {
		log.Printf("SendMessage: Failed to get participants for chat %s: %v", chatID, err)

		h.wsManager.BroadcastToChat(chatID.String(), &WSMessage{
			Type: "new_message",
			Data: map[string]interface{}{
				"id":         message.ID.String(),
				"chat_id":    message.ChatID.String(),
				"sender_id":  message.SenderID.String(),
				"content":    message.Content,
				"type":       message.Type,
				"media_url":  message.MediaURL,
				"created_at": message.CreatedAt,
			},
		})
	} else {
		participantIDs := make([]string, len(participants))
		for i, participant := range participants {
			participantIDs[i] = participant.String()
		}

		h.wsManager.BroadcastToAllParticipants(chatID.String(), participantIDs, &WSMessage{
			Type: "new_message",
			Data: map[string]interface{}{
				"id":         message.ID.String(),
				"chat_id":    message.ChatID.String(),
				"sender_id":  message.SenderID.String(),
				"content":    message.Content,
				"type":       message.Type,
				"media_url":  message.MediaURL,
				"created_at": message.CreatedAt,
			},
		})
	}

	msgType := req.Type
	if msgType == pb.MessageType_TEXT && messageType != "text" {

		switch messageType {
		case "image":
			msgType = pb.MessageType_IMAGE
		case "video":
			msgType = pb.MessageType_VIDEO
		case "gif":
			msgType = pb.MessageType_GIF
		}
	}

	return &pb.SendMessageResponse{
		Success: true,
		Message: "Message sent successfully",
		MessageData: &pb.Message{
			Id:             message.ID.String(),
			ChatId:         message.ChatID.String(),
			SenderId:       message.SenderID.String(),
			Content:        message.Content,
			Type:           msgType,
			CreatedAt:      timestamppb.New(message.CreatedAt),
			MediaUrl:       message.MediaURL,
			IsDeleted:      message.IsDeleted,
			SenderUsername: "",
			SenderName:     "",
		},
	}, nil
}

func (h *ChatHandler) GetMessages(ctx context.Context, req *pb.GetMessagesRequest) (*pb.GetMessagesResponse, error) {
	log.Printf("GetMessages: userID=%s, chatID=%s, page=%d, limit=%d", req.UserId, req.ChatId, req.Page, req.Limit)
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		log.Printf("GetMessages: invalid userID: %v", err)
		return &pb.GetMessagesResponse{Success: false, Message: "Invalid user ID"}, nil
	}
	chatID, err := uuid.Parse(req.ChatId)
	if err != nil {
		log.Printf("GetMessages: invalid chatID: %v", err)
		return &pb.GetMessagesResponse{Success: false, Message: "Invalid chat ID"}, nil
	}
	if !h.chatRepo.IsParticipant(chatID, userID) {
		log.Printf("GetMessages: user %s is not a participant of chat %s", userID, chatID)
		return &pb.GetMessagesResponse{Success: false, Message: "User is not a participant of this chat"}, nil
	}
	messages, total, err := h.messageRepo.GetMessagesByChatID(chatID, int(req.Page), int(req.Limit))
	if err != nil {
		log.Printf("GetMessages: DB error: %v", err)
		return &pb.GetMessagesResponse{Success: false, Message: "Failed to fetch messages"}, nil
	}

	var pbMessages []*pb.Message
	for _, msg := range messages {
		msgType := pb.MessageType_TEXT
		switch msg.Type {
		case "image":
			msgType = pb.MessageType_IMAGE
		case "video":
			msgType = pb.MessageType_VIDEO
		case "gif":
			msgType = pb.MessageType_GIF
		}

		pbMessages = append(pbMessages, &pb.Message{
			Id:             msg.ID.String(),
			ChatId:         msg.ChatID.String(),
			SenderId:       msg.SenderID.String(),
			Content:        msg.Content,
			Type:           msgType,
			CreatedAt:      timestamppb.New(msg.CreatedAt),
			IsDeleted:      msg.IsDeleted,
			MediaUrl:       msg.MediaURL,
			SenderUsername: "",
			SenderName:     "",
		})
	}

	return &pb.GetMessagesResponse{
		Success:  true,
		Message:  "Messages fetched successfully",
		Messages: pbMessages,
		Total:    int32(total),
	}, nil
}

func (h *ChatHandler) GetChats(ctx context.Context, req *pb.GetChatsRequest) (*pb.GetChatsResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.GetChatsResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}

	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 20
	}

	chats, total, err := h.chatRepo.GetChatsByUserID(userID, page, limit)
	if err != nil {
		return &pb.GetChatsResponse{
			Success: false,
			Message: "Failed to fetch chats",
		}, nil
	}
	var pbChats []*pb.Chat
	for _, chat := range chats {

		participantUUIDs, err := h.chatRepo.GetParticipants(chat.ID)
		if err != nil {
			log.Printf("GetChats: Failed to get participants for chat %s: %v", chat.ID, err)

			participantUUIDs = []uuid.UUID{}
		}

		var participants []string
		for _, p := range participantUUIDs {
			participants = append(participants, p.String())
		}

		var lastMessageAt *timestamppb.Timestamp
		if chat.LastMessageAt != nil {
			lastMessageAt = timestamppb.New(*chat.LastMessageAt)
		}

		pbChats = append(pbChats, &pb.Chat{
			Id:            chat.ID.String(),
			Name:          chat.Name,
			IsGroup:       chat.IsGroup,
			CreatedBy:     chat.CreatedBy.String(),
			CreatedAt:     timestamppb.New(chat.CreatedAt),
			UpdatedAt:     timestamppb.New(chat.UpdatedAt),
			Participants:  participants,
			LastMessage:   chat.LastMessage,
			LastMessageAt: lastMessageAt,
		})
	}

	return &pb.GetChatsResponse{
		Success: true,
		Message: "Chats fetched successfully",
		Chats:   pbChats,
		Total:   int32(total),
	}, nil
}

func (h *ChatHandler) DeleteChat(ctx context.Context, req *pb.DeleteChatRequest) (*pb.DeleteChatResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.DeleteChatResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}

	chatID, err := uuid.Parse(req.ChatId)
	if err != nil {
		return &pb.DeleteChatResponse{
			Success: false,
			Message: "Invalid chat ID",
		}, nil
	}

	chat, err := h.chatRepo.GetChatByID(chatID)
	if err != nil {
		return &pb.DeleteChatResponse{
			Success: false,
			Message: "Chat not found",
		}, nil
	}

	if chat.CreatedBy != userID {
		return &pb.DeleteChatResponse{
			Success: false,
			Message: "Only chat creator can delete the chat",
		}, nil
	}

	if err := h.chatRepo.DeleteChat(chatID); err != nil {
		return &pb.DeleteChatResponse{
			Success: false,
			Message: "Failed to delete chat",
		}, nil
	}

	return &pb.DeleteChatResponse{
		Success: true,
		Message: "Chat deleted successfully",
	}, nil
}

func (h *ChatHandler) AddParticipant(ctx context.Context, req *pb.AddParticipantRequest) (*pb.AddParticipantResponse, error) {
	log.Printf("AddParticipant - Received request: UserID=%s, ChatID=%s, ParticipantID=%s",
		req.UserId, req.ChatId, req.ParticipantId)

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		log.Printf("AddParticipant - Invalid user ID: %s, error: %v", req.UserId, err)
		return &pb.AddParticipantResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}

	chatID, err := uuid.Parse(req.ChatId)
	if err != nil {
		log.Printf("AddParticipant - Invalid chat ID: %s, error: %v", req.ChatId, err)
		return &pb.AddParticipantResponse{
			Success: false,
			Message: "Invalid chat ID",
		}, nil
	}

	participantID, err := uuid.Parse(req.ParticipantId)
	if err != nil {
		log.Printf("AddParticipant - Invalid participant ID: %s, error: %v", req.ParticipantId, err)
		return &pb.AddParticipantResponse{
			Success: false,
			Message: "Invalid participant ID",
		}, nil
	}

	log.Printf("AddParticipant - Parsed UUIDs successfully: UserID=%s, ChatID=%s, ParticipantID=%s",
		userID, chatID, participantID)

	chat, err := h.chatRepo.GetChatByID(chatID)
	if err != nil {
		log.Printf("AddParticipant - Chat not found: %s, error: %v", chatID, err)
		return &pb.AddParticipantResponse{
			Success: false,
			Message: "Chat not found",
		}, nil
	}

	log.Printf("AddParticipant - Chat found: ID=%s, IsGroup=%t", chat.ID, chat.IsGroup)

	if !chat.IsGroup {
		return &pb.AddParticipantResponse{
			Success: false,
			Message: "Cannot add participants to direct chats",
		}, nil
	}

	if !h.chatRepo.IsParticipant(chatID, userID) {
		return &pb.AddParticipantResponse{
			Success: false,
			Message: "User is not a participant of this chat",
		}, nil
	}

	if h.chatRepo.IsParticipant(chatID, participantID) {
		return &pb.AddParticipantResponse{
			Success: false,
			Message: "User is already a participant",
		}, nil
	}
	if err := h.chatRepo.AddParticipant(chatID, participantID); err != nil {
		return &pb.AddParticipantResponse{
			Success: false,
			Message: "Failed to add participant",
		}, nil
	}

	participants, err := h.chatRepo.GetParticipants(chatID)
	if err != nil {
		log.Printf("AddParticipant: Failed to get participants for broadcasting: %v", err)
	} else {
		participantIDs := make([]string, len(participants))
		for i, participant := range participants {
			participantIDs[i] = participant.String()
		}

		h.wsManager.BroadcastToAllParticipants(chatID.String(), participantIDs, &WSMessage{
			Type: "chat_update",
			Data: map[string]interface{}{
				"chat_id":              chatID.String(),
				"type":                 "participant_added",
				"added_participant_id": participantID.String(),
			},
		})
		log.Printf("AddParticipant: Broadcast sent to %d participants including newly added one", len(participantIDs))
	}

	return &pb.AddParticipantResponse{
		Success: true,
		Message: "Participant added successfully",
	}, nil
}

func (h *ChatHandler) RemoveParticipant(ctx context.Context, req *pb.RemoveParticipantRequest) (*pb.RemoveParticipantResponse, error) {
	log.Printf("RemoveParticipant called with UserID: %s, ChatID: %s, ParticipantID: %s", req.UserId, req.ChatId, req.ParticipantId)

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		log.Printf("RemoveParticipant: Invalid user ID: %v", err)
		return &pb.RemoveParticipantResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}

	chatID, err := uuid.Parse(req.ChatId)
	if err != nil {
		log.Printf("RemoveParticipant: Invalid chat ID: %v", err)
		return &pb.RemoveParticipantResponse{
			Success: false,
			Message: "Invalid chat ID",
		}, nil
	}

	participantID, err := uuid.Parse(req.ParticipantId)
	if err != nil {
		log.Printf("RemoveParticipant: Invalid participant ID: %v", err)
		return &pb.RemoveParticipantResponse{
			Success: false,
			Message: "Invalid participant ID",
		}, nil
	}
	chat, err := h.chatRepo.GetChatByID(chatID)
	if err != nil {
		log.Printf("RemoveParticipant: Chat not found: %v", err)
		return &pb.RemoveParticipantResponse{
			Success: false,
			Message: "Chat not found",
		}, nil
	}
	log.Printf("RemoveParticipant: Found chat: %s, IsGroup: %t, CreatedBy: %s", chat.ID, chat.IsGroup, chat.CreatedBy)

	if !chat.IsGroup {
		log.Printf("RemoveParticipant: Cannot remove from direct chat")
		return &pb.RemoveParticipantResponse{
			Success: false,
			Message: "Cannot remove participants from direct chats",
		}, nil
	}

	if chat.CreatedBy != userID && userID != participantID {
		log.Printf("RemoveParticipant: Permission denied. CreatedBy: %s, UserID: %s, ParticipantID: %s", chat.CreatedBy, userID, participantID)
		return &pb.RemoveParticipantResponse{
			Success: false,
			Message: "Only chat creator or the participant themselves can remove participant",
		}, nil
	}
	if !h.chatRepo.IsParticipant(chatID, participantID) {
		log.Printf("RemoveParticipant: User %s is not a participant of chat %s", participantID, chatID)
		return &pb.RemoveParticipantResponse{
			Success: false,
			Message: "User is not a participant",
		}, nil
	}
	if err := h.chatRepo.RemoveParticipant(chatID, participantID); err != nil {
		log.Printf("RemoveParticipant: Database error: %v", err)
		return &pb.RemoveParticipantResponse{
			Success: false,
			Message: "Failed to remove participant",
		}, nil
	}

	log.Printf("RemoveParticipant: Successfully removed participant %s from chat %s", participantID, chatID)

	participants, err := h.chatRepo.GetParticipants(chatID)
	if err != nil {
		log.Printf("RemoveParticipant: Failed to get participants for broadcasting: %v", err)
	} else {
		participantIDs := make([]string, len(participants))
		for i, participant := range participants {
			participantIDs[i] = participant.String()
		}

		h.wsManager.BroadcastToAllParticipants(chatID.String(), participantIDs, &WSMessage{
			Type: "chat_update",
			Data: map[string]interface{}{
				"chat_id":                chatID.String(),
				"type":                   "participant_removed",
				"removed_participant_id": participantID.String(),
			},
		})
		log.Printf("RemoveParticipant: Broadcast sent to %d remaining participants", len(participantIDs))
	}

	return &pb.RemoveParticipantResponse{
		Success: true,
		Message: "Participant removed successfully",
	}, nil
}

func (h *ChatHandler) UnsendMessage(ctx context.Context, req *pb.UnsendMessageRequest) (*pb.UnsendMessageResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.UnsendMessageResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}

	messageID, err := uuid.Parse(req.MessageId)
	if err != nil {
		return &pb.UnsendMessageResponse{
			Success: false,
			Message: "Invalid message ID",
		}, nil
	}

	if !h.messageRepo.CanUnsendMessage(messageID, userID) {
		return &pb.UnsendMessageResponse{
			Success: false,
			Message: "Cannot unsend this message (only within 1 minute of sending)",
		}, nil
	}

	if err := h.messageRepo.DeleteMessage(messageID); err != nil {
		return &pb.UnsendMessageResponse{
			Success: false,
			Message: "Failed to unsend message",
		}, nil
	}

	return &pb.UnsendMessageResponse{
		Success: true,
		Message: "Message unsent successfully",
	}, nil
}

func (h *ChatHandler) SearchMessages(ctx context.Context, req *pb.SearchMessagesRequest) (*pb.SearchMessagesResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.SearchMessagesResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}

	var chatID *uuid.UUID
	if req.ChatId != "" {
		cid, err := uuid.Parse(req.ChatId)
		if err != nil {
			return &pb.SearchMessagesResponse{
				Success: false,
				Message: "Invalid chat ID",
			}, nil
		}
		chatID = &cid
	}

	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 20
	}

	messages, total, err := h.messageRepo.SearchMessages(userID, req.Query, chatID, page, limit)
	if err != nil {
		return &pb.SearchMessagesResponse{
			Success: false,
			Message: "Failed to search messages",
		}, nil
	}

	var pbMessages []*pb.Message
	for _, msg := range messages {
		msgType := pb.MessageType_TEXT
		switch msg.Type {
		case "image":
			msgType = pb.MessageType_IMAGE
		case "video":
			msgType = pb.MessageType_VIDEO
		case "gif":
			msgType = pb.MessageType_GIF
		}

		pbMessages = append(pbMessages, &pb.Message{
			Id:             msg.ID.String(),
			ChatId:         msg.ChatID.String(),
			SenderId:       msg.SenderID.String(),
			Content:        msg.Content,
			Type:           msgType,
			CreatedAt:      timestamppb.New(msg.CreatedAt),
			IsDeleted:      msg.IsDeleted,
			MediaUrl:       msg.MediaURL,
			SenderUsername: "",
			SenderName:     "",
		})
	}

	return &pb.SearchMessagesResponse{
		Success:  true,
		Message:  "Search completed successfully",
		Messages: pbMessages,
		Total:    int32(total),
	}, nil
}

func (h *ChatHandler) GetChatDetails(ctx context.Context, req *pb.GetChatDetailsRequest) (*pb.GetChatDetailsResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.GetChatDetailsResponse{
			Success: false,
			Message: "Invalid user ID",
		}, nil
	}

	chatID, err := uuid.Parse(req.ChatId)
	if err != nil {
		return &pb.GetChatDetailsResponse{
			Success: false,
			Message: "Invalid chat ID",
		}, nil
	}

	if !h.chatRepo.IsParticipant(chatID, userID) {
		return &pb.GetChatDetailsResponse{
			Success: false,
			Message: "User is not a participant of this chat",
		}, nil
	}

	chat, err := h.chatRepo.GetChatByID(chatID)
	if err != nil {
		return &pb.GetChatDetailsResponse{
			Success: false,
			Message: "Chat not found",
		}, nil
	}

	participantUUIDs, err := h.chatRepo.GetParticipants(chatID)
	if err != nil {
		log.Printf("GetChatDetails: Failed to get participants for chat %s: %v", chatID, err)
		return &pb.GetChatDetailsResponse{
			Success: false,
			Message: "Failed to get chat participants",
		}, nil
	}

	var participants []string
	for _, p := range participantUUIDs {
		participants = append(participants, p.String())
	}

	log.Printf("GetChatDetails: Chat %s has %d participants: %v", chatID, len(participants), participants)

	var lastMessageAt *timestamppb.Timestamp
	if chat.LastMessageAt != nil {
		lastMessageAt = timestamppb.New(*chat.LastMessageAt)
	}

	return &pb.GetChatDetailsResponse{
		Success: true,
		Message: "Chat details fetched successfully",
		Chat: &pb.Chat{
			Id:            chat.ID.String(),
			Name:          chat.Name,
			IsGroup:       chat.IsGroup,
			CreatedBy:     chat.CreatedBy.String(),
			CreatedAt:     timestamppb.New(chat.CreatedAt),
			UpdatedAt:     timestamppb.New(chat.UpdatedAt),
			Participants:  participants,
			LastMessage:   chat.LastMessage,
			LastMessageAt: lastMessageAt,
		},
	}, nil
}
