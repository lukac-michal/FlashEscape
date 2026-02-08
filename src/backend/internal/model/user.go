package model

import "time"

// User represents an application user, potentially linked via Google OAuth.
type User struct {
	BaseModel
	GoogleID    string     `json:"-" db:"google_id"` // Don't expose in standard JSON
	Email       string     `json:"email" db:"email"`
	Name        string     `json:"name" db:"name"`
	LastLoginAt *time.Time `json:"-" db:"last_login_at"` // Pointer allows null
	IsActive    bool       `json:"-" db:"is_active"`
	// Add other fields like profile picture URL, etc.
} 