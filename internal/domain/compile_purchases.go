package domain

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/yfernandes/uyuni/internal/config"
)

// flattenPurchases recursively flattens the purchase tree and computes effective priorities
func (c *Compiler) flattenPurchases(cfg *config.Config, purchases map[string]config.PurchaseNode, defaults config.PurchaseDefaults, parentPath []string, parentPriority int, quantityMultiplier int) ([]*Purchase, []*Cashflow, error) {
	var result []*Purchase
	var cashflows []*Cashflow

	for key, node := range purchases {
		// Skip the defaults key - it's not a purchase item
		if key == "defaults" {
			continue
		}

		// Build the category path for this node
		currentPath := append(parentPath, key)

		// Calculate effective quantity
		nodeQty := node.Quantity
		if nodeQty < 1 {
			nodeQty = 1
		}
		effectiveQty := quantityMultiplier * nodeQty

		// Determine the node's priority
		var nodePriority *config.Priority

		// Priority resolution order:
		// 1. Check for $P (shorthand for relative priority)
		if node.P != nil {
			nodePriority = &config.Priority{
				Level: *node.P,
				Mode:  "relative",
			}
		} else if node.Priority != nil {
			// 2. Use explicit Priority field
			nodePriority = node.Priority
			if node.PriorityMode != "" {
				nodePriority.Mode = node.PriorityMode
			}
		} else if defaults.Priority.Mode != "" {
			// 3. Use default priority if set
			// Use a copy to avoid modifying the default
			p := defaults.Priority
			nodePriority = &p
		} else {
			// 4. Default: inherit parent priority (relative 0)
			nodePriority = &config.Priority{
				Level: 0,
				Mode:  "relative",
			}
		}

		// Compute effective priority
		var effectivePriority int
		if nodePriority.Mode == "absolute" {
			// Absolute priority ignores parent
			effectivePriority = nodePriority.Level
		} else {
			// Relative priority: add to parent
			effectivePriority = parentPriority + nodePriority.Level
		}

		// Apply default schedule if missing
		schedule := node.Schedule
		if schedule == nil {
			schedule = node.Frequency // Alias
		}
		if schedule == nil && defaults.Frequency.Kind != "" {
			// Use default frequency
			// Copy to avoid modification
			s := defaults.Frequency
			schedule = &s
		}
		if schedule != nil && node.TriggeredBy != "" {
			if schedule.TriggeredBy == nil {
				schedule.TriggeredBy = &config.Trigger{Event: node.TriggeredBy}
			}
		}

		// If the node has children, recurse
		if len(node.Children) > 0 {
			childPurchases, childCashflows, err := c.flattenPurchases(cfg, node.Children, defaults, currentPath, effectivePriority, effectiveQty)
			if err != nil {
				return nil, nil, err
			}
			applyBundle(node.Bundle, currentPath, childPurchases)
			result = append(result, childPurchases...)
			cashflows = append(cashflows, childCashflows...)
		}

		// If the node has a cost, it's a purchase item (not just a category)
		if node.CostSet || node.Cost != 0 {
			if node.Cost < 0 {
				return nil, nil, fmt.Errorf("purchase item %q cost cannot be negative", strings.Join(currentPath, "."))
			}
			totalCost := node.Cost * float64(effectiveQty)
			purchaseID := strings.Join(currentPath, ".")

			// If payment is specified, expand to cashflows instead of purchase
			if node.Payment != nil {
				expanded, err := c.expandPurchasePayment(cfg, purchaseID, firstNonEmpty(node.Label, key), totalCost, node.Account, node.Payment, node.Meta)
				if err != nil {
					return nil, nil, fmt.Errorf("purchase item %q: %w", purchaseID, err)
				}
				cashflows = append(cashflows, expanded...)
			} else {
				compiledSchedule, err := compileSchedule(cfg, schedule)
				if err != nil {
					return nil, nil, fmt.Errorf("purchase item %q: invalid schedule: %w", purchaseID, err)
				}

				result = append(result, &Purchase{
					ID:                "purchases." + purchaseID,
					Label:             key,
					Cost:              totalCost,
					Account:           node.Account,
					CategoryPath:      currentPath,
					EffectivePriority: effectivePriority,
					BundleID:          "",
					Schedule:          compiledSchedule,
					Metadata:          node.Meta,
				})
			}
		}

		// Validate that node has either cost or children
		if !node.CostSet && node.Cost == 0 && len(node.Children) == 0 {
			return nil, nil, fmt.Errorf("purchase item %q has neither cost nor children", strings.Join(currentPath, "."))
		}
	}

	sort.SliceStable(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	sort.SliceStable(cashflows, func(i, j int) bool {
		return cashflows[i].ID < cashflows[j].ID
	})
	return result, cashflows, nil
}

func applyBundle(mode string, groupPath []string, purchases []*Purchase) {
	if mode == "" || mode == "none" || len(purchases) == 0 {
		return
	}
	groupID := strings.Join(groupPath, ".")
	switch mode {
	case "all":
		for _, purchase := range purchases {
			purchase.BundleID = groupID + "#all"
		}
	case "same_priority":
		for _, purchase := range purchases {
			if purchase.BundleID != "" || len(purchase.CategoryPath) != len(groupPath)+1 {
				continue
			}
			purchase.BundleID = fmt.Sprintf("%s#priority:%d", groupID, purchase.EffectivePriority)
		}
	}
}

// expandPurchasePayment expands a purchase with payment terms into individual cashflows
func (c *Compiler) expandPurchasePayment(cfg *config.Config, id string, label string, cost float64, account string, payment *config.Payment, meta map[string]interface{}) ([]*Cashflow, error) {
	resolvedAccount, err := resolveAccount(cfg, account)
	if err != nil {
		return nil, err
	}

	startMonth := cfg.General.StartMonth
	if payment.StartMonth != "" {
		startMonth = payment.StartMonth
	}
	start, err := parseMonth(startMonth)
	if err != nil {
		return nil, err
	}

	var result []*Cashflow
	principal := cost

	if payment.DownPayment > 0 {
		principal = cost - payment.DownPayment
		result = append(result, &Cashflow{
			ID:           id + ".down_payment",
			Label:        label + " (down payment)",
			Kind:         CashflowKindExpense,
			Amount:       payment.DownPayment,
			Account:      resolvedAccount,
			CategoryPath: []string{id, "down_payment"},
			Schedule:     RecurrenceSchedule{Kind: ScheduleKindOnce, StartMonth: start},
			Metadata:     meta,
		})
	}

	switch payment.Method {
	case "cash":
		result = append(result, &Cashflow{
			ID:           id + ".payment",
			Label:        label + " (cash)",
			Kind:         CashflowKindExpense,
			Amount:       principal,
			Account:      resolvedAccount,
			CategoryPath: []string{id, "payment"},
			Schedule:     RecurrenceSchedule{Kind: ScheduleKindOnce, StartMonth: start},
			Metadata:     meta,
		})
	case "installments":
		amt := installmentAmount(principal, payment.Count)
		result = append(result, &Cashflow{
			ID:           id + ".installments",
			Label:        label + " (installments)",
			Kind:         CashflowKindExpense,
			Amount:       amt,
			Account:      resolvedAccount,
			CategoryPath: []string{id, "installments"},
			Schedule: RecurrenceSchedule{
				Kind:       ScheduleKindParcelado,
				Frequency:  &Frequency{Unit: FrequencyUnitMonth, Every: 1},
				StartMonth: start,
				Count:      payment.Count,
			},
			Metadata: meta,
		})
	case "financing_price":
		pmt := pricePayment(principal, payment.Rate, payment.Count)
		result = append(result, &Cashflow{
			ID:           id + ".financing",
			Label:        label + " (financing PRICE)",
			Kind:         CashflowKindExpense,
			Amount:       math.Round(pmt*100) / 100,
			Account:      resolvedAccount,
			CategoryPath: []string{id, "financing"},
			Schedule: RecurrenceSchedule{
				Kind:       ScheduleKindParcelado,
				Frequency:  &Frequency{Unit: FrequencyUnitMonth, Every: 1},
				StartMonth: start,
				Count:      payment.Count,
			},
			Metadata: meta,
		})
	case "financing_sac":
		payments := sacPayments(principal, payment.Rate, payment.Count)
		for i, pmt := range payments {
			monthOffset := start.AddDate(0, i, 0)
			result = append(result, &Cashflow{
				ID:           fmt.Sprintf("%s.sac.%d", id, i+1),
				Label:        fmt.Sprintf("%s (SAC %d/%d)", label, i+1, payment.Count),
				Kind:         CashflowKindExpense,
				Amount:       math.Round(pmt*100) / 100,
				Account:      resolvedAccount,
				CategoryPath: []string{id, "sac"},
				Schedule:     RecurrenceSchedule{Kind: ScheduleKindOnce, StartMonth: monthOffset},
				Metadata:     meta,
			})
		}
	}

	return result, nil
}
