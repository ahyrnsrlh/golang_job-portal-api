package model

import "time"

// EmploymentType represents valid employment types for a job posting.
type EmploymentType string

const (
	EmploymentFullTime   EmploymentType = "full_time"
	EmploymentPartTime   EmploymentType = "part_time"
	EmploymentContract   EmploymentType = "contract"
	EmploymentInternship EmploymentType = "internship"
	EmploymentFreelance  EmploymentType = "freelance"
)

// JobStatus represents the lifecycle state of a job posting.
type JobStatus string

const (
	JobStatusOpen   JobStatus = "open"
	JobStatusClosed JobStatus = "closed"
	JobStatusDraft  JobStatus = "draft"
)

// Job represents the jobs table.
//
// Go concept: Pointer types vs value types in structs.
// SalaryMin and SalaryMax are *uint (pointer to uint) rather than uint.
// This allows them to be NULL in the database and nil in Go.
// A plain uint would always have a zero value (0) which is ambiguous:
// does 0 mean "no salary defined" or "salary is literally 0"?
// Using *uint makes the "not set" case explicit.
//
// Laravel equivalent: nullable() in migrations + null check in code.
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

	// Belongs to Company — GORM will join on companies.id = jobs.company_id
	Company Company `gorm:"foreignKey:CompanyID" json:"company,omitempty"`

	// Has many Applications
	Applications []Application `gorm:"foreignKey:JobID" json:"applications,omitempty"`
}
