package service

import (
	"context"
	"fmt"
	"log/slog" // Import slog

	"google.golang.org/genai"
)

// GeminiService provides methods for interacting with the Gemini API.
type GeminiService struct {
	apiKey    string
	modelName string
	logger    *slog.Logger // Add logger field
}

// NewGeminiService creates a new GeminiService.
// modelName should be the specific Gemini model to use for image generation.
func NewGeminiService(apiKey, modelName string, logger *slog.Logger) *GeminiService {
	if apiKey == "" {
		logger.Warn("GeminiService created without API key.")
	}
	if modelName == "" {
		logger.Warn("GeminiService created without model name.")
		// Provide a default maybe?
		// modelName = "gemini-2.0-flash-exp-image-generation"
	}
	return &GeminiService{
		apiKey:    apiKey,
		modelName: modelName,
		logger:    logger.With(slog.String("service", "GeminiService")), // Add service context
	}
}

// GenerateImage generates an image based on the provided prompt.
func (s *GeminiService) GenerateImage(ctx context.Context, prompt string) ([]byte, string, error) {
	// Use logger for errors
	if s.apiKey == "" {
		s.logger.Error("API key is not configured")
		return nil, "", fmt.Errorf("Gemini API key is not configured")
	}
	if s.modelName == "" {
		s.logger.Error("Model name is not configured")
		return nil, "", fmt.Errorf("Gemini model name is not configured")
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: s.apiKey,
	})
	if err != nil {
		s.logger.Error("Failed to create Gemini client", slog.Any("error", err))
		return nil, "", fmt.Errorf("failed to create Gemini client: %w", err)
	}
	// No client.Close() method exists on genai.Client as of current SDK versions

	config := &genai.GenerateContentConfig{
		ResponseModalities: []string{"IMAGE"}, // Request only image output
	}

	// Log request details (avoid logging full prompt if sensitive)
	s.logger.Info("Sending request to Gemini model",
		slog.String("model", s.modelName),
		slog.Int("prompt_length", len(prompt))) // Log length instead of content

	result, err := client.Models.GenerateContent(
		ctx,
		s.modelName,
		genai.Text(prompt),
		config,
	)
	if err != nil {
		s.logger.Error("Error generating content via Gemini", slog.Any("error", err))
		return nil, "", fmt.Errorf("failed to generate content: %w", err)
	}

	// Extract image data and mime type
	var imageBytes []byte
	mimeType := "image/png" // Default
	if result != nil && len(result.Candidates) > 0 && result.Candidates[0].Content != nil {
		for _, part := range result.Candidates[0].Content.Parts {
			if part.InlineData != nil {
				imageBytes = part.InlineData.Data
				if part.InlineData.MIMEType != "" {
					mimeType = part.InlineData.MIMEType
				}
				break // Found the image data
			}
		}
	}

	if len(imageBytes) == 0 {
		s.logger.Error("No image data found in Gemini response")
		return nil, "", fmt.Errorf("no image data returned from Gemini")
	}

	s.logger.Info("Successfully received image data",
		slog.String("mime_type", mimeType),
		slog.Int("bytes", len(imageBytes)))
	return imageBytes, mimeType, nil
}
