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
	engine := NewEngine(Dependencies{})
	start := parseTime("2024-01")

	tests := []struct {
		name        string
		cashflow    *domain.Cashflow
		monthIndex  int
		shouldOccur bool
	}{
		{
			name: "monthly recurring from start",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: start,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			monthIndex:  0,
			shouldOccur: true,
		},
		{
			name: "monthly recurring second month",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: start,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			monthIndex:  1,
			shouldOccur: true,
		},
		{
			name: "every 3 months - month 0",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: start,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 3,
					},
				},
			},
			monthIndex:  0,
			shouldOccur: true,
		},
		{
			name: "every 3 months - month 1",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: start,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 3,
					},
				},
			},
			monthIndex:  1,
			shouldOccur: false,
		},
		{
			name: "every 3 months - month 3",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: start,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 3,
					},
				},
			},
			monthIndex:  3,
			shouldOccur: true,
		},
		{
			name: "yearly recurring - month 0",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: start,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitYear,
						Every: 1,
					},
				},
			},
			monthIndex:  0,
			shouldOccur: true,
		},
		{
			name: "yearly recurring - month 6",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: start,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitYear,
						Every: 1,
					},
				},
			},
			monthIndex:  6,
			shouldOccur: false,
		},
		{
			name: "yearly recurring - month 12",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: start,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitYear,
						Every: 1,
					},
				},
			},
			monthIndex:  12,
			shouldOccur: true,
		},
		{
			name: "before start month",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: addMonths(start, 2), // starts in month 2
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			monthIndex:  1,
			shouldOccur: false,
		},
		{
			name: "at start month when delayed",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: addMonths(start, 2), // starts in month 2
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			monthIndex:  2,
			shouldOccur: true,
		},
		{
			name: "after end month",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: start,
					EndMonth:   timePtr(addMonths(start, 3)),
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			monthIndex:  4,
			shouldOccur: false,
		},
		{
			name: "at end month",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: start,
					EndMonth:   timePtr(addMonths(start, 3)),
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			monthIndex:  3,
			shouldOccur: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := &domain.Model{
				Config: domain.ModelConfig{
					StartMonth: start,
				},
				Events: map[string]*domain.Event{},
			}

			occurs, err := engine.evaluateCashflowForMonth(tt.cashflow, tt.monthIndex, model)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if occurs != tt.shouldOccur {
				t.Errorf("month %d: expected occurs=%v, got %v", tt.monthIndex, tt.shouldOccur, occurs)
			}
		})
	}
}

// Helper function to create time pointer
func timePtr(t time.Time) *time.Time {
	return &t
}

func TestEvaluateCashflowOnce(t *testing.T) {
	engine := NewEngine(Dependencies{})
	start := parseTime("2024-01")

	tests := []struct {
		name        string
		cashflow    *domain.Cashflow
		monthIndex  int
		shouldOccur bool
	}{
		{
			name: "occurs at start month",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindOnce,
					StartMonth: start,
				},
			},
			monthIndex:  0,
			shouldOccur: true,
		},
		{
			name: "does not occur before start month",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindOnce,
					StartMonth: addMonths(start, 5),
				},
			},
			monthIndex:  4,
			shouldOccur: false,
		},
		{
			name: "occurs at delayed start month",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindOnce,
					StartMonth: addMonths(start, 5),
				},
			},
			monthIndex:  5,
			shouldOccur: true,
		},
		{
			name: "does not occur after start month",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindOnce,
					StartMonth: start,
				},
			},
			monthIndex:  1,
			shouldOccur: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := &domain.Model{
				Config: domain.ModelConfig{
					StartMonth: start,
				},
				Events: map[string]*domain.Event{},
			}

			occurs, err := engine.evaluateCashflowForMonth(tt.cashflow, tt.monthIndex, model)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if occurs != tt.shouldOccur {
				t.Errorf("month %d: expected occurs=%v, got %v", tt.monthIndex, tt.shouldOccur, occurs)
			}
		})
	}
}

func TestEvaluateCashflowParcelado(t *testing.T) {
	engine := NewEngine(Dependencies{})
	start := parseTime("2024-01")

	tests := []struct {
		name        string
		cashflow    *domain.Cashflow
		monthIndex  int
		shouldOccur bool
	}{
		{
			name: "first installment",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindParcelado,
					StartMonth: start,
					Count:      12,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			monthIndex:  0,
			shouldOccur: true,
		},
		{
			name: "middle installment",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindParcelado,
					StartMonth: start,
					Count:      12,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			monthIndex:  6,
			shouldOccur: true,
		},
		{
			name: "last installment",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindParcelado,
					StartMonth: start,
					Count:      12,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			monthIndex:  11,
			shouldOccur: true,
		},
		{
			name: "after all installments",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindParcelado,
					StartMonth: start,
					Count:      12,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			monthIndex:  12,
			shouldOccur: false,
		},
		{
			name: "before start month",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindParcelado,
					StartMonth: addMonths(start, 3),
					Count:      6,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			monthIndex:  2,
			shouldOccur: false,
		},
		{
			name: "parcelado with 3 month frequency - installment 0",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindParcelado,
					StartMonth: start,
					Count:      4, // 4 payments spread over 12 months
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 3,
					},
				},
			},
			monthIndex:  0,
			shouldOccur: true,
		},
		{
			name: "parcelado with 3 month frequency - non-installment month",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindParcelado,
					StartMonth: start,
					Count:      4,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 3,
					},
				},
			},
			monthIndex:  1,
			shouldOccur: false,
		},
		{
			name: "parcelado with 3 month frequency - installment 1",
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindParcelado,
					StartMonth: start,
					Count:      4,
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 3,
					},
				},
			},
			monthIndex:  3,
			shouldOccur: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := &domain.Model{
				Config: domain.ModelConfig{
					StartMonth: start,
				},
				Events: map[string]*domain.Event{},
			}

			occurs, err := engine.evaluateCashflowForMonth(tt.cashflow, tt.monthIndex, model)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if occurs != tt.shouldOccur {
				t.Errorf("month %d: expected occurs=%v, got %v", tt.monthIndex, tt.shouldOccur, occurs)
			}
		})
	}
}

func TestEvaluateCashflowTriggered(t *testing.T) {
	engine := NewEngine(Dependencies{})
	start := parseTime("2024-01")

	tests := []struct {
		name        string
		event       *domain.Event
		cashflow    *domain.Cashflow
		monthIndex  int
		shouldOccur bool
	}{
		{
			name: "triggered once at event month",
			event: &domain.Event{
				ID:    "birthday",
				Month: addMonths(start, 6), // June
			},
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:         domain.ScheduleKindOnce,
					StartMonth:   start,
					TriggeredBy:  stringPtr("birthday"),
					OffsetMonths: 0,
				},
			},
			monthIndex:  6,
			shouldOccur: true,
		},
		{
			name: "triggered once before event month",
			event: &domain.Event{
				ID:    "birthday",
				Month: addMonths(start, 6),
			},
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:         domain.ScheduleKindOnce,
					StartMonth:   start,
					TriggeredBy:  stringPtr("birthday"),
					OffsetMonths: 0,
				},
			},
			monthIndex:  5,
			shouldOccur: false,
		},
		{
			name: "triggered once after event month",
			event: &domain.Event{
				ID:    "birthday",
				Month: addMonths(start, 6),
			},
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:         domain.ScheduleKindOnce,
					StartMonth:   start,
					TriggeredBy:  stringPtr("birthday"),
					OffsetMonths: 0,
				},
			},
			monthIndex:  7,
			shouldOccur: false,
		},
		{
			name: "triggered with positive offset",
			event: &domain.Event{
				ID:    "move_in",
				Month: addMonths(start, 3), // April
			},
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:         domain.ScheduleKindOnce,
					StartMonth:   start,
					TriggeredBy:  stringPtr("move_in"),
					OffsetMonths: 2, // 2 months after event
				},
			},
			monthIndex:  5, // June (April + 2)
			shouldOccur: true,
		},
		{
			name: "triggered recurring from event month",
			event: &domain.Event{
				ID:    "start_job",
				Month: addMonths(start, 2), // March
			},
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindRecurring,
					StartMonth:  start,
					TriggeredBy: stringPtr("start_job"),
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			monthIndex:  2, // March
			shouldOccur: true,
		},
		{
			name: "triggered recurring first occurrence after event",
			event: &domain.Event{
				ID:    "start_job",
				Month: addMonths(start, 2),
			},
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindRecurring,
					StartMonth:  start,
					TriggeredBy: stringPtr("start_job"),
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			monthIndex:  3, // April
			shouldOccur: true,
		},
		{
			name: "triggered recurring before event",
			event: &domain.Event{
				ID:    "start_job",
				Month: addMonths(start, 2),
			},
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindRecurring,
					StartMonth:  start,
					TriggeredBy: stringPtr("start_job"),
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 1,
					},
				},
			},
			monthIndex:  1, // February (before March)
			shouldOccur: false,
		},
		{
			name: "triggered recurring with every 3 months",
			event: &domain.Event{
				ID:    "quarterly_review",
				Month: addMonths(start, 1), // February
			},
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindRecurring,
					StartMonth:  start,
					TriggeredBy: stringPtr("quarterly_review"),
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 3,
					},
				},
			},
			monthIndex:  4, // May (3 months after Feb)
			shouldOccur: true,
		},
		{
			name: "triggered recurring skip non-matching month",
			event: &domain.Event{
				ID:    "quarterly_review",
				Month: addMonths(start, 1),
			},
			cashflow: &domain.Cashflow{
				ID: "test",
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindRecurring,
					StartMonth:  start,
					TriggeredBy: stringPtr("quarterly_review"),
					Frequency: &domain.Frequency{
						Unit:  domain.FrequencyUnitMonth,
						Every: 3,
					},
				},
			},
			monthIndex:  3, // April (2 months after Feb, doesn't match)
			shouldOccur: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := &domain.Model{
				Config: domain.ModelConfig{
					StartMonth: start,
				},
				Events: map[string]*domain.Event{
					tt.event.ID: tt.event,
				},
			}

			occurs, err := engine.evaluateCashflowForMonth(tt.cashflow, tt.monthIndex, model)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if occurs != tt.shouldOccur {
				t.Errorf("month %d: expected occurs=%v, got %v", tt.monthIndex, tt.shouldOccur, occurs)
			}
		})
	}
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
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
