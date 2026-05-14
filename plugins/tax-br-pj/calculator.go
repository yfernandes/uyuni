package main

import (
	"fmt"
	"math"
)

// TaxInput holds all inputs for the Brazilian PJ tax calculation.
type TaxInput struct {
	// GrossMonthlyRevenue is the gross revenue for the current month (NF value), in BRL.
	GrossMonthlyRevenue float64
	// AnnualRevenue is the accumulated gross revenue of the last 12 months, in BRL.
	// Used to determine the Simples Nacional bracket and fatorR.
	AnnualRevenue float64
	// ProLaboreRatio is the fraction of GrossMonthlyRevenue paid as pró-labore.
	// Defaults to FatorRThreshold (0.28) if zero.
	ProLaboreRatio float64
	// Dependents is the number of IRPF dependents.
	Dependents int
	// DeductionMode is "simplified" (default) or "itemized".
	DeductionMode string
	// Annex overrides automatic annex selection: "III" or "V". Empty = auto.
	Annex string
	// Tables holds all versioned tax constants.
	Tables *TaxTables
}

// TaxResult holds the computed tax line items.
type TaxResult struct {
	LineItems []TaxLineItem
}

// TaxLineItem is a single tax component.
type TaxLineItem struct {
	Label  string  `json:"label"`
	Amount float64 `json:"amount"`
}

// Calculate computes DAS, INSS, and IRPF for a Brazilian PJ on Simples Nacional.
func Calculate(in TaxInput) (*TaxResult, error) {
	tables := in.Tables
	if tables == nil {
		return nil, fmt.Errorf("tax tables must be provided")
	}

	// Validate ceiling
	if in.AnnualRevenue > tables.Ceiling {
		return nil, fmt.Errorf("annual revenue R$%.2f exceeds Simples Nacional ceiling R$%.2f; empresa deve migrar para Lucro Presumido ou Real", in.AnnualRevenue, tables.Ceiling)
	}

	proLaboreRatio := in.ProLaboreRatio
	if proLaboreRatio <= 0 {
		proLaboreRatio = tables.FatorRThreshold
	}
	proLabore := in.GrossMonthlyRevenue * proLaboreRatio

	// 1. FatorR = pró-labore acumulado 12m / receita acumulada 12m
	// We use monthly proxy: proLabore / GrossMonthlyRevenue as ratio already known.
	// For bracket selection we use the actual annual revenue.
	fatorR := proLabore * 12 / in.AnnualRevenue

	// 2. Select annex
	annex := in.Annex
	if annex == "" {
		if fatorR >= tables.FatorRThreshold {
			annex = "III"
		} else {
			annex = "V"
		}
	}

	// 3. Compute DAS (effective aliquot from bracket)
	var brackets []SimpleBracket
	switch annex {
	case "III":
		brackets = tables.AnexoIII
	case "V":
		brackets = tables.AnexoV
	default:
		return nil, fmt.Errorf("invalid annex %q: must be III or V", annex)
	}

	das, err := computeDAS(in.AnnualRevenue, in.GrossMonthlyRevenue, brackets)
	if err != nil {
		return nil, fmt.Errorf("compute DAS: %w", err)
	}

	// 4. INSS on pró-labore (11%, capped at ceiling)
	inssBase := math.Min(proLabore, tables.INSS.Ceiling)
	inss := round2(inssBase * tables.INSS.Rate)

	// 5. IRPF on pró-labore base after deductions
	irpf := computeIRPF(proLabore, in.Dependents, in.DeductionMode, tables.IRPF)

	return &TaxResult{
		LineItems: []TaxLineItem{
			{Label: "DAS", Amount: round2(das)},
			{Label: "INSS", Amount: inss},
			{Label: "IRPF", Amount: irpf},
		},
	}, nil
}

// computeDAS calculates the Simples Nacional monthly DAS payment.
// Formula: (annualRevenue * rate - deduction) / 12, applied to the monthly gross.
func computeDAS(annualRevenue, monthlyRevenue float64, brackets []SimpleBracket) (float64, error) {
	for _, b := range brackets {
		if annualRevenue <= b.To {
			effectiveRate := (annualRevenue*b.Rate - b.Deduction) / annualRevenue
			return monthlyRevenue * effectiveRate, nil
		}
	}
	return 0, fmt.Errorf("annual revenue R$%.2f not matched by any bracket", annualRevenue)
}

// computeIRPF calculates monthly IRPF using the progressive table.
func computeIRPF(proLabore float64, dependents int, deductionMode string, irpf IRPFTable) float64 {
	// Apply deduction to find taxable base
	var deduction float64
	if deductionMode == "itemized" {
		// Itemized: only dependent deduction (user must add other itemized amounts externally)
		deduction = float64(dependents) * irpf.DependentDeductionMonthly
	} else {
		// Simplified: 20% of proLabore capped at monthly cap, plus dependents
		simplified := proLabore * irpf.SimplifiedDeductionRate
		if simplified > irpf.SimplifiedDeductionCapMonthly {
			simplified = irpf.SimplifiedDeductionCapMonthly
		}
		deduction = simplified + float64(dependents)*irpf.DependentDeductionMonthly
	}

	base := proLabore - deduction
	if base <= 0 {
		return 0
	}

	for _, b := range irpf.Brackets {
		if base <= b.To {
			tax := base*b.Rate - b.Deduction
			if tax < 0 {
				tax = 0
			}
			return round2(tax)
		}
	}
	return 0
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
