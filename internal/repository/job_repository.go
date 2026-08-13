package repository

import (
	"errors"
	"fmt"

	"job-application-api/internal/dto"
	"job-application-api/internal/model"

	"gorm.io/gorm"
)

// JobRepository defines the contract for job database operations.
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

// FindAll retrieves paginated jobs with optional filters and company preload.
//
// Key design decisions:
//  1. We always Preload("Company") so job list responses include company info.
//     This avoids N+1 queries: GORM issues ONE extra query for all companies
//     rather than one per job.
//  2. Filters are applied before Count() for accurate pagination totals.
//  3. Sort column is parameterized via GORM (table-qualified to avoid ambiguity).
//
// N+1 problem explained: Without Preload, fetching 10 jobs then accessing
// job.Company would fire 10 separate SELECT queries (1 per job). Preload
// fires 1 extra query: SELECT * FROM companies WHERE id IN (1,2,3...).
// Laravel equivalent: Job::with('company')->paginate(10)
func (r *jobRepository) FindAll(filter dto.JobFilter, pagination dto.PaginationQuery) ([]model.Job, int64, error) {
	var jobs []model.Job
	var total int64

	query := r.db.Model(&model.Job{})

	// Search in title and description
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

	// Count before pagination
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Fetch with company preloaded
	err := query.
		Preload("Company").
		Order(fmt.Sprintf("jobs.%s %s", pagination.Sort, pagination.Order)).
		Limit(pagination.Limit).
		Offset(pagination.Offset()).
		Find(&jobs).Error

	return jobs, total, err
}

// FindByID retrieves a job by ID with its company preloaded.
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

// Delete removes a job. Business rule: we rely on the DB cascade to clean up
// related applications and interviews (enforced via FK constraints).
func (r *jobRepository) Delete(id uint) error {
	return r.db.Delete(&model.Job{}, id).Error
}
