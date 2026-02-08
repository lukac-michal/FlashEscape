package model

// Idea represents a user-saved note or idea in the Ideas Hub.
type Idea struct {
	BaseModel
	UserID       string `json:"userId" db:"user_id"`
	Text         string `json:"text" db:"text"`
	IsScratchpad bool   `json:"isScratchpad" db:"is_scratchpad"` // Differentiate scratchpad vs maybe saved AI ideas?
	// Could add tags or link to GeneratedContent if it's a saved AI idea
} 