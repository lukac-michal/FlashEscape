package repository

import (
	"context"

	"github.com/your-username/social-scheduler/internal/model" // Adjust import path
)

// Using type aliases for clarity, assuming UUIDs for IDs eventually
type UserID string
type SocialAccountID string
type ScheduledPostID string
type GeneratedContentID string
type IdeaID string

// Common filters/options might be defined here or passed as structs
type ListOptions struct {
	Limit  int
	Offset int
	// Add other filter fields like Status, UserID etc. as needed
}

// UserRepository defines operations for user data.
type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id UserID) (*model.User, error)
	GetByGoogleID(ctx context.Context, googleID string) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
	// Delete might not be common for users, maybe Deactivate?
}

// SocialAccountRepository defines operations for connected social accounts.
type SocialAccountRepository interface {
	Create(ctx context.Context, account *model.SocialAccount) error
	GetByID(ctx context.Context, id SocialAccountID) (*model.SocialAccount, error)
	ListByUserID(ctx context.Context, userID UserID, opts ListOptions) ([]*model.SocialAccount, error)
	Update(ctx context.Context, account *model.SocialAccount) error
	Delete(ctx context.Context, id SocialAccountID) error
}

// ScheduledPostRepository defines operations for scheduled posts.
type ScheduledPostRepository interface {
	Create(ctx context.Context, post *model.ScheduledPost) error
	GetByID(ctx context.Context, id ScheduledPostID) (*model.ScheduledPost, error)
	ListByUserID(ctx context.Context, userID UserID, opts ListOptions) ([]*model.ScheduledPost, error)
	ListByStatus(ctx context.Context, status model.PostStatus, opts ListOptions) ([]*model.ScheduledPost, error)
	Update(ctx context.Context, post *model.ScheduledPost) error
	Delete(ctx context.Context, id ScheduledPostID) error
}

// GeneratedContentRepository defines operations for AI-generated images/videos/ideas.
type GeneratedContentRepository interface {
	Create(ctx context.Context, content *model.GeneratedContent) error
	GetByID(ctx context.Context, id GeneratedContentID) (*model.GeneratedContent, error)
	ListByUserID(ctx context.Context, userID UserID, contentType model.ContentType, opts ListOptions) ([]*model.GeneratedContent, error)
	Update(ctx context.Context, content *model.GeneratedContent) error // e.g., update status or add ResultURL
	Delete(ctx context.Context, id GeneratedContentID) error           // Maybe for cleanup
}

// IdeaRepository defines operations for user ideas (scratchpad).
type IdeaRepository interface {
	Create(ctx context.Context, idea *model.Idea) error
	GetByID(ctx context.Context, id IdeaID) (*model.Idea, error)
	ListByUserID(ctx context.Context, userID UserID, opts ListOptions) ([]*model.Idea, error)
	Update(ctx context.Context, idea *model.Idea) error
	Delete(ctx context.Context, id IdeaID) error
}

// Add other repository interfaces as needed (e.g., SettingsRepository)
