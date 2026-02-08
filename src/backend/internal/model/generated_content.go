package model

// GeneratedContent represents content created via AI (image, video, idea).
type GeneratedContent struct {
	BaseModel
	UserID       string      `json:"userId" db:"user_id"`
	ContentType  ContentType `json:"contentType" db:"content_type"`
	Prompt       string      `json:"prompt" db:"prompt"`
	// SourceContentID could link source images used for video generation, etc.
	// SourceContentID *string `json:"sourceContentId" db:"source_content_id"`
	ResultURL      string      `json:"resultUrl" db:"result_url"` // URL/path to the generated file (image/video)
	// ResultData could store generated text ideas directly
	// ResultData string `json:"resultData" db:"result_data"`
	// Add fields for generation parameters if needed (model used, seed, etc.)
} 