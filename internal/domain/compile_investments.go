package domain

import (
	"fmt"
	"strings"

	"github.com/yfernandes/uyuni/internal/config"
)

// compileInvestmentPolicy converts config forced investments to domain investment policy
func (c *Compiler) compileInvestmentPolicy(cfg *config.Config) (*InvestmentPolicy, error) {
	inv := cfg.ForcedInvestments
	if inv == nil || !inv.Enabled {
		return nil, nil
	}

	// Compile frequency
	freq := Frequency{
		Unit:  FrequencyUnit(strings.ToLower(inv.Frequency.Unit)),
		Every: inv.Frequency.Every,
	}

	// Validate frequency unit
	if freq.Unit != FrequencyUnitMonth && freq.Unit != FrequencyUnitYear {
		return nil, fmt.Errorf("forced_investments: unsupported frequency unit '%s'", inv.Frequency.Unit)
	}

	// Compile amount mode
	var amountMode InvestmentAmountMode
	var amountValue float64
	var amountRef string

	switch inv.Amount.Mode {
	case "fixed":
		amountMode = InvestmentAmountModeFixed
		amountValue = inv.Amount.Value
	case "percent_of":
		amountMode = InvestmentAmountModePercentOf
		amountValue = inv.Amount.Value // Value is used for both modes
		amountRef = inv.Amount.PercentOf
	default:
		return nil, fmt.Errorf("forced_investments: unsupported amount mode '%s'", inv.Amount.Mode)
	}

	// Compile trigger (optional)
	var triggerAccount string
	var triggerOp ComparisonOp
	var triggerValue float64
	var targetAccount string

	if inv.Trigger != nil {
		triggerAccount = inv.Trigger.Condition.Account
		triggerValue = inv.Trigger.Condition.Value

		// Parse comparison operator
		switch inv.Trigger.Condition.Op {
		case ">=":
			triggerOp = ComparisonOpGTE
		case "<=":
			triggerOp = ComparisonOpLTE
		case ">":
			triggerOp = ComparisonOpGT
		case "<":
			triggerOp = ComparisonOpLT
		case "==":
			triggerOp = ComparisonOpEQ
		default:
			return nil, fmt.Errorf("forced_investments: unsupported trigger operator '%s'", inv.Trigger.Condition.Op)
		}

		targetAccount = inv.Trigger.TargetAccount
	}

	return &InvestmentPolicy{
		Enabled:        true,
		Frequency:      freq,
		AmountMode:     amountMode,
		AmountValue:    amountValue,
		AmountRef:      amountRef,
		TriggerAccount: triggerAccount,
		TriggerOp:      triggerOp,
		TriggerValue:   triggerValue,
		TargetAccount:  targetAccount,
	}, nil
}
