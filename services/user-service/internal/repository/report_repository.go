package repository

import (
	"log"

	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type reportRepository struct {
	db *gorm.DB
}

func NewReportRepository(db *gorm.DB) domain.UserReportRepository {
	return &reportRepository{
		db: db,
	}
}

func (r *reportRepository) CreateReport(report *domain.UserReport) error {
	log.Printf("[ReportRepo] Creating report: User %s reporting user %s", report.ReporterID, report.ReportedID)

	err := r.db.Create(report).Error
	if err != nil {
		log.Printf("ERROR [ReportRepo] Failed to create report: %v", err)
		return err
	}

	log.Printf("[ReportRepo] Successfully created report with ID: %s", report.ID)
	return nil
}

func (r *reportRepository) GetReportByID(id uuid.UUID) (*domain.UserReport, error) {
	var report domain.UserReport
	err := r.db.Preload("Reporter").
		Preload("ReportedUser").
		Preload("Reviewer").
		Where("id = ?", id).
		First(&report).Error

	if err != nil {
		log.Printf("ERROR [ReportRepo] Failed to find report with ID %s: %v", id, err)
		return nil, err
	}

	return &report, nil
}

func (r *reportRepository) GetReportsByReportedUser(reportedID uuid.UUID, page, limit int) ([]*domain.UserReport, int64, error) {
	offset := (page - 1) * limit
	var reports []*domain.UserReport
	var total int64

	err := r.db.Model(&domain.UserReport{}).
		Where("reported_id = ?", reportedID).
		Count(&total).Error

	if err != nil {
		log.Printf("ERROR [ReportRepo] Failed to count reports for user %s: %v", reportedID, err)
		return nil, 0, err
	}

	err = r.db.Preload("Reporter").
		Preload("ReportedUser").
		Preload("Reviewer").
		Where("reported_id = ?", reportedID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&reports).Error

	if err != nil {
		log.Printf("ERROR [ReportRepo] Failed to get reports for user %s: %v", reportedID, err)
		return nil, 0, err
	}

	return reports, total, nil
}

func (r *reportRepository) GetReportsByStatus(status domain.ReportStatus, page, limit int) ([]*domain.UserReport, int64, error) {
	offset := (page - 1) * limit
	var reports []*domain.UserReport
	var total int64

	err := r.db.Model(&domain.UserReport{}).
		Where("status = ?", status).
		Count(&total).Error

	if err != nil {
		log.Printf("ERROR [ReportRepo] Failed to count reports with status %s: %v", status, err)
		return nil, 0, err
	}

	err = r.db.Preload("Reporter").
		Preload("ReportedUser").
		Preload("Reviewer").
		Where("status = ?", status).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&reports).Error

	if err != nil {
		log.Printf("ERROR [ReportRepo] Failed to get reports with status %s: %v", status, err)
		return nil, 0, err
	}

	return reports, total, nil
}

func (r *reportRepository) GetAllReports(page, limit int) ([]*domain.UserReport, int64, error) {
	offset := (page - 1) * limit
	var reports []*domain.UserReport
	var total int64

	err := r.db.Model(&domain.UserReport{}).Count(&total).Error
	if err != nil {
		log.Printf("ERROR [ReportRepo] Failed to count all reports: %v", err)
		return nil, 0, err
	}

	err = r.db.Preload("Reporter").
		Preload("ReportedUser").
		Preload("Reviewer").
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&reports).Error

	if err != nil {
		log.Printf("ERROR [ReportRepo] Failed to get all reports: %v", err)
		return nil, 0, err
	}

	return reports, total, nil
}

func (r *reportRepository) UpdateReportStatus(id uuid.UUID, status domain.ReportStatus, reviewedBy uuid.UUID, notes string) error {
	log.Printf("[ReportRepo] Updating report %s status to %s by admin %s", id, status, reviewedBy)

	now := gorm.Expr("NOW()")
	updates := map[string]interface{}{
		"status":      status,
		"reviewed_by": reviewedBy,
		"admin_notes": notes,
	}

	if status != domain.ReportStatusPending {
		updates["resolved_at"] = now
	}

	result := r.db.Model(&domain.UserReport{}).
		Where("id = ?", id).
		Updates(updates)

	if result.Error != nil {
		log.Printf("ERROR [ReportRepo] Failed to update report status: %v", result.Error)
		return result.Error
	}

	if result.RowsAffected == 0 {
		log.Printf("[ReportRepo] No report found with ID %s", id)
		return gorm.ErrRecordNotFound
	}

	log.Printf("[ReportRepo] Successfully updated report %s status", id)
	return nil
}
