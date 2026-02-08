package model

import "time"

// ScheduledPost represents a piece of content scheduled for publication.
type ScheduledPost struct {
	BaseModel
	UserID          string         `json:"userId" db:"user_id"`
	SocialAccountID string         `json:"socialAccountId" db:"social_account_id"`
	ContentText     string         `json:"contentText" db:"content_text"`         // Title, description, etc.
	MediaURL        string         `json:"mediaUrl" db:"media_url"`             // Link to the final video/image to be posted
	GeneratedContentID *string     `json:"generatedContentId" db:"generated_content_id"` // Link back to generated content if applicable
	Status          PostStatus     `json:"status" db:"status"`
	ScheduledAt     time.Time      `json:"scheduledAt" db:"scheduled_at"`
	PublishedAt     *time.Time     `json:"publishedAt" db:"published_at"` // Pointer allows null
	FailureReason   *string        `json:"failureReason" db:"failure_reason"` // Pointer allows null
} 