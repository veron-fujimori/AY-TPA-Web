package models

type PollApiInput struct {
	Question        string   `json:"question" validate:"required,min=1,max=255"`
	Options         []string `json:"options" validate:"required,min=2,max=4,dive,required,min=1,max=100"`
	DurationMinutes int32    `json:"durationMinutes" validate:"required,min=5,max=10080"`
}
