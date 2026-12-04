package models

type CreateChatRequest struct {
	Name         string   `json:"name"`
	IsGroup      bool     `json:"is_group"`
	Participants []string `json:"participants"`
}

type CreateChatResponse struct {
	ChatID string `json:"chat_id"`
}

type SendMessageRequest struct {
	ChatID   string `json:"chat_id"`
	Content  string `json:"content"`
	Type     string `json:"type"`
	MediaURL string `json:"media_url,omitempty"`
}

type ParticipantRequest struct {
	ParticipantID string `json:"participant_id"`
}
