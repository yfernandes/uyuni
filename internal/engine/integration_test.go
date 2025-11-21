package engine

import (
	"context"
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
	"github.com/yfernandes/yamlang/internal/domain"
)

func TestEndToEnd(t *testing.T) {
	// 1. Load config from YAML
	loader := config.NewLoader()
	cfg, err := loader.Load(context.Background(), "../../examples/configs/minimal.yaml")
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// 2. Compile to domain model
	compiler := domain.NewCompiler()
	model, err := compiler.Compile(cfg)
	if err != nil {
		t.Fatalf("Failed to compile: %v", err)
	}

	// 3. Run simulation
	engine := NewEngine(Dependencies{})
	result, err := engine.Run(context.Background(), model)
	if err != nil {
		t.Fatalf("Failed to run simulation: %v", err)
	}

	// 4. Verify results
	if result == nil {
		t.Fatal("result is nil")
	}

	if len(result.Months) == 0 {
		t.Error("expected at least one month in result")
	}

	// Should have positive total income
	if result.Summary.TotalIncome <= 0 {
		t.Errorf("expected positive total income, got %f", result.Summary.TotalIncome)
	}

	// Should have some expenses
	if result.Summary.TotalExpenses <= 0 {
		t.Errorf("expected positive total expenses, got %f", result.Summary.TotalExpenses)
	}

	// Net should be income - expenses - debts - investments
	expectedNet := result.Summary.TotalIncome - result.Summary.TotalExpenses - result.Summary.TotalDebts - result.Summary.TotalInvestments
	actualNet := 0.0
	for _, month := range result.Months {
		actualNet += month.NetCashflow
	}
	if actualNet != expectedNet {
		t.Errorf("net cashflow mismatch: expected %f, got %f", expectedNet, actualNet)
	}

	t.Logf("✓ End-to-end test successful!")
	t.Logf("  Simulated %d months", len(result.Months))
	t.Logf("  Total Income: %.2f", result.Summary.TotalIncome)
	t.Logf("  Total Expenses: %.2f", result.Summary.TotalExpenses)
	t.Logf("  Net: %.2f", actualNet)
	t.Logf("  Purchases affordable: %d", result.Summary.PurchasesAffordable)
	t.Logf("  Purchases unaffordable: %d", result.Summary.PurchasesUnaffordable)

	// Check first month in detail
	if len(result.Months) > 0 {
		firstMonth := result.Months[0]
		t.Logf("  First month (%s):", firstMonth.Month)
		t.Logf("    Income: %.2f", firstMonth.Income)
		t.Logf("    Expenses: %.2f", firstMonth.Expenses)
		t.Logf("    Net: %.2f", firstMonth.NetCashflow)
		t.Logf("    Cashflows: %d", len(firstMonth.Cashflows))
	}
}
