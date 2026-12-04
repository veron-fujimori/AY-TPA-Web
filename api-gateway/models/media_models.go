package models

// MediaAuthorInfo represents the author info for media items
type MediaAuthorInfo struct {
	ID             string `json:"id"`
	Username       string `json:"username"`
	Name           string `json:"name"`
	ProfilePicture string `json:"profilePicture"`
}

// CommunityMedia represents a media item from the community
type CommunityMedia struct {
	ID        string          `json:"id"`
	URL       string          `json:"url"`
	Type      string          `json:"type"` // "image", "video", or "gif"
	ThreadID  string          `json:"threadId"`
	CreatedAt string          `json:"createdAt"`
	Author    MediaAuthorInfo `json:"author"`
}

// CommunityMediaResponse represents the response for community media
type CommunityMediaResponse struct {
	Media   []CommunityMedia `json:"media"`
	HasMore bool             `json:"hasMore"`
	Page    int              `json:"page"`
	Total   int64            `json:"total,omitempty"`
}
