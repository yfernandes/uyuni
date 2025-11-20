package config

import (
	"context"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Loader handles reading and parsing YAML configuration files
type Loader struct {
	// TODO: Add validation options, strict mode, etc.
}

// NewLoader creates a new configuration loader
func NewLoader() *Loader {
	return &Loader{}
}

// Load reads a YAML file and unmarshals it into a Config struct
func (l *Loader) Load(ctx context.Context, path string) (*Config, error) {
	// TODO: Implement YAML loading
	// 1. Read file
	// 2. Unmarshal YAML
	// 3. Validate against schema
	// 4. Return Config or error

	return nil, fmt.Errorf("not implemented")
}

// LoadFromReader loads configuration from an io.Reader
func (l *Loader) LoadFromReader(ctx context.Context, reader interface{}) (*Config, error) {
	// TODO: Implement loading from reader
	return nil, fmt.Errorf("not implemented")
}

// Validate checks if a Config is valid according to the spec
func (l *Loader) Validate(cfg *Config) error {
	// TODO: Implement validation logic
	// - Check required fields
	// - Validate date formats (YYYY-MM)
	// - Validate currency codes
	// - Check references (account IDs, event IDs, etc.)
	// - Ensure no circular dependencies
	return fmt.Errorf("not implemented")
}

// placeholder to avoid unused import error during scaffolding
var _ = os.ErrNotExist
var _ = yaml.Marshal
