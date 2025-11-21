package domain

import (
	"context"
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestLoadAndCompileMinimal(t *testing.T) {
	// Load config
	loader := config.NewLoader()
	cfg, err := loader.Load(context.Background(), "../../examples/configs/minimal.yaml")
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Compile to domain model
	compiler := NewCompiler()
	model, err := compiler.Compile(cfg)
	if err != nil {
		t.Fatalf("Failed to compile: %v", err)
	}

	// Verify model structure
	if model == nil {
		t.Fatal("model is nil")
	}

	// Verify accounts
	if len(model.Accounts) == 0 {
		t.Error("expected at least one account")
	}

	// Verify cashflows (should have income + expenses)
	if len(model.Cashflows) == 0 {
		t.Error("expected at least one cashflow")
	}

	// Verify start month is set
	if model.Config.StartMonth.IsZero() {
		t.Error("start month should be set")
	}

	// Verify base currency is set
	if model.Config.BaseCurrency == "" {
		t.Error("base currency should be set")
	}

	t.Logf("✓ Successfully compiled model with %d accounts, %d cashflows, %d purchases",
		len(model.Accounts), len(model.Cashflows), len(model.Purchases))
}
