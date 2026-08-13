package service

import (
	"errors"
	"fmt"
	"time"

	"job-application-api/internal/dto"
	"job-application-api/internal/model"
	"job-application-api/internal/repository"
)

var ErrJobNotFound = errors.New("job not found")

// JobService defines business logic for job management.
type JobService interface {
	GetAll(filter dto.JobFilter, pagination dto.PaginationQuery) ([]dto.JobResponse, int64, error)
	GetByID(id uint) (*dto.JobResponse, error)
	Create(req *dto.CreateJobRequest) (*dto.JobResponse, error)
	Update(id uint, req *dto.UpdateJobRequest) (*dto.JobResponse, error)
	Delete(id uint) error
}

type jobService struct {
	jobRepo     repository.JobRepository
	companyRepo repository.CompanyRepository
}

func NewJobService(jobRepo repository.JobRepository, companyRepo repository.CompanyRepository) JobService {
	return &jobService{
		jobRepo:     jobRepo,
		companyRepo: companyRepo,
	}
}

func (s *jobService) GetAll(filter dto.JobFilter, pagination dto.PaginationQuery) ([]dto.JobResponse, int64, error) {
	jobs, total, err := s.jobRepo.FindAll(filter, pagination)
	if err != nil {
		return nil, 0, fmt.Errorf("fetching jobs: %w", err)
	}

	result := make([]dto.JobResponse, 0, len(jobs))
	for _, j := range jobs {
		result = append(result, *toJobResponse(&j))
	}

	return result, total, nil
}

func (s *jobService) GetByID(id uint) (*dto.JobResponse, error) {
	job, err := s.jobRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("fetching job: %w", err)
	}
	if job == nil {
		return nil, ErrJobNotFound
	}
	return toJobResponse(job), nil
}

func (s *jobService) Create(req *dto.CreateJobRequest) (*dto.JobResponse, error) {
	// Validate that the company exists before creating the job
	company, err := s.companyRepo.FindByID(req.CompanyID)
	if err != nil {
		return nil, fmt.Errorf("validating company: %w", err)
	}
	if company == nil {
		return nil, ErrCompanyNotFound
	}

	// Default status to "draft" if not specified
	status := model.JobStatusDraft
	if req.Status != "" {
		status = model.JobStatus(req.Status)
	}

	job := &model.Job{
		CompanyID:      req.CompanyID,
		Title:          req.Title,
		Description:    req.Description,
		Location:       req.Location,
		EmploymentType: model.EmploymentType(req.EmploymentType),
		SalaryMin:      req.SalaryMin,
		SalaryMax:      req.SalaryMax,
		Status:         status,
	}

	if err := s.jobRepo.Create(job); err != nil {
		return nil, fmt.Errorf("creating job: %w", err)
	}

	// Reload with company preloaded for the response
	return s.GetByID(job.ID)
}

func (s *jobService) Update(id uint, req *dto.UpdateJobRequest) (*dto.JobResponse, error) {
	job, err := s.jobRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("fetching job: %w", err)
	}
	if job == nil {
		return nil, ErrJobNotFound
	}

	// Selective update — only apply non-empty fields from the request
	if req.Title != "" {
		job.Title = req.Title
	}
	if req.Description != "" {
		job.Description = req.Description
	}
	if req.Location != "" {
		job.Location = req.Location
	}
	if req.EmploymentType != "" {
		job.EmploymentType = model.EmploymentType(req.EmploymentType)
	}
	if req.SalaryMin != nil {
		job.SalaryMin = req.SalaryMin
	}
	if req.SalaryMax != nil {
		job.SalaryMax = req.SalaryMax
	}
	if req.Status != "" {
		job.Status = model.JobStatus(req.Status)
	}

	if err := s.jobRepo.Update(job); err != nil {
		return nil, fmt.Errorf("updating job: %w", err)
	}

	return toJobResponse(job), nil
}

func (s *jobService) Delete(id uint) error {
	job, err := s.jobRepo.FindByID(id)
	if err != nil {
		return fmt.Errorf("fetching job: %w", err)
	}
	if job == nil {
		return ErrJobNotFound
	}
	return s.jobRepo.Delete(id)
}

// toJobResponse maps a model.Job to dto.JobResponse.
// If the Company was preloaded (Company.ID > 0), it maps that too.
func toJobResponse(j *model.Job) *dto.JobResponse {
	resp := &dto.JobResponse{
		ID:             j.ID,
		CompanyID:      j.CompanyID,
		Title:          j.Title,
		Description:    j.Description,
		Location:       j.Location,
		EmploymentType: string(j.EmploymentType),
		SalaryMin:      j.SalaryMin,
		SalaryMax:      j.SalaryMax,
		Status:         string(j.Status),
		CreatedAt:      j.CreatedAt.Format(time.RFC3339),
		UpdatedAt:      j.UpdatedAt.Format(time.RFC3339),
	}

	// Only include company if it was preloaded
	if j.Company.ID > 0 {
		resp.Company = toCompanyResponse(&j.Company)
	}

	return resp
}
