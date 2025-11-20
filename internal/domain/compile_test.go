package domain

import (
	"testing"

	"github.com/yagofernandes/yamlang/internal/config"
)

func TestCompilerCompile(t *testing.T) {
	// TODO: Implement test
	// Test compilation from Config to Model
	t.Skip("not implemented")
}

func TestFlattenExpenses(t *testing.T) {
	// TODO: Implement test
	// Test expense tree flattening
	t.Skip("not implemented")
}

func TestFlattenPurchases(t *testing.T) {
	// TODO: Implement test
	// Test purchase tree flattening with priority resolution
	t.Skip("not implemented")
}

func TestEffectivePriority(t *testing.T) {
	// TODO: Implement test
	// Test effective priority calculation
	// - Absolute vs relative
	// - Inheritance from parent
	t.Skip("not implemented")
}

func TestParseMonth(t *testing.T) {
	// TODO: Implement test
	// Test YYYY-MM parsing to time.Time
	t.Skip("not implemented")
}

// Placeholder
var _ = config.Config{}
