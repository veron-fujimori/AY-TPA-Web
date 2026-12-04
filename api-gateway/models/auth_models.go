package models

import "time"

type RegisterRequest struct {
	Name             string    `json:"name"`
	Username         string    `json:"username"`
	Email            string    `json:"email"`
	Password         string    `json:"password"`
	ConfirmPassword  string    `json:"confirmPassword"`
	Gender           string    `json:"gender"`
	ProfilePicture   string    `json:"profilePicture"`
	Banner           string    `json:"banner"`
	DateOfBirth      time.Time `json:"dateOfBirth"`
	IsSubscribe      bool      `json:"isSubscribe"`
	SecurityQuestion string    `json:"securityQuestion"`
	SecurityAnswer   string    `json:"securityAnswer"`
}

type RegisterResponse struct {
	ID string `json:"id"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type RefreshTokenResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type ValidateTokenResponse struct {
	Valid bool `json:"valid"`
}

type GoogleUserInfo struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

type HomeResponse struct {
	Message  string `json:"message"`
	UserID   string `json:"userID"`
	Username string `json:"username"`
}

type UserBasicInfo struct {
	ID             string `json:"id"`
	Username       string `json:"username"`
	Name           string `json:"name"`
	ProfilePicture string `json:"profilePicture"`
	IsVerified     bool   `json:"isVerified"`
}
type UserProfileApiResponse struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Username       string    `json:"username"`
	Email          string    `json:"email,omitempty"`
	Gender         string    `json:"gender,omitempty"`
	DateOfBirth    string    `json:"dateOfBirth,omitempty"`
	Bio            string    `json:"bio,omitempty"`
	ProfilePicture string    `json:"profilePicture"`
	Banner         string    `json:"banner"`
	CreatedAt      time.Time `json:"createdAt"`
	IsVerified     bool      `json:"isVerified"`
	IsPrivate      bool      `json:"isPrivate"`
	IsAdmin        bool      `json:"isAdmin"`
}

// ApiResponse represents a generic API response
type ApiResponse struct {
	Status string      `json:"status"`
	Data   interface{} `json:"data,omitempty"`
	Error  string      `json:"error,omitempty"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}
