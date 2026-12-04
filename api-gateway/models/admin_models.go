package models

type AdminUserResponse struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Username       string `json:"username"`
	Email          string `json:"email"`
	IsVerified     bool   `json:"isVerified"`
	IsAdmin        bool   `json:"isAdmin"`
	IsBanned       bool   `json:"isBanned"`
	ProfilePicture string `json:"profilePicture"`
	CreatedAt      string `json:"createdAt"`
	FollowerCount  int    `json:"followerCount"`
	FollowingCount int    `json:"followingCount"`
}

type AdminUsersListResponse struct {
	Users      []AdminUserResponse `json:"users"`
	TotalCount int                 `json:"totalCount"`
	Page       int                 `json:"page"`
	Limit      int                 `json:"limit"`
}

type AdminBanUserRequest struct {
	Reason string `json:"reason"`
}

// Admin Premium Request Models
type AdminUpdatePremiumRequestStatusRequest struct {
	Status string `json:"status"` // "approved" or "rejected"
	Reason string `json:"reason,omitempty"`
}

// Admin Report Management Models
type AdminUpdateReportStatusRequest struct {
	Status     string `json:"status"` // "reviewed", "dismissed", "actioned"
	AdminNotes string `json:"adminNotes"`
}

// Common response models
type AdminActionResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// User Info model
type UserInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

// Dashboard Stats Models
type AdminDashboardStatsResponse struct {
	TotalUsers         int64 `json:"totalUsers"`
	TotalCommunities   int64 `json:"totalCommunities"`
	PendingReports     int64 `json:"pendingReports"`
	PendingCommunities int64 `json:"pendingCommunities"`
	PremiumRequests    int64 `json:"premiumRequests"`
	ActiveUsers        int64 `json:"activeUsers"`
	TotalThreads       int64 `json:"totalThreads"`
	TotalReplies       int64 `json:"totalReplies"`
}

// Report Management Models
type AdminReportResponse struct {
	ID          string   `json:"id"`
	ReportType  string   `json:"reportType"`
	Description string   `json:"description"`
	Status      string   `json:"status"`
	ReportedBy  UserInfo `json:"reportedBy"`
	TargetUser  UserInfo `json:"targetUser"`
	CreatedAt   string   `json:"createdAt"`
	ReviewedAt  string   `json:"reviewedAt,omitempty"`
	AdminNotes  string   `json:"adminNotes,omitempty"`
}

type AdminReportsListResponse struct {
	Reports    []AdminReportResponse `json:"reports"`
	TotalCount int                   `json:"totalCount"`
}

// Premium Request Management Models
type AdminPremiumRequestResponse struct {
	ID                     string    `json:"id"`
	Status                 string    `json:"status"`
	User                   UserInfo  `json:"user"`
	NationalIdentityNumber string    `json:"nationalIdentityNumber,omitempty"`
	Reason                 string    `json:"reason"`
	FacePictureURL         string    `json:"facePictureUrl,omitempty"`
	AdminNotes             string    `json:"adminNotes,omitempty"`
	CreatedAt              string    `json:"createdAt"`
	ReviewedAt             *string   `json:"reviewedAt,omitempty"`
	Reviewer               *UserInfo `json:"reviewer,omitempty"`
	AdminReason            string    `json:"adminReason,omitempty"` // For backward compatibility
}

type AdminPremiumRequestsListResponse struct {
	Requests   []AdminPremiumRequestResponse `json:"requests"`
	TotalCount int                           `json:"totalCount"`
}

// Category Management Models
type AdminCategoryResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ThreadCount int64  `json:"threadCount"`
}

type AdminCategoriesListResponse struct {
	Categories []AdminCategoryResponse `json:"categories"`
	Total      int                     `json:"total"`
}

type AdminCreateCategoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type AdminCreateCategoryResponse struct {
	Success  bool                  `json:"success"`
	Message  string                `json:"message"`
	Category AdminCategoryResponse `json:"category"`
}

type AdminUpdateCategoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type AdminUpdateCategoryResponse struct {
	Success  bool                  `json:"success"`
	Message  string                `json:"message"`
	Category AdminCategoryResponse `json:"category"`
}

// Community Management Models
type AdminCommunityResponse struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Status      string   `json:"status"`
	Creator     UserInfo `json:"creator"`
	CreatedAt   string   `json:"createdAt"`
	ApprovedAt  string   `json:"approvedAt,omitempty"`
	RejectedAt  string   `json:"rejectedAt,omitempty"`
	AdminReason string   `json:"adminReason,omitempty"`
}

type AdminRejectCommunityRequest struct {
	Reason string `json:"reason"`
}

// Newsletter Management Models
type AdminNewsletterSubscriberResponse struct {
	User         UserInfo `json:"user"`
	SubscribedAt string   `json:"subscribedAt"`
}

type AdminNewsletterHistoryResponse struct {
	ID             string `json:"id"`
	Subject        string `json:"subject"`
	Content        string `json:"content"`
	IsHtml         bool   `json:"isHtml"`
	SentAt         string `json:"sentAt"`
	RecipientCount int    `json:"recipientCount"`
	OpenedCount    int    `json:"openedCount"`
	ClickedCount   int    `json:"clickedCount"`
}

type AdminSendNewsletterRequest struct {
	Subject string `json:"subject"`
	Content string `json:"content"`
	IsHtml  bool   `json:"isHtml"`
}

type AdminSendNewsletterResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	SentCount int    `json:"sentCount"`
}
