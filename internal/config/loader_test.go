package config

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestLoaderLoadValid(t *testing.T) {
	yaml := `version: "0.1"
general:
  user: "Test User"
  base_currency: "BRL"
  start_month: "2025-01"
  horizon_months: 12
  locale: "pt-BR"
accounts:
  checking:
    label: "Checking"
    type: "checking"
    start_balance: 1000.0
income:
  salary:
    label: "Salary"
    kind: "base"
    account: "checking"
    amount: 5000.0
    schedule:
      kind: "recurring"
      frequency:
        unit: "month"
        every: 1
expenses:
  rent:
    label: "Rent"
    cost: 1500.0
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
    priority:
      mode: "absolute"
      level: 0
`

	loader := NewLoader()
	reader := bytes.NewReader([]byte(yaml))
	cfg, err := loader.LoadFromReader(context.Background(), reader)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg == nil {
		t.Fatal("expected config, got nil")
	}

	if cfg.General.User != "Test User" {
		t.Errorf("expected user 'Test User', got '%s'", cfg.General.User)
	}

	if cfg.General.BaseCurrency != "BRL" {
		t.Errorf("expected BRL, got %s", cfg.General.BaseCurrency)
	}

	if len(cfg.Accounts) != 1 {
		t.Errorf("expected 1 account, got %d", len(cfg.Accounts))
	}

	if len(cfg.Income) != 1 {
		t.Errorf("expected 1 income, got %d", len(cfg.Income))
	}

	if len(cfg.Expenses) != 1 {
		t.Errorf("expected 1 expense, got %d", len(cfg.Expenses))
	}
}

func TestLoaderValidateMissingVersion(t *testing.T) {
	cfg := &Config{
		Version: "",
	}

	loader := NewLoader()
	err := loader.Validate(cfg)

	if err == nil {
		t.Fatal("expected error for missing version")
	}

	if !strings.Contains(err.Error(), "version") {
		t.Errorf("expected error about version, got: %v", err)
	}
}

func TestLoaderValidateMissingUser(t *testing.T) {
	cfg := &Config{
		Version: "0.1",
		General: General{
			User: "",
		},
	}

	loader := NewLoader()
	err := loader.Validate(cfg)

	if err == nil {
		t.Fatal("expected error for missing user")
	}

	if !strings.Contains(err.Error(), "user") {
		t.Errorf("expected error about user, got: %v", err)
	}
}

func TestLoaderValidateInvalidCurrency(t *testing.T) {
	cfg := &Config{
		Version: "0.1",
		General: General{
			User:         "Test",
			BaseCurrency: "INVALID",
		},
	}

	loader := NewLoader()
	err := loader.Validate(cfg)

	if err == nil {
		t.Fatal("expected error for invalid currency")
	}

	if !strings.Contains(err.Error(), "currency") {
		t.Errorf("expected error about currency, got: %v", err)
	}
}

func TestLoaderValidateInvalidDateFormat(t *testing.T) {
	cfg := &Config{
		Version: "0.1",
		General: General{
			User:         "Test",
			BaseCurrency: "USD",
			StartMonth:   "2025/01",
		},
	}

	loader := NewLoader()
	err := loader.Validate(cfg)

	if err == nil {
		t.Fatal("expected error for invalid date format")
	}

	if !strings.Contains(err.Error(), "start_month") {
		t.Errorf("expected error about start_month, got: %v", err)
	}
}

func TestLoaderValidateInvalidLocale(t *testing.T) {
	cfg := &Config{
		Version: "0.1",
		General: General{
			User:          "Test",
			BaseCurrency:  "USD",
			StartMonth:    "2025-01",
			HorizonMonths: 12,
			Locale:        "invalid_locale",
		},
	}

	loader := NewLoader()
	err := loader.Validate(cfg)

	if err == nil {
		t.Fatal("expected error for invalid locale")
	}

	if !strings.Contains(err.Error(), "locale") {
		t.Errorf("expected error about locale, got: %v", err)
	}
}

func TestLoaderValidateMissingAccounts(t *testing.T) {
	cfg := &Config{
		Version: "0.1",
		General: General{
			User:          "Test",
			BaseCurrency:  "USD",
			StartMonth:    "2025-01",
			HorizonMonths: 12,
		},
		Accounts: map[string]Account{},
	}

	loader := NewLoader()
	err := loader.Validate(cfg)

	if err == nil {
		t.Fatal("expected error for missing accounts")
	}

	if !strings.Contains(err.Error(), "account") {
		t.Errorf("expected error about accounts, got: %v", err)
	}
}

func TestLoaderValidateInvalidAccountType(t *testing.T) {
	cfg := &Config{
		Version: "0.1",
		General: General{
			User:          "Test",
			BaseCurrency:  "USD",
			StartMonth:    "2025-01",
			HorizonMonths: 12,
		},
		Accounts: map[string]Account{
			"test": {
				Label:        "Test",
				Type:         "invalid_type",
				StartBalance: 100,
			},
		},
	}

	loader := NewLoader()
	err := loader.Validate(cfg)

	if err == nil {
		t.Fatal("expected error for invalid account type")
	}

	if !strings.Contains(err.Error(), "type") {
		t.Errorf("expected error about type, got: %v", err)
	}
}

func TestLoaderValidateMissingIncome(t *testing.T) {
	cfg := &Config{
		Version: "0.1",
		General: General{
			User:          "Test",
			BaseCurrency:  "USD",
			StartMonth:    "2025-01",
			HorizonMonths: 12,
		},
		Accounts: map[string]Account{
			"test": {
				Label:        "Test",
				Type:         "checking",
				StartBalance: 100,
			},
		},
		Income: map[string]Income{},
	}

	loader := NewLoader()
	err := loader.Validate(cfg)

	if err == nil {
		t.Fatal("expected error for missing income")
	}

	if !strings.Contains(err.Error(), "income") {
		t.Errorf("expected error about income, got: %v", err)
	}
}

func TestLoaderValidateMissingExpenses(t *testing.T) {
	cfg := &Config{
		Version: "0.1",
		General: General{
			User:          "Test",
			BaseCurrency:  "USD",
			StartMonth:    "2025-01",
			HorizonMonths: 12,
		},
		Accounts: map[string]Account{
			"test": {
				Label:        "Test",
				Type:         "checking",
				StartBalance: 100,
			},
		},
		Income: map[string]Income{
			"salary": {
				Label:   "Salary",
				Kind:    "base",
				Account: "test",
				Amount:  5000,
			},
		},
		Expenses: map[string]ExpenseNode{},
	}

	loader := NewLoader()
	err := loader.Validate(cfg)

	if err == nil {
		t.Fatal("expected error for missing expenses")
	}

	if !strings.Contains(err.Error(), "expense") {
		t.Errorf("expected error about expenses, got: %v", err)
	}
}

func TestLoaderValidateInvalidExpenseNode(t *testing.T) {
	cfg := &Config{
		Version: "0.1",
		General: General{
			User:          "Test",
			BaseCurrency:  "USD",
			StartMonth:    "2025-01",
			HorizonMonths: 12,
		},
		Accounts: map[string]Account{
			"test": {
				Label:        "Test",
				Type:         "checking",
				StartBalance: 100,
			},
		},
		Income: map[string]Income{
			"salary": {
				Label:   "Salary",
				Kind:    "base",
				Account: "test",
				Amount:  5000,
			},
		},
		Expenses: map[string]ExpenseNode{
			"invalid": {
				// No cost and no children
			},
		},
	}

	loader := NewLoader()
	err := loader.Validate(cfg)

	if err == nil {
		t.Fatal("expected error for invalid expense node")
	}

	if !strings.Contains(err.Error(), "children") && !strings.Contains(err.Error(), "cost") {
		t.Errorf("expected error about children or cost, got: %v", err)
	}
}

func TestLoaderValidateAccountReference(t *testing.T) {
	cfg := &Config{
		Version: "0.1",
		General: General{
			User:          "Test",
			BaseCurrency:  "USD",
			StartMonth:    "2025-01",
			HorizonMonths: 12,
		},
		Accounts: map[string]Account{
			"checking": {
				Label:        "Checking",
				Type:         "checking",
				StartBalance: 100,
			},
		},
		Income: map[string]Income{
			"salary": {
				Label:   "Salary",
				Kind:    "base",
				Account: "unknown_account",
				Amount:  5000,
			},
		},
		Expenses: map[string]ExpenseNode{
			"rent": {
				Cost: 1500,
			},
		},
		Purchases: PurchasesSection{
			Defaults: PurchaseDefaults{
				Frequency: Schedule{
					Kind: "once",
				},
				PriorityOrder: "asc",
			},
		},
	}

	loader := NewLoader()
	err := loader.Validate(cfg)

	if err == nil {
		t.Fatal("expected error for unknown account reference")
	}

	if !strings.Contains(err.Error(), "unknown account") {
		t.Errorf("expected error about unknown account, got: %v", err)
	}
}

func TestLoaderValidateEventReference(t *testing.T) {
	cfg := &Config{
		Version: "0.1",
		General: General{
			User:          "Test",
			BaseCurrency:  "USD",
			StartMonth:    "2025-01",
			HorizonMonths: 12,
		},
		Accounts: map[string]Account{
			"checking": {
				Label:        "Checking",
				Type:         "checking",
				StartBalance: 100,
			},
		},
		Income: map[string]Income{
			"salary": {
				Label:   "Salary",
				Kind:    "base",
				Account: "checking",
				Amount:  5000,
			},
		},
		Expenses: map[string]ExpenseNode{
			"bonus": {
				Cost: 500,
				Schedule: &Schedule{
					Kind: "once",
					TriggeredBy: &Trigger{
						Event: "unknown_event",
					},
				},
			},
		},
		Purchases: PurchasesSection{
			Defaults: PurchaseDefaults{
				Frequency: Schedule{
					Kind: "once",
				},
				PriorityOrder: "asc",
			},
		},
	}

	loader := NewLoader()
	err := loader.Validate(cfg)

	if err == nil {
		t.Fatal("expected error for unknown event reference")
	}

	if !strings.Contains(err.Error(), "unknown event") {
		t.Errorf("expected error about unknown event, got: %v", err)
	}
}

func TestLoaderValidateFXRates(t *testing.T) {
	cfg := &Config{
		Version: "0.1",
		General: General{
			User:          "Test",
			BaseCurrency:  "USD",
			StartMonth:    "2025-01",
			HorizonMonths: 12,
			FX: map[string]float64{
				"EUR": 1.1,
				"BRL": -5.0, // Invalid: negative rate
			},
		},
	}

	loader := NewLoader()
	err := loader.Validate(cfg)

	if err == nil {
		t.Fatal("expected error for negative FX rate")
	}

	if !strings.Contains(err.Error(), "positive") {
		t.Errorf("expected error about positive rate, got: %v", err)
	}
}

func TestLoaderValidatePurchasePriorityOrder(t *testing.T) {
	cfg := &Config{
		Version: "0.1",
		General: General{
			User:          "Test",
			BaseCurrency:  "USD",
			StartMonth:    "2025-01",
			HorizonMonths: 12,
		},
		Accounts: map[string]Account{
			"checking": {
				Label:        "Checking",
				Type:         "checking",
				StartBalance: 100,
			},
		},
		Income: map[string]Income{
			"salary": {
				Label:   "Salary",
				Kind:    "base",
				Account: "checking",
				Amount:  5000,
			},
		},
		Expenses: map[string]ExpenseNode{
			"rent": {
				Cost: 1500,
			},
		},
		Purchases: PurchasesSection{
			Defaults: PurchaseDefaults{
				Frequency: Schedule{
					Kind: "once",
				},
				PriorityOrder: "invalid",
			},
		},
	}

	loader := NewLoader()
	err := loader.Validate(cfg)

	if err == nil {
		t.Fatal("expected error for invalid priority order")
	}

	if !strings.Contains(err.Error(), "priority_order") {
		t.Errorf("expected error about priority_order, got: %v", err)
	}
}
