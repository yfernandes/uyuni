package yamlang

import (
	"context"
	"testing"
)

func TestEngineNew(t *testing.T) {
	// Test basic engine construction
	engine := NewEngine(EngineOptions{})
	if engine == nil {
		t.Fatal("expected engine to be non-nil")
	}
	if engine.loader == nil {
		t.Error("expected loader to be non-nil")
	}
	if engine.compiler == nil {
		t.Error("expected compiler to be non-nil")
	}
	if engine.engine == nil {
		t.Error("expected engine to be non-nil")
	}
}

func TestEngineLoadAndRun(t *testing.T) {
	// Test end-to-end workflow with minimal.yaml
	engine := NewEngine(EngineOptions{})

	result, err := engine.LoadAndRun(context.Background(), "../../examples/configs/minimal.yaml")
	if err != nil {
		t.Fatalf("LoadAndRun failed: %v", err)
	}

	// Verify result structure
	if result == nil {
		t.Fatal("result is nil")
	}

	// Should have at least one month
	if len(result.Months) == 0 {
		t.Error("expected at least one month in results")
	}

	// Check first month has reasonable values
	firstMonth := result.GetMonth(0)
	if firstMonth == nil {
		t.Fatal("first month is nil")
	}
	if firstMonth.Month == "" {
		t.Error("expected month to have a value")
	}

	// Verify summary
	if result.Summary.TotalIncome == 0 {
		t.Error("expected non-zero total income")
	}

	// Test helper methods
	totalBalance := result.GetTotalBalance()
	if totalBalance == 0 {
		t.Error("expected non-zero total balance")
	}

	netCashflow := result.GetNetCashflow()
	expectedNet := result.Summary.TotalIncome - result.Summary.TotalExpenses - result.Summary.TotalDebts - result.Summary.TotalInvestments
	if netCashflow != expectedNet {
		t.Errorf("expected net cashflow %f, got %f", expectedNet, netCashflow)
	}

	t.Logf("✓ Successfully ran projection:")
	t.Logf("  Months: %d", len(result.Months))
	t.Logf("  Total Income: %.2f", result.Summary.TotalIncome)
	t.Logf("  Total Expenses: %.2f", result.Summary.TotalExpenses)
	t.Logf("  Net: %.2f", netCashflow)
	t.Logf("  Affordable Purchases: %d", result.Summary.PurchasesAffordable)
	t.Logf("  Unaffordable Purchases: %d", result.Summary.PurchasesUnaffordable)
}

func TestEngineValidate(t *testing.T) {
	// Test config validation with valid config
	engine := NewEngine(EngineOptions{})

	err := engine.Validate(context.Background(), "../../examples/configs/minimal.yaml")
	if err != nil {
		t.Fatalf("Validate failed on valid config: %v", err)
	}

	t.Log("✓ Validation passed for minimal.yaml")
}

func TestEngineValidateInvalidConfig(t *testing.T) {
	// Test validation with non-existent file
	engine := NewEngine(EngineOptions{})

	err := engine.Validate(context.Background(), "nonexistent.yaml")
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

func TestProjectionResultHelpers(t *testing.T) {
	// Create a simple test result
	result := &ProjectionResult{
		Months: []*MonthResult{
			{Month: "2024-01", Income: 5000, Expenses: 2000, NetCashflow: 3000, Balances: map[string]float64{"checking": 3000}},
			{Month: "2024-02", Income: 5000, Expenses: 2000, NetCashflow: 3000, Balances: map[string]float64{"checking": 6000}},
		},
		ScheduledPurchases: []*ScheduledPurchase{
			{ID: "p1", Label: "Laptop", Cost: 2000, ScheduledAt: intPtr(0)},
			{ID: "p2", Label: "Car", Cost: 20000, ScheduledAt: nil},
		},
		Summary: Summary{
			TotalIncome:           10000,
			TotalExpenses:         4000,
			FinalBalances:         map[string]float64{"checking": 6000},
			PurchasesAffordable:   1,
			PurchasesUnaffordable: 1,
		},
	}

	// Test GetMonth
	month0 := result.GetMonth(0)
	if month0 == nil || month0.Month != "2024-01" {
		t.Error("GetMonth(0) failed")
	}

	// Test GetMonthByYearMonth
	month := result.GetMonthByYearMonth("2024-02")
	if month == nil || month.Income != 5000 {
		t.Error("GetMonthByYearMonth failed")
	}

	// Test GetAffordablePurchases
	affordable := result.GetAffordablePurchases()
	if len(affordable) != 1 {
		t.Errorf("expected 1 affordable purchase, got %d", len(affordable))
	}

	// Test GetUnaffordablePurchases
	unaffordable := result.GetUnaffordablePurchases()
	if len(unaffordable) != 1 {
		t.Errorf("expected 1 unaffordable purchase, got %d", len(unaffordable))
	}

	// Test GetTotalBalance
	totalBal := result.GetTotalBalance()
	if totalBal != 6000 {
		t.Errorf("expected total balance 6000, got %f", totalBal)
	}

	// Test GetNetCashflow
	net := result.GetNetCashflow()
	if net != 6000 {
		t.Errorf("expected net cashflow 6000, got %f", net)
	}

	t.Log("✓ All helper methods work correctly")
}

func intPtr(i int) *int {
	return &i
}

// Placeholder
var _ = context.Background
