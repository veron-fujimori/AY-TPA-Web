package models

type SendVerificationCodeRequest struct {
	Email string `json:"email"`
}

type SendVerificationCodeResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type VerifyCodeRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

type VerificationCodeResponse struct {
	Success     bool   `json:"success"`
	Message     string `json:"message"`
	RedirectUrl string `json:"redirectUrl"`
}
