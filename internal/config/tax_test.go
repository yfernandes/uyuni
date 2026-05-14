package config

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// minimalYAML returns a base valid config with the given income block injected
func taxTestConfig(incomeBlock string) string {
	return `version: "0.1"
general:
  user: "Test User"
  base_currency: "BRL"
  start_month: "2025-01"
  horizon_months: 12
accounts:
  checking:
    label: "Checking"
    type: "checking"
    start_balance: 1000.0
income:
` + incomeBlock + `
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
`
}

func loadTaxConfig(t *testing.T, incomeBlock string) (*Config, error) {
	t.Helper()
	loader := NewLoader()
	reader := bytes.NewReader([]byte(taxTestConfig(incomeBlock)))
	return loader.LoadFromReader(context.Background(), reader)
}

func mustLoadTaxConfig(t *testing.T, incomeBlock string) *Config {
	t.Helper()
	cfg, err := loadTaxConfig(t, incomeBlock)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return cfg
}

// --- Behaviour: tax block is optional ---

func TestTaxOptional(t *testing.T) {
	cfg := mustLoadTaxConfig(t, `  salary:
    label: "Salary"
    kind: "base"
    account: "checking"
    amount: 5000.0
`)
	if cfg.Income["salary"].Tax != nil {
		t.Error("expected nil Tax when no tax block is specified")
	}
}

// --- Behaviour: simple mode with percent ---

func TestTaxSimplePercent(t *testing.T) {
	cfg := mustLoadTaxConfig(t, `  salary:
    label: "Salary"
    kind: "base"
    account: "checking"
    amount: 5000.0
    tax:
      mode: simple
      percent: 20
`)
	tax := cfg.Income["salary"].Tax
	if tax == nil {
		t.Fatal("expected Tax block, got nil")
	}
	if tax.Mode != "simple" {
		t.Errorf("expected mode 'simple', got '%s'", tax.Mode)
	}
	if tax.Percent != 20 {
		t.Errorf("expected percent 20, got %v", tax.Percent)
	}
	if len(tax.Deductions) != 0 {
		t.Errorf("expected no deductions, got %d", len(tax.Deductions))
	}
}

// --- Behaviour: simple mode with named deductions ---

func TestTaxSimpleDeductions(t *testing.T) {
	cfg := mustLoadTaxConfig(t, `  salary:
    label: "Salary"
    kind: "base"
    account: "checking"
    amount: 5000.0
    tax:
      mode: simple
      deductions:
        - label: "INSS"
          percent: 7.5
        - label: "IRRF"
          percent: 12
`)
	tax := cfg.Income["salary"].Tax
	if tax == nil {
		t.Fatal("expected Tax block, got nil")
	}
	if len(tax.Deductions) != 2 {
		t.Fatalf("expected 2 deductions, got %d", len(tax.Deductions))
	}
	if tax.Deductions[0].Label != "INSS" || tax.Deductions[0].Percent != 7.5 {
		t.Errorf("unexpected first deduction: %+v", tax.Deductions[0])
	}
	if tax.Deductions[1].Label != "IRRF" || tax.Deductions[1].Percent != 12 {
		t.Errorf("unexpected second deduction: %+v", tax.Deductions[1])
	}
}

// --- Behaviour: plugin mode ---

func TestTaxPluginMode(t *testing.T) {
	cfg := mustLoadTaxConfig(t, `  pj_revenue:
    label: "PJ Revenue"
    kind: "base"
    account: "checking"
    amount: 15000.0
    tax:
      mode: plugin
      plugin: "tax-br-pj"
      params:
        pro_labore_ratio: 0.28
        dependents: 0
        deduction_mode: "simplified"
`)
	tax := cfg.Income["pj_revenue"].Tax
	if tax == nil {
		t.Fatal("expected Tax block, got nil")
	}
	if tax.Mode != "plugin" {
		t.Errorf("expected mode 'plugin', got '%s'", tax.Mode)
	}
	if tax.Plugin != "tax-br-pj" {
		t.Errorf("expected plugin 'tax-br-pj', got '%s'", tax.Plugin)
	}
	if tax.Params == nil {
		t.Error("expected Params map, got nil")
	}
}

// --- Validation: unknown mode ---

func TestTaxUnknownModeRejected(t *testing.T) {
	_, err := loadTaxConfig(t, `  salary:
    label: "Salary"
    kind: "base"
    account: "checking"
    amount: 5000.0
    tax:
      mode: magic
      percent: 10
`)
	if err == nil {
		t.Fatal("expected error for unknown tax mode, got nil")
	}
	if !strings.Contains(err.Error(), "mode") {
		t.Errorf("expected error to mention 'mode', got: %v", err)
	}
}

// --- Validation: simple with both percent and deductions ---

func TestTaxSimpleBothPercentAndDeductionsRejected(t *testing.T) {
	_, err := loadTaxConfig(t, `  salary:
    label: "Salary"
    kind: "base"
    account: "checking"
    amount: 5000.0
    tax:
      mode: simple
      percent: 20
      deductions:
        - label: "INSS"
          percent: 7.5
`)
	if err == nil {
		t.Fatal("expected error when both percent and deductions are set")
	}
}

// --- Validation: simple percent must be > 0 ---

func TestTaxSimplePercentZeroRejected(t *testing.T) {
	_, err := loadTaxConfig(t, `  salary:
    label: "Salary"
    kind: "base"
    account: "checking"
    amount: 5000.0
    tax:
      mode: simple
      percent: 0
`)
	if err == nil {
		t.Fatal("expected error for percent <= 0")
	}
}

// --- Validation: simple percent must be <= 100 ---

func TestTaxSimplePercentOver100Rejected(t *testing.T) {
	_, err := loadTaxConfig(t, `  salary:
    label: "Salary"
    kind: "base"
    account: "checking"
    amount: 5000.0
    tax:
      mode: simple
      percent: 101
`)
	if err == nil {
		t.Fatal("expected error for percent > 100")
	}
}

// --- Validation: plugin mode with empty plugin ID ---

func TestTaxPluginEmptyIDRejected(t *testing.T) {
	_, err := loadTaxConfig(t, `  salary:
    label: "Salary"
    kind: "base"
    account: "checking"
    amount: 5000.0
    tax:
      mode: plugin
      plugin: ""
`)
	if err == nil {
		t.Fatal("expected error for empty plugin ID in plugin mode")
	}
}
