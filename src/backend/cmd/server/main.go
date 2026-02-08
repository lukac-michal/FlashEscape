package main

import (
	"fmt"
	"io" // Import io for MultiWriter
	"log/slog"
	"net/http"
	"os"
	"path/filepath" // Import filepath
	"time"          // Import time

	// Add the missing import here
	rotatelogs "github.com/lestrrat-go/file-rotatelogs"

	// Import internal packages using the go.mod module path
	"github.com/your-username/social-scheduler/internal/config"
	"github.com/your-username/social-scheduler/internal/handler"
	"github.com/your-username/social-scheduler/internal/router"
	"github.com/your-username/social-scheduler/internal/service"
)

func main() {
	// --- Temp Logger for Config Loading ---
	tempLogger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// 1. Load Configuration (using temp logger)
	cfg, err := config.LoadConfig(tempLogger)
	if err != nil {
		tempLogger.Error("Failed to load initial configuration", slog.Any("error", err))
		os.Exit(1)
	}

	// --- Setup Final Logger ---
	logFilePathPattern := cfg.GetLogFilePathPattern() // Get the pattern like logs/app.%Y%m%d%H%M.log
	logLinkPath := cfg.GetLogLinkPath()               // Get the link path like logs/app.log
	logDir := filepath.Dir(logLinkPath)               // Get directory from link path

	absLogDir, _ := filepath.Abs(logDir)
	tempLogger.Info("Attempting to ensure log directory exists", slog.String("relative_path", logDir), slog.String("absolute_path", absLogDir))

	// Ensure log directory exists
	if err := os.MkdirAll(logDir, 0755); err != nil {
		tempLogger.Error("Failed to create log directory", slog.String("path", absLogDir), slog.Any("error", err))
		os.Exit(1)
	}
	tempLogger.Info("Log directory checked/created", slog.String("path", absLogDir))

	// Configure file-rotatelogs
	logWriter, err := rotatelogs.New(
		logFilePathPattern, // Use the pattern directly
		rotatelogs.WithLinkName(logLinkPath),
		rotatelogs.WithRotationTime(time.Duration(cfg.LogRotationTimeMinutes)*time.Minute),
		rotatelogs.WithMaxAge(time.Duration(cfg.LogMaxAgeDays)*24*time.Hour),
	)

	if err != nil {
		tempLogger.Error("Failed to initialize log rotation", slog.Any("error", err))
		os.Exit(1)
	}

	// Log to both file and console
	multiWriter := io.MultiWriter(os.Stdout, logWriter)
	logger := slog.New(slog.NewJSONHandler(multiWriter, nil)) // Log JSON to both
	// OR: Log only to file in production:
	// logger := slog.New(slog.NewJSONHandler(logWriter, nil))

	slog.SetDefault(logger) // Set the final logger as default

	logger.Info("Logger initialized", slog.String("log_link", logLinkPath), slog.Int("rotation_minutes", cfg.LogRotationTimeMinutes))

	// Continue with application setup using the final logger...
	if cfg.GeminiAPIKey == "" {
		logger.Error("GEMINI_API_KEY is not configured. Server cannot start.")
		os.Exit(1)
	}
	logger.Info("Configuration loaded successfully")

	// Initialize Services (pass final logger)
	geminiModel := "gemini-2.0-flash-exp-image-generation"
	geminiSvc := service.NewGeminiService(cfg.GeminiAPIKey, geminiModel, logger)
	logger.Info("Services initialized", slog.String("gemini_model", geminiModel))

	// Initialize Handlers (pass final logger)
	imageHandler := handler.NewImageHandler(geminiSvc, logger)
	logger.Info("Handlers initialized")

	// Initialize Router
	appRouter := router.NewRouter(imageHandler)
	logger.Info("Router initialized")

	// Start Server
	serverAddr := fmt.Sprintf(":%s", cfg.ServerPort)
	logger.Info("Starting server", slog.String("address", serverAddr))

	srv := &http.Server{
		Addr:    serverAddr,
		Handler: appRouter,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		// Use the final logger here as well
		logger.Error("Server failed to start", slog.String("address", serverAddr), slog.Any("error", err))
		os.Exit(1) // Ensure exit on fatal error
	}

	logger.Info("Server stopped gracefully")
}
