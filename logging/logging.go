// Package logging creates structured file loggers with rotation.
package logging

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"gopkg.in/natefinch/lumberjack.v2"
)

// Config controls whether and where logs are written.
type Config struct {
	Enabled       bool
	Path          string
	Level         string // Empty uses INFO.
	RetentionDays int    // Zero keeps rotated files indefinitely.
}

// New creates a JSON logger and returns a function to close its log file.
// A disabled logger discards messages and does not open a file.
func New(cfg Config) (*slog.Logger, func() error, error) {
	if !cfg.Enabled {
		return slog.New(slog.DiscardHandler), func() error { return nil }, nil
	}

	if strings.TrimSpace(cfg.Path) == "" {
		return nil, nil, fmt.Errorf("log file path is required")
	}
	if cfg.RetentionDays < 0 {
		return nil, nil, fmt.Errorf("log retention days must be non-negative")
	}

	level := slog.LevelInfo
	if value := strings.TrimSpace(cfg.Level); value != "" {
		if err := level.UnmarshalText([]byte(value)); err != nil {
			return nil, nil, fmt.Errorf("invalid log level: %w", err)
		}
	}

	info, err := os.Stat(cfg.Path)
	if err != nil && !os.IsNotExist(err) {
		return nil, nil, fmt.Errorf("inspect log file: %w", err)
	}
	if info != nil && !info.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("log path is not a regular file: %q", cfg.Path)
	}

	file := &lumberjack.Logger{
		Filename: cfg.Path,
		MaxAge:   cfg.RetentionDays,
	}
	if _, err := file.Write(nil); err != nil {
		_ = file.Close()
		return nil, nil, fmt.Errorf("open log file: %w", err)
	}

	logger := slog.New(slog.NewJSONHandler(file, &slog.HandlerOptions{Level: level}))
	return logger, file.Close, nil
}
