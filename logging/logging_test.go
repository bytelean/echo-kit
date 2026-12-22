package logging

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestNewWritesFilteredJSON verifies that the logger writes only enabled levels.
func TestNewWritesFilteredJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "app.log")
	logger, closeLog, err := New(Config{
		Enabled:       true,
		Path:          path,
		Level:         "warn",
		RetentionDays: 7,
	})
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("filtered message")
	logger.Warn("written message")
	if err := closeLog(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte(`"level":"WARN","msg":"written message"`)) ||
		bytes.Contains(data, []byte("filtered message")) {
		t.Fatalf("unexpected log output: %s", data)
	}
}

// TestNewDisabled verifies that logging can be disabled without creating a file.
func TestNewDisabled(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	logger, closeLog, err := New(Config{Path: path})
	if err != nil {
		t.Fatal(err)
	}
	logger.Error("discarded message")
	if err := closeLog(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected no log file, got %v", err)
	}
}

// TestNewRejectsInvalidConfig verifies that invalid settings fail during initialization.
func TestNewRejectsInvalidConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	for _, cfg := range []Config{
		{Enabled: true},
		{Enabled: true, Path: dir},
		{Enabled: true, Path: path, Level: "invalid"},
		{Enabled: true, Path: path, RetentionDays: -1},
	} {
		if _, _, err := New(cfg); err == nil {
			t.Errorf("expected an error for %+v", cfg)
		}
	}
}
