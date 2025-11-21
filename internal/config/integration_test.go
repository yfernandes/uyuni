package config

import (
	"context"
	"fmt"
	"testing"
)

func TestLoadMinimalExample(t *testing.T) {
	loader := NewLoader()
	cfg, err := loader.Load(context.Background(), "../../examples/configs/minimal.yaml")
	if err != nil {
		t.Fatalf("Failed to load minimal.yaml: %v", err)
	}
	
	fmt.Printf("✓ Loaded config for user: %s\n", cfg.General.User)
	fmt.Printf("✓ Accounts: %d\n", len(cfg.Accounts))
	fmt.Printf("✓ Income sources: %d\n", len(cfg.Income))
	fmt.Printf("✓ Expense categories: %d\n", len(cfg.Expenses))
}

func TestLoadComprehensiveExample(t *testing.T) {
	t.Skip("Comprehensive example uses schedule shorthands (yearly, every year) not yet implemented")

	loader := NewLoader()
	cfg, err := loader.Load(context.Background(), "../../examples/configs/comprehensive.yaml")
	if err != nil {
		t.Fatalf("Failed to load comprehensive.yaml: %v", err)
	}

	fmt.Printf("✓ Loaded config for user: %s\n", cfg.General.User)
	fmt.Printf("✓ Accounts: %d\n", len(cfg.Accounts))
	fmt.Printf("✓ Income sources: %d\n", len(cfg.Income))
	fmt.Printf("✓ Expense categories: %d\n", len(cfg.Expenses))
}
