package model

import "time"

// BaseModel includes common fields for database models.
// We might use UUIDs later, but string is flexible for now.
type BaseModel struct {
	ID        string    `json:"id" db:"id"` // Example db tag for sqlx/pgx
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
} 