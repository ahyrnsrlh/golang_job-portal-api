package model

import "time"

// Company represents the companies table.
// A company has many Jobs.
type Company struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"type:varchar(255);not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Website     string    `gorm:"type:varchar(255)" json:"website"`
	Location    string    `gorm:"type:varchar(255)" json:"location"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// One company has many jobs.
	Jobs []Job `gorm:"foreignKey:CompanyID" json:"jobs,omitempty"`
}
