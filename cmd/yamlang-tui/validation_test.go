package main

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestCanDeleteAccount(t *testing.T) {
	cfg := &config.Config{
		Accounts: map[string]config.Account{
			"acc1": {},
			"acc2": {},
		},
		Income: map[string]config.Income{
			"inc1": {Account: "acc1"},
		},
		Debts: map[string]config.Debt{
			"debt1": {Account: "acc1"},
		},
		Expenses: map[string]config.ExpenseNode{
			"exp1": {Account: "acc1"},
			"exp2": {
				Account: "acc2",
				Children: map[string]config.ExpenseNode{
					"subexp1": {Account: "acc1"},
				},
			},
		},
		Purchases: config.PurchasesSection{
			Items: map[string]config.PurchaseNode{
				"pur1": {Account: "acc1"},
			},
		},
	}

	// Case 1: Used by Income
	can, reason := CanDeleteAccount(cfg, "acc1")
	if can {
		t.Error("Should not be able to delete account used by income")
	}
	if reason == "" {
		t.Error("Expected reason for failure")
	}

	// Remove income dependency
	delete(cfg.Income, "inc1")

	// Case 2: Used by Debt
	can, reason = CanDeleteAccount(cfg, "acc1")
	if can {
		t.Error("Should not be able to delete account used by debt")
	}

	// Remove debt dependency
	delete(cfg.Debts, "debt1")

	// Case 3: Used by Expense (top level)
	can, reason = CanDeleteAccount(cfg, "acc1")
	if can {
		t.Error("Should not be able to delete account used by expense")
	}

	// Remove top level expense dependency
	delete(cfg.Expenses, "exp1")

	// Case 4: Used by Expense (nested)
	can, reason = CanDeleteAccount(cfg, "acc1")
	if can {
		t.Error("Should not be able to delete account used by nested expense")
	}

	// Remove nested expense dependency
	delete(cfg.Expenses, "exp2")

	// Case 5: Used by Purchase
	can, reason = CanDeleteAccount(cfg, "acc1")
	if can {
		t.Error("Should not be able to delete account used by purchase")
	}

	// Remove purchase dependency
	delete(cfg.Purchases.Items, "pur1")

	// Case 6: Safe to delete
	can, reason = CanDeleteAccount(cfg, "acc1")
	if !can {
		t.Errorf("Should be able to delete unused account: %s", reason)
	}

	// Case 7: Last account
	delete(cfg.Accounts, "acc2")
	can, reason = CanDeleteAccount(cfg, "acc1")
	if can {
		t.Error("Should not be able to delete last account")
	}
}

func TestCanDeleteIncome(t *testing.T) {
	cfg := &config.Config{
		Income: map[string]config.Income{
			"inc1": {},
			"inc2": {},
		},
		Debts: map[string]config.Debt{
			"debt1": {
				Repayment: config.Repayment{
					Amount: config.RepaymentAmount{
						PercentOf: "inc1",
					},
				},
			},
		},
	}

	// Case 1: Used by Debt Repayment
	can, reason := CanDeleteIncome(cfg, "inc1")
	if can {
		t.Error("Should not be able to delete income used by debt repayment")
	}

	// Remove debt dependency
	delete(cfg.Debts, "debt1")

	// Case 2: Used by Derived Income
	cfg.Income["derived"] = config.Income{
		Formula: &config.Formula{
			Inputs: []string{"inc1"},
		},
	}
	can, reason = CanDeleteIncome(cfg, "inc1")
	if can {
		t.Error("Should not be able to delete income used by derived income")
	}

	// Remove derived income dependency
	delete(cfg.Income, "derived")

	// Case 3: Safe to delete
	can, reason = CanDeleteIncome(cfg, "inc1")
	if !can {
		t.Errorf("Should be able to delete unused income: %s", reason)
	}

	// Case 4: Last income
	delete(cfg.Income, "inc2")
	can, reason = CanDeleteIncome(cfg, "inc1")
	if can {
		t.Error("Should not be able to delete last income source")
	}
}

func TestCanDeleteEvent(t *testing.T) {
	cfg := &config.Config{
		Events: map[string]config.Event{
			"ev1": {},
		},
		Expenses: map[string]config.ExpenseNode{
			"exp1": {TriggeredBy: "ev1"},
		},
	}

	// Case 1: Used by expense
	can, _ := CanDeleteEvent(cfg, "ev1")
	if can {
		t.Error("Should not be able to delete event used by expense")
	}

	// Case 2: Safe to delete
	delete(cfg.Expenses, "exp1")
	can, _ = CanDeleteEvent(cfg, "ev1")
	if !can {
		t.Error("Should be able to delete unused event")
	}
}