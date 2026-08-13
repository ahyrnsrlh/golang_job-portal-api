package repository

import (
	"errors"
	"fmt"

	"job-application-api/internal/dto"
	"job-application-api/internal/model"

	"gorm.io/gorm"
)

type JobRepository interface {
	FindAll(filter dto.JobFilter, pagination dto.PaginationQuery) ([]model.Job, int64, error)
	FindByID(id uint) (*model.Job, error)
	Create(job *model.Job) error
	Update(job *model.Job) error
	Delete(id uint) error
}

type jobRepository struct {
	db *gorm.DB
}

func NewJobRepository(db *gorm.DB) JobRepository {
	return &jobRepository{db: db}
}

func (r *jobRepository) FindAll(filter dto.JobFilter, pagination dto.PaginationQuery) ([]model.Job, int64, error) {
	var jobs []model.Job
	var total int64

	query := r.db.Model(&model.Job{})

	if filter.Search != "" {
		searchTerm := fmt.Sprintf("%%%s%%", filter.Search)
		query = query.Where("title LIKE ? OR description LIKE ?", searchTerm, searchTerm)
	}

	if filter.Status != "" {
		query = query.Where("jobs.status = ?", filter.Status)
	}

	if filter.EmploymentType != "" {
		query = query.Where("jobs.employment_type = ?", filter.EmploymentType)
	}

	if filter.CompanyID > 0 {
		query = query.Where("jobs.company_id = ?", filter.CompanyID)
	}

	if filter.Location != "" {
		query = query.Where("jobs.location LIKE ?", fmt.Sprintf("%%%s%%", filter.Location))
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Preload("Company").
		Order(fmt.Sprintf("jobs.%s %s", pagination.Sort, pagination.Order)).
		Limit(pagination.Limit).
		Offset(pagination.Offset()).
		Find(&jobs).Error

	return jobs, total, err
}

func (r *jobRepository) FindByID(id uint) (*model.Job, error) {
	var job model.Job
	err := r.db.Preload("Company").First(&job, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &job, nil
}

func (r *jobRepository) Create(job *model.Job) error {
	return r.db.Create(job).Error
}

func (r *jobRepository) Update(job *model.Job) error {
	return r.db.Save(job).Error
}

func (r *jobRepository) Delete(id uint) error {
	return r.db.Delete(&model.Job{}, id).Error
}
