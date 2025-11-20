package engine

import (
	"fmt"

	"github.com/yagofernandes/yamlang/internal/domain"
)

// PurchasePlanner handles the "when can I buy cool shit?" logic
type PurchasePlanner struct {
	// TODO: Add options for safety margin, minimum balance, etc.
}

// NewPurchasePlanner creates a new purchase planner
func NewPurchasePlanner() *PurchasePlanner {
	return &PurchasePlanner{}
}

// SchedulePurchases determines when each purchase can be afforded
func (p *PurchasePlanner) SchedulePurchases(
	purchases []*domain.Purchase,
	monthResults []*MonthResult,
	model *domain.Model,
) ([]*ScheduledPurchase, error) {
	// TODO: Implement purchase scheduling
	// 1. Sort purchases by effective priority (ascending or descending based on config)
	// 2. For each month in the projection:
	//    a. Calculate free cash = balance - safety_margin
	//    b. For each unscheduled purchase in priority order:
	//       - If free_cash >= cost -> schedule it here, subtract cost
	//       - Else -> continue to next month
	// 3. Return scheduled purchases + unaffordable ones

	return nil, fmt.Errorf("not implemented")
}

// calculateFreeCash computes how much money is available for purchases in a given month
func (p *PurchasePlanner) calculateFreeCash(monthResult *MonthResult, safetyMargin float64) float64 {
	// TODO: Implement free cash calculation
	// Consider:
	// - Current balances
	// - Minimum balance requirements
	// - Safety margins
	// - Already scheduled purchases this month
	return 0
}

// sortPurchasesByPriority sorts purchases according to priority order
func (p *PurchasePlanner) sortPurchasesByPriority(purchases []*domain.Purchase, order string) []*domain.Purchase {
	// TODO: Implement sorting
	// If order == "asc": lower effective priority comes first
	// If order == "desc": higher effective priority comes first
	return purchases
}
