package main

import (
	"fmt"
	"github.com/yfernandes/yamlang/internal/config"
)

// CanDeleteAccount checks if an account can be safely deleted
func CanDeleteAccount(cfg *config.Config, accountID string) (bool, string) {
	// Check if only one account left
	if len(cfg.Accounts) <= 1 {
		return false, "cannot delete last account"
	}

	// Check if used by income
	for id, income := range cfg.Income {
		if income.Account == accountID {
			return false, fmt.Sprintf("used by income: %s", id)
		}
	}

	// Check if used by debts
	for id, debt := range cfg.Debts {
		if debt.Account == accountID {
			return false, fmt.Sprintf("used by debt: %s", id)
		}
	}

	// Check if used by expenses (need to traverse tree)
	if usedByExpense := checkExpensesUseAccount(cfg.Expenses, accountID); usedByExpense != "" {
		return false, fmt.Sprintf("used by expense: %s", usedByExpense)
	}

	// Check if used by purchases (need to traverse tree)
	if usedByPurchase := checkPurchasesUseAccount(cfg.Purchases.Items, accountID); usedByPurchase != "" {
		return false, fmt.Sprintf("used by purchase: %s", usedByPurchase)
	}

	return true, ""
}

func checkExpensesUseAccount(expenses map[string]config.ExpenseNode, accountID string) string {
	for id, expense := range expenses {
		if expense.Account == accountID {
			return id
		}
		if len(expense.Children) > 0 {
			if found := checkExpensesUseAccount(expense.Children, accountID); found != "" {
				return found
			}
		}
	}
	return ""
}

func checkPurchasesUseAccount(purchases map[string]config.PurchaseNode, accountID string) string {
	for id, purchase := range purchases {
		if purchase.Account == accountID {
			return id
		}
		if len(purchase.Children) > 0 {
			if found := checkPurchasesUseAccount(purchase.Children, accountID); found != "" {
				return found
			}
		}
	}
	return ""
}

// CanDeleteEvent checks if an event can be safely deleted
func CanDeleteEvent(cfg *config.Config, eventID string) (bool, string) {
	// Check expenses for triggered_by
	if usedBy := checkExpensesUseEvent(cfg.Expenses, eventID); usedBy != "" {
		return false, fmt.Sprintf("used by expense: %s", usedBy)
	}

	// Check purchases for triggered_by
	if usedBy := checkPurchasesUseEvent(cfg.Purchases.Items, eventID); usedBy != "" {
		return false, fmt.Sprintf("used by purchase: %s", usedBy)
	}

	return true, ""
}

func checkExpensesUseEvent(expenses map[string]config.ExpenseNode, eventID string) string {
	for id, expense := range expenses {
		if expense.TriggeredBy == eventID {
			return id
		}
		if len(expense.Children) > 0 {
			if found := checkExpensesUseEvent(expense.Children, eventID); found != "" {
				return found
			}
		}
	}
	return ""
}

func checkPurchasesUseEvent(purchases map[string]config.PurchaseNode, eventID string) string {
	for id, purchase := range purchases {
		if purchase.TriggeredBy == eventID {
			return id
		}
		if len(purchase.Children) > 0 {
			if found := checkPurchasesUseEvent(purchase.Children, eventID); found != "" {
				return found
			}
		}
	}
	return ""
}

// CanDeleteIncome checks if an income source can be safely deleted
func CanDeleteIncome(cfg *config.Config, incomeID string) (bool, string) {
	// Check if only one income left
	if len(cfg.Income) <= 1 {
		return false, "cannot delete last income source"
	}

	// Check if used by derived income formulas
	for id, income := range cfg.Income {
		if income.Formula != nil {
			for _, inputID := range income.Formula.Inputs {
				if inputID == incomeID {
					return false, fmt.Sprintf("used by derived income: %s", id)
				}
			}
		}
	}

	// Check if used by debt repayment
	for id, debt := range cfg.Debts {
		if debt.Repayment.Amount.PercentOf == incomeID {
			return false, fmt.Sprintf("used by debt repayment: %s", id)
		}
	}

	return true, ""
}
