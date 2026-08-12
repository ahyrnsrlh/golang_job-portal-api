package model

import (
	"time"
)

// Role type for user roles — using a custom string type improves type safety.
// Instead of passing raw strings like "admin" or "user" everywhere (which are
// easy to typo), you use the typed constants below. The compiler will catch
// type mismatches.
//
// Laravel equivalent: you'd use an enum cast or a constants class.
// Go equivalent: a custom type + const block.
type UserRole string

const (
	RoleUser  UserRole = "user"
	RoleAdmin UserRole = "admin"
)

// User represents the users table.
//
// Go concept: Embedding gorm.Model is similar to adding $timestamps = true and
// using an auto-incrementing primary key in Laravel. It gives you:
//   - ID        uint (primary key, auto-increment)
//   - CreatedAt time.Time
//   - UpdatedAt time.Time
//   - DeletedAt gorm.DeletedAt (soft delete support)
//
// Struct tags explained:
//   - `gorm:"..."` → GORM configuration for this field
//   - `json:"..."` → JSON serialization key
//   - `json:"-"`   → NEVER include this field in JSON output (critical for passwords!)
//
// Why not embed gorm.Model directly for all models?
// We use gorm.Model for simplicity here. Later, if you need UUIDs as primary
// keys, you'd define your own base model struct.
type User struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"type:varchar(255);not null" json:"name"`
	Email     string    `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"type:varchar(255);not null" json:"-"` // NEVER expose in JSON
	Role      UserRole  `gorm:"type:enum('user','admin');default:'user';not null" json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Associations — GORM uses field naming conventions to detect relationships.
	// This field is not stored in the DB; it's populated by GORM's Preload().
	// Laravel equivalent: $user->applications (via hasMany in the model).
	Applications []Application `gorm:"foreignKey:UserID" json:"applications,omitempty"`
}
