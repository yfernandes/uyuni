package domain

import (
	"fmt"

	"github.com/yfernandes/uyuni/internal/config"
)

// compileIncome converts config income to domain cashflows (two-pass: base then derived)
func (c *Compiler) compileIncome(cfg *config.Config) ([]*Cashflow, error) {
	if len(cfg.Income) == 0 {
		return nil, nil
	}

	var cashflows []*Cashflow
	baseAmounts := make(map[string]float64)

	// Pass 1: base income
	for id, inc := range cfg.Income {
		if inc.Kind == "derived" {
			continue
		}

		account, err := resolveAccount(cfg, inc.Account)
		if err != nil {
			return nil, fmt.Errorf("income '%s': %w", id, err)
		}
		schedule, err := compileSchedule(cfg, inc.Schedule)
		if err != nil {
			return nil, fmt.Errorf("income '%s': %w", id, err)
		}
		if inc.Amount < 0 {
			return nil, fmt.Errorf("income '%s' amount must be positive", id)
		}

		baseAmounts[id] = inc.Amount

		currency := ""
		if inc.Currency != "" && inc.Currency != cfg.General.BaseCurrency {
			currency = inc.Currency
		}

		cashflows = append(cashflows, &Cashflow{
			ID:             "income." + id,
			Label:          firstNonEmpty(inc.Label, id),
			Kind:           CashflowKindIncome,
			Amount:         inc.Amount,
			Account:        account,
			CategoryPath:   []string{"income", id},
			Schedule:       schedule,
			Metadata:       inc.Meta,
			Currency:       currency,
			OriginalAmount: inc.Amount,
			Tax:            compileTaxConfig(inc.Tax),
		})
	}

	// Pass 2: derived income
	for id, inc := range cfg.Income {
		if inc.Kind != "derived" {
			continue
		}

		amount, err := evaluateFormula(inc.Formula, baseAmounts)
		if err != nil {
			return nil, fmt.Errorf("income '%s': %w", id, err)
		}
		account, err := resolveAccount(cfg, inc.Account)
		if err != nil {
			return nil, fmt.Errorf("income '%s': %w", id, err)
		}
		schedule, err := compileSchedule(cfg, inc.Schedule)
		if err != nil {
			return nil, fmt.Errorf("income '%s': %w", id, err)
		}

		currency := ""
		if inc.Currency != "" && inc.Currency != cfg.General.BaseCurrency {
			currency = inc.Currency
		}

		cashflows = append(cashflows, &Cashflow{
			ID:             "income." + id,
			Label:          firstNonEmpty(inc.Label, id),
			Kind:           CashflowKindIncome,
			Amount:         amount,
			Account:        account,
			CategoryPath:   []string{"income", id},
			Schedule:       schedule,
			Metadata:       inc.Meta,
			Currency:       currency,
			OriginalAmount: amount,
			Tax:            compileTaxConfig(inc.Tax),
		})
	}

	return cashflows, nil
}

// compileTaxConfig compiles tax configuration
func compileTaxConfig(tax *config.TaxConfig) *CompiledTaxConfig {
	if tax == nil {
		return nil
	}
	compiled := &CompiledTaxConfig{
		Mode:   TaxMode(tax.Mode),
		Params: tax.Params,
	}
	if tax.Mode == "plugin" {
		compiled.PluginID = tax.Plugin
		return compiled
	}
	// simple mode: normalise percent shorthand into single-element deductions list
	if tax.Percent != 0 {
		compiled.Deductions = []CompiledTaxDeduction{{Label: "Tax", Percent: tax.Percent}}
	} else {
		for _, d := range tax.Deductions {
			compiled.Deductions = append(compiled.Deductions, CompiledTaxDeduction{
				Label:   d.Label,
				Percent: d.Percent,
			})
		}
	}
	return compiled
}

// evaluateFormula evaluates an income formula
func evaluateFormula(formula *config.Formula, baseAmounts map[string]float64) (float64, error) {
	if formula == nil {
		return 0, fmt.Errorf("formula is required for derived income")
	}
	switch formula.Type {
	case "sum":
		var total float64
		for _, input := range formula.Inputs {
			amt, ok := baseAmounts[input]
			if !ok {
				return 0, fmt.Errorf("formula input '%s' not found in base income", input)
			}
			total += amt
		}
		return total, nil
	case "percent_of":
		if len(formula.Inputs) != 1 {
			return 0, fmt.Errorf("percent_of formula requires exactly 1 input")
		}
		amt, ok := baseAmounts[formula.Inputs[0]]
		if !ok {
			return 0, fmt.Errorf("formula input '%s' not found in base income", formula.Inputs[0])
		}
		return amt * formula.Rate / 100, nil
	default:
		return 0, fmt.Errorf("unsupported formula type '%s'", formula.Type)
	}
}
