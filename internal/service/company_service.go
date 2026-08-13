package service

import (
	"errors"
	"fmt"
	"time"

	"job-application-api/internal/dto"
	"job-application-api/internal/model"
	"job-application-api/internal/repository"
)

var ErrCompanyNotFound = errors.New("company not found")

// CompanyService defines business logic for company management.
type CompanyService interface {
	GetAll(filter dto.CompanyFilter, pagination dto.PaginationQuery) ([]dto.CompanyResponse, int64, error)
	GetByID(id uint) (*dto.CompanyResponse, error)
	Create(req *dto.CreateCompanyRequest) (*dto.CompanyResponse, error)
	Update(id uint, req *dto.UpdateCompanyRequest) (*dto.CompanyResponse, error)
	Delete(id uint) error
}

type companyService struct {
	companyRepo repository.CompanyRepository
}

func NewCompanyService(companyRepo repository.CompanyRepository) CompanyService {
	return &companyService{companyRepo: companyRepo}
}

func (s *companyService) GetAll(filter dto.CompanyFilter, pagination dto.PaginationQuery) ([]dto.CompanyResponse, int64, error) {
	companies, total, err := s.companyRepo.FindAll(filter, pagination)
	if err != nil {
		return nil, 0, fmt.Errorf("fetching companies: %w", err)
	}

	// Map models to response DTOs
	// Go concept: make([]T, 0) creates an empty non-nil slice.
	// Returning nil vs empty slice matters in JSON: nil encodes as `null`,
	// empty slice encodes as `[]`. We always want `[]` for list endpoints.
	result := make([]dto.CompanyResponse, 0, len(companies))
	for _, c := range companies {
		result = append(result, *toCompanyResponse(&c))
	}

	return result, total, nil
}

func (s *companyService) GetByID(id uint) (*dto.CompanyResponse, error) {
	company, err := s.companyRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("fetching company: %w", err)
	}
	if company == nil {
		return nil, ErrCompanyNotFound
	}
	return toCompanyResponse(company), nil
}

func (s *companyService) Create(req *dto.CreateCompanyRequest) (*dto.CompanyResponse, error) {
	company := &model.Company{
		Name:        req.Name,
		Description: req.Description,
		Website:     req.Website,
		Location:    req.Location,
	}

	if err := s.companyRepo.Create(company); err != nil {
		return nil, fmt.Errorf("creating company: %w", err)
	}

	return toCompanyResponse(company), nil
}

func (s *companyService) Update(id uint, req *dto.UpdateCompanyRequest) (*dto.CompanyResponse, error) {
	company, err := s.companyRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("fetching company: %w", err)
	}
	if company == nil {
		return nil, ErrCompanyNotFound
	}

	// Selective update: only overwrite fields that were provided in the request.
	// This is the "PATCH semantics" pattern — if a field is empty string in the
	// request, we don't touch the existing value in the DB.
	if req.Name != "" {
		company.Name = req.Name
	}
	if req.Description != "" {
		company.Description = req.Description
	}
	if req.Website != "" {
		company.Website = req.Website
	}
	if req.Location != "" {
		company.Location = req.Location
	}

	if err := s.companyRepo.Update(company); err != nil {
		return nil, fmt.Errorf("updating company: %w", err)
	}

	return toCompanyResponse(company), nil
}

func (s *companyService) Delete(id uint) error {
	company, err := s.companyRepo.FindByID(id)
	if err != nil {
		return fmt.Errorf("fetching company: %w", err)
	}
	if company == nil {
		return ErrCompanyNotFound
	}
	return s.companyRepo.Delete(id)
}

// toCompanyResponse maps a model.Company to dto.CompanyResponse.
// Centralizing this mapping ensures the response shape is consistent
// everywhere companies are returned.
func toCompanyResponse(c *model.Company) *dto.CompanyResponse {
	return &dto.CompanyResponse{
		ID:          c.ID,
		Name:        c.Name,
		Description: c.Description,
		Website:     c.Website,
		Location:    c.Location,
		CreatedAt:   c.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   c.UpdatedAt.Format(time.RFC3339),
	}
}
