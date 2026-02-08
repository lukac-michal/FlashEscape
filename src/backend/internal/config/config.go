package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds application configuration values
type Config struct {
	GeminiAPIKey           string
	ServerPort             string
	LogDirectory           string // Directory for log files
	LogFilename            string // Base filename without extension
	LogRotationTimeMinutes int    // Rotation interval
	LogMaxAgeDays          int    // How long to keep old logs
}

// LoadConfig loads configuration from environment variables
// Pass logger for consistent logging
func LoadConfig(logger *slog.Logger) (*Config, error) {
	err := godotenv.Load()
	if err != nil && !os.IsNotExist(err) { // Log error only if it's not "file not found"
		logger.Warn("Error loading .env file", slog.Any("error", err))
	} else if err == nil {
		logger.Info("Loaded configuration from .env file")
	} else {
		logger.Info("No .env file found, loading config from environment only.")
	}

	rotationTimeStr := getEnv("LOG_ROTATION_MINUTES", "10") // Default to 10 minutes
	rotationTime, err := strconv.Atoi(rotationTimeStr)
	if err != nil {
		logger.Warn("Invalid LOG_ROTATION_MINUTES value, defaulting to 10", slog.String("value", rotationTimeStr))
		rotationTime = 10
	}

	maxAgeStr := getEnv("LOG_MAX_AGE_DAYS", "7") // Default to 7 days
	maxAge, err := strconv.Atoi(maxAgeStr)
	if err != nil {
		logger.Warn("Invalid LOG_MAX_AGE_DAYS value, defaulting to 7", slog.String("value", maxAgeStr))
		maxAge = 7
	}

	cfg := &Config{
		GeminiAPIKey: os.Getenv("GEMINI_API_KEY"),
		ServerPort:   getEnv("SERVER_PORT", "8080"),
		LogDirectory: getEnv("LOG_DIRECTORY", "logs"),
		// Ensure LogFilename does not contain extension here for pattern generation
		LogFilename:            strings.TrimSuffix(getEnv("LOG_FILENAME", "app"), ".log"), // Default base 'app'
		LogRotationTimeMinutes: rotationTime,
		LogMaxAgeDays:          maxAge,
	}

	if cfg.GeminiAPIKey == "" {
		// This is now handled as a fatal error in main.go after LoadConfig returns
		logger.Warn("GEMINI_API_KEY environment variable not set.")
		// Optionally return an error if needed here:
		// return nil, fmt.Errorf("GEMINI_API_KEY environment variable not set")
	}

	return cfg, nil // Return nil error even if key is missing, check in main
}

// Helper function to get environment variable or return default
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// GetLogFilePathPattern constructs the full log file path pattern for rotated files
func (c *Config) GetLogFilePathPattern() string {
	// Pattern for rotated files (e.g., logs/app.%Y%m%d%H%M.log)
	return filepath.Join(c.LogDirectory, c.LogFilename+".%Y%m%d%H%M.log")
}

// GetLogLinkPath constructs the path for the symlink to the current log
func (c *Config) GetLogLinkPath() string {
	// e.g., logs/app.log
	return filepath.Join(c.LogDirectory, c.LogFilename+".log")
}
