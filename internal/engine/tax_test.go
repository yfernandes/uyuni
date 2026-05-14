package engine

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/yfernandes/uyuni/internal/domain"
)

// mockTaxProvider is a test double for TaxProvider
type mockTaxProvider struct {
	result *TaxResult
	err    error
}

func (m *mockTaxProvider) CalculateTax(_ context.Context, _ TaxRequest) (*TaxResult, error) {
	return m.result, m.err
}

func taxTestModel(tax *domain.CompiledTaxConfig) *domain.Model {
	return &domain.Model{
		Config: domain.ModelConfig{
			BaseCurrency:  "BRL",
			StartMonth:    time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			HorizonMonths: 3,
			PriorityOrder: "asc",
		},
		Accounts: map[string]*domain.Account{
			"checking": {ID: "checking", Label: "Checking", Type: domain.AccountTypeChecking, StartBalance: 0},
		},
		Cashflows: []*domain.Cashflow{
			{
				ID:      "income.salary",
				Label:   "Salary",
				Kind:    domain.CashflowKindIncome,
				Amount:  10000,
				Account: "checking",
				Schedule: domain.RecurrenceSchedule{
					Kind:      domain.ScheduleKindRecurring,
					Frequency: &domain.Frequency{Unit: domain.FrequencyUnitMonth, Every: 1},
				},
				Tax: tax,
			},
		},
	}
}

// Behaviour: income without tax compiles normally, Taxes stays 0

func TestEngineSimpleModeTaxAbsent(t *testing.T) {
	model := taxTestModel(nil)
	result, err := NewEngine(Dependencies{}).Run(context.Background(), model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m := result.Months[0]
	if m.Income != 10000 {
		t.Errorf("expected income 10000, got %v", m.Income)
	}
	if m.Taxes != 0 {
		t.Errorf("expected Taxes 0, got %v", m.Taxes)
	}
	if m.NetCashflow != 10000 {
		t.Errorf("expected NetCashflow 10000, got %v", m.NetCashflow)
	}
}

// Behaviour: simple-mode flat percent generates tax deductions, updates Taxes + NetCashflow

func TestEngineSimpleModePercent(t *testing.T) {
	tax := &domain.CompiledTaxConfig{
		Mode: domain.TaxModeSimple,
		Deductions: []domain.CompiledTaxDeduction{
			{Label: "Tax", Percent: 20},
		},
	}
	model := taxTestModel(tax)
	result, err := NewEngine(Dependencies{}).Run(context.Background(), model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m := result.Months[0]

	expectedTax := 10000 * 0.20 // 2000
	if m.Taxes != expectedTax {
		t.Errorf("expected Taxes %v, got %v", expectedTax, m.Taxes)
	}
	expectedNet := 10000 - expectedTax
	if m.NetCashflow != expectedNet {
		t.Errorf("expected NetCashflow %v, got %v", expectedNet, m.NetCashflow)
	}
	if m.Balances["checking"] != expectedNet {
		t.Errorf("expected checking balance %v, got %v", expectedNet, m.Balances["checking"])
	}
}

// Behaviour: named deductions each appear as separate tax CashflowDetail entries

func TestEngineSimpleModeNamedDeductions(t *testing.T) {
	tax := &domain.CompiledTaxConfig{
		Mode: domain.TaxModeSimple,
		Deductions: []domain.CompiledTaxDeduction{
			{Label: "INSS", Percent: 7.5},
			{Label: "IRRF", Percent: 12},
		},
	}
	model := taxTestModel(tax)
	result, err := NewEngine(Dependencies{}).Run(context.Background(), model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m := result.Months[0]

	// Count tax CashflowDetail entries
	var taxDetails []*CashflowDetail
	for _, d := range m.Cashflows {
		if d.Kind == domain.CashflowKindTax {
			taxDetails = append(taxDetails, d)
		}
	}
	if len(taxDetails) != 2 {
		t.Fatalf("expected 2 tax detail entries, got %d", len(taxDetails))
	}

	inssAmt := 10000 * 0.075
	irrfAmt := 10000 * 0.12
	totalTax := inssAmt + irrfAmt

	if m.Taxes != totalTax {
		t.Errorf("expected Taxes %v, got %v", totalTax, m.Taxes)
	}
	if result.Summary.TotalTaxes != totalTax*3 { // 3 months
		t.Errorf("expected TotalTaxes %v, got %v", totalTax*3, result.Summary.TotalTaxes)
	}
}

// --- Issue #5: TaxProvider interface + plugin mode wiring ---

func taxPluginModel(pluginID string) *domain.Model {
	return &domain.Model{
		Config: domain.ModelConfig{
			BaseCurrency:  "BRL",
			StartMonth:    time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			HorizonMonths: 1,
			PriorityOrder: "asc",
		},
		Accounts: map[string]*domain.Account{
			"checking": {ID: "checking", Label: "Checking", Type: domain.AccountTypeChecking, StartBalance: 0},
		},
		Cashflows: []*domain.Cashflow{
			{
				ID:      "income.pj",
				Label:   "PJ Revenue",
				Kind:    domain.CashflowKindIncome,
				Amount:  15000,
				Account: "checking",
				Schedule: domain.RecurrenceSchedule{
					Kind:      domain.ScheduleKindRecurring,
					Frequency: &domain.Frequency{Unit: domain.FrequencyUnitMonth, Every: 1},
				},
				Tax: &domain.CompiledTaxConfig{
					Mode:     domain.TaxModePlugin,
					PluginID: pluginID,
				},
			},
		},
	}
}

// Behaviour: plugin-mode income with registered provider applies returned line items

func TestEnginePluginModeTaxWithProvider(t *testing.T) {
	provider := &mockTaxProvider{
		result: &TaxResult{
			LineItems: []TaxLineItem{
				{Label: "DAS", Amount: 1500},
				{Label: "INSS", Amount: 450},
			},
		},
	}
	deps := Dependencies{
		TaxProviders: map[string]TaxProvider{"tax-br-pj": provider},
	}
	model := taxPluginModel("tax-br-pj")
	result, err := NewEngine(deps).Run(context.Background(), model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m := result.Months[0]
	if m.Taxes != 1950 {
		t.Errorf("expected Taxes 1950, got %v", m.Taxes)
	}
	if m.NetCashflow != 15000-1950 {
		t.Errorf("expected NetCashflow %v, got %v", 15000-1950, m.NetCashflow)
	}
}

// Behaviour: plugin-mode income with no registered provider returns a descriptive error

func TestEnginePluginModeTaxMissingProviderError(t *testing.T) {
	model := taxPluginModel("tax-br-pj")
	_, err := NewEngine(Dependencies{}).Run(context.Background(), model)
	if err == nil {
		t.Fatal("expected error when tax plugin not registered")
	}
	if !containsString(err.Error(), "tax-br-pj") {
		t.Errorf("expected error to mention plugin ID 'tax-br-pj', got: %v", err)
	}
}

func containsString(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && containsSubstring(s, sub))
}

func containsSubstring(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// Keep fmt imported via a usage so we can reference it in future tests
var _ = fmt.Sprintf
