package model

import "time"

type EmploymentType string

const (
	EmploymentFullTime   EmploymentType = "full_time"
	EmploymentPartTime   EmploymentType = "part_time"
	EmploymentContract   EmploymentType = "contract"
	EmploymentInternship EmploymentType = "internship"
	EmploymentFreelance  EmploymentType = "freelance"
)

type JobStatus string

const (
	JobStatusOpen   JobStatus = "open"
	JobStatusClosed JobStatus = "closed"
	JobStatusDraft  JobStatus = "draft"
)

type Job struct {
	ID             uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	CompanyID      uint           `gorm:"not null;index" json:"company_id"`
	Title          string         `gorm:"type:varchar(255);not null" json:"title"`
	Description    string         `gorm:"type:text;not null" json:"description"`
	Location       string         `gorm:"type:varchar(255)" json:"location"`
	EmploymentType EmploymentType `gorm:"type:enum('full_time','part_time','contract','internship','freelance');not null" json:"employment_type"`
	SalaryMin      *uint          `gorm:"type:int unsigned" json:"salary_min"`
	SalaryMax      *uint          `gorm:"type:int unsigned" json:"salary_max"`
	Status         JobStatus      `gorm:"type:enum('open','closed','draft');default:'draft';not null" json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	Company        Company        `gorm:"foreignKey:CompanyID" json:"company,omitempty"`
	Applications   []Application  `gorm:"foreignKey:JobID" json:"applications,omitempty"`
}
