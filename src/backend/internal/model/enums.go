package model

// Platform represents social media platforms.
type Platform string

const (
	PlatformYouTube   Platform = "YOUTUBE"
	PlatformTikTok    Platform = "TIKTOK"
	PlatformInstagram Platform = "INSTAGRAM"
	// Add other platforms
)

// PostStatus represents the status of a scheduled post.
type PostStatus string

const (
	StatusPending   PostStatus = "PENDING"
	StatusPublished PostStatus = "PUBLISHED"
	StatusFailed    PostStatus = "FAILED"
	StatusDraft     PostStatus = "DRAFT" // Maybe useful
)

// ContentType represents the type of generated content.
type ContentType string

const (
	TypeImage ContentType = "IMAGE"
	TypeVideo ContentType = "VIDEO"
	TypeIdea  ContentType = "IDEA" // For AI-generated ideas stored
)
