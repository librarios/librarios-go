package xlog

import (
	"log/slog"
	"os"
)

// NewJSONLogger creates and returns a new slog.Logger instance
// configured to output logs in JSON format. The log level can
// be customized by providing it as a parameter.
//
// Parameters:
//   - logLevel (slog.Level): The logging level to set for the logger.
//
// Returns:
//   - *slog.Logger: A logger instance configured with a JSON handler.
//
// Example:
//
//	logger := NewJSONLogger(slog.LevelInfo)
//	logger.Info("Application started")
func NewJSONLogger(logLevel slog.Level) *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})

	return slog.New(handler)
}

// NewTextLogger creates and returns a new slog.Logger instance
// configured to output logs in a plain text format. The log level
// can be customized by providing it as a parameter.
//
// Parameters:
//   - logLevel (slog.Level): The logging level to set for the logger.
//
// Returns:
//   - *slog.Logger: A logger instance configured with a text handler.
//
// Example:
//
//	logger := NewTextLogger(slog.LevelDebug)
//	logger.Debug("Debugging application")
func NewTextLogger(logLevel slog.Level) *slog.Logger {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})
	return slog.New(handler)
}
