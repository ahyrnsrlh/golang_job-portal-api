package model

import "time"

// ApplicationStatus represents the lifecycle of a job application.
type ApplicationStatus string

const (
	ApplicationStatusApplied   ApplicationStatus = "applied"
	ApplicationStatusScreening ApplicationStatus = "screening"
	ApplicationStatusInterview ApplicationStatus = "interview"
	ApplicationStatusOffer     ApplicationStatus = "offer"
	ApplicationStatusHired     ApplicationStatus = "hired"
	ApplicationStatusRejected  ApplicationStatus = "rejected"
	ApplicationStatusWithdrawn ApplicationStatus = "withdrawn"
)

// Application represents the applications table.
// It is the pivot/junction between a User and a Job, but with extra data
// (notes, status, applied_at) — so it's a full model, not just a pivot table.
//
// Business rule enforced at the DB level:
// The unique composite index on (user_id, job_id) ensures a user cannot
// apply to the same job twice at the database level, even if the service
// layer check somehow fails. Defense in depth.
//
// Go concept: `gorm:"uniqueIndex:idx_user_job"` — this creates a named
// composite unique index spanning both user_id and job_id columns.
type Application struct {
	ID        uint              `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint              `gorm:"not null;uniqueIndex:idx_user_job" json:"user_id"`
	JobID     uint              `gorm:"not null;uniqueIndex:idx_user_job" json:"job_id"`
	Status    ApplicationStatus `gorm:"type:enum('applied','screening','interview','offer','hired','rejected','withdrawn');default:'applied';not null" json:"status"`
	AppliedAt time.Time         `gorm:"not null" json:"applied_at"`
	Notes     string            `gorm:"type:text" json:"notes"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`

	// Belongs to User
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`

	// Belongs to Job (which itself belongs to a Company)
	Job Job `gorm:"foreignKey:JobID" json:"job,omitempty"`

	// Has many Interviews
	Interviews []Interview `gorm:"foreignKey:ApplicationID" json:"interviews,omitempty"`
}
