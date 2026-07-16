package domain

import (
	"fmt"
	"strings"

	"github.com/yfernandes/uyuni/internal/config"
)

// flattenExpenses recursively flattens the expense tree into a list of cashflows
func (c *Compiler) flattenExpenses(cfg *config.Config, expenses map[string]config.ExpenseNode, parentPath []string, quantityMultiplier int) ([]*Cashflow, error) {
	var cashflows []*Cashflow

	for key, node := range expenses {
		currentPath := append(parentPath, key)

		// Calculate effective quantity for this node
		nodeQty := node.Quantity
		if nodeQty < 1 {
			nodeQty = 1
		}
		effectiveQty := quantityMultiplier * nodeQty

		hasChildren := len(node.Children) > 0
		hasCost := node.CostSet || node.Cost != 0

		if !hasChildren && !hasCost {
			return nil, fmt.Errorf("expense '%s' must have either children or cost", strings.Join(currentPath, "."))
		}

		if hasChildren {
			children, err := c.flattenExpenses(cfg, node.Children, currentPath, effectiveQty)
			if err != nil {
				return nil, err
			}
			cashflows = append(cashflows, children...)
		}

		if hasCost {
			if node.Cost < 0 {
				return nil, fmt.Errorf("expense '%s' cost cannot be negative", strings.Join(currentPath, "."))
			}

			account, err := resolveAccount(cfg, node.Account)
			if err != nil {
				return nil, err
			}

			schedule, err := compileExpenseSchedule(cfg, node.Schedule, node.TriggeredBy)
			if err != nil {
				return nil, err
			}

			amount := node.Cost * float64(effectiveQty)
			currency := ""
			if node.Currency != "" && node.Currency != cfg.General.BaseCurrency {
				currency = node.Currency
			}

			cashflows = append(cashflows, &Cashflow{
				ID:             strings.Join(currentPath, "."),
				Label:          firstNonEmpty(node.Label, key),
				Kind:           CashflowKindExpense,
				Amount:         amount,
				Account:        account,
				CategoryPath:   append([]string(nil), currentPath...),
				Schedule:       schedule,
				Metadata:       node.Meta,
				Currency:       currency,
				OriginalAmount: amount,
			})
		}
	}

	return cashflows, nil
}
