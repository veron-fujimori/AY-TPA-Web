package domain

import (
	"time"

	"github.com/google/uuid"
)

type ReportStatus string

const (
	ReportStatusPending   ReportStatus = "pending"
	ReportStatusReviewed  ReportStatus = "reviewed"
	ReportStatusDismissed ReportStatus = "dismissed"
	ReportStatusActioned  ReportStatus = "actioned"
)

type UserReport struct {
	ID         uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ReporterID uuid.UUID    `gorm:"type:uuid;not null;index"`
	ReportedID uuid.UUID    `gorm:"type:uuid;not null;index"`
	Reason     string       `gorm:"type:text;not null"`
	Status     ReportStatus `gorm:"type:varchar(20);not null;default:'pending'"`
	ReviewedBy *uuid.UUID   `gorm:"type:uuid"`
	AdminNotes string       `gorm:"type:text"`
	ResolvedAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time

	Reporter     User  `gorm:"foreignKey:ReporterID"`
	ReportedUser User  `gorm:"foreignKey:ReportedID"`
	Reviewer     *User `gorm:"foreignKey:ReviewedBy"`
}

type UserReportRepository interface {
	CreateReport(report *UserReport) error
	GetReportByID(id uuid.UUID) (*UserReport, error)
	GetReportsByReportedUser(reportedID uuid.UUID, page, limit int) ([]*UserReport, int64, error)
	GetReportsByStatus(status ReportStatus, page, limit int) ([]*UserReport, int64, error)
	GetAllReports(page, limit int) ([]*UserReport, int64, error)
	UpdateReportStatus(id uuid.UUID, status ReportStatus, reviewedBy uuid.UUID, notes string) error
}
