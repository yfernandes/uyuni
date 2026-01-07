package engine

import (
	"context"
	"testing"
	"time"

	"github.com/yfernandes/yamlang/internal/domain"
)

func TestDebtRepayment(t *testing.T) {
	// Scenario:
	// Debt Principal: 1000
	// Interest Rate: 1% monthly (12% yearly simple)
	// Payment: 200/month
	//
	// Month 1:
	//   Principal: 1000
	//   Interest: 1000 * 0.01 = 10
	//   Payment: 200
	//   Principal Payment: 190
	//   Remaining Principal: 810
	//
	// Month 2:
	//   Principal: 810
	//   Interest: 810 * 0.01 = 8.10
	//   Payment: 200
	//   Principal Payment: 191.90
	//   Remaining Principal: 618.10
	//
	// ...
	//
	// Final Month (approx Month 6):
	//   Remaining Principal < 200.
	//   Payment should adjust to clear debt.

	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	model := &domain.Model{
		Config: domain.ModelConfig{
			StartMonth:    start,
			HorizonMonths: 10,
			PriorityOrder: "asc",
		},
		Accounts: map[string]*domain.Account{
			"checking": {ID: "checking", StartBalance: 2000},
		},
		Cashflows: []*domain.Cashflow{
			{
				ID:             "debts.loan",
				Kind:           domain.CashflowKindDebt,
				Amount:         200,
				Account:        "checking",
				Principal:      1000,
				InterestRate:   12, // 12% yearly
				InterestPeriod: "year",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: start,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
		},
	}

	eng := NewEngine(Dependencies{})
	result, err := eng.Run(context.Background(), model)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Month 0
	m0 := result.Months[0]
	if m0.Debts != 200 {
		t.Errorf("Month 0 payment: expected 200, got %.2f", m0.Debts)
	}
	// Balance: 2000 - 200 = 1800
	if m0.Balances["checking"] != 1800 {
		t.Errorf("Month 0 balance: expected 1800, got %.2f", m0.Balances["checking"])
	}

	// Calculate expected runoff
	// principals := []float64{1000, 810, 618.10} // Expected starting principals for month 0, 1, 2
	
	// We can't easily inspect internal principal state from result, 
	// but we can infer it from when payments stop or reduce.
	
	// Let's look at total payments
	totalPaid := 0.0
	for _, m := range result.Months {
		totalPaid += m.Debts
	}

	// Total paid should be > 1000 (principal) and < 1200 (approx max interest)
	if totalPaid <= 1000 {
		t.Errorf("Total paid %.2f should be > 1000", totalPaid)
	}

	// Verify last payment is partial
	// 1000 at 1%/mo:
	// M0: 1000 -> 10 int, 190 prin -> 810 rem
	// M1: 810 -> 8.1 int, 191.9 prin -> 618.1 rem
	// M2: 618.1 -> 6.18 int, 193.82 prin -> 424.28 rem
	// M3: 424.28 -> 4.24 int, 195.76 prin -> 228.52 rem
	// M4: 228.52 -> 2.29 int, 197.71 prin -> 30.81 rem
	// M5: 30.81 -> 0.31 int, 30.81 prin -> 0 rem (Total due 31.12)
	
	// So M5 (6th month) should be ~31.12
	m5 := result.Months[5]
	if m5.Debts < 31 || m5.Debts > 32 {
		t.Errorf("Month 5 payment: expected ~31.12, got %.2f", m5.Debts)
	}

	// M6 should be 0
	m6 := result.Months[6]
	if m6.Debts != 0 {
		t.Errorf("Month 6 payment: expected 0, got %.2f", m6.Debts)
	}
}
