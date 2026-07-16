package domain

import (
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/yfernandes/uyuni/internal/config"
)

func TestCompilerCompile(t *testing.T) {
	cfg := &config.Config{
		General: config.General{
			BaseCurrency:  "USD",
			StartMonth:    "2024-01",
			HorizonMonths: 12,
			Locale:        "en-US",
			FX: map[string]float64{
				"BRL": 5.0,
			},
		},
		Accounts: map[string]config.Account{
			"checking": {
				Label:        "Checking Account",
				Type:         "checking",
				Currency:     "USD",
				StartBalance: 1000,
			},
			"savings": {
				Label:        "Savings",
				Type:         "savings",
				StartBalance: 5000,
			},
		},
		Events: map[string]config.Event{
			"bonus": {
				Label: "Year-end Bonus",
				Month: "2024-12",
			},
		},
		Income: map[string]config.Income{
			"salary": {
				Label:   "Monthly Salary",
				Kind:    "base",
				Amount:  5000,
				Account: "checking",
			},
		},
		Expenses: map[string]config.ExpenseNode{
			"rent": {
				Label:   "Rent",
				Cost:    1200,
				Account: "checking",
			},
		},
	}

	c := NewCompiler()
	model, err := c.Compile(cfg)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}

	// Verify model config
	if model.Config.BaseCurrency != "USD" {
		t.Errorf("expected base currency USD, got %s", model.Config.BaseCurrency)
	}
	if model.Config.HorizonMonths != 12 {
		t.Errorf("expected horizon 12, got %d", model.Config.HorizonMonths)
	}

	// Verify accounts
	if len(model.Accounts) != 2 {
		t.Errorf("expected 2 accounts, got %d", len(model.Accounts))
	}
	if acc, ok := model.Accounts["checking"]; !ok {
		t.Error("checking account not found")
	} else {
		if acc.Type != AccountTypeChecking {
			t.Errorf("expected checking type, got %s", acc.Type)
		}
		if acc.StartBalance != 1000 {
			t.Errorf("expected balance 1000, got %f", acc.StartBalance)
		}
		if acc.Currency != "USD" {
			t.Errorf("expected currency USD, got %s", acc.Currency)
		}
	}

	// Verify events
	if len(model.Events) != 1 {
		t.Errorf("expected 1 event, got %d", len(model.Events))
	}
	if evt, ok := model.Events["bonus"]; !ok {
		t.Error("bonus event not found")
	} else {
		if evt.Label != "Year-end Bonus" {
			t.Errorf("unexpected event label: %s", evt.Label)
		}
	}

	// Verify cashflows (income + expenses)
	if len(model.Cashflows) != 2 {
		t.Errorf("expected 2 cashflows (1 income + 1 expense), got %d", len(model.Cashflows))
	}

	// Find income cashflow
	var incomeCF *Cashflow
	for _, cf := range model.Cashflows {
		if cf.Kind == CashflowKindIncome {
			incomeCF = cf
			break
		}
	}
	if incomeCF == nil {
		t.Fatal("income cashflow not found")
	}
	if incomeCF.ID != "income.salary" {
		t.Errorf("unexpected income ID: %s", incomeCF.ID)
	}
	if incomeCF.Amount != 5000 {
		t.Errorf("expected income amount 5000, got %f", incomeCF.Amount)
	}

	// Find expense cashflow
	var expenseCF *Cashflow
	for _, cf := range model.Cashflows {
		if cf.Kind == CashflowKindExpense {
			expenseCF = cf
			break
		}
	}
	if expenseCF == nil {
		t.Fatal("expense cashflow not found")
	}
	if expenseCF.ID != "expenses.rent" {
		t.Errorf("unexpected expense ID: %s", expenseCF.ID)
	}
	if expenseCF.Amount != 1200 {
		t.Errorf("expected expense amount 1200, got %f", expenseCF.Amount)
	}
}

func TestFlattenExpensesSingleExpenseWithSchedule(t *testing.T) {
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

	cashflows, err := c.flattenExpenses(cfg, expenses, []string{"expenses"}, 1)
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

	cashflows, err := c.flattenExpenses(cfg, expenses, []string{"expenses"}, 1)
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

	cashflows, err := c.flattenExpenses(cfg, expenses, []string{"expenses"}, 1)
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

	_, err := c.flattenExpenses(cfg, expenses, []string{"expenses"}, 1)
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

	cashflows, err := c.flattenExpenses(cfg, expenses, []string{"expenses"}, 1)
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

	cashflows, err := c.flattenExpenses(cfg, expenses, []string{"expenses"}, 1)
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

func TestFlattenPurchases(t *testing.T) {
	tests := []struct {
		name           string
		purchases      map[string]config.PurchaseNode
		defaults       config.PurchaseDefaults
		parentPath     []string
		parentPriority int
		expectedCount  int
		checkFn        func(t *testing.T, purchases []*Purchase)
		shouldError    bool
	}{
		{
			name: "absolute priority ignores parent",
			purchases: map[string]config.PurchaseNode{
				"tech": {
					Priority: &config.Priority{Mode: "absolute", Level: 50},
					Cost:     1000,
				},
			},
			parentPath:     []string{},
			parentPriority: 100,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].EffectivePriority != 50 {
					t.Errorf("expected priority 50, got %d", purchases[0].EffectivePriority)
				}
			},
		},
		{
			name: "relative priority adds to parent",
			purchases: map[string]config.PurchaseNode{
				"laptop": {
					Priority: &config.Priority{Mode: "relative", Level: 10},
					Cost:     3000,
				},
			},
			parentPath:     []string{},
			parentPriority: 100,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].EffectivePriority != 110 {
					t.Errorf("expected priority 110, got %d", purchases[0].EffectivePriority)
				}
			},
		},
		{
			name: "no priority inherits from parent",
			purchases: map[string]config.PurchaseNode{
				"phone": {
					Cost: 1500,
				},
			},
			parentPath:     []string{},
			parentPriority: 50,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].EffectivePriority != 50 {
					t.Errorf("expected priority 50, got %d", purchases[0].EffectivePriority)
				}
			},
		},
		{
			name: "shorthand $P creates relative priority",
			purchases: map[string]config.PurchaseNode{
				"upgrade": {
					P:    intPtr(-5),
					Cost: 500,
				},
			},
			parentPath:     []string{},
			parentPriority: 100,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].EffectivePriority != 95 {
					t.Errorf("expected priority 95, got %d", purchases[0].EffectivePriority)
				}
			},
		},
		{
			name: "nested categories with mixed priority modes",
			purchases: map[string]config.PurchaseNode{
				"tech": {
					Priority: &config.Priority{Mode: "absolute", Level: 100},
					Children: map[string]config.PurchaseNode{
						"laptop": {
							Priority: &config.Priority{Mode: "relative", Level: 5},
							Cost:     3000,
						},
						"phone": {
							P:    intPtr(-10),
							Cost: 800,
						},
					},
				},
			},
			parentPath:     []string{},
			parentPriority: 0,
			expectedCount:  2,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				// laptop: absolute 100 + relative 5 = 105
				if purchases[0].EffectivePriority != 105 {
					t.Errorf("expected laptop priority 105, got %d", purchases[0].EffectivePriority)
				}
				// phone: absolute 100 + relative -10 = 90
				if purchases[1].EffectivePriority != 90 {
					t.Errorf("expected phone priority 90, got %d", purchases[1].EffectivePriority)
				}
			},
		},
		{
			name: "deep nesting (3+ levels) with priority propagation",
			purchases: map[string]config.PurchaseNode{
				"electronics": {
					Priority: &config.Priority{Mode: "absolute", Level: 50},
					Children: map[string]config.PurchaseNode{
						"computers": {
							P: intPtr(10),
							Children: map[string]config.PurchaseNode{
								"laptop": {
									P:    intPtr(5),
									Cost: 2000,
								},
							},
						},
					},
				},
			},
			parentPath:     []string{},
			parentPriority: 0,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				// electronics: absolute 50
				// computers: 50 + relative 10 = 60
				// laptop: 60 + relative 5 = 65
				if purchases[0].EffectivePriority != 65 {
					t.Errorf("expected priority 65, got %d", purchases[0].EffectivePriority)
				}
				if purchases[0].CategoryPath[0] != "electronics" {
					t.Errorf("expected category path to start with electronics")
				}
				if purchases[0].CategoryPath[1] != "computers" {
					t.Errorf("expected category path to include computers")
				}
			},
		},
		{
			name: "zero priority",
			purchases: map[string]config.PurchaseNode{
				"free": {
					Priority: &config.Priority{Mode: "absolute", Level: 0},
					Cost:     0,
				},
			},
			parentPath:     []string{},
			parentPriority: 100,
			expectedCount:  0,
			shouldError:    true,
		},
		{
			name: "negative relative priority",
			purchases: map[string]config.PurchaseNode{
				"low_priority": {
					P:    intPtr(-50),
					Cost: 100,
				},
			},
			parentPath:     []string{},
			parentPriority: 100,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].EffectivePriority != 50 {
					t.Errorf("expected priority 50, got %d", purchases[0].EffectivePriority)
				}
			},
		},
		{
			name: "large priority numbers",
			purchases: map[string]config.PurchaseNode{
				"critical": {
					Priority: &config.Priority{Mode: "absolute", Level: 10000},
					Cost:     5000,
				},
			},
			parentPath:     []string{},
			parentPriority: 5000,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].EffectivePriority != 10000 {
					t.Errorf("expected priority 10000, got %d", purchases[0].EffectivePriority)
				}
			},
		},
		{
			name: "multiple items at same level",
			purchases: map[string]config.PurchaseNode{
				"item1": {
					Cost: 100,
				},
				"item2": {
					Priority: &config.Priority{Mode: "relative", Level: 10},
					Cost:     200,
				},
				"item3": {
					P:    intPtr(-5),
					Cost: 300,
				},
			},
			parentPath:     []string{},
			parentPriority: 50,
			expectedCount:  3,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				priorities := map[string]int{
					"item1": 50,
					"item2": 60,
					"item3": 45,
				}
				for _, p := range purchases {
					expected := priorities[p.Label]
					if p.EffectivePriority != expected {
						t.Errorf("%s: expected priority %d, got %d", p.Label, expected, p.EffectivePriority)
					}
				}
			},
		},
		{
			name: "category with no cost (only children)",
			purchases: map[string]config.PurchaseNode{
				"tech": {
					Priority: &config.Priority{Mode: "absolute", Level: 100},
					Children: map[string]config.PurchaseNode{
						"laptop": {
							Cost: 3000,
						},
					},
				},
			},
			parentPath:     []string{},
			parentPriority: 0,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].CategoryPath[0] != "tech" || purchases[0].CategoryPath[1] != "laptop" {
					t.Errorf("expected category path to be [tech, laptop], got %v", purchases[0].CategoryPath)
				}
			},
		},
		{
			name: "error: node with neither cost nor children",
			purchases: map[string]config.PurchaseNode{
				"invalid": {
					Cost: 0,
				},
			},
			parentPath:     []string{},
			parentPriority: 0,
			shouldError:    true,
		},
		{
			name: "category path construction",
			purchases: map[string]config.PurchaseNode{
				"electronics": {
					Children: map[string]config.PurchaseNode{
						"computers": {
							Children: map[string]config.PurchaseNode{
								"laptop": {
									Cost: 3000,
								},
							},
						},
					},
				},
			},
			parentPath:     []string{"category1"},
			parentPriority: 0,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				expected := []string{"category1", "electronics", "computers", "laptop"}
				if len(purchases[0].CategoryPath) != len(expected) {
					t.Errorf("category path length mismatch: expected %d, got %d", len(expected), len(purchases[0].CategoryPath))
				}
				for i, exp := range expected {
					if purchases[0].CategoryPath[i] != exp {
						t.Errorf("category path[%d]: expected %q, got %q", i, exp, purchases[0].CategoryPath[i])
					}
				}
			},
		},
		{
			name: "ID format",
			purchases: map[string]config.PurchaseNode{
				"tech": {
					Children: map[string]config.PurchaseNode{
						"laptop": {
							Cost: 3000,
						},
					},
				},
			},
			parentPath:     []string{},
			parentPriority: 0,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].ID != "purchases.tech.laptop" {
					t.Errorf("expected ID 'purchases.tech.laptop', got %q", purchases[0].ID)
				}
			},
		},
	}

	compiler := NewCompiler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			purchases, _, err := compiler.flattenPurchases(baseTestConfig(), tt.purchases, tt.defaults, tt.parentPath, tt.parentPriority, 1)

			if tt.shouldError && err == nil {
				t.Errorf("expected error, got nil")
				return
			}
			if !tt.shouldError && err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(purchases) != tt.expectedCount {
				t.Errorf("expected %d purchases, got %d", tt.expectedCount, len(purchases))
			}

			if tt.checkFn != nil && !tt.shouldError {
				tt.checkFn(t, purchases)
			}
		})
	}
}

func TestEffectivePriority(t *testing.T) {
	tests := []struct {
		name           string
		parentPriority int
		mode           string
		level          int
		expected       int
	}{
		{"absolute ignores parent", 100, "absolute", 50, 50},
		{"relative adds positive", 100, "relative", 10, 110},
		{"relative adds negative", 100, "relative", -50, 50},
		{"absolute zero", 100, "absolute", 0, 0},
		{"relative zero", 100, "relative", 0, 100},
		{"deep relative", 1000, "relative", 100, 1100},
	}

	compiler := NewCompiler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			purchases, _, err := compiler.flattenPurchases(
				baseTestConfig(),
				map[string]config.PurchaseNode{
					"item": {
						Priority: &config.Priority{Mode: tt.mode, Level: tt.level},
						Cost:     100,
					},
				},
				config.PurchaseDefaults{},
				[]string{},
				tt.parentPriority,
				1,
			)

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(purchases) != 1 {
				t.Errorf("expected 1 purchase, got %d", len(purchases))
				return
			}

			if purchases[0].EffectivePriority != tt.expected {
				t.Errorf("expected priority %d, got %d", tt.expected, purchases[0].EffectivePriority)
			}
		})
	}
}

func TestParseMonth(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    time.Time
		wantErr bool
	}{
		{
			name:  "valid month january",
			input: "2025-01",
			want:  time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "valid month december",
			input: "2025-12",
			want:  time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "valid month june",
			input: "2025-06",
			want:  time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "valid month february",
			input: "2024-02",
			want:  time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:    "invalid format missing month",
			input:   "2025",
			wantErr: true,
		},
		{
			name:    "invalid format extra characters",
			input:   "2025-01-01",
			wantErr: true,
		},
		{
			name:    "invalid format bad separator",
			input:   "2025/01",
			wantErr: true,
		},
		{
			name:    "invalid month 13",
			input:   "2025-13",
			wantErr: true,
		},
		{
			name:    "invalid month 00",
			input:   "2025-00",
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
		{
			name:    "invalid format letters",
			input:   "invalid",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseMonth(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseMonth(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("parseMonth(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestResolveEventMonth(t *testing.T) {
	compiler := NewCompiler()

	cfg := &config.Config{
		Events: map[string]config.Event{
			"birthday": {
				Label: "My Birthday",
				Month: "2025-06",
			},
			"anniversary": {
				Label: "Our Anniversary",
				Month: "2025-12",
			},
			"invalid_month": {
				Label: "Event with bad month",
				Month: "2025-13",
			},
			"planned_move": {
				Label:  "Planned move",
				Status: "planned",
			},
		},
	}

	tests := []struct {
		name    string
		eventID string
		want    time.Time
		wantErr bool
	}{
		{
			name:    "resolve valid event",
			eventID: "birthday",
			want:    time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:    "resolve another valid event",
			eventID: "anniversary",
			want:    time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:    "event not found",
			eventID: "unknown",
			wantErr: true,
		},
		{
			name:    "invalid month in event",
			eventID: "invalid_month",
			wantErr: true,
		},
		{
			name:    "planned unscheduled event",
			eventID: "planned_move",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := compiler.resolveEventMonth(cfg, tt.eventID)
			if (err != nil) != tt.wantErr {
				t.Errorf("resolveEventMonth(%q) error = %v, wantErr %v", tt.eventID, err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("resolveEventMonth(%q) = %v, want %v", tt.eventID, got, tt.want)
			}
		})
	}
}

// intPtr is a helper function to create a pointer to an int
func intPtr(i int) *int {
	return &i
}

func TestCompileAccounts(t *testing.T) {
	tests := []struct {
		name        string
		cfg         *config.Config
		wantCount   int
		checkFn     func(t *testing.T, accounts map[string]*Account)
		shouldError bool
	}{
		{
			name: "all account types",
			cfg: &config.Config{
				General: config.General{BaseCurrency: "USD"},
				Accounts: map[string]config.Account{
					"checking": {Type: "checking", Currency: "USD", StartBalance: 1000},
					"savings":  {Type: "savings", Currency: "USD", StartBalance: 5000},
					"invest":   {Type: "investment", Currency: "USD", StartBalance: 10000},
					"cash":     {Type: "cash", Currency: "BRL", StartBalance: 500},
					"credit":   {Type: "credit", Currency: "USD", StartBalance: -2000},
				},
			},
			wantCount: 5,
			checkFn: func(t *testing.T, accounts map[string]*Account) {
				if accounts["checking"].Type != AccountTypeChecking {
					t.Errorf("expected checking type, got %s", accounts["checking"].Type)
				}
				if accounts["savings"].Type != AccountTypeSavings {
					t.Errorf("expected savings type, got %s", accounts["savings"].Type)
				}
				if accounts["invest"].Type != AccountTypeInvestment {
					t.Errorf("expected investment type, got %s", accounts["invest"].Type)
				}
				if accounts["cash"].Type != AccountTypeCash {
					t.Errorf("expected cash type, got %s", accounts["cash"].Type)
				}
				if accounts["credit"].Type != AccountTypeCredit {
					t.Errorf("expected credit type, got %s", accounts["credit"].Type)
				}
			},
		},
		{
			name: "currency defaults to base currency",
			cfg: &config.Config{
				General: config.General{BaseCurrency: "BRL"},
				Accounts: map[string]config.Account{
					"checking": {Type: "checking", StartBalance: 1000},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, accounts map[string]*Account) {
				if accounts["checking"].Currency != "BRL" {
					t.Errorf("expected currency BRL, got %s", accounts["checking"].Currency)
				}
			},
		},
		{
			name: "explicit currency overrides base currency",
			cfg: &config.Config{
				General: config.General{BaseCurrency: "BRL"},
				Accounts: map[string]config.Account{
					"usd_account": {Type: "checking", Currency: "USD", StartBalance: 1000},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, accounts map[string]*Account) {
				if accounts["usd_account"].Currency != "USD" {
					t.Errorf("expected currency USD, got %s", accounts["usd_account"].Currency)
				}
			},
		},
		{
			name: "label defaults to id",
			cfg: &config.Config{
				General: config.General{BaseCurrency: "USD"},
				Accounts: map[string]config.Account{
					"my_account": {Type: "checking", StartBalance: 1000},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, accounts map[string]*Account) {
				if accounts["my_account"].Label != "my_account" {
					t.Errorf("expected label 'my_account', got %s", accounts["my_account"].Label)
				}
			},
		},
		{
			name: "explicit label overrides id",
			cfg: &config.Config{
				General: config.General{BaseCurrency: "USD"},
				Accounts: map[string]config.Account{
					"checking": {Type: "checking", Label: "My Checking Account", StartBalance: 1000},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, accounts map[string]*Account) {
				if accounts["checking"].Label != "My Checking Account" {
					t.Errorf("expected label 'My Checking Account', got %s", accounts["checking"].Label)
				}
			},
		},
		{
			name: "start balance is preserved",
			cfg: &config.Config{
				General: config.General{BaseCurrency: "USD"},
				Accounts: map[string]config.Account{
					"savings": {Type: "savings", StartBalance: 12345.67},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, accounts map[string]*Account) {
				if accounts["savings"].StartBalance != 12345.67 {
					t.Errorf("expected balance 12345.67, got %f", accounts["savings"].StartBalance)
				}
			},
		},
		{
			name: "metadata is preserved",
			cfg: &config.Config{
				General: config.General{BaseCurrency: "USD"},
				Accounts: map[string]config.Account{
					"checking": {
						Type:         "checking",
						StartBalance: 1000,
						Meta: map[string]interface{}{
							"bank":   "Example Bank",
							"branch": "001",
						},
					},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, accounts map[string]*Account) {
				if accounts["checking"].Metadata["bank"] != "Example Bank" {
					t.Errorf("expected metadata bank 'Example Bank', got %v", accounts["checking"].Metadata["bank"])
				}
				if accounts["checking"].Metadata["branch"] != "001" {
					t.Errorf("expected metadata branch '001', got %v", accounts["checking"].Metadata["branch"])
				}
			},
		},
		{
			name: "invalid account type",
			cfg: &config.Config{
				General: config.General{BaseCurrency: "USD"},
				Accounts: map[string]config.Account{
					"invalid": {Type: "invalid_type", StartBalance: 1000},
				},
			},
			shouldError: true,
		},
		{
			name: "no accounts (error)",
			cfg: &config.Config{
				General:  config.General{BaseCurrency: "USD"},
				Accounts: map[string]config.Account{},
			},
			shouldError: true,
		},
	}

	compiler := NewCompiler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accounts, err := compiler.compileAccounts(tt.cfg)

			if tt.shouldError && err == nil {
				t.Errorf("expected error, got nil")
				return
			}
			if !tt.shouldError && err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if !tt.shouldError {
				if len(accounts) != tt.wantCount {
					t.Errorf("expected %d accounts, got %d", tt.wantCount, len(accounts))
				}

				if tt.checkFn != nil {
					tt.checkFn(t, accounts)
				}
			}
		})
	}
}

func TestCompileEvents(t *testing.T) {
	tests := []struct {
		name        string
		cfg         *config.Config
		wantCount   int
		checkFn     func(t *testing.T, events map[string]*Event)
		shouldError bool
	}{
		{
			name: "empty events map (valid)",
			cfg: &config.Config{
				Events: map[string]config.Event{},
			},
			wantCount: 0,
		},
		{
			name: "single event",
			cfg: &config.Config{
				Events: map[string]config.Event{
					"birthday": {
						Label: "My Birthday",
						Month: "2025-06",
					},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, events map[string]*Event) {
				evt := events["birthday"]
				if evt.ID != "birthday" {
					t.Errorf("expected ID 'birthday', got %s", evt.ID)
				}
				if evt.Label != "My Birthday" {
					t.Errorf("expected label 'My Birthday', got %s", evt.Label)
				}
				expectedMonth := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
				if evt.Month != expectedMonth {
					t.Errorf("expected month %v, got %v", expectedMonth, evt.Month)
				}
			},
		},
		{
			name: "multiple events",
			cfg: &config.Config{
				Events: map[string]config.Event{
					"event1": {Month: "2025-01"},
					"event2": {Month: "2025-06"},
					"event3": {Month: "2025-12"},
				},
			},
			wantCount: 3,
			checkFn: func(t *testing.T, events map[string]*Event) {
				if _, ok := events["event1"]; !ok {
					t.Error("event1 not found")
				}
				if _, ok := events["event2"]; !ok {
					t.Error("event2 not found")
				}
				if _, ok := events["event3"]; !ok {
					t.Error("event3 not found")
				}
			},
		},
		{
			name: "label defaults to id",
			cfg: &config.Config{
				Events: map[string]config.Event{
					"birthday": {Month: "2025-06"},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, events map[string]*Event) {
				if events["birthday"].Label != "birthday" {
					t.Errorf("expected label to default to 'birthday', got %s", events["birthday"].Label)
				}
			},
		},
		{
			name: "explicit label overrides id",
			cfg: &config.Config{
				Events: map[string]config.Event{
					"event1": {
						Label: "Important Event",
						Month: "2025-06",
					},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, events map[string]*Event) {
				if events["event1"].Label != "Important Event" {
					t.Errorf("expected label 'Important Event', got %s", events["event1"].Label)
				}
			},
		},
		{
			name: "tags are preserved",
			cfg: &config.Config{
				Events: map[string]config.Event{
					"birthday": {
						Month: "2025-06",
						Tags:  []string{"personal", "important"},
					},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, events map[string]*Event) {
				tags := events["birthday"].Tags
				if len(tags) != 2 {
					t.Errorf("expected 2 tags, got %d", len(tags))
				}
				if tags[0] != "personal" || tags[1] != "important" {
					t.Errorf("unexpected tags: %v", tags)
				}
			},
		},
		{
			name: "invalid month format",
			cfg: &config.Config{
				Events: map[string]config.Event{
					"invalid": {
						Month: "2025-13",
					},
				},
			},
			shouldError: true,
		},
		{
			name: "invalid month format (wrong separator)",
			cfg: &config.Config{
				Events: map[string]config.Event{
					"invalid": {
						Month: "2025/06",
					},
				},
			},
			shouldError: true,
		},
	}

	compiler := NewCompiler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events, err := compiler.compileEvents(tt.cfg)

			if tt.shouldError && err == nil {
				t.Errorf("expected error, got nil")
				return
			}
			if !tt.shouldError && err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if !tt.shouldError {
				if len(events) != tt.wantCount {
					t.Errorf("expected %d events, got %d", tt.wantCount, len(events))
				}

				if tt.checkFn != nil {
					tt.checkFn(t, events)
				}
			}
		})
	}
}

func TestCompileIncome(t *testing.T) {
	tests := []struct {
		name        string
		cfg         *config.Config
		wantCount   int
		checkFn     func(t *testing.T, cashflows []*Cashflow)
		shouldError bool
	}{
		{
			name: "empty income map (valid)",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
			},
			wantCount: 0,
		},
		{
			name: "single income item",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Accounts: map[string]config.Account{
					"checking": {Type: "checking"},
				},
				Income: map[string]config.Income{
					"salary": {
						Label:   "Monthly Salary",
						Kind:    "base",
						Amount:  5000,
						Account: "checking",
					},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				cf := cashflows[0]
				if cf.ID != "income.salary" {
					t.Errorf("expected ID 'income.salary', got %s", cf.ID)
				}
				if cf.Label != "Monthly Salary" {
					t.Errorf("expected label 'Monthly Salary', got %s", cf.Label)
				}
				if cf.Kind != CashflowKindIncome {
					t.Errorf("expected kind income, got %s", cf.Kind)
				}
				if cf.Amount != 5000 {
					t.Errorf("expected amount 5000, got %f", cf.Amount)
				}
				if cf.Account != "checking" {
					t.Errorf("expected account 'checking', got %s", cf.Account)
				}
				if !reflect.DeepEqual(cf.CategoryPath, []string{"income", "salary"}) {
					t.Errorf("expected category path [income salary], got %v", cf.CategoryPath)
				}
			},
		},
		{
			name: "multiple income items",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Accounts: map[string]config.Account{
					"checking": {Type: "checking"},
				},
				Income: map[string]config.Income{
					"salary":    {Amount: 5000, Account: "checking"},
					"freelance": {Amount: 2000, Account: "checking"},
				},
			},
			wantCount: 2,
		},
		{
			name: "label defaults to id",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Accounts: map[string]config.Account{
					"checking": {Type: "checking"},
				},
				Income: map[string]config.Income{
					"salary": {
						Amount:  5000,
						Account: "checking",
					},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				if cashflows[0].Label != "salary" {
					t.Errorf("expected label to default to 'salary', got %s", cashflows[0].Label)
				}
			},
		},
		{
			name: "account resolution defaults to first account",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Accounts: map[string]config.Account{
					"zz_account": {Type: "checking"},
					"aa_account": {Type: "savings"},
				},
				Income: map[string]config.Income{
					"salary": {Amount: 5000},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				if cashflows[0].Account != "aa_account" {
					t.Errorf("expected default account 'aa_account', got %s", cashflows[0].Account)
				}
			},
		},
		{
			name: "default schedule is monthly recurring",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Accounts: map[string]config.Account{
					"checking": {Type: "checking"},
				},
				Income: map[string]config.Income{
					"salary": {Amount: 5000, Account: "checking"},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				if cashflows[0].Schedule.Kind != ScheduleKindRecurring {
					t.Errorf("expected recurring schedule, got %s", cashflows[0].Schedule.Kind)
				}
				if cashflows[0].Schedule.Frequency == nil {
					t.Error("expected frequency to be set")
				} else {
					if cashflows[0].Schedule.Frequency.Unit != FrequencyUnitMonth {
						t.Errorf("expected monthly frequency, got %s", cashflows[0].Schedule.Frequency.Unit)
					}
					if cashflows[0].Schedule.Frequency.Every != 1 {
						t.Errorf("expected frequency every 1, got %d", cashflows[0].Schedule.Frequency.Every)
					}
				}
			},
		},
		{
			name: "metadata is preserved",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Accounts: map[string]config.Account{
					"checking": {Type: "checking"},
				},
				Income: map[string]config.Income{
					"salary": {
						Amount:  5000,
						Account: "checking",
						Meta: map[string]any{
							"source": "employer",
							"taxed":  true,
						},
					},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				if cashflows[0].Metadata["source"] != "employer" {
					t.Errorf("expected metadata source 'employer', got %v", cashflows[0].Metadata["source"])
				}
				if cashflows[0].Metadata["taxed"] != true {
					t.Errorf("expected metadata taxed true, got %v", cashflows[0].Metadata["taxed"])
				}
			},
		},
		{
			name: "negative amount should error",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Accounts: map[string]config.Account{
					"checking": {Type: "checking"},
				},
				Income: map[string]config.Income{
					"salary": {Amount: -5000, Account: "checking"},
				},
			},
			shouldError: true,
		},
		{
			name: "unsupported income kind (derived)",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Accounts: map[string]config.Account{
					"checking": {Type: "checking"},
				},
				Income: map[string]config.Income{
					"bonus": {
						Kind:    "derived",
						Amount:  1000,
						Account: "checking",
					},
				},
			},
			shouldError: true,
		},
		{
			name: "kind base is explicitly supported",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Accounts: map[string]config.Account{
					"checking": {Type: "checking"},
				},
				Income: map[string]config.Income{
					"salary": {
						Kind:    "base",
						Amount:  5000,
						Account: "checking",
					},
				},
			},
			wantCount: 1,
		},
		{
			name: "empty kind defaults to base",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Accounts: map[string]config.Account{
					"checking": {Type: "checking"},
				},
				Income: map[string]config.Income{
					"salary": {
						Amount:  5000,
						Account: "checking",
					},
				},
			},
			wantCount: 1,
		},
	}

	compiler := NewCompiler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cashflows, err := compiler.compileIncome(tt.cfg)

			if tt.shouldError && err == nil {
				t.Errorf("expected error, got nil")
				return
			}
			if !tt.shouldError && err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if !tt.shouldError {
				if len(cashflows) != tt.wantCount {
					t.Errorf("expected %d cashflows, got %d", tt.wantCount, len(cashflows))
				}

				if tt.checkFn != nil {
					tt.checkFn(t, cashflows)
				}
			}
		})
	}
}

func TestCompileDebts(t *testing.T) {
	tests := []struct {
		name        string
		cfg         *config.Config
		wantCount   int
		checkFn     func(t *testing.T, cashflows []*Cashflow)
		shouldError bool
	}{
		{
			name: "empty debts map (valid)",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
			},
			wantCount: 0,
		},
		{
			name: "single debt with fixed repayment",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Debts: map[string]config.Debt{
					"car_loan": {
						Label:   "Car Loan",
						Account: "checking",
						Repayment: config.Repayment{
							Amount: config.RepaymentAmount{
								Mode:  "fixed",
								Value: 500,
							},
							Schedule: config.Schedule{
								Kind:       "recurring",
								StartMonth: "2024-01",
								Frequency: &config.Frequency{
									Unit:  "month",
									Every: 1,
								},
							},
						},
					},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				cf := cashflows[0]
				if cf.ID != "debts.car_loan" {
					t.Errorf("expected ID 'debts.car_loan', got %s", cf.ID)
				}
				if cf.Label != "Car Loan" {
					t.Errorf("expected label 'Car Loan', got %s", cf.Label)
				}
				if cf.Kind != CashflowKindDebt {
					t.Errorf("expected kind debt, got %s", cf.Kind)
				}
				if cf.Amount != 500 {
					t.Errorf("expected amount 500, got %f", cf.Amount)
				}
				if cf.Account != "checking" {
					t.Errorf("expected account 'checking', got %s", cf.Account)
				}
				if !reflect.DeepEqual(cf.CategoryPath, []string{"debts", "car_loan"}) {
					t.Errorf("expected category path [debts car_loan], got %v", cf.CategoryPath)
				}
			},
		},
		{
			name: "friendly amount_due debt normalized to pay in full",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Debts: map[string]config.Debt{
					"credit_card": {
						Label:     "Credit Card Debt",
						Principal: 6260.84,
						Account:   "checking",
						Interest:  &config.Interest{Rate: 12, Period: "month", Compounds: "monthly"},
						Repayment: config.Repayment{
							Amount:   config.RepaymentAmount{Mode: "fixed", Value: 6260.84},
							Schedule: config.Schedule{Kind: "once", StartMonth: "2024-05"},
						},
					},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				cf := cashflows[0]
				if cf.Amount != 6260.84 {
					t.Errorf("expected pay-in-full amount 6260.84, got %f", cf.Amount)
				}
				if cf.Principal != 6260.84 {
					t.Errorf("expected principal 6260.84, got %f", cf.Principal)
				}
				if cf.Schedule.Kind != ScheduleKindOnce {
					t.Errorf("expected once schedule, got %s", cf.Schedule.Kind)
				}
				if cf.InterestCompounds != "monthly" {
					t.Errorf("expected monthly compounding to be preserved, got %q", cf.InterestCompounds)
				}
				expectedStart := time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)
				if cf.Schedule.StartMonth != expectedStart {
					t.Errorf("expected start month %v, got %v", expectedStart, cf.Schedule.StartMonth)
				}
			},
		},
		{
			name: "multiple debts",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Debts: map[string]config.Debt{
					"car_loan": {
						Account: "checking",
						Repayment: config.Repayment{
							Amount:   config.RepaymentAmount{Mode: "fixed", Value: 500},
							Schedule: config.Schedule{Kind: "recurring", StartMonth: "2024-01"},
						},
					},
					"student_loan": {
						Account: "checking",
						Repayment: config.Repayment{
							Amount:   config.RepaymentAmount{Mode: "fixed", Value: 300},
							Schedule: config.Schedule{Kind: "recurring", StartMonth: "2024-01"},
						},
					},
				},
			},
			wantCount: 2,
		},
		{
			name: "label defaults to id",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Debts: map[string]config.Debt{
					"car_loan": {
						Account: "checking",
						Repayment: config.Repayment{
							Amount:   config.RepaymentAmount{Mode: "fixed", Value: 500},
							Schedule: config.Schedule{Kind: "recurring", StartMonth: "2024-01"},
						},
					},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				if cashflows[0].Label != "car_loan" {
					t.Errorf("expected label to default to 'car_loan', got %s", cashflows[0].Label)
				}
			},
		},
		{
			name: "metadata is preserved",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Debts: map[string]config.Debt{
					"car_loan": {
						Account: "checking",
						Meta: map[string]any{
							"bank":     "Example Bank",
							"interest": 5.5,
						},
						Repayment: config.Repayment{
							Amount:   config.RepaymentAmount{Mode: "fixed", Value: 500},
							Schedule: config.Schedule{Kind: "recurring", StartMonth: "2024-01"},
						},
					},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				if cashflows[0].Metadata["bank"] != "Example Bank" {
					t.Errorf("expected metadata bank 'Example Bank', got %v", cashflows[0].Metadata["bank"])
				}
				if cashflows[0].Metadata["interest"] != 5.5 {
					t.Errorf("expected metadata interest 5.5, got %v", cashflows[0].Metadata["interest"])
				}
			},
		},
		{
			name: "unsupported repayment mode (percentage)",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Debts: map[string]config.Debt{
					"loan": {
						Account: "checking",
						Repayment: config.Repayment{
							Amount:   config.RepaymentAmount{Mode: "percentage", Value: 10},
							Schedule: config.Schedule{Kind: "recurring", StartMonth: "2024-01"},
						},
					},
				},
			},
			shouldError: true,
		},
		{
			name: "zero repayment amount should error",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Debts: map[string]config.Debt{
					"loan": {
						Account: "checking",
						Repayment: config.Repayment{
							Amount:   config.RepaymentAmount{Mode: "fixed", Value: 0},
							Schedule: config.Schedule{Kind: "recurring", StartMonth: "2024-01"},
						},
					},
				},
			},
			shouldError: true,
		},
		{
			name: "negative repayment amount should error",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Debts: map[string]config.Debt{
					"loan": {
						Account: "checking",
						Repayment: config.Repayment{
							Amount:   config.RepaymentAmount{Mode: "fixed", Value: -100},
							Schedule: config.Schedule{Kind: "recurring", StartMonth: "2024-01"},
						},
					},
				},
			},
			shouldError: true,
		},
		{
			name: "schedule is compiled correctly",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
				Debts: map[string]config.Debt{
					"loan": {
						Account: "checking",
						Repayment: config.Repayment{
							Amount: config.RepaymentAmount{Mode: "fixed", Value: 500},
							Schedule: config.Schedule{
								Kind:       "recurring",
								StartMonth: "2024-06",
								Frequency: &config.Frequency{
									Unit:  "month",
									Every: 1,
								},
							},
						},
					},
				},
			},
			wantCount: 1,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				if cashflows[0].Schedule.Kind != ScheduleKindRecurring {
					t.Errorf("expected recurring schedule, got %s", cashflows[0].Schedule.Kind)
				}
				expectedStart := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
				if cashflows[0].Schedule.StartMonth != expectedStart {
					t.Errorf("expected start month %v, got %v", expectedStart, cashflows[0].Schedule.StartMonth)
				}
			},
		},
	}

	compiler := NewCompiler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cashflows, err := compiler.compileDebts(tt.cfg)

			if tt.shouldError && err == nil {
				t.Errorf("expected error, got nil")
				return
			}
			if !tt.shouldError && err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if !tt.shouldError {
				if len(cashflows) != tt.wantCount {
					t.Errorf("expected %d cashflows, got %d", tt.wantCount, len(cashflows))
				}

				if tt.checkFn != nil {
					tt.checkFn(t, cashflows)
				}
			}
		})
	}
}

func TestCompileInvestmentPolicy(t *testing.T) {
	tests := []struct {
		name        string
		cfg         *config.Config
		checkFn     func(t *testing.T, policy *InvestmentPolicy)
		shouldError bool
	}{
		{
			name: "disabled investment policy",
			cfg: &config.Config{
				ForcedInvestments: &config.ForcedInvestments{
					Enabled: false,
				},
			},
			checkFn: func(t *testing.T, policy *InvestmentPolicy) {
				if policy != nil {
					t.Error("expected nil policy for disabled investments")
				}
			},
		},
		{
			name: "nil investment policy",
			cfg:  &config.Config{},
			checkFn: func(t *testing.T, policy *InvestmentPolicy) {
				if policy != nil {
					t.Error("expected nil policy when ForcedInvestments is nil")
				}
			},
		},
		{
			name: "fixed amount mode",
			cfg: &config.Config{
				ForcedInvestments: &config.ForcedInvestments{
					Enabled: true,
					Frequency: config.Frequency{
						Unit:  "month",
						Every: 1,
					},
					Amount: config.InvestmentAmount{
						Mode:  "fixed",
						Value: 1000,
					},
				},
			},
			checkFn: func(t *testing.T, policy *InvestmentPolicy) {
				if !policy.Enabled {
					t.Error("expected policy to be enabled")
				}
				if policy.AmountMode != InvestmentAmountModeFixed {
					t.Errorf("expected fixed amount mode, got %s", policy.AmountMode)
				}
				if policy.AmountValue != 1000 {
					t.Errorf("expected amount value 1000, got %f", policy.AmountValue)
				}
			},
		},
		{
			name: "percent_of amount mode",
			cfg: &config.Config{
				ForcedInvestments: &config.ForcedInvestments{
					Enabled: true,
					Frequency: config.Frequency{
						Unit:  "month",
						Every: 1,
					},
					Amount: config.InvestmentAmount{
						Mode:      "percent_of",
						Value:     20,
						PercentOf: "income.salary",
					},
				},
			},
			checkFn: func(t *testing.T, policy *InvestmentPolicy) {
				if policy.AmountMode != InvestmentAmountModePercentOf {
					t.Errorf("expected percent_of amount mode, got %s", policy.AmountMode)
				}
				if policy.AmountValue != 20 {
					t.Errorf("expected amount value 20, got %f", policy.AmountValue)
				}
				if policy.AmountRef != "income.salary" {
					t.Errorf("expected amount ref 'income.salary', got %s", policy.AmountRef)
				}
			},
		},
		{
			name: "monthly frequency",
			cfg: &config.Config{
				ForcedInvestments: &config.ForcedInvestments{
					Enabled: true,
					Frequency: config.Frequency{
						Unit:  "month",
						Every: 1,
					},
					Amount: config.InvestmentAmount{
						Mode:  "fixed",
						Value: 1000,
					},
				},
			},
			checkFn: func(t *testing.T, policy *InvestmentPolicy) {
				if policy.Frequency.Unit != FrequencyUnitMonth {
					t.Errorf("expected month frequency, got %s", policy.Frequency.Unit)
				}
				if policy.Frequency.Every != 1 {
					t.Errorf("expected frequency every 1, got %d", policy.Frequency.Every)
				}
			},
		},
		{
			name: "yearly frequency",
			cfg: &config.Config{
				ForcedInvestments: &config.ForcedInvestments{
					Enabled: true,
					Frequency: config.Frequency{
						Unit:  "year",
						Every: 1,
					},
					Amount: config.InvestmentAmount{
						Mode:  "fixed",
						Value: 12000,
					},
				},
			},
			checkFn: func(t *testing.T, policy *InvestmentPolicy) {
				if policy.Frequency.Unit != FrequencyUnitYear {
					t.Errorf("expected year frequency, got %s", policy.Frequency.Unit)
				}
			},
		},
		{
			name: "unsupported frequency unit",
			cfg: &config.Config{
				ForcedInvestments: &config.ForcedInvestments{
					Enabled: true,
					Frequency: config.Frequency{
						Unit:  "week",
						Every: 1,
					},
					Amount: config.InvestmentAmount{
						Mode:  "fixed",
						Value: 100,
					},
				},
			},
			shouldError: true,
		},
		{
			name: "unsupported amount mode",
			cfg: &config.Config{
				ForcedInvestments: &config.ForcedInvestments{
					Enabled: true,
					Frequency: config.Frequency{
						Unit:  "month",
						Every: 1,
					},
					Amount: config.InvestmentAmount{
						Mode:  "dynamic",
						Value: 100,
					},
				},
			},
			shouldError: true,
		},
		{
			name: "trigger with >= operator",
			cfg: &config.Config{
				ForcedInvestments: &config.ForcedInvestments{
					Enabled: true,
					Frequency: config.Frequency{
						Unit:  "month",
						Every: 1,
					},
					Amount: config.InvestmentAmount{
						Mode:  "fixed",
						Value: 1000,
					},
					Trigger: &config.InvestmentTrigger{
						Condition: config.TriggerCondition{
							Account: "savings",
							Op:      ">=",
							Value:   10000,
						},
						TargetAccount: "investment",
					},
				},
			},
			checkFn: func(t *testing.T, policy *InvestmentPolicy) {
				if policy.TriggerAccount != "savings" {
					t.Errorf("expected trigger account 'savings', got %s", policy.TriggerAccount)
				}
				if policy.TriggerOp != ComparisonOpGTE {
					t.Errorf("expected GTE operator, got %s", policy.TriggerOp)
				}
				if policy.TriggerValue != 10000 {
					t.Errorf("expected trigger value 10000, got %f", policy.TriggerValue)
				}
				if policy.TargetAccount != "investment" {
					t.Errorf("expected target account 'investment', got %s", policy.TargetAccount)
				}
			},
		},
		{
			name: "trigger with all comparison operators",
			cfg: &config.Config{
				ForcedInvestments: &config.ForcedInvestments{
					Enabled: true,
					Frequency: config.Frequency{
						Unit:  "month",
						Every: 1,
					},
					Amount: config.InvestmentAmount{
						Mode:  "fixed",
						Value: 1000,
					},
					Trigger: &config.InvestmentTrigger{
						Condition: config.TriggerCondition{
							Account: "checking",
							Op:      "<=",
							Value:   1000,
						},
						TargetAccount: "savings",
					},
				},
			},
			checkFn: func(t *testing.T, policy *InvestmentPolicy) {
				if policy.TriggerOp != ComparisonOpLTE {
					t.Errorf("expected LTE operator, got %s", policy.TriggerOp)
				}
			},
		},
		{
			name: "unsupported trigger operator",
			cfg: &config.Config{
				ForcedInvestments: &config.ForcedInvestments{
					Enabled: true,
					Frequency: config.Frequency{
						Unit:  "month",
						Every: 1,
					},
					Amount: config.InvestmentAmount{
						Mode:  "fixed",
						Value: 1000,
					},
					Trigger: &config.InvestmentTrigger{
						Condition: config.TriggerCondition{
							Account: "checking",
							Op:      "!=",
							Value:   1000,
						},
						TargetAccount: "savings",
					},
				},
			},
			shouldError: true,
		},
	}

	compiler := NewCompiler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy, err := compiler.compileInvestmentPolicy(tt.cfg)

			if tt.shouldError && err == nil {
				t.Errorf("expected error, got nil")
				return
			}
			if !tt.shouldError && err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if !tt.shouldError && tt.checkFn != nil {
				tt.checkFn(t, policy)
			}
		})
	}
}

func TestCompileSchedule(t *testing.T) {
	tests := []struct {
		name        string
		cfg         *config.Config
		schedule    *config.Schedule
		checkFn     func(t *testing.T, schedule RecurrenceSchedule)
		shouldError bool
	}{
		{
			name: "nil schedule defaults to monthly recurring",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
			},
			schedule: nil,
			checkFn: func(t *testing.T, schedule RecurrenceSchedule) {
				if schedule.Kind != ScheduleKindRecurring {
					t.Errorf("expected recurring schedule, got %s", schedule.Kind)
				}
				if schedule.Frequency == nil {
					t.Error("expected frequency to be set")
				} else {
					if schedule.Frequency.Unit != FrequencyUnitMonth {
						t.Errorf("expected month unit, got %s", schedule.Frequency.Unit)
					}
					if schedule.Frequency.Every != 1 {
						t.Errorf("expected every 1, got %d", schedule.Frequency.Every)
					}
				}
				expectedStart := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
				if schedule.StartMonth != expectedStart {
					t.Errorf("expected start month %v, got %v", expectedStart, schedule.StartMonth)
				}
			},
		},
		{
			name: "recurring schedule with explicit frequency",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
			},
			schedule: &config.Schedule{
				Kind: "recurring",
				Frequency: &config.Frequency{
					Unit:  "month",
					Every: 3,
				},
				StartMonth: "2024-02",
			},
			checkFn: func(t *testing.T, schedule RecurrenceSchedule) {
				if schedule.Kind != ScheduleKindRecurring {
					t.Errorf("expected recurring schedule, got %s", schedule.Kind)
				}
				if schedule.Frequency.Every != 3 {
					t.Errorf("expected every 3, got %d", schedule.Frequency.Every)
				}
				expectedStart := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
				if schedule.StartMonth != expectedStart {
					t.Errorf("expected start month %v, got %v", expectedStart, schedule.StartMonth)
				}
			},
		},
		{
			name: "once schedule",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
			},
			schedule: &config.Schedule{
				Kind:       "once",
				StartMonth: "2024-06",
			},
			checkFn: func(t *testing.T, schedule RecurrenceSchedule) {
				if schedule.Kind != ScheduleKindOnce {
					t.Errorf("expected once schedule, got %s", schedule.Kind)
				}
				expectedStart := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
				if schedule.StartMonth != expectedStart {
					t.Errorf("expected start month %v, got %v", expectedStart, schedule.StartMonth)
				}
			},
		},
		{
			name: "parcelado schedule",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
			},
			schedule: &config.Schedule{
				Kind:       "parcelado",
				Count:      12,
				StartMonth: "2024-01",
				Frequency: &config.Frequency{
					Unit:  "month",
					Every: 1,
				},
			},
			checkFn: func(t *testing.T, schedule RecurrenceSchedule) {
				if schedule.Kind != ScheduleKindParcelado {
					t.Errorf("expected parcelado schedule, got %s", schedule.Kind)
				}
				if schedule.Count != 12 {
					t.Errorf("expected count 12, got %d", schedule.Count)
				}
			},
		},
		{
			name: "unsupported schedule kind",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
			},
			schedule: &config.Schedule{
				Kind: "custom",
			},
			shouldError: true,
		},
		{
			name: "negative frequency every should error",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
			},
			schedule: &config.Schedule{
				Kind: "recurring",
				Frequency: &config.Frequency{
					Unit:  "month",
					Every: 0,
				},
			},
			shouldError: true,
		},
		{
			name: "yearly frequency",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
			},
			schedule: &config.Schedule{
				Kind: "recurring",
				Frequency: &config.Frequency{
					Unit:  "year",
					Every: 1,
				},
			},
			checkFn: func(t *testing.T, schedule RecurrenceSchedule) {
				if schedule.Frequency.Unit != FrequencyUnitYear {
					t.Errorf("expected year unit, got %s", schedule.Frequency.Unit)
				}
			},
		},
		{
			name: "weekly frequency",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
			},
			schedule: &config.Schedule{
				Kind: "recurring",
				Frequency: &config.Frequency{
					Unit:  "week",
					Every: 1,
				},
			},
			checkFn: func(t *testing.T, schedule RecurrenceSchedule) {
				if schedule.Frequency.Unit != FrequencyUnitWeek {
					t.Errorf("expected week unit, got %s", schedule.Frequency.Unit)
				}
			},
		},
		{
			name: "end month is set",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
			},
			schedule: &config.Schedule{
				Kind:       "recurring",
				StartMonth: "2024-01",
				EndMonth:   "2024-12",
				Frequency: &config.Frequency{
					Unit:  "month",
					Every: 1,
				},
			},
			checkFn: func(t *testing.T, schedule RecurrenceSchedule) {
				if schedule.EndMonth == nil {
					t.Error("expected end month to be set")
				} else {
					expectedEnd := time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC)
					if *schedule.EndMonth != expectedEnd {
						t.Errorf("expected end month %v, got %v", expectedEnd, *schedule.EndMonth)
					}
				}
			},
		},
		{
			name: "triggered by event",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
			},
			schedule: &config.Schedule{
				Kind: "once",
				TriggeredBy: &config.Trigger{
					Event:        "birthday",
					OffsetMonths: 2,
				},
			},
			checkFn: func(t *testing.T, schedule RecurrenceSchedule) {
				if schedule.TriggeredBy == nil {
					t.Error("expected triggeredBy to be set")
				} else {
					if *schedule.TriggeredBy != "birthday" {
						t.Errorf("expected triggeredBy 'birthday', got %s", *schedule.TriggeredBy)
					}
				}
				if schedule.OffsetMonths != 2 {
					t.Errorf("expected offset 2, got %d", schedule.OffsetMonths)
				}
			},
		},
		{
			name: "default start month from config",
			cfg: &config.Config{
				General: config.General{StartMonth: "2025-06"},
			},
			schedule: &config.Schedule{
				Kind: "recurring",
				Frequency: &config.Frequency{
					Unit:  "month",
					Every: 1,
				},
			},
			checkFn: func(t *testing.T, schedule RecurrenceSchedule) {
				expectedStart := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
				if schedule.StartMonth != expectedStart {
					t.Errorf("expected start month %v, got %v", expectedStart, schedule.StartMonth)
				}
			},
		},
		{
			name: "recurring with no frequency defaults to monthly",
			cfg: &config.Config{
				General: config.General{StartMonth: "2024-01"},
			},
			schedule: &config.Schedule{
				Kind:       "recurring",
				StartMonth: "2024-01",
			},
			checkFn: func(t *testing.T, schedule RecurrenceSchedule) {
				if schedule.Frequency == nil {
					t.Error("expected frequency to be set")
				} else {
					if schedule.Frequency.Unit != FrequencyUnitMonth {
						t.Errorf("expected month unit, got %s", schedule.Frequency.Unit)
					}
					if schedule.Frequency.Every != 1 {
						t.Errorf("expected every 1, got %d", schedule.Frequency.Every)
					}
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schedule, err := compileSchedule(tt.cfg, tt.schedule)

			if tt.shouldError && err == nil {
				t.Errorf("expected error, got nil")
				return
			}
			if !tt.shouldError && err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if !tt.shouldError && tt.checkFn != nil {
				tt.checkFn(t, schedule)
			}
		})
	}
}
func TestCompileSchedulePattern(t *testing.T) {
	tests := []struct {
		name      string
		pattern   string
		wantEvery int
	}{
		{"bimonthly", "bimonthly", 2},
		{"quarterly", "quarterly", 3},
		{"semiannually", "semiannually", 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := baseTestConfig()
			schedule, err := compileSchedule(cfg, &config.Schedule{
				Kind:       "recurring",
				Pattern:    tt.pattern,
				StartMonth: "2024-01",
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if schedule.Frequency == nil {
				t.Fatal("expected frequency to be set")
			}
			if schedule.Frequency.Every != tt.wantEvery {
				t.Errorf("expected every=%d, got %d", tt.wantEvery, schedule.Frequency.Every)
			}
			if schedule.Frequency.Unit != FrequencyUnitMonth {
				t.Errorf("expected unit=month, got %s", schedule.Frequency.Unit)
			}
		})
	}
}

func TestCompileDerivedIncome(t *testing.T) {
	t.Run("sum formula", func(t *testing.T) {
		cfg := &config.Config{
			General:  config.General{BaseCurrency: "USD", StartMonth: "2024-01", HorizonMonths: 12},
			Accounts: map[string]config.Account{"checking": {Label: "Checking", Type: "checking"}},
			Income: map[string]config.Income{
				"salary": {Label: "Salary", Kind: "base", Amount: 5000, Account: "checking"},
				"bonus":  {Label: "Bonus", Kind: "base", Amount: 1000, Account: "checking"},
				"total": {
					Label: "Total", Kind: "derived", Account: "checking",
					Formula: &config.Formula{Type: "sum", Inputs: []string{"salary", "bonus"}},
				},
			},
		}
		c := NewCompiler()
		cashflows, err := c.compileIncome(cfg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		var derivedAmount float64
		for _, cf := range cashflows {
			if cf.ID == "income.total" {
				derivedAmount = cf.Amount
			}
		}
		if derivedAmount != 6000 {
			t.Errorf("expected sum=6000, got %v", derivedAmount)
		}
	})

	t.Run("percent_of formula", func(t *testing.T) {
		cfg := &config.Config{
			General:  config.General{BaseCurrency: "USD", StartMonth: "2024-01", HorizonMonths: 12},
			Accounts: map[string]config.Account{"checking": {Label: "Checking", Type: "checking"}},
			Income: map[string]config.Income{
				"salary": {Label: "Salary", Kind: "base", Amount: 5000, Account: "checking"},
				"fgts": {
					Label: "FGTS", Kind: "derived", Account: "checking",
					Formula: &config.Formula{Type: "percent_of", Inputs: []string{"salary"}, Rate: 8},
				},
			},
		}
		c := NewCompiler()
		cashflows, err := c.compileIncome(cfg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		var derivedAmount float64
		for _, cf := range cashflows {
			if cf.ID == "income.fgts" {
				derivedAmount = cf.Amount
			}
		}
		if derivedAmount != 400 {
			t.Errorf("expected 8%% of 5000=400, got %v", derivedAmount)
		}
	})
}

func TestCompilePurchaseWithPayment(t *testing.T) {
	baseCfg := func(items map[string]config.PurchaseNode) *config.Config {
		return &config.Config{
			General:  config.General{BaseCurrency: "USD", StartMonth: "2024-01", HorizonMonths: 12},
			Accounts: map[string]config.Account{"checking": {Label: "Checking", Type: "checking"}},
			Income:   map[string]config.Income{"salary": {Label: "Salary", Kind: "base", Amount: 5000, Account: "checking"}},
			Expenses: map[string]config.ExpenseNode{"rent": {Cost: 1000}},
			Purchases: config.PurchasesSection{
				Defaults: config.PurchaseDefaults{
					Frequency:     config.Schedule{Kind: "once"},
					Priority:      config.Priority{Mode: "absolute", Level: 0},
					PriorityOrder: "asc",
				},
				Items: items,
			},
		}
	}

	t.Run("cash payment becomes cashflow not purchase", func(t *testing.T) {
		cfg := baseCfg(map[string]config.PurchaseNode{
			"laptop": {Cost: 3000, Payment: &config.Payment{Method: "cash"}},
		})
		model, err := NewCompiler().Compile(cfg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(model.Purchases) != 0 {
			t.Errorf("expected 0 purchases, got %d", len(model.Purchases))
		}
		found := false
		for _, cf := range model.Cashflows {
			if cf.ID == "purchases.laptop.payment" {
				found = true
				if cf.Amount != 3000 {
					t.Errorf("expected 3000, got %v", cf.Amount)
				}
			}
		}
		if !found {
			t.Error("expected cashflow for laptop payment")
		}
	})

	t.Run("down payment creates separate cashflow", func(t *testing.T) {
		cfg := baseCfg(map[string]config.PurchaseNode{
			"laptop": {Cost: 3000, Payment: &config.Payment{Method: "installments", Count: 10, DownPayment: 500}},
		})
		model, err := NewCompiler().Compile(cfg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		var downFound, installFound bool
		for _, cf := range model.Cashflows {
			if cf.ID == "purchases.laptop.down_payment" {
				downFound = true
				if cf.Amount != 500 {
					t.Errorf("expected 500, got %v", cf.Amount)
				}
			}
			if cf.ID == "purchases.laptop.installments" {
				installFound = true
				if cf.Amount != 250 {
					t.Errorf("expected 250, got %v", cf.Amount)
				}
			}
		}
		if !downFound {
			t.Error("missing down payment cashflow")
		}
		if !installFound {
			t.Error("missing installments cashflow")
		}
	})

	t.Run("SAC generates N individual cashflows", func(t *testing.T) {
		cfg := baseCfg(map[string]config.PurchaseNode{
			"car": {Cost: 12000, Payment: &config.Payment{Method: "financing_sac", Count: 12, Rate: 0.12}},
		})
		model, err := NewCompiler().Compile(cfg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		sacCount := 0
		for _, cf := range model.Cashflows {
			if len(cf.CategoryPath) > 0 && cf.CategoryPath[len(cf.CategoryPath)-1] == "sac" {
				sacCount++
			}
		}
		if sacCount != 12 {
			t.Errorf("expected 12 SAC cashflows, got %d", sacCount)
		}
	})
}

func TestExpandPurchasePayment(t *testing.T) {
	cfg := baseTestConfig()
	c := NewCompiler()
	meta := map[string]interface{}{"key": "value"}

	tests := []struct {
		name          string
		payment       *config.Payment
		cost          float64
		expectedCount int
		checkFn       func(t *testing.T, cashflows []*Cashflow)
	}{
		{
			name: "Cash payment",
			payment: &config.Payment{
				Method: "cash",
			},
			cost:          1000,
			expectedCount: 1,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				cf := cashflows[0]
				if cf.Amount != 1000 {
					t.Errorf("expected 1000, got %f", cf.Amount)
				}
				if cf.Kind != CashflowKindExpense {
					t.Errorf("expected expense, got %s", cf.Kind)
				}
			},
		},
		{
			name: "Cash with down payment",
			payment: &config.Payment{
				Method:      "cash",
				DownPayment: 200,
			},
			cost:          1000,
			expectedCount: 2,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				// Down payment first usually
				if cashflows[0].Amount != 200 {
					t.Errorf("expected down payment 200, got %f", cashflows[0].Amount)
				}
				if cashflows[1].Amount != 800 {
					t.Errorf("expected remaining payment 800, got %f", cashflows[1].Amount)
				}
			},
		},
		{
			name: "Installments",
			payment: &config.Payment{
				Method: "installments",
				Count:  10,
			},
			cost:          1000,
			expectedCount: 1,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				cf := cashflows[0]
				if cf.Amount != 100 {
					t.Errorf("expected 100, got %f", cf.Amount)
				}
				if cf.Schedule.Count != 10 {
					t.Errorf("expected count 10, got %d", cf.Schedule.Count)
				}
				if cf.Schedule.Kind != ScheduleKindParcelado {
					t.Errorf("expected parcelado, got %s", cf.Schedule.Kind)
				}
			},
		},
		{
			name: "Financing Price",
			payment: &config.Payment{
				Method: "financing_price",
				Count:  12,
				Rate:   0.12,
			},
			cost:          1000,
			expectedCount: 1,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				cf := cashflows[0]
				// 1000 * (0.01 * (1.01)^12) / ((1.01)^12 - 1) approx 88.85
				if cf.Amount != 88.85 {
					t.Errorf("expected 88.85, got %f", cf.Amount)
				}
			},
		},
		{
			name: "Financing SAC",
			payment: &config.Payment{
				Method: "financing_sac",
				Count:  12,
				Rate:   0.12,
			},
			cost:          1200,
			expectedCount: 12,
			checkFn: func(t *testing.T, cashflows []*Cashflow) {
				// Principal = 1200, Amortization = 100/mo
				// First pmt: 100 + 1200 * 0.01 = 112
				// Last pmt: 100 + 100 * 0.01 = 101
				if cashflows[0].Amount != 112 {
					t.Errorf("expected first payment 112, got %f", cashflows[0].Amount)
				}
				if cashflows[11].Amount != 101 {
					t.Errorf("expected last payment 101, got %f", cashflows[11].Amount)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cashflows, err := c.expandPurchasePayment(cfg, "p1", "Purchase 1", tt.cost, "checking", tt.payment, meta)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(cashflows) != tt.expectedCount {
				t.Errorf("expected %d cashflows, got %d", tt.expectedCount, len(cashflows))
			}
			if tt.checkFn != nil {
				tt.checkFn(t, cashflows)
			}
		})
	}
}
