package router

import (
	"net/http"

	"github.com/your-username/social-scheduler/internal/handler"
)

// NewRouter creates a new HTTP request multiplexer with configured routes.
func NewRouter(imageHandler *handler.ImageHandler) *http.ServeMux {
	mux := http.NewServeMux()

	// Simple root handler (optional, can be removed)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" { // Basic check to prevent catching all paths
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Backend Server Running"))
	})

	// Health check endpoint (good practice)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// API routes
	apiMux := http.NewServeMux()
	apiMux.HandleFunc("/generate/image", imageHandler.HandleGenerateImage) // POST
	// Add other API handlers here
	// Example: apiMux.HandleFunc("/ideas/generate", ideasHandler.HandleGenerateIdea)

	// Mount the API sub-router under /api/
	mux.Handle("/api/", http.StripPrefix("/api", apiMux))

	return mux
}
