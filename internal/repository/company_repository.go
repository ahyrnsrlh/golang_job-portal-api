package repository

import (
	"errors"
	"fmt"

	"job-application-api/internal/dto"
	"job-application-api/internal/model"

	"gorm.io/gorm"
)

// CompanyRepository defines the contract for company database operations.
type CompanyRepository interface {
	FindAll(filter dto.CompanyFilter, pagination dto.PaginationQuery) ([]model.Company, int64, error)
	FindByID(id uint) (*model.Company, error)
	Create(company *model.Company) error
	Update(company *model.Company) error
	Delete(id uint) error
}

type companyRepository struct {
	db *gorm.DB
}

func NewCompanyRepository(db *gorm.DB) CompanyRepository {
	return &companyRepository{db: db}
}

// FindAll retrieves a paginated, filtered list of companies.
//
// Go concept: We build the query incrementally by chaining GORM methods.
// Each method returns a *gorm.DB that carries the accumulated query state.
// The actual SQL is only executed when we call .Find() or .Count().
// This is called the "builder pattern" and is similar to Laravel's
// query builder: Company::where('name', 'like', '%google%')->paginate(10)
func (r *companyRepository) FindAll(filter dto.CompanyFilter, pagination dto.PaginationQuery) ([]model.Company, int64, error) {
	var companies []model.Company
	var total int64

	query := r.db.Model(&model.Company{})

	// Apply search filter (case-insensitive partial match on name)
	if filter.Search != "" {
		query = query.Where("name LIKE ?", fmt.Sprintf("%%%s%%", filter.Search))
	}

	if filter.Location != "" {
		query = query.Where("location LIKE ?", fmt.Sprintf("%%%s%%", filter.Location))
	}

	// Count total matching records BEFORE applying pagination
	// This gives us the total for pagination metadata
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting and pagination, then fetch results
	err := query.
		Order(fmt.Sprintf("%s %s", pagination.Sort, pagination.Order)).
		Limit(pagination.Limit).
		Offset(pagination.Offset()).
		Find(&companies).Error

	return companies, total, err
}

func (r *companyRepository) FindByID(id uint) (*model.Company, error) {
	var company model.Company
	err := r.db.First(&company, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &company, nil
}

func (r *companyRepository) Create(company *model.Company) error {
	return r.db.Create(company).Error
}

// Update saves all non-zero fields of the company struct to the database.
// We use .Save() instead of .Updates() to also save zero-value fields
// (e.g., if someone clears the website field to empty string).
func (r *companyRepository) Update(company *model.Company) error {
	return r.db.Save(company).Error
}

func (r *companyRepository) Delete(id uint) error {
	// Hard delete — remove the record permanently.
	// Use .Delete(&model.Company{}, id) to avoid GORM's batch-delete protection
	// which requires a WHERE clause when deleting all records of a type.
	return r.db.Delete(&model.Company{}, id).Error
}
