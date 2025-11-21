package domain

import (
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/yfernandes/yamlang/internal/config"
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
			purchases, err := compiler.flattenPurchases(tt.purchases, tt.defaults, tt.parentPath, tt.parentPriority)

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
			purchases, err := compiler.flattenPurchases(
				map[string]config.PurchaseNode{
					"item": {
						Priority: &config.Priority{Mode: tt.mode, Level: tt.level},
						Cost:     100,
					},
				},
				config.PurchaseDefaults{},
				[]string{},
				tt.parentPriority,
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
