package model

import "time"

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

type Application struct {
	ID         uint              `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint              `gorm:"not null;uniqueIndex:idx_user_job" json:"user_id"`
	JobID      uint              `gorm:"not null;uniqueIndex:idx_user_job" json:"job_id"`
	Status     ApplicationStatus `gorm:"type:enum('applied','screening','interview','offer','hired','rejected','withdrawn');default:'applied';not null" json:"status"`
	AppliedAt  time.Time         `gorm:"not null" json:"applied_at"`
	Notes      string            `gorm:"type:text" json:"notes"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
	User       User              `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Job        Job               `gorm:"foreignKey:JobID" json:"job,omitempty"`
	Interviews []Interview       `gorm:"foreignKey:ApplicationID" json:"interviews,omitempty"`
}
