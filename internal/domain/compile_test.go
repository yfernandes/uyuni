package domain

import (
	"reflect"
	"sort"
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestCompilerCompile(t *testing.T) {
	// TODO: Implement test
	// Test compilation from Config to Model
	t.Skip("not implemented")
}

func TestFlattenExpenses(t *testing.T) {
	cfg := baseTestConfig()
	c := NewCompiler()

	expenses := map[string]config.ExpenseNode{
		"rent": {
			Label:   "Rent",
			Cost:    1200,
			Account: "checking",
			Schedule: &config.Schedule{
				Kind: "recurring",
				Frequency: &config.Frequency{
					Unit:  "month",
					Every: 1,
				},
			},
		},
	}

	cashflows, err := c.flattenExpenses(cfg, expenses, []string{"expenses"})
	if err != nil {
		t.Fatalf("flattenExpenses returned error: %v", err)
	}

	if len(cashflows) != 1 {
		t.Fatalf("expected 1 cashflow, got %d", len(cashflows))
	}

	cf := cashflows[0]
	if cf.ID != "expenses.rent" {
		t.Fatalf("unexpected ID: %s", cf.ID)
	}

	if cf.Kind != CashflowKindExpense {
		t.Fatalf("unexpected kind: %s", cf.Kind)
	}

	if cf.Amount != 1200 {
		t.Fatalf("unexpected amount: %f", cf.Amount)
	}

	if cf.Account != "checking" {
		t.Fatalf("unexpected account: %s", cf.Account)
	}

	if !reflect.DeepEqual(cf.CategoryPath, []string{"expenses", "rent"}) {
		t.Fatalf("unexpected category path: %#v", cf.CategoryPath)
	}

	if cf.Schedule.Kind != ScheduleKindRecurring {
		t.Fatalf("unexpected schedule kind: %s", cf.Schedule.Kind)
	}

	if cf.Schedule.Frequency == nil || cf.Schedule.Frequency.Unit != FrequencyUnitMonth || cf.Schedule.Frequency.Every != 1 {
		t.Fatalf("unexpected schedule frequency: %#v", cf.Schedule.Frequency)
	}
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

func TestFlattenExpensesNestedCategories(t *testing.T) {
	cfg := baseTestConfig()
	c := NewCompiler()

	expenses := map[string]config.ExpenseNode{
		"home": {
			Children: map[string]config.ExpenseNode{
				"fixed": {
					Children: map[string]config.ExpenseNode{
						"rent": {
							Cost:    1500,
							Account: "checking",
						},
					},
				},
				"utilities": {
					Children: map[string]config.ExpenseNode{
						"electric": {
							Cost: 200,
						},
					},
				},
			},
		},
	}

	cashflows, err := c.flattenExpenses(cfg, expenses, []string{"expenses"})
	if err != nil {
		t.Fatalf("flattenExpenses returned error: %v", err)
	}

	if len(cashflows) != 2 {
		t.Fatalf("expected 2 cashflows, got %d", len(cashflows))
	}

	sort.Slice(cashflows, func(i, j int) bool {
		return cashflows[i].ID < cashflows[j].ID
	})

	if got := cashflows[0].ID; got != "expenses.home.fixed.rent" {
		t.Fatalf("unexpected ID for rent: %s", got)
	}

	if !reflect.DeepEqual(cashflows[0].CategoryPath, []string{"expenses", "home", "fixed", "rent"}) {
		t.Fatalf("unexpected category path: %#v", cashflows[0].CategoryPath)
	}

	if got := cashflows[1].ID; got != "expenses.home.utilities.electric" {
		t.Fatalf("unexpected ID for electric: %s", got)
	}

	if !reflect.DeepEqual(cashflows[1].CategoryPath, []string{"expenses", "home", "utilities", "electric"}) {
		t.Fatalf("unexpected category path: %#v", cashflows[1].CategoryPath)
	}
}

func TestFlattenExpensesTriggeredBy(t *testing.T) {
	cfg := baseTestConfig()
	c := NewCompiler()

	expenses := map[string]config.ExpenseNode{
		"housing": {
			Children: map[string]config.ExpenseNode{
				"utilities": {
					Cost:        200,
					TriggeredBy: "move_in",
				},
			},
		},
	}

	cashflows, err := c.flattenExpenses(cfg, expenses, []string{"expenses"})
	if err != nil {
		t.Fatalf("flattenExpenses returned error: %v", err)
	}

	if len(cashflows) != 1 {
		t.Fatalf("expected 1 cashflow, got %d", len(cashflows))
	}

	if cashflows[0].Schedule.TriggeredBy == nil || *cashflows[0].Schedule.TriggeredBy != "move_in" {
		t.Fatalf("expected triggeredBy to be set, got %#v", cashflows[0].Schedule.TriggeredBy)
	}

	if cashflows[0].Schedule.Kind != ScheduleKindRecurring {
		t.Fatalf("expected recurring schedule for triggered expense, got %s", cashflows[0].Schedule.Kind)
	}
}

func TestFlattenExpensesMissingCostError(t *testing.T) {
	cfg := baseTestConfig()
	c := NewCompiler()

	expenses := map[string]config.ExpenseNode{
		"invalid": {},
	}

	_, err := c.flattenExpenses(cfg, expenses, []string{"expenses"})
	if err == nil {
		t.Fatalf("expected error for missing cost and children")
	}
}

func TestFlattenExpensesDefaultSchedule(t *testing.T) {
	cfg := baseTestConfig()
	c := NewCompiler()

	expenses := map[string]config.ExpenseNode{
		"internet": {
			Cost: 120,
		},
	}

	cashflows, err := c.flattenExpenses(cfg, expenses, []string{"expenses"})
	if err != nil {
		t.Fatalf("flattenExpenses returned error: %v", err)
	}

	if len(cashflows) != 1 {
		t.Fatalf("expected 1 cashflow, got %d", len(cashflows))
	}

	expectedStart, _ := parseMonth(cfg.General.StartMonth)
	if !cashflows[0].Schedule.StartMonth.Equal(expectedStart) {
		t.Fatalf("expected start month %v, got %v", expectedStart, cashflows[0].Schedule.StartMonth)
	}

	if cashflows[0].Schedule.Frequency == nil || cashflows[0].Schedule.Frequency.Unit != FrequencyUnitMonth {
		t.Fatalf("expected default monthly frequency, got %#v", cashflows[0].Schedule.Frequency)
	}
}

func TestFlattenExpensesDefaultAccount(t *testing.T) {
	cfg := &config.Config{
		General: config.General{
			StartMonth: "2024-01",
		},
		Accounts: map[string]config.Account{
			"zz_savings":  {Label: "Savings", Type: "savings"},
			"aa_checking": {Label: "Checking", Type: "checking"},
		},
	}

	c := NewCompiler()
	expenses := map[string]config.ExpenseNode{
		"gym": {Cost: 80},
	}

	cashflows, err := c.flattenExpenses(cfg, expenses, []string{"expenses"})
	if err != nil {
		t.Fatalf("flattenExpenses returned error: %v", err)
	}

	if cashflows[0].Account != "aa_checking" {
		t.Fatalf("expected default account 'aa_checking', got %s", cashflows[0].Account)
	}
}

func baseTestConfig() *config.Config {
	return &config.Config{
		General: config.General{
			StartMonth: "2024-01",
		},
		Accounts: map[string]config.Account{
			"checking": {Label: "Checking Account", Type: "checking"},
			"savings":  {Label: "Savings", Type: "savings"},
		},
		Events: map[string]config.Event{
			"move_in": {Label: "Move in", Month: "2024-02"},
		},
	}
}
