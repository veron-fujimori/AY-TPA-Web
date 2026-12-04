package models

type FindAccountRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type FindAccountResponse struct {
	SecurityQuestionText string `json:"securityQuestionText"`
}

type VerifyAnswerRequest struct {
	Email          string `json:"email" validate:"required,email"`
	SecurityAnswer string `json:"securityAnswer" validate:"required"`
}

type VerifyAnswerResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type ResetPasswordRequest struct {
	Email          string `json:"email" validate:"required,email"`
	SecurityAnswer string `json:"securityAnswer" validate:"required"`
	NewPassword    string `json:"newPassword" validate:"required,min=8"`
}

type ResetPasswordResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
