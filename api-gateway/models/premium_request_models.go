package models

type PremiumVerificationRequest struct {
	NationalIdentityNumber string `json:"national_identity_number" binding:"required"`
	Reason                 string `json:"reason" binding:"required"`
	FacePictureURL         string `json:"face_picture_url" binding:"required,url"`
}

type PremiumVerificationResponse struct {
	RequestID string `json:"request_id,omitempty"`
	Message   string `json:"message"`
	Success   bool   `json:"success"`
}
