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

func TestValidateSchedulePattern(t *testing.T) {
	loader := NewLoader()

	t.Run("valid pattern", func(t *testing.T) {
		s := &Schedule{Kind: "recurring", Pattern: "quarterly", StartMonth: "2024-01"}
		if err := loader.validateSchedule("test", s); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("invalid pattern", func(t *testing.T) {
		s := &Schedule{Kind: "recurring", Pattern: "weekly", StartMonth: "2024-01"}
		err := loader.validateSchedule("test", s)
		if err == nil {
			t.Fatal("expected error for invalid pattern")
		}
		if !strings.Contains(err.Error(), "invalid") {
			t.Errorf("expected invalid pattern error, got: %v", err)
		}
	})

	t.Run("pattern and frequency conflict", func(t *testing.T) {
		s := &Schedule{Kind: "recurring", Pattern: "quarterly", Frequency: &Frequency{Unit: "month", Every: 1}, StartMonth: "2024-01"}
		err := loader.validateSchedule("test", s)
		if err == nil {
			t.Fatal("expected error for pattern+frequency conflict")
		}
		if !strings.Contains(err.Error(), "both") {
			t.Errorf("expected conflict error, got: %v", err)
		}
	})

	t.Run("pattern without start_month", func(t *testing.T) {
		s := &Schedule{Kind: "recurring", Pattern: "bimonthly"}
		err := loader.validateSchedule("test", s)
		if err == nil {
			t.Fatal("expected error for pattern without start_month")
		}
	})
}

func TestValidateDerivedIncome(t *testing.T) {
	loader := NewLoader()

	baseCfg := func() *Config {
		return &Config{
			Version: "0.1",
			General: General{User: "test", BaseCurrency: "BRL", StartMonth: "2025-01", HorizonMonths: 12},
			Accounts: map[string]Account{
				"checking": {Label: "Checking", Type: "checking"},
			},
			Income: map[string]Income{
				"salary": {Label: "Salary", Kind: "base", Amount: 5000, Account: "checking"},
			},
			Expenses: map[string]ExpenseNode{"rent": {Label: "Rent", Cost: 1000}},
			Purchases: PurchasesSection{
				Defaults: PurchaseDefaults{
					Frequency:     Schedule{Kind: "once"},
					Priority:      Priority{Mode: "absolute", Level: 0},
					PriorityOrder: "asc",
				},
			},
		}
	}

	t.Run("derived without formula", func(t *testing.T) {
		cfg := baseCfg()
		cfg.Income["bonus"] = Income{Label: "Bonus", Kind: "derived", Account: "checking"}
		err := loader.Validate(cfg)
		if err == nil || !strings.Contains(err.Error(), "formula is required") {
			t.Errorf("expected 'formula is required' error, got: %v", err)
		}
	})

	t.Run("derived with invalid formula type", func(t *testing.T) {
		cfg := baseCfg()
		cfg.Income["bonus"] = Income{Label: "Bonus", Kind: "derived", Account: "checking", Formula: &Formula{Type: "bad", Inputs: []string{"salary"}}}
		err := loader.Validate(cfg)
		if err == nil || !strings.Contains(err.Error(), "invalid") {
			t.Errorf("expected invalid type error, got: %v", err)
		}
	})

	t.Run("formula referencing unknown income", func(t *testing.T) {
		cfg := baseCfg()
		cfg.Income["bonus"] = Income{Label: "Bonus", Kind: "derived", Account: "checking", Formula: &Formula{Type: "sum", Inputs: []string{"nonexistent"}}}
		err := loader.Validate(cfg)
		if err == nil || !strings.Contains(err.Error(), "unknown income") {
			t.Errorf("expected unknown income error, got: %v", err)
		}
	})

	t.Run("percent_of with wrong input count", func(t *testing.T) {
		cfg := baseCfg()
		cfg.Income["salary2"] = Income{Label: "Salary2", Kind: "base", Amount: 3000, Account: "checking"}
		cfg.Income["bonus"] = Income{Label: "Bonus", Kind: "derived", Account: "checking", Formula: &Formula{Type: "percent_of", Inputs: []string{"salary", "salary2"}, Rate: 10}}
		err := loader.Validate(cfg)
		if err == nil || !strings.Contains(err.Error(), "exactly 1") {
			t.Errorf("expected 'exactly 1' error, got: %v", err)
		}
	})

	t.Run("percent_of with rate out of range", func(t *testing.T) {
		cfg := baseCfg()
		cfg.Income["bonus"] = Income{Label: "Bonus", Kind: "derived", Account: "checking", Formula: &Formula{Type: "percent_of", Inputs: []string{"salary"}, Rate: 150}}
		err := loader.Validate(cfg)
		if err == nil || !strings.Contains(err.Error(), "rate") {
			t.Errorf("expected rate error, got: %v", err)
		}
	})

	t.Run("valid sum formula", func(t *testing.T) {
		cfg := baseCfg()
		cfg.Income["total"] = Income{Label: "Total", Kind: "derived", Account: "checking", Formula: &Formula{Type: "sum", Inputs: []string{"salary"}}}
		err := loader.Validate(cfg)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})
}

func TestValidatePayment(t *testing.T) {
	loader := NewLoader()

	t.Run("invalid method", func(t *testing.T) {
		err := loader.validatePayment("test", &Payment{Method: "barter"})
		if err == nil || !strings.Contains(err.Error(), "invalid") {
			t.Errorf("expected invalid method error, got: %v", err)
		}
	})

	t.Run("installments without count", func(t *testing.T) {
		err := loader.validatePayment("test", &Payment{Method: "installments"})
		if err == nil || !strings.Contains(err.Error(), "count") {
			t.Errorf("expected count error, got: %v", err)
		}
	})

	t.Run("financing without rate", func(t *testing.T) {
		err := loader.validatePayment("test", &Payment{Method: "financing_price", Count: 12})
		if err == nil || !strings.Contains(err.Error(), "rate") {
			t.Errorf("expected rate error, got: %v", err)
		}
	})

	t.Run("negative down payment", func(t *testing.T) {
		err := loader.validatePayment("test", &Payment{Method: "cash", DownPayment: -100})
		if err == nil || !strings.Contains(err.Error(), "down_payment") {
			t.Errorf("expected down_payment error, got: %v", err)
		}
	})

	t.Run("valid cash", func(t *testing.T) {
		err := loader.validatePayment("test", &Payment{Method: "cash"})
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("valid financing_price", func(t *testing.T) {
		err := loader.validatePayment("test", &Payment{Method: "financing_price", Count: 12, Rate: 0.12})
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})
}
