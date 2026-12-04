package models

import "time"

type CreateCommunityRequest struct {
	Name        string   `json:"name" binding:"required,min=3,max=100"`
	Description string   `json:"description" binding:"required,min=10,max=500"`
	Categories  []string `json:"categories" binding:"required,min=1,max=5"`
	Icon        string   `json:"icon" binding:"required"`
	Banner      string   `json:"banner" binding:"required"`
	Rules       []string `json:"rules" binding:"required,min=1,max=10"`
}

type CommunityResponse struct {
	ID               string                    `json:"id"`
	Name             string                    `json:"name"`
	Description      string                    `json:"description"`
	Categories       []string                  `json:"categories"`
	Icon             string                    `json:"icon"`
	Banner           string                    `json:"banner"`
	Rules            []string                  `json:"rules"`
	MemberCount      int32                     `json:"member_count"`
	CreatedAt        string                    `json:"created_at"`
	IsJoined         bool                      `json:"is_joined"`
	JoinStatus       string                    `json:"join_status"`
	Status           string                    `json:"status"`
	Moderators       []CommunityMemberResponse `json:"moderators,omitempty"`
	Creator          UserBasicInfo             `json:"creator,omitempty"`
	CanManageMembers bool                      `json:"canManageMembers"`
}

type JoinCommunityRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
}

type ApproveCommunityRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
}

type SearchCommunitiesRequest struct {
	Query      string   `json:"query,omitempty"`
	Categories []string `json:"categories,omitempty"`
	Page       int32    `json:"page,omitempty"`
	PageSize   int32    `json:"page_size,omitempty"`
}

type PaginatedCommunitiesResponse struct {
	Communities []CommunityResponse `json:"communities"`
	TotalCount  int32               `json:"total_count"`
	Page        int32               `json:"page"`
	PageSize    int32               `json:"page_size"`
	TotalPages  int32               `json:"total_pages"`
}

type CommunityMemberResponse struct {
	ID          string        `json:"id"`
	UserID      string        `json:"user_id"`
	CommunityID string        `json:"community_id"`
	Role        string        `json:"role"`
	Status      string        `json:"status"`
	JoinedAt    time.Time     `json:"joined_at"`
	Username    string        `json:"username,omitempty"`
	FullName    string        `json:"full_name,omitempty"`
	User        UserBasicInfo `json:"user,omitempty"`
}

type CommunityMembersResponse struct {
	Members    []CommunityMemberResponse `json:"members"`
	Moderators []CommunityMemberResponse `json:"moderators"`
	Total      int32                     `json:"total"`
	Page       int32                     `json:"page"`
	Limit      int32                     `json:"limit"`
	HasMore    bool                      `json:"has_more"`
}

type ManageMemberRequest struct {
	UserID string `json:"userId" binding:"required"`
	Action string `json:"action" binding:"required,oneof=promote demote remove"`
}

type TopMember struct {
	ID             string `json:"id"`
	Username       string `json:"username"`
	Name           string `json:"name"`
	ProfilePicture string `json:"profilePicture"`
	IsVerified     bool   `json:"isVerified"`
	FollowerCount  int32  `json:"followerCount"`
	Rank           int    `json:"rank"`
}

type TopMembersResponse struct {
	Members []TopMember `json:"members"`
}

type CommunityJoinRequestResponse struct {
	ID          string        `json:"id"`
	UserID      string        `json:"user_id"`
	CommunityID string        `json:"community_id"`
	Status      string        `json:"status"`
	User        UserBasicInfo `json:"user"` // Added user info for frontend
}

type PaginatedCommunityJoinRequestsResponse struct {
	Requests []CommunityJoinRequestResponse `json:"requests"`
	Total    int32                          `json:"total"`
	Page     int32                          `json:"page"`
	Limit    int32                          `json:"limit"`
	HasMore  bool                           `json:"has_more"`
}

type HandleJoinRequestRequest struct {
	RequestID string `json:"requestId" binding:"required"`
	Action    string `json:"action" binding:"required,oneof=approve reject"`
}
