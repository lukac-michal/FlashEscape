package model

// ImageRequest defines the structure for the image generation API request body
type ImageRequest struct {
	Prompt string `json:"prompt"`
}
