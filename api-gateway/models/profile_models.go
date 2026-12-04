package models

type UserProfile struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Username       string `json:"username"`
	Email          string `json:"email,omitempty"`
	Bio            string `json:"bio,omitempty"`
	ProfilePicture string `json:"profilePicture,omitempty"`
	BannerImage    string `json:"bannerImage,omitempty"`
	Gender         string `json:"gender,omitempty"`
	IsVerified     bool   `json:"isVerified"`
	FollowerCount  int    `json:"followerCount"`
	FollowingCount int    `json:"followingCount"`
	ThreadCount    int    `json:"threadCount"`
	IsFollowing    bool   `json:"isFollowing"`
	JoinedAt       string `json:"joinedAt"`
	IsPremium      bool   `json:"isPremium"`
}

type UpdateProfileRequest struct {
	Name           string `json:"name,omitempty"`
	Username       string `json:"username,omitempty"`
	Bio            string `json:"bio,omitempty"`
	ProfilePicture string `json:"profilePicture,omitempty"`
	BannerImage    string `json:"bannerImage,omitempty"`
	Gender         string `json:"gender,omitempty"`
	DateOfBirth    string `json:"dateOfBirth,omitempty"`
	Password       string `json:"password,omitempty"`
}

