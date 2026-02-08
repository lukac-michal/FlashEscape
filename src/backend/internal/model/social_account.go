package model

import "time"

// SocialAccount represents a user's connected account for a specific platform.
type SocialAccount struct {
	BaseModel
	UserID       string     `json:"userId" db:"user_id"`
	Platform     Platform   `json:"platform" db:"platform"`
	AccountName  string     `json:"accountName" db:"account_name"` // e.g., YouTube channel name, TikTok handle
	AccessToken  string     `json:"-" db:"access_token"`           // Sensitive, don't expose
	RefreshToken string     `json:"-" db:"refresh_token"`          // Sensitive, don't expose
	Scope        string     `json:"-" db:"scope"`                  // Permissions granted
	ExpiresAt    *time.Time `json:"-" db:"expires_at"`             // When the access token expires
	// Add fields for specific platform IDs if needed
} 