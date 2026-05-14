package domain

import (
	"testing"

	"github.com/yfernandes/uyuni/internal/config"
)

func minimalCfgWithIncome(income map[string]config.Income) *config.Config {
	return &config.Config{
		General: config.General{
			BaseCurrency:  "BRL",
			StartMonth:    "2025-01",
			HorizonMonths: 12,
		},
		Accounts: map[string]config.Account{
			"checking": {Label: "Checking", Type: "checking", StartBalance: 1000},
		},
		Income: income,
		Expenses: map[string]config.ExpenseNode{
			"rent": {Label: "Rent", Cost: 1000, Schedule: &config.Schedule{
				Kind:      "recurring",
				Frequency: &config.Frequency{Unit: "month", Every: 1},
			}},
		},
		Purchases: config.PurchasesSection{
			Defaults: config.PurchaseDefaults{
				Frequency:     config.Schedule{Kind: "once"},
				PriorityOrder: "asc",
			},
		},
	}
}

func findIncomeCashflow(cashflows []*Cashflow, id string) *Cashflow {
	for _, cf := range cashflows {
		if cf.ID == "income."+id {
			return cf
		}
	}
	return nil
}

// Behaviour: income without tax compiles with nil TaxConfig

func TestCompileTaxNilWhenAbsent(t *testing.T) {
	cfg := minimalCfgWithIncome(map[string]config.Income{
		"salary": {Label: "Salary", Kind: "base", Account: "checking", Amount: 5000},
	})

	model, err := NewCompiler().Compile(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cf := findIncomeCashflow(model.Cashflows, "salary")
	if cf == nil {
		t.Fatal("salary cashflow not found")
	}
	if cf.Tax != nil {
		t.Error("expected nil Tax on cashflow without tax block")
	}
}

// Behaviour: simple percent shorthand normalised to single-element deductions list

func TestCompileTaxSimplePercentNormalized(t *testing.T) {
	cfg := minimalCfgWithIncome(map[string]config.Income{
		"salary": {
			Label:   "Salary",
			Kind:    "base",
			Account: "checking",
			Amount:  5000,
			Tax:     &config.TaxConfig{Mode: "simple", Percent: 20},
		},
	})

	model, err := NewCompiler().Compile(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cf := findIncomeCashflow(model.Cashflows, "salary")
	if cf == nil {
		t.Fatal("salary cashflow not found")
	}
	tax := cf.Tax
	if tax == nil {
		t.Fatal("expected Tax on cashflow, got nil")
	}
	if tax.Mode != TaxModeSimple {
		t.Errorf("expected mode simple, got %s", tax.Mode)
	}
	if len(tax.Deductions) != 1 {
		t.Fatalf("expected 1 deduction, got %d", len(tax.Deductions))
	}
	if tax.Deductions[0].Label != "Tax" || tax.Deductions[0].Percent != 20 {
		t.Errorf("unexpected deduction: %+v", tax.Deductions[0])
	}
}

// Behaviour: simple deductions compiled faithfully

func TestCompileTaxSimpleDeductionsFaithful(t *testing.T) {
	cfg := minimalCfgWithIncome(map[string]config.Income{
		"salary": {
			Label:   "Salary",
			Kind:    "base",
			Account: "checking",
			Amount:  5000,
			Tax: &config.TaxConfig{
				Mode: "simple",
				Deductions: []config.TaxDeduction{
					{Label: "INSS", Percent: 7.5},
					{Label: "IRRF", Percent: 12},
				},
			},
		},
	})

	model, err := NewCompiler().Compile(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cf := findIncomeCashflow(model.Cashflows, "salary")
	if cf == nil || cf.Tax == nil {
		t.Fatal("expected Tax on cashflow")
	}
	if len(cf.Tax.Deductions) != 2 {
		t.Fatalf("expected 2 deductions, got %d", len(cf.Tax.Deductions))
	}
	if cf.Tax.Deductions[0].Label != "INSS" || cf.Tax.Deductions[0].Percent != 7.5 {
		t.Errorf("unexpected deduction[0]: %+v", cf.Tax.Deductions[0])
	}
}

// Behaviour: plugin mode compiled with PluginID and Params

func TestCompileTaxPluginMode(t *testing.T) {
	params := map[string]interface{}{"pro_labore_ratio": 0.28}
	cfg := minimalCfgWithIncome(map[string]config.Income{
		"pj": {
			Label:   "PJ Revenue",
			Kind:    "base",
			Account: "checking",
			Amount:  15000,
			Tax:     &config.TaxConfig{Mode: "plugin", Plugin: "tax-br-pj", Params: params},
		},
	})

	model, err := NewCompiler().Compile(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cf := findIncomeCashflow(model.Cashflows, "pj")
	if cf == nil || cf.Tax == nil {
		t.Fatal("expected Tax on cashflow")
	}
	if cf.Tax.Mode != TaxModePlugin {
		t.Errorf("expected plugin mode, got %s", cf.Tax.Mode)
	}
	if cf.Tax.PluginID != "tax-br-pj" {
		t.Errorf("expected PluginID 'tax-br-pj', got '%s'", cf.Tax.PluginID)
	}
	if cf.Tax.Params == nil {
		t.Error("expected Params, got nil")
	}
}
