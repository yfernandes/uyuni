package domain

import (
	"fmt"

	"github.com/yfernandes/uyuni/internal/config"
)

// compileDebts converts config debts to domain cashflows
func (c *Compiler) compileDebts(cfg *config.Config) ([]*Cashflow, error) {
	if len(cfg.Debts) == 0 {
		return nil, nil // No debts is valid
	}

	var cashflows []*Cashflow
	for id, debt := range cfg.Debts {
		// Compile repayment schedule
		schedule, err := compileSchedule(cfg, &debt.Repayment.Schedule)
		if err != nil {
			return nil, fmt.Errorf("debt '%s': %w", id, err)
		}

		// For MVP, only support fixed repayment amounts
		if debt.Repayment.Amount.Mode != "fixed" {
			return nil, fmt.Errorf("debt '%s': only 'fixed' repayment mode is supported in MVP (got '%s')", id, debt.Repayment.Amount.Mode)
		}

		// Debt payments are negative (money going out)
		amount := debt.Repayment.Amount.Value
		if amount <= 0 {
			return nil, fmt.Errorf("debt '%s' repayment amount must be positive", id)
		}

		var interestRate float64
		var interestPeriod string
		var interestCompounds string
		if debt.Interest != nil {
			interestRate = debt.Interest.Rate
			interestPeriod = debt.Interest.Period
			interestCompounds = debt.Interest.Compounds
		}

		cashflows = append(cashflows, &Cashflow{
			ID:                "debts." + id,
			Label:             firstNonEmpty(debt.Label, id),
			Kind:              CashflowKindDebt,
			Amount:            amount,
			Account:           debt.Account,
			CategoryPath:      []string{"debts", id},
			Schedule:          schedule,
			Metadata:          debt.Meta,
			Principal:         debt.Principal,
			InterestRate:      interestRate,
			InterestPeriod:    interestPeriod,
			InterestCompounds: interestCompounds,
		})
	}

	return cashflows, nil
}
