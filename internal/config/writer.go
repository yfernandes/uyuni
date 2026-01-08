package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Save writes a Config to a YAML file atomically.
// It uses atomic write (temp file + rename) to ensure the original file
// is not corrupted if the write fails partway through.
func Save(cfg *Config, path string) error {
	// Marshal config to YAML
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Get original file permissions (default to 0644 if file doesn't exist)
	var perm os.FileMode = 0644
	if info, err := os.Stat(path); err == nil {
		perm = info.Mode().Perm()
	}

	// Write to temporary file first
	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, perm); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	// Atomically rename temp file to target file
	if err := os.Rename(tmpPath, path); err != nil {
		// Clean up temp file on failure
		os.Remove(tmpPath)
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	return nil
}
