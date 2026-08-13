package repository

import (
	"errors"
	"fmt"

	"job-application-api/internal/dto"
	"job-application-api/internal/model"

	"gorm.io/gorm"
)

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

func (r *companyRepository) FindAll(filter dto.CompanyFilter, pagination dto.PaginationQuery) ([]model.Company, int64, error) {
	var companies []model.Company
	var total int64

	query := r.db.Model(&model.Company{})

	if filter.Search != "" {
		query = query.Where("name LIKE ?", fmt.Sprintf("%%%s%%", filter.Search))
	}

	if filter.Location != "" {
		query = query.Where("location LIKE ?", fmt.Sprintf("%%%s%%", filter.Location))
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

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

func (r *companyRepository) Update(company *model.Company) error {
	return r.db.Save(company).Error
}

func (r *companyRepository) Delete(id uint) error {
	return r.db.Delete(&model.Company{}, id).Error
}
