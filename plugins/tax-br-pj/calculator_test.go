package main

import (
	"testing"
)

// tables2026 loads the embedded tables once for all tests.
func tables2026(t *testing.T) *TaxTables {
	t.Helper()
	tables, err := LoadTables()
	if err != nil {
		t.Fatalf("LoadTables: %v", err)
	}
	return tables
}

// Acceptance scenario from issue #7:
// R$56k/month, 28% pró-labore, 0 dependents, simplified deduction.
// Annual revenue = 56000 * 12 = 672000 → bracket 4 (AnexoIII, fatorR=0.28 exactly → III).
func TestCalculate_AcceptanceScenario(t *testing.T) {
	tables := tables2026(t)
	result, err := Calculate(TaxInput{
		GrossMonthlyRevenue: 56000,
		AnnualRevenue:       672000,
		ProLaboreRatio:      0.28,
		Dependents:          0,
		DeductionMode:       "simplified",
		Tables:              tables,
	})
	if err != nil {
		t.Fatalf("Calculate: %v", err)
	}
	if len(result.LineItems) != 3 {
		t.Fatalf("expected 3 line items, got %d", len(result.LineItems))
	}

	// DAS: annualRevenue=672000 in 4th bracket (360000–720000), rate=0.135, deduction=17640
	// effectiveRate = (672000*0.135 - 17640) / 672000 = (90720 - 17640) / 672000 = 73080/672000 ≈ 0.10875
	// DAS = 56000 * 0.10875 = 6090.00
	assertApprox(t, "DAS", result.LineItems[0].Amount, 6090.00, 1.0)

	// INSS: proLabore = 56000*0.28 = 15680, capped at 8157.41 → INSS = 8157.41*0.11 = 897.32
	assertApprox(t, "INSS", result.LineItems[1].Amount, 897.32, 0.01)

	// IRPF: proLabore=15680, simplified deduction = min(15680*0.20, 1396.20) = 1396.20
	// base = 15680 - 1396.20 = 14283.80 → top bracket (>6101.06): 14283.80*0.275 - 1148.65 = 3928.05 - 1148.65 = 2779.40
	assertApprox(t, "IRPF", result.LineItems[2].Amount, 2779.40, 0.50)
}

func TestCalculate_LowRevenue_AnexoIII_Exempt(t *testing.T) {
	tables := tables2026(t)
	// Small freelancer: R$5000/month, annualRevenue=60000, proLabore=28%=1400
	// fatorR = 1400*12/60000 = 0.28 → AnexoIII
	// DAS: bracket 1 (0-180000), rate=0.06 → 5000*0.06=300
	// INSS: 1400*0.11=154
	// IRPF: base = 1400 - min(1400*0.20,1396.20) = 1400-280 = 1120 → isento (≤2824)
	result, err := Calculate(TaxInput{
		GrossMonthlyRevenue: 5000,
		AnnualRevenue:       60000,
		ProLaboreRatio:      0.28,
		Tables:              tables,
	})
	if err != nil {
		t.Fatalf("Calculate: %v", err)
	}
	assertApprox(t, "DAS", result.LineItems[0].Amount, 300.00, 0.01)
	assertApprox(t, "INSS", result.LineItems[1].Amount, 154.00, 0.01)
	assertApprox(t, "IRPF", result.LineItems[2].Amount, 0.00, 0.01)
}

func TestCalculate_AnexoV_ForcedLowFatorR(t *testing.T) {
	tables := tables2026(t)
	// proLaboreRatio=0.10 → fatorR < 0.28 → AnexoV
	// annualRevenue=120000 (bracket 1: 0-180000), rate=0.155
	// DAS = 10000*0.155=1550
	result, err := Calculate(TaxInput{
		GrossMonthlyRevenue: 10000,
		AnnualRevenue:       120000,
		ProLaboreRatio:      0.10,
		Tables:              tables,
	})
	if err != nil {
		t.Fatalf("Calculate: %v", err)
	}
	assertApprox(t, "DAS", result.LineItems[0].Amount, 1550.00, 0.01)
}

func TestCalculate_AnnexOverride(t *testing.T) {
	tables := tables2026(t)
	// fatorR=0.28 would pick III, but override to V
	// annualRevenue=120000, bracket 1 AnexoV rate=0.155 → DAS=10000*0.155=1550
	result, err := Calculate(TaxInput{
		GrossMonthlyRevenue: 10000,
		AnnualRevenue:       120000,
		ProLaboreRatio:      0.28,
		Annex:               "V",
		Tables:              tables,
	})
	if err != nil {
		t.Fatalf("Calculate: %v", err)
	}
	assertApprox(t, "DAS AnexoV override", result.LineItems[0].Amount, 1550.00, 0.01)
}

func TestCalculate_CeilingExceeded(t *testing.T) {
	tables := tables2026(t)
	_, err := Calculate(TaxInput{
		GrossMonthlyRevenue: 500000,
		AnnualRevenue:       5000000, // > 4.8M ceiling
		Tables:              tables,
	})
	if err == nil {
		t.Fatal("expected error for revenue above ceiling, got nil")
	}
}

func TestCalculate_Dependents(t *testing.T) {
	tables := tables2026(t)
	// proLabore=10000, 2 dependents, simplified deduction
	// simplified = min(10000*0.20, 1396.20) = 1396.20
	// dependents = 2 * 189.59 = 379.18
	// base = 10000 - 1396.20 - 379.18 = 8224.62
	// bracket (>6101.06): 8224.62*0.275 - 1148.65 = 2261.77 - 1148.65 = 1113.12
	result, err := Calculate(TaxInput{
		GrossMonthlyRevenue: 10000,
		AnnualRevenue:       120000,
		ProLaboreRatio:      1.0, // proLabore = full 10000
		Dependents:          2,
		DeductionMode:       "simplified",
		Tables:              tables,
	})
	if err != nil {
		t.Fatalf("Calculate: %v", err)
	}
	assertApprox(t, "IRPF with 2 dependents", result.LineItems[2].Amount, 1113.12, 0.50)
}

func assertApprox(t *testing.T, label string, got, want, tolerance float64) {
	t.Helper()
	diff := got - want
	if diff < 0 {
		diff = -diff
	}
	if diff > tolerance {
		t.Errorf("%s: got %.2f, want %.2f (tolerance %.2f)", label, got, want, tolerance)
	}
}
