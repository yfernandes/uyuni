package engine

import (
	"context"
	"math"
	"testing"

	"github.com/yfernandes/uyuni/internal/domain"
)

func TestScheduleOccurrenceCashflowOccurs(t *testing.T) {
	start := parseTime("2024-01")

	tests := []struct {
		name        string
		events      map[string]*domain.Event
		cashflow    *domain.Cashflow
		monthIndex  int
		shouldOccur bool
	}{
		{
			name: "monthly recurring cashflow occurs every month from start",
			cashflow: &domain.Cashflow{
				ID: "rent",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindRecurring,
					StartMonth: start,
					Frequency:  &domain.Frequency{Unit: domain.FrequencyUnitMonth, Every: 1},
				},
			},
			monthIndex:  2,
			shouldOccur: true,
		},
		{
			name: "parcelado cashflow stops after count",
			cashflow: &domain.Cashflow{
				ID: "installment",
				Schedule: domain.RecurrenceSchedule{
					Kind:       domain.ScheduleKindParcelado,
					StartMonth: start,
					Count:      3,
					Frequency:  &domain.Frequency{Unit: domain.FrequencyUnitMonth, Every: 1},
				},
			},
			monthIndex:  3,
			shouldOccur: false,
		},
		{
			name: "triggered recurring cashflow anchors frequency to event month",
			events: map[string]*domain.Event{
				"move": {ID: "move", Month: addMonths(start, 1)},
			},
			cashflow: &domain.Cashflow{
				ID: "storage",
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindRecurring,
					StartMonth:  start,
					TriggeredBy: occurrenceStringPtr("move"),
					Frequency:   &domain.Frequency{Unit: domain.FrequencyUnitMonth, Every: 3},
				},
			},
			monthIndex:  4,
			shouldOccur: true,
		},
		{
			name: "triggered once cashflow does not occur outside trigger month",
			events: map[string]*domain.Event{
				"move": {ID: "move", Month: addMonths(start, 1)},
			},
			cashflow: &domain.Cashflow{
				ID: "deposit",
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindOnce,
					StartMonth:  start,
					TriggeredBy: occurrenceStringPtr("move"),
				},
			},
			monthIndex:  2,
			shouldOccur: false,
		},
		{
			name: "triggered cashflow waits for unscheduled planned event",
			events: map[string]*domain.Event{
				"move": {ID: "move"},
			},
			cashflow: &domain.Cashflow{
				ID: "rent",
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindRecurring,
					StartMonth:  start,
					TriggeredBy: occurrenceStringPtr("move"),
					Frequency:   &domain.Frequency{Unit: domain.FrequencyUnitMonth, Every: 1},
				},
			},
			monthIndex:  2,
			shouldOccur: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events := tt.events
			if events == nil {
				events = map[string]*domain.Event{}
			}
			model := &domain.Model{
				Config: domain.ModelConfig{StartMonth: start},
				Events: events,
			}

			occurs, err := newScheduleOccurrence(model).cashflowOccurs(tt.cashflow, tt.monthIndex)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if occurs != tt.shouldOccur {
				t.Fatalf("expected occurs=%v, got %v", tt.shouldOccur, occurs)
			}
		})
	}
}

func TestScheduleOccurrenceMissingTriggeredEvent(t *testing.T) {
	start := parseTime("2024-01")
	model := &domain.Model{
		Config: domain.ModelConfig{StartMonth: start},
		Events: map[string]*domain.Event{},
	}
	cashflow := &domain.Cashflow{
		ID: "deposit",
		Schedule: domain.RecurrenceSchedule{
			Kind:        domain.ScheduleKindOnce,
			StartMonth:  start,
			TriggeredBy: occurrenceStringPtr("missing"),
		},
	}

	_, err := newScheduleOccurrence(model).cashflowOccurs(cashflow, 0)
	if err == nil {
		t.Fatal("expected missing event error")
	}
}

func TestEvaluationContextScenarioCanAssumeUnscheduledEventActive(t *testing.T) {
	start := parseTime("2026-01")
	event := &domain.Event{ID: "MovingOutEvent", Label: "Moving to new apartment"}
	model := &domain.Model{
		Config: domain.ModelConfig{
			StartMonth:    start,
			HorizonMonths: 12,
		},
		Events: map[string]*domain.Event{
			"MovingOutEvent": event,
		},
		Cashflows: []*domain.Cashflow{
			{
				ID:     "expenses.household.rent",
				Label:  "rent",
				Kind:   domain.CashflowKindExpense,
				Amount: 2500,
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindRecurring,
					StartMonth:  start,
					Frequency:   &domain.Frequency{Unit: domain.FrequencyUnitMonth, Every: 1},
					TriggeredBy: occurrenceStringPtr("MovingOutEvent"),
				},
			},
			{
				ID:     "expenses.household.electricity",
				Label:  "electricity",
				Kind:   domain.CashflowKindExpense,
				Amount: 330,
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindRecurring,
					StartMonth:  start,
					Frequency:   &domain.Frequency{Unit: domain.FrequencyUnitMonth, Every: 1},
					TriggeredBy: occurrenceStringPtr("MovingOutEvent"),
				},
			},
			{
				ID:     "expenses.household.internet",
				Label:  "internet",
				Kind:   domain.CashflowKindExpense,
				Amount: 150,
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindRecurring,
					StartMonth:  start,
					Frequency:   &domain.Frequency{Unit: domain.FrequencyUnitMonth, Every: 1},
					TriggeredBy: occurrenceStringPtr("MovingOutEvent"),
				},
			},
		},
	}

	mainTotal, err := ProjectedMonthlyExpenses(model, 0, EvaluationContext{Kind: MainProjection})
	if err != nil {
		t.Fatalf("main projection expenses returned error: %v", err)
	}
	if mainTotal != 0 {
		t.Fatalf("expected main projection to exclude unscheduled event-gated expenses, got %.2f", mainTotal)
	}

	beforeEventMonth := event.Month
	scenarioTotal, err := ProjectedMonthlyExpenses(model, 0, EvaluationContext{
		Kind: ScenarioProjection,
		AssumedActiveEvents: map[string]bool{
			"MovingOutEvent": true,
		},
	})
	if err != nil {
		t.Fatalf("scenario expenses returned error: %v", err)
	}
	if scenarioTotal != 2980 {
		t.Fatalf("expected scenario to include moving-out expenses, got %.2f", scenarioTotal)
	}
	if event.Month != beforeEventMonth {
		t.Fatalf("scenario evaluation mutated event month: before=%v after=%v", beforeEventMonth, event.Month)
	}
}

func TestMainProjectionDoesNotApplyUnscheduledEventGatedExpenses(t *testing.T) {
	start := parseTime("2026-01")
	model := &domain.Model{
		Config: domain.ModelConfig{
			StartMonth:    start,
			HorizonMonths: 2,
		},
		Accounts: map[string]*domain.Account{
			"checking": {
				ID:           "checking",
				Label:        "Checking",
				Type:         domain.AccountTypeChecking,
				StartBalance: 5000,
			},
		},
		Events: map[string]*domain.Event{
			"MovingOutEvent": {ID: "MovingOutEvent", Label: "Moving to new apartment"},
		},
		Cashflows: []*domain.Cashflow{
			{
				ID:      "expenses.household.rent",
				Label:   "rent",
				Kind:    domain.CashflowKindExpense,
				Amount:  2500,
				Account: "checking",
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindRecurring,
					StartMonth:  start,
					Frequency:   &domain.Frequency{Unit: domain.FrequencyUnitMonth, Every: 1},
					TriggeredBy: occurrenceStringPtr("MovingOutEvent"),
				},
			},
		},
	}

	result, err := NewEngine(Dependencies{}).Run(context.Background(), model)
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if got := result.Months[0].Balances["checking"]; got != 5000 {
		t.Fatalf("expected main projection balance unchanged by unscheduled gated rent, got %.2f", got)
	}
	if model.Events["MovingOutEvent"].Month.IsZero() != true {
		t.Fatalf("main projection mutated planned event month: %v", model.Events["MovingOutEvent"].Month)
	}
}

func TestEmergencyBufferCanUseProjectedExpensesForAssumedEvent(t *testing.T) {
	start := parseTime("2026-01")
	model := &domain.Model{
		Config: domain.ModelConfig{StartMonth: start},
		Events: map[string]*domain.Event{
			"MovingOutEvent": {ID: "MovingOutEvent", Label: "Moving to new apartment"},
		},
		Cashflows: []*domain.Cashflow{
			{
				ID:     "expenses.household.rent",
				Kind:   domain.CashflowKindExpense,
				Amount: 2500,
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindRecurring,
					StartMonth:  start,
					Frequency:   &domain.Frequency{Unit: domain.FrequencyUnitMonth, Every: 1},
					TriggeredBy: occurrenceStringPtr("MovingOutEvent"),
				},
			},
			{
				ID:     "expenses.household.electricity",
				Kind:   domain.CashflowKindExpense,
				Amount: 330,
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindRecurring,
					StartMonth:  start,
					Frequency:   &domain.Frequency{Unit: domain.FrequencyUnitMonth, Every: 1},
					TriggeredBy: occurrenceStringPtr("MovingOutEvent"),
				},
			},
			{
				ID:     "expenses.household.internet",
				Kind:   domain.CashflowKindExpense,
				Amount: 150,
				Schedule: domain.RecurrenceSchedule{
					Kind:        domain.ScheduleKindRecurring,
					StartMonth:  start,
					Frequency:   &domain.Frequency{Unit: domain.FrequencyUnitMonth, Every: 1},
					TriggeredBy: occurrenceStringPtr("MovingOutEvent"),
				},
			},
		},
	}

	monthlyExpenses, err := ProjectedMonthlyExpenses(model, 0, EvaluationContext{
		Kind: ScenarioProjection,
		AssumedActiveEvents: map[string]bool{
			"MovingOutEvent": true,
		},
	})
	if err != nil {
		t.Fatalf("scenario projected expenses returned error: %v", err)
	}
	requiredBuffer := monthlyExpenses * 12 * 1.15
	if requiredBuffer != 41124 {
		t.Fatalf("expected emergency buffer 41124.00, got %.2f", requiredBuffer)
	}
	if !model.Events["MovingOutEvent"].Month.IsZero() {
		t.Fatalf("emergency buffer calculation scheduled the event: %v", model.Events["MovingOutEvent"].Month)
	}
}

func TestAccountYieldIsAppliedMonthly(t *testing.T) {
	model := &domain.Model{
		Config: domain.ModelConfig{
			StartMonth:    parseTime("2026-01"),
			HorizonMonths: 1,
		},
		Accounts: map[string]*domain.Account{
			"emergency": {
				ID:           "emergency",
				Label:        "Emergency Fund",
				Type:         domain.AccountTypeSavings,
				StartBalance: 1200,
				Yield:        &domain.AccountYield{Rate: 14.9, Per: "year", Paid: "monthly"},
			},
		},
		Events: map[string]*domain.Event{},
	}

	result, err := NewEngine(Dependencies{}).Run(context.Background(), model)
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	gotYield := result.Months[0].Income
	if math.Abs(gotYield-14.9) > 0.0001 {
		t.Fatalf("expected monthly account yield 14.9, got %.4f", gotYield)
	}
	gotBalance := result.Months[0].Balances["emergency"]
	if math.Abs(gotBalance-1214.9) > 0.0001 {
		t.Fatalf("expected balance with yield 1214.9, got %.4f", gotBalance)
	}
}

func occurrenceStringPtr(s string) *string {
	return &s
}
