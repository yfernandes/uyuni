package config

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestConfigUnmarshal(t *testing.T) {
	yamlStr := `version: "0.1"
general:
  user: "Test User"
  base_currency: "USD"
  start_month: "2025-01"
  horizon_months: 12
  locale: "en-US"
  fx:
    EUR: 1.1
    BRL: 5.5

accounts:
  checking:
    label: "Checking Account"
    type: "checking"
    currency: "USD"
    start_balance: 5000.0

events:
  move_out:
    label: "Moving Out"
    month: "2025-06"
    tags: ["housing", "major"]

income:
  salary:
    label: "Monthly Salary"
    kind: "base"
    account: "checking"
    amount: 5000.0
    schedule:
      kind: "recurring"
      frequency:
        unit: "month"
        every: 1

expenses:
  housing:
    label: "Housing"
    rent:
      label: "Rent"
      cost: 1200.0
      currency: "USD"
      schedule:
        kind: "recurring"
        frequency:
          unit: "month"
          every: 1
  food:
    label: "Food"
    groceries:
      label: "Groceries"
      cost: 400.0
      schedule:
        kind: "recurring"
        frequency:
          unit: "month"
          every: 1

purchases:
  defaults:
    frequency:
      kind: "once"
    priority:
      mode: "absolute"
      level: 0
    priority_order: "asc"
  laptop:
    cost: 2000.0
    currency: "USD"
    priority:
      mode: "absolute"
      level: 10
    planned_month: "2025-03"
`

	var cfg Config
	err := yaml.Unmarshal([]byte(yamlStr), &cfg)
	if err != nil {
		t.Fatalf("failed to unmarshal YAML: %v", err)
	}

	// Verify basic structure
	if cfg.Version != "0.1" {
		t.Errorf("expected version 0.1, got %s", cfg.Version)
	}

	if cfg.General.User != "Test User" {
		t.Errorf("expected user 'Test User', got %s", cfg.General.User)
	}

	if cfg.General.BaseCurrency != "USD" {
		t.Errorf("expected base currency USD, got %s", cfg.General.BaseCurrency)
	}

	// Verify accounts
	if len(cfg.Accounts) != 1 {
		t.Errorf("expected 1 account, got %d", len(cfg.Accounts))
	}

	checking, exists := cfg.Accounts["checking"]
	if !exists {
		t.Fatal("expected 'checking' account")
	}

	if checking.Type != "checking" {
		t.Errorf("expected account type 'checking', got %s", checking.Type)
	}

	// Verify events
	if len(cfg.Events) != 1 {
		t.Errorf("expected 1 event, got %d", len(cfg.Events))
	}

	// Verify income
	if len(cfg.Income) != 1 {
		t.Errorf("expected 1 income, got %d", len(cfg.Income))
	}

	// Verify expenses (nested structure)
	if len(cfg.Expenses) != 2 {
		t.Errorf("expected 2 top-level expenses, got %d", len(cfg.Expenses))
	}

	housing, exists := cfg.Expenses["housing"]
	if !exists {
		t.Fatal("expected 'housing' category")
	}

	if housing.Label != "Housing" {
		t.Errorf("expected label 'Housing', got %s", housing.Label)
	}

	// Verify FX rates
	if len(cfg.General.FX) != 2 {
		t.Errorf("expected 2 FX rates, got %d", len(cfg.General.FX))
	}

	if eurRate, exists := cfg.General.FX["EUR"]; !exists {
		t.Fatal("expected EUR in FX rates")
	} else if eurRate != 1.1 {
		t.Errorf("expected EUR rate 1.1, got %f", eurRate)
	}
}

func TestScheduleValidation(t *testing.T) {
	tests := []struct {
		name    string
		yamlStr string
		wantErr bool
	}{
		{
			name: "valid recurring schedule",
			yamlStr: `kind: "recurring"
frequency:
  unit: "month"
  every: 1`,
			wantErr: false,
		},
		{
			name: "valid once schedule",
			yamlStr: `kind: "once"
start_month: "2025-03"`,
			wantErr: false,
		},
		{
			name: "valid parcelado schedule",
			yamlStr: `kind: "parcelado"
count: 12
start_month: "2025-01"`,
			wantErr: false,
		},
		{
			name:    "recurring without frequency",
			yamlStr: `kind: "recurring"`,
			wantErr: true,
		},
		{
			name:    "invalid schedule kind",
			yamlStr: `kind: "invalid_kind"`,
			wantErr: true,
		},
		{
			name: "invalid frequency unit",
			yamlStr: `kind: "recurring"
frequency:
  unit: "day"
  every: 0`,
			wantErr: true,
		},
		{
			name: "with event trigger",
			yamlStr: `kind: "recurring"
frequency:
  unit: "month"
  every: 1
triggered_by:
  event: "some_event"
  offset_months: 2`,
			wantErr: false,
		},
	}

	loader := NewLoader()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var schedule Schedule
			err := yaml.Unmarshal([]byte(tt.yamlStr), &schedule)
			if err != nil {
				t.Fatalf("failed to unmarshal schedule: %v", err)
			}

			err = loader.validateSchedule("test", &schedule)

			if (err != nil) != tt.wantErr {
				if tt.wantErr {
					t.Errorf("expected error, got nil")
				} else {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestPriorityParsing(t *testing.T) {
	tests := []struct {
		name      string
		yamlStr   string
		wantMode  string
		wantLevel int
		wantErr   bool
	}{
		{
			name:      "absolute priority",
			yamlStr:   "mode: \"absolute\"\nlevel: 5",
			wantMode:  "absolute",
			wantLevel: 5,
			wantErr:   false,
		},
		{
			name:      "relative priority",
			yamlStr:   "mode: \"relative\"\nlevel: 2",
			wantMode:  "relative",
			wantLevel: 2,
			wantErr:   false,
		},
		{
			name:      "zero priority level",
			yamlStr:   "mode: \"absolute\"\nlevel: 0",
			wantMode:  "absolute",
			wantLevel: 0,
			wantErr:   false,
		},
		{
			name:      "negative priority level",
			yamlStr:   "mode: \"relative\"\nlevel: -3",
			wantMode:  "relative",
			wantLevel: -3,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var priority Priority
			err := yaml.Unmarshal([]byte(tt.yamlStr), &priority)
			if err != nil {
				t.Fatalf("failed to unmarshal priority: %v", err)
			}

			if priority.Mode != tt.wantMode {
				t.Errorf("expected mode %s, got %s", tt.wantMode, priority.Mode)
			}

			if priority.Level != tt.wantLevel {
				t.Errorf("expected level %d, got %d", tt.wantLevel, priority.Level)
			}
		})
	}
}

func TestExpenseNodeUnmarshal(t *testing.T) {
	tests := []struct {
		name    string
		yamlStr string
		want    string // label
		wantErr bool
	}{
		{
			name: "expense item with cost",
			yamlStr: `label: "Groceries"
cost: 100.0
schedule:
  kind: "recurring"
  frequency:
    unit: "month"
    every: 1`,
			want:    "Groceries",
			wantErr: false,
		},
		{
			name: "expense category with children",
			yamlStr: `label: "Food"
housing:
  label: "Housing"
  cost: 1200.0`,
			want:    "Food",
			wantErr: false,
		},
		{
			name: "expense with triggered_by",
			yamlStr: `label: "Bonus"
cost: 500.0
$triggeredBy: "bonus_event"`,
			want:    "Bonus",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var node ExpenseNode
			err := yaml.Unmarshal([]byte(tt.yamlStr), &node)
			if (err != nil) != tt.wantErr {
				if tt.wantErr {
					t.Errorf("expected error, got nil")
				} else {
					t.Errorf("unexpected error: %v", err)
				}
			}

			if !tt.wantErr && node.Label != tt.want {
				t.Errorf("expected label %s, got %s", tt.want, node.Label)
			}
		})
	}
}

func TestPurchaseNodeUnmarshal(t *testing.T) {
	tests := []struct {
		name    string
		yamlStr string
		hasCost bool
		wantErr bool
	}{
		{
			name: "purchase item",
			yamlStr: `cost: 2000.0
priority:
  mode: "absolute"
  level: 10`,
			hasCost: true,
			wantErr: false,
		},
		{
			name: "purchase category",
			yamlStr: `laptop:
  cost: 2000.0`,
			hasCost: false,
			wantErr: false,
		},
		{
			name: "purchase with $P shorthand",
			yamlStr: `cost: 1000.0
$P: 5`,
			hasCost: true,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var node PurchaseNode
			err := yaml.Unmarshal([]byte(tt.yamlStr), &node)
			if (err != nil) != tt.wantErr {
				if tt.wantErr {
					t.Errorf("expected error, got nil")
				} else {
					t.Errorf("unexpected error: %v", err)
				}
			}

			if !tt.wantErr && (node.Cost > 0) != tt.hasCost {
				if tt.hasCost {
					t.Errorf("expected cost to be present")
				} else {
					t.Errorf("expected cost to be zero")
				}
			}
		})
	}
}

func TestProgressiveExpenseAndPurchaseSyntax(t *testing.T) {
	yamlStr := `version: "0.1"
general:
  user: "Test User"
  base_currency: "BRL"
  start_month: "2026-01"
  horizon_months: 12
accounts:
  checking:
    label: "Checking"
    type: "checking"
    start_balance: 10000
events:
  MovingOutEvent:
    label: "Moving Out"
    month: "2026-05"
income:
  salary:
    label: "Salary"
    kind: "base"
    account: "checking"
    amount: 5000
expenses:
  household:
    starts_after: MovingOutEvent
    rent: 2500
    personal_hygiene:
      cost: 100
      schedule:
        every: 2 months
        start: 2026-04
purchases:
  base_month: 2026-05
  clothing:
    shorts_set: 65.9
    socks_set: 55
  new_home:
    starts_after: MovingOutEvent
    bedroom:
      bundle: same_priority
      bed_frame:
        cost: 527.12
        priority: 0
      mattress:
        cost: 1499
        priority: 0
    pet_setup:
      bundle: all
      cat_screens: 600
      scratching_post:
        cost: 120
        priority: 1
`

	loader := NewLoader()
	cfg, err := loader.LoadFromReader(nil, strings.NewReader(yamlStr))
	if err != nil {
		t.Fatalf("LoadFromReader returned error: %v", err)
	}

	rent := cfg.Expenses["household"].Children["rent"]
	if !rent.CostSet || rent.Cost != 2500 || rent.Quantity != 1 {
		t.Fatalf("rent scalar shorthand not normalized: %#v", rent)
	}
	if rent.TriggeredBy != "MovingOutEvent" {
		t.Fatalf("expected group starts_after to propagate, got %q", rent.TriggeredBy)
	}

	hygiene := cfg.Expenses["household"].Children["personal_hygiene"]
	if hygiene.Schedule == nil || hygiene.Schedule.Frequency == nil {
		t.Fatalf("expected compact schedule to normalize: %#v", hygiene.Schedule)
	}
	if hygiene.Schedule.Kind != "recurring" || hygiene.Schedule.Frequency.Unit != "month" || hygiene.Schedule.Frequency.Every != 2 || hygiene.Schedule.StartMonth != "2026-04" {
		t.Fatalf("unexpected compact schedule normalization: %#v", hygiene.Schedule)
	}

	shorts := cfg.Purchases.Items["clothing"].Children["shorts_set"]
	if !shorts.CostSet || shorts.Cost != 65.9 || shorts.Quantity != 1 {
		t.Fatalf("purchase scalar shorthand not normalized: %#v", shorts)
	}
	if cfg.Purchases.Defaults.Priority.Level != 0 || cfg.Purchases.Defaults.Priority.Mode != "relative" || cfg.Purchases.Defaults.PriorityOrder != "asc" {
		t.Fatalf("purchase defaults not normalized: %#v", cfg.Purchases.Defaults)
	}
	if cfg.Purchases.Defaults.Frequency.StartMonth != "2026-05" {
		t.Fatalf("expected purchases base_month to seed default frequency, got %q", cfg.Purchases.Defaults.Frequency.StartMonth)
	}
}

func TestPlannedUndatedEventCanGateExpenses(t *testing.T) {
	yamlStr := `version: "0.1"
general:
  user: "Test User"
  base_currency: "BRL"
  start_month: "2026-01"
  horizon_months: 12
accounts:
  checking:
    label: "Checking"
    type: "checking"
    start_balance: 10000
events:
  MovingOutEvent:
    status: planned
    label: "Moving to new apartment"
income:
  salary:
    label: "Salary"
    kind: "base"
    account: "checking"
    amount: 5000
expenses:
  household:
    starts_after: MovingOutEvent
    rent: 2500
purchases:
  base_month: 2026-01
`

	cfg, err := NewLoader().LoadFromReader(nil, strings.NewReader(yamlStr))
	if err != nil {
		t.Fatalf("expected planned undated event reference to validate, got %v", err)
	}
	if cfg.Events["MovingOutEvent"].Month != "" {
		t.Fatalf("expected planned event to remain undated, got %q", cfg.Events["MovingOutEvent"].Month)
	}
	rent := cfg.Expenses["household"].Children["rent"]
	if rent.TriggeredBy != "MovingOutEvent" {
		t.Fatalf("expected event gate to be preserved on rent, got %q", rent.TriggeredBy)
	}
}

func TestPlansArePreservedAndFriendlyDebtSyntaxNormalizes(t *testing.T) {
	yamlStr := `version: "0.1"
general:
  user: "Test User"
  base_currency: "BRL"
  start_month: "2026-01"
  horizon_months: 12
accounts:
  checking:
    label: "Checking"
    type: "checking"
    start_balance: 10000
  emergency:
    label: "Emergency"
    type: "savings"
    yield:
      rate: 14.9%
      per: year
      paid: monthly
    start_balance: 0
events:
  MovingOutEvent:
    status: planned
    label: "Moving to new apartment"
income:
  salary:
    label: "Salary"
    kind: "base"
    account: "checking"
    amount: 5000
    tax_mode: simple
    tax_rate: 19.4%
expenses:
  rent: 1000
plans:
  emergency_fund:
    label: Emergency fund
    account: emergency
    goal:
      kind: emergency_buffer
debts:
  credit_card:
    label: Credit Card Debt
    amount_due: 6260.84
    pay_from: checking
    payment:
      kind: pay_in_full
      planned_for: 2026-05
    if_late:
      interest:
        rate: 12%
        per: month
        compounds: monthly
purchases:
  base_month: 2026-01
`

	cfg, err := NewLoader().LoadFromReader(nil, strings.NewReader(yamlStr))
	if err != nil {
		t.Fatalf("LoadFromReader returned error: %v", err)
	}
	if len(cfg.Plans) != 1 {
		t.Fatalf("expected plans to be preserved, got %d", len(cfg.Plans))
	}
	if cfg.Accounts["emergency"].Yield == nil || cfg.Accounts["emergency"].Yield.Rate != 14.9 {
		t.Fatalf("expected account yield to be preserved, got %#v", cfg.Accounts["emergency"].Yield)
	}
	if cfg.Income["salary"].Tax == nil || cfg.Income["salary"].Tax.Mode != "simple" || cfg.Income["salary"].Tax.Percent != 19.4 {
		t.Fatalf("expected tax_mode/tax_rate to normalize, got %#v", cfg.Income["salary"].Tax)
	}
	debt := cfg.Debts["credit_card"]
	if debt.Principal != 6260.84 {
		t.Fatalf("expected amount_due to normalize to principal, got %.2f", debt.Principal)
	}
	if debt.Account != "checking" {
		t.Fatalf("expected pay_from to normalize to account, got %q", debt.Account)
	}
	if debt.Repayment.Amount.Mode != "fixed" || debt.Repayment.Amount.Value != 6260.84 {
		t.Fatalf("expected pay_in_full repayment for amount_due, got %#v", debt.Repayment.Amount)
	}
	if debt.Repayment.Schedule.Kind != "once" || debt.Repayment.Schedule.StartMonth != "2026-05" {
		t.Fatalf("expected pay_in_full planned_for schedule, got %#v", debt.Repayment.Schedule)
	}
	if debt.Interest == nil || debt.Interest.Rate != 12 || debt.Interest.Period != "month" || debt.Interest.Compounds != "monthly" {
		t.Fatalf("expected if_late interest to normalize, got %#v", debt.Interest)
	}
}

func TestProgressiveSyntaxValidation(t *testing.T) {
	loader := NewLoader()
	tests := []struct {
		name    string
		yamlStr string
		want    string
	}{
		{
			name: "invalid duration string",
			yamlStr: `kind: recurring
every: someday`,
			want: "invalid",
		},
		{
			name: "quantity zero",
			yamlStr: `cost: 10
quantity: 0`,
			want: "quantity must be positive",
		},
		{
			name: "invalid bundle",
			yamlStr: `bundle: together
item: 1`,
			want: "bundle",
		},
	}

	t.Run(tests[0].name, func(t *testing.T) {
		var schedule Schedule
		if err := yaml.Unmarshal([]byte(tests[0].yamlStr), &schedule); err != nil {
			t.Fatalf("unmarshal schedule: %v", err)
		}
		normalizeSchedule(&schedule)
		err := loader.validateSchedule("schedule", &schedule)
		if err == nil || !strings.Contains(err.Error(), tests[0].want) {
			t.Fatalf("expected %q error, got %v", tests[0].want, err)
		}
	})

	t.Run(tests[1].name, func(t *testing.T) {
		var node ExpenseNode
		if err := yaml.Unmarshal([]byte(tests[1].yamlStr), &node); err != nil {
			t.Fatalf("unmarshal expense: %v", err)
		}
		err := loader.validateExpenseNode("expenses.item", &node)
		if err == nil || !strings.Contains(err.Error(), tests[1].want) {
			t.Fatalf("expected %q error, got %v", tests[1].want, err)
		}
	})

	t.Run(tests[2].name, func(t *testing.T) {
		var node PurchaseNode
		if err := yaml.Unmarshal([]byte(tests[2].yamlStr), &node); err != nil {
			t.Fatalf("unmarshal purchase: %v", err)
		}
		err := loader.validatePurchaseNode("purchases.group", &node)
		if err == nil || !strings.Contains(err.Error(), tests[2].want) {
			t.Fatalf("expected %q error, got %v", tests[2].want, err)
		}
	})
}

func TestScheduleAllTypes(t *testing.T) {
	tests := []struct {
		name    string
		kind    string
		wantErr bool
	}{
		{"recurring", "recurring", false},
		{"once", "once", false},
		{"parcelado", "parcelado", false},
		{"invalid", "invalid", true},
	}

	loader := NewLoader()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schedule := &Schedule{Kind: tt.kind}

			// Add required fields for recurring
			if tt.kind == "recurring" {
				schedule.Frequency = &Frequency{Unit: "month", Every: 1}
			}

			err := loader.validateSchedule("test", schedule)

			if (err != nil) != tt.wantErr {
				if tt.wantErr {
					t.Errorf("expected error, got nil")
				} else {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestPaymentMethodParsing(t *testing.T) {
	tests := []struct {
		name    string
		yamlStr string
		wantErr bool
	}{
		{
			name: "cash payment",
			yamlStr: `method: "cash"
month: "2025-03"`,
			wantErr: false,
		},
		{
			name: "installment payment",
			yamlStr: `method: "installments"
installments: 12
down_payment: 500
interest_rate: 0.0
starts: "2025-01"`,
			wantErr: false,
		},
		{
			name: "simple installment",
			yamlStr: `method: "installments"
installments: 6
starts: "2025-02"`,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// This test just verifies YAML unmarshaling works
			// Actual validation would be in a Payment type if it existed
			var data map[string]interface{}
			err := yaml.Unmarshal([]byte(tt.yamlStr), &data)
			if (err != nil) != tt.wantErr {
				if tt.wantErr {
					t.Errorf("expected error, got nil")
				} else {
					t.Errorf("unexpected error: %v", err)
				}
			}

			if !tt.wantErr {
				if method, ok := data["method"]; !ok || method == "" {
					t.Error("payment method not found or empty")
				}
			}
		})
	}
}

func TestComplexNestedStructure(t *testing.T) {
	yamlStr := `version: "0.1"
general:
  user: "Complex User"
  base_currency: "BRL"
  start_month: "2025-01"
  horizon_months: 24

accounts:
  checking:
    label: "Checking"
    type: "checking"
    start_balance: 10000.0
  savings:
    label: "Savings"
    type: "savings"
    start_balance: 5000.0

income:
  salary:
    label: "Salary"
    kind: "base"
    account: "checking"
    amount: 10000.0
    schedule:
      kind: "recurring"
      frequency:
        unit: "month"
        every: 1
  bonus:
    label: "Annual Bonus"
    kind: "base"
    account: "savings"
    amount: 5000.0
    schedule:
      kind: "once"
      start_month: "2025-12"

expenses:
  essential:
    label: "Essential"
    housing:
      label: "Housing"
      rent:
        cost: 2000.0
        schedule:
          kind: "recurring"
          frequency:
            unit: "month"
            every: 1
      utilities:
        cost: 200.0
        schedule:
          kind: "recurring"
          frequency:
            unit: "month"
            every: 1
    food:
      label: "Food"
      groceries:
        cost: 600.0
        schedule:
          kind: "recurring"
          frequency:
            unit: "month"
            every: 1
  entertainment:
    label: "Entertainment"
    streaming:
      cost: 50.0
      schedule:
        kind: "recurring"
        frequency:
          unit: "month"
          every: 1

purchases:
  defaults:
    frequency:
      kind: "once"
    priority:
      mode: "absolute"
      level: 0
    priority_order: "asc"
  tech:
    laptop:
      cost: 3000.0
      priority:
        mode: "absolute"
        level: 100
    phone:
      cost: 1500.0
      priority:
        mode: "absolute"
        level: 50
  travel:
    trip:
      cost: 5000.0
      priority:
        mode: "absolute"
        level: 75
`

	var cfg Config
	err := yaml.Unmarshal([]byte(yamlStr), &cfg)
	if err != nil {
		t.Fatalf("failed to unmarshal complex YAML: %v", err)
	}

	// Verify accounts
	if len(cfg.Accounts) != 2 {
		t.Errorf("expected 2 accounts, got %d", len(cfg.Accounts))
	}

	// Verify income
	if len(cfg.Income) != 2 {
		t.Errorf("expected 2 income sources, got %d", len(cfg.Income))
	}

	// Verify nested expenses
	if len(cfg.Expenses) != 2 {
		t.Errorf("expected 2 top-level expense categories, got %d", len(cfg.Expenses))
	}

	essential, hasEssential := cfg.Expenses["essential"]
	if !hasEssential {
		t.Fatal("expected 'essential' expense category")
	}

	if len(essential.Children) != 2 {
		t.Errorf("expected 2 children in essential, got %d", len(essential.Children))
	}

	housing, hasHousing := essential.Children["housing"]
	if !hasHousing {
		t.Fatal("expected 'housing' in essential")
	}

	if len(housing.Children) != 2 {
		t.Errorf("expected 2 children in housing, got %d", len(housing.Children))
	}

	// Verify purchases
	if len(cfg.Purchases.Items) != 2 {
		t.Errorf("expected 2 purchase categories, got %d", len(cfg.Purchases.Items))
	}

	tech, hasTech := cfg.Purchases.Items["tech"]
	if !hasTech {
		t.Fatal("expected 'tech' purchase category")
	}

	if len(tech.Children) != 2 {
		t.Errorf("expected 2 items in tech, got %d", len(tech.Children))
	}
}

func TestYAMLUnmarshalErrors(t *testing.T) {
	tests := []struct {
		name    string
		yamlStr string
		wantErr bool
	}{
		{
			name:    "invalid YAML syntax",
			yamlStr: "invalid: yaml: content:",
			wantErr: true,
		},
		{
			name:    "duplicate keys",
			yamlStr: "key: value1\nkey: value2",
			wantErr: true, // YAML v3 errors on duplicate keys
		},
		{
			name:    "invalid schedule frequency unit",
			yamlStr: "kind: recurring\nfrequency:\n  unit: invalid_unit\n  every: 1",
			wantErr: false, // YAML unmarshals OK, validation catches it later
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var data interface{}
			err := yaml.Unmarshal([]byte(tt.yamlStr), &data)

			if (err != nil) != tt.wantErr {
				if tt.wantErr {
					t.Errorf("expected YAML error, got nil")
				} else {
					t.Errorf("unexpected YAML error: %v", err)
				}
			}
		})
	}
}

func TestAllAccountTypes(t *testing.T) {
	accountTypes := []string{"checking", "savings", "investment", "cash", "credit"}

	loader := NewLoader()

	cfg := &Config{
		Version: "0.1",
		General: General{
			User:          "Test",
			BaseCurrency:  "USD",
			StartMonth:    "2025-01",
			HorizonMonths: 12,
		},
		Accounts:  make(map[string]Account),
		Income:    make(map[string]Income),
		Expenses:  make(map[string]ExpenseNode),
		Purchases: PurchasesSection{},
	}

	for _, accType := range accountTypes {
		id := strings.ToLower(accType)
		cfg.Accounts[id] = Account{
			Label:        strings.Title(accType),
			Type:         accType,
			StartBalance: 1000.0,
		}

		cfg.Income[id] = Income{
			Label:   strings.Title(accType) + " Income",
			Kind:    "base",
			Account: id,
			Amount:  5000.0,
		}

		cfg.Expenses[id] = ExpenseNode{
			Cost: 100.0,
		}
	}

	cfg.Purchases.Defaults = PurchaseDefaults{
		Frequency:     Schedule{Kind: "once"},
		PriorityOrder: "asc",
	}

	err := loader.validateAccounts(cfg)
	if err != nil {
		t.Errorf("unexpected error for valid account types: %v", err)
	}
}

func TestPriorityShorthand(t *testing.T) {
	tests := []struct {
		name      string
		yamlStr   string
		wantMode  string
		wantLevel int
	}{
		{
			name:      "integer shorthand",
			yamlStr:   "5",
			wantMode:  "absolute",
			wantLevel: 5,
		},
		{
			name:      "zero shorthand",
			yamlStr:   "0",
			wantMode:  "absolute",
			wantLevel: 0,
		},
		{
			name:      "negative shorthand",
			yamlStr:   "-3",
			wantMode:  "absolute",
			wantLevel: -3,
		},
		{
			name:      "full form absolute",
			yamlStr:   "mode: absolute\nlevel: 10",
			wantMode:  "absolute",
			wantLevel: 10,
		},
		{
			name:      "full form relative",
			yamlStr:   "mode: relative\nlevel: 2",
			wantMode:  "relative",
			wantLevel: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var priority Priority
			err := yaml.Unmarshal([]byte(tt.yamlStr), &priority)
			if err != nil {
				t.Fatalf("failed to unmarshal: %v", err)
			}

			if priority.Mode != tt.wantMode {
				t.Errorf("expected mode %s, got %s", tt.wantMode, priority.Mode)
			}

			if priority.Level != tt.wantLevel {
				t.Errorf("expected level %d, got %d", tt.wantLevel, priority.Level)
			}
		})
	}
}
