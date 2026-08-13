package dto

type CreateJobRequest struct {
	CompanyID      uint   `json:"company_id" validate:"required"`
	Title          string `json:"title" validate:"required,min=2,max=255"`
	Description    string `json:"description" validate:"required,min=10"`
	Location       string `json:"location" validate:"max=255"`
	EmploymentType string `json:"employment_type" validate:"required,oneof=full_time part_time contract internship freelance"`
	SalaryMin      *uint  `json:"salary_min" validate:"omitempty"`
	SalaryMax      *uint  `json:"salary_max" validate:"omitempty"`
	Status         string `json:"status" validate:"omitempty,oneof=open closed draft"`
}

type UpdateJobRequest struct {
	Title          string `json:"title" validate:"omitempty,min=2,max=255"`
	Description    string `json:"description" validate:"omitempty,min=10"`
	Location       string `json:"location" validate:"omitempty,max=255"`
	EmploymentType string `json:"employment_type" validate:"omitempty,oneof=full_time part_time contract internship freelance"`
	SalaryMin      *uint  `json:"salary_min" validate:"omitempty"`
	SalaryMax      *uint  `json:"salary_max" validate:"omitempty"`
	Status         string `json:"status" validate:"omitempty,oneof=open closed draft"`
}

type JobResponse struct {
	ID             uint             `json:"id"`
	CompanyID      uint             `json:"company_id"`
	Company        *CompanyResponse `json:"company,omitempty"`
	Title          string           `json:"title"`
	Description    string           `json:"description"`
	Location       string           `json:"location"`
	EmploymentType string           `json:"employment_type"`
	SalaryMin      *uint            `json:"salary_min"`
	SalaryMax      *uint            `json:"salary_max"`
	Status         string           `json:"status"`
	CreatedAt      string           `json:"created_at"`
	UpdatedAt      string           `json:"updated_at"`
}

type JobFilter struct {
	Search         string
	Status         string
	EmploymentType string
	CompanyID      uint
	Location       string
}
