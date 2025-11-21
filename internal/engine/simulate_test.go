package engine

import (
	"context"
	"testing"
	"time"

	"github.com/yfernandes/yamlang/internal/domain"
)

func TestEngineRun(t *testing.T) {
	// Create a simple model for testing
	model := createTestModel()

	// Create engine with no dependencies (we don't need FX for this test)
	engine := NewEngine(Dependencies{})

	// Run simulation
	result, err := engine.Run(context.Background(), model)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify result structure
	if result == nil {
		t.Fatal("result is nil")
	}

	// Should have 12 months (default horizon)
	if len(result.Months) != 12 {
		t.Errorf("expected 12 months, got %d", len(result.Months))
	}

	// Check first month
	firstMonth := result.Months[0]
	if firstMonth.Index != 0 {
		t.Errorf("expected month index 0, got %d", firstMonth.Index)
	}
	if firstMonth.Month != "2024-01" {
		t.Errorf("expected month 2024-01, got %s", firstMonth.Month)
	}

	// Should have income (5000) and expenses (1200)
	if firstMonth.Income != 5000 {
		t.Errorf("expected income 5000, got %f", firstMonth.Income)
	}
	if firstMonth.Expenses != 1200 {
		t.Errorf("expected expenses 1200, got %f", firstMonth.Expenses)
	}

	// Net cashflow should be positive
	expectedNet := 5000.0 - 1200.0
	if firstMonth.NetCashflow != expectedNet {
		t.Errorf("expected net cashflow %f, got %f", expectedNet, firstMonth.NetCashflow)
	}

	// Check balances updated
	if len(firstMonth.Balances) == 0 {
		t.Error("balances should not be empty")
	}

	// Check summary
	if result.Summary.TotalIncome != 5000*12 {
		t.Errorf("expected total income %f, got %f", 5000.0*12, result.Summary.TotalIncome)
	}
	if result.Summary.TotalExpenses != 1200*12 {
		t.Errorf("expected total expenses %f, got %f", 1200.0*12, result.Summary.TotalExpenses)
	}

	// Should have scheduled purchases
	if len(result.ScheduledPurchases) != 2 {
		t.Errorf("expected 2 purchases, got %d", len(result.ScheduledPurchases))
	}

	t.Logf("✓ Successfully simulated %d months with %d scheduled purchases",
		len(result.Months), len(result.ScheduledPurchases))
}

func TestEvaluateCashflowRecurring(t *testing.T) {
	// TODO: Implement test
	// Test recurring cashflow evaluation
	t.Skip("not implemented")
}

func TestEvaluateCashflowOnce(t *testing.T) {
	// TODO: Implement test
	// Test one-time cashflow evaluation
	t.Skip("not implemented")
}

func TestEvaluateCashflowParcelado(t *testing.T) {
	// TODO: Implement test
	// Test parcelado (installment) cashflow evaluation
	t.Skip("not implemented")
}

func TestEvaluateCashflowTriggered(t *testing.T) {
	// TODO: Implement test
	// Test event-triggered cashflow evaluation
	t.Skip("not implemented")
}

// Helper function to create a test model
func createTestModel() *domain.Model {
	startMonth := parseTime("2024-01")

	return &domain.Model{
		Config: domain.ModelConfig{
			BaseCurrency:  "USD",
			StartMonth:    startMonth,
			HorizonMonths: 12,
			Locale:        "en-US",
		},
		Accounts: map[string]*domain.Account{
			"checking": {
				ID:           "checking",
				Label:        "Checking Account",
				Type:         domain.AccountTypeChecking,
				Currency:     "USD",
				StartBalance: 1000,
			},
		},
		Events: map[string]*domain.Event{},
		Cashflows: []*domain.Cashflow{
			{
				ID:           "income.salary",
				Label:        "Monthly Salary",
				Kind:         domain.CashflowKindIncome,
				Amount:       5000,
				Account:      "checking",
				CategoryPath: []string{"income", "salary"},
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: startMonth,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			{
				ID:           "expenses.rent",
				Label:        "Rent",
				Kind:         domain.CashflowKindExpense,
				Amount:       1200,
				Account:      "checking",
				CategoryPath: []string{"expenses", "rent"},
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: startMonth,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
		},
		Purchases: []*domain.Purchase{
			{
				ID:                "purchases.laptop",
				Label:             "Laptop",
				Cost:              2000,
				Account:           "checking",
				EffectivePriority: 1,
			},
			{
				ID:                "purchases.vacation",
				Label:             "Vacation",
				Cost:              3000,
				Account:           "checking",
				EffectivePriority: 2,
			},
		},
	}
}

// Helper to parse YYYY-MM strings to time.Time
func parseTime(s string) time.Time {
	t, _ := time.Parse("2006-01", s)
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// Placeholder
var _ = context.Background
var _ = domain.Model{}
