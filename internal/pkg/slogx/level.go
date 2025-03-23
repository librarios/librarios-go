package slogx

import (
	"log/slog"
	"os"
	"strings"
)

// GetLogLevelFromEnv retrieves the log level from the environment variable
// specified by `envName`. It reads the value of the environment variable,
// converts it to lowercase, and maps it to one of the `slog.Level` constants.
// Supported log levels are:
//   - "debug" -> slog.LevelDebug
//   - "info"  -> slog.LevelInfo
//   - "warn"  -> slog.LevelWarn
//   - "error" -> slog.LevelError
//
// If the environment variable is not set or contains an unsupported value,
// the default log level `slog.LevelInfo` is returned.
//
// Parameters:
//   - envName: The name of the environment variable to read the log level from.
//
// Returns:
//   - slog.Level: The corresponding log level or the default log level.
func GetLogLevelFromEnv(envName string) slog.Level {
	levelStr := os.Getenv(envName)
	switch strings.ToLower(levelStr) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
