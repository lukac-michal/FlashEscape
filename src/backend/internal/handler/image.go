package handler

import (
	"encoding/json"
	"fmt"
	"log/slog" // Import slog
	"net/http"

	"github.com/your-username/social-scheduler/internal/model" // Adjust import path based on go.mod
	"github.com/your-username/social-scheduler/internal/service"
)

// ImageHandler handles HTTP requests related to image generation.
type ImageHandler struct {
	geminiSvc *service.GeminiService
	logger    *slog.Logger // Add logger field
}

// NewImageHandler creates a new ImageHandler.
func NewImageHandler(svc *service.GeminiService, logger *slog.Logger) *ImageHandler {
	if svc == nil {
		// Use logger if available, fallback to log.Fatal if needed early
		if logger != nil {
			logger.Error("GeminiService cannot be nil for ImageHandler")
		}
		panic("GeminiService cannot be nil for ImageHandler") // Panic better than log.Fatal here
	}
	return &ImageHandler{
		geminiSvc: svc,
		logger:    logger.With(slog.String("handler", "ImageHandler")), // Add handler context
	}
}

// HandleGenerateImage handles POST requests to generate an image.
func (h *ImageHandler) HandleGenerateImage(w http.ResponseWriter, r *http.Request) {
	// Add request ID or other context if using middleware later
	ctxLogger := h.logger

	if r.Method != http.MethodPost {
		ctxLogger.Warn("Method not allowed", slog.String("method", r.Method))
		http.Error(w, "Only POST method is allowed", http.StatusMethodNotAllowed)
		return
	}

	var reqBody model.ImageRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		ctxLogger.Error("Failed to decode request body", slog.Any("error", err))
		http.Error(w, fmt.Sprintf("Error decoding request body: %v", err), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if reqBody.Prompt == "" {
		ctxLogger.Warn("Received empty prompt")
		http.Error(w, "Prompt cannot be empty", http.StatusBadRequest)
		return
	}

	// Avoid logging full prompt if sensitive
	ctxLogger.Info("Handler received image generation request", slog.Int("prompt_length", len(reqBody.Prompt)))

	imageBytes, mimeType, err := h.geminiSvc.GenerateImage(r.Context(), reqBody.Prompt)
	if err != nil {
		ctxLogger.Error("Error from Gemini service", slog.Any("error", err))
		http.Error(w, fmt.Sprintf("Failed to generate image: %v", err), http.StatusInternalServerError)
		return
	}

	// This check might be redundant if service returns error, but keep for safety
	if len(imageBytes) == 0 {
		ctxLogger.Error("Service returned zero bytes for image.")
		http.Error(w, "Service returned no image data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", mimeType)
	_, err = w.Write(imageBytes)
	if err != nil {
		ctxLogger.Error("Error writing image response to client", slog.Any("error", err))
	} else {
		ctxLogger.Info("Handler successfully returned generated image", slog.String("mime_type", mimeType), slog.Int("bytes", len(imageBytes)))
	}
}

// HealthCheck handler (Example)
func (h *ImageHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	h.logger.Debug("Health check endpoint hit") // Use Debug level
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Image Handler OK")
}
