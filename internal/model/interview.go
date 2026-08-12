package model

import "time"

// InterviewType represents how the interview is conducted.
type InterviewType string

const (
	InterviewTypeOnline  InterviewType = "online"
	InterviewTypeOffline InterviewType = "offline"
)

// InterviewStatus represents the current state of a scheduled interview.
type InterviewStatus string

const (
	InterviewStatusScheduled InterviewStatus = "scheduled"
	InterviewStatusCompleted InterviewStatus = "completed"
	InterviewStatusCancelled InterviewStatus = "cancelled"
)

// Interview represents the interviews table.
// An interview always belongs to an Application.
// If the Application is deleted, its interviews should also be cleaned up
// (enforced via ON DELETE CASCADE in the migration or GORM's constraint tag).
type Interview struct {
	ID            uint            `gorm:"primaryKey;autoIncrement" json:"id"`
	ApplicationID uint            `gorm:"not null;index" json:"application_id"`
	ScheduledAt   time.Time       `gorm:"not null" json:"scheduled_at"`
	Type          InterviewType   `gorm:"type:enum('online','offline');not null" json:"type"`
	Location      string          `gorm:"type:varchar(255)" json:"location"`
	Notes         string          `gorm:"type:text" json:"notes"`
	Status        InterviewStatus `gorm:"type:enum('scheduled','completed','cancelled');default:'scheduled';not null" json:"status"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`

	// Belongs to Application
	// constraint:OnDelete:CASCADE → deleting an application deletes its interviews
	Application Application `gorm:"foreignKey:ApplicationID;constraint:OnDelete:CASCADE" json:"application,omitempty"`
}
