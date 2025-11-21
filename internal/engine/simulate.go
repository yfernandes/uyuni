package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/yfernandes/yamlang/internal/domain"
)

// Engine is the core simulation engine
// It's pure - no I/O, only depends on interfaces
type Engine struct {
	deps Dependencies
}

// Dependencies are the interfaces the engine needs
// These are satisfied by plugins or built-in implementations
type Dependencies struct {
	FXProvider FXProvider
	// Future: Logger, Clock, etc.
}

// FXProvider interface for getting exchange rates
type FXProvider interface {
	GetRates(ctx context.Context, base string, symbols []string, atMonth string) (map[string]float64, error)
}

// NewEngine creates a new simulation engine
func NewEngine(deps Dependencies) *Engine {
	return &Engine{deps: deps}
}

// Run executes the financial projection simulation
func (e *Engine) Run(ctx context.Context, model *domain.Model) (*ProjectionResult, error) {
	if model == nil {
		return nil, fmt.Errorf("model is required")
	}

	// Initialize account balances
	balances := make(map[string]float64)
	for id, acc := range model.Accounts {
		balances[id] = acc.StartBalance
	}

	// Initialize result tracking
	var months []*MonthResult
	totalIncome := 0.0
	totalExpenses := 0.0
	totalDebts := 0.0
	totalInvestments := 0.0

	// Simulate each month
	for monthIdx := 0; monthIdx < model.Config.HorizonMonths; monthIdx++ {
		currentMonth := addMonths(model.Config.StartMonth, monthIdx)

		monthResult := &MonthResult{
			Index:     monthIdx,
			Month:     formatMonth(currentMonth),
			Balances:  make(map[string]float64),
			Cashflows: []*CashflowDetail{},
		}

		// Evaluate all cashflows for this month
		for _, cf := range model.Cashflows {
			occurs, err := e.evaluateCashflowForMonth(cf, monthIdx, model)
			if err != nil {
				return nil, fmt.Errorf("error evaluating cashflow %s: %w", cf.ID, err)
			}

			if occurs {
				// Record cashflow detail
				detail := &CashflowDetail{
					ID:       cf.ID,
					Label:    cf.Label,
					Kind:     cf.Kind,
					Amount:   cf.Amount,
					Account:  cf.Account,
					Category: cf.CategoryPath,
				}
				monthResult.Cashflows = append(monthResult.Cashflows, detail)

				// Update balances and totals based on cashflow kind
				switch cf.Kind {
				case domain.CashflowKindIncome:
					balances[cf.Account] += cf.Amount
					monthResult.Income += cf.Amount
					totalIncome += cf.Amount
				case domain.CashflowKindExpense:
					balances[cf.Account] -= cf.Amount
					monthResult.Expenses += cf.Amount
					totalExpenses += cf.Amount
				case domain.CashflowKindDebt:
					balances[cf.Account] -= cf.Amount
					monthResult.Debts += cf.Amount
					totalDebts += cf.Amount
				}
			}
		}

		// Apply investment policy if enabled
		if model.Investments != nil && model.Investments.Enabled {
			investmentAmount, err := e.evaluateInvestment(model, balances, monthIdx)
			if err != nil {
				return nil, fmt.Errorf("error evaluating investment: %w", err)
			}
			if investmentAmount > 0 {
				monthResult.Investments = investmentAmount
				totalInvestments += investmentAmount
			}
		}

		// Calculate net cashflow
		monthResult.NetCashflow = monthResult.Income - monthResult.Expenses - monthResult.Debts - monthResult.Investments

		// Copy final balances for this month
		for id, balance := range balances {
			monthResult.Balances[id] = balance
		}

		months = append(months, monthResult)
	}

	// Schedule purchases based on priority
	scheduledPurchases, err := e.schedulePurchases(model, months)
	if err != nil {
		return nil, fmt.Errorf("error scheduling purchases: %w", err)
	}

	// Count affordable vs unaffordable purchases
	affordable := 0
	unaffordable := 0
	for _, sp := range scheduledPurchases {
		if sp.ScheduledAt != nil {
			affordable++
		} else {
			unaffordable++
		}
	}

	// Build summary
	summary := ProjectionSummary{
		TotalIncome:           totalIncome,
		TotalExpenses:         totalExpenses,
		TotalDebts:            totalDebts,
		TotalInvestments:      totalInvestments,
		FinalBalances:         balances,
		PurchasesAffordable:   affordable,
		PurchasesUnaffordable: unaffordable,
	}

	return &ProjectionResult{
		Months:             months,
		ScheduledPurchases: scheduledPurchases,
		Summary:            summary,
	}, nil
}

// ProjectionResult contains the complete simulation output
type ProjectionResult struct {
	Months            []*MonthResult
	ScheduledPurchases []*ScheduledPurchase
	Summary           ProjectionSummary
}

// MonthResult represents the state for a single month
type MonthResult struct {
	Index       int                // month index (0 = start_month)
	Month       string             // YYYY-MM
	Income      float64            // total income this month
	Expenses    float64            // total expenses this month
	Debts       float64            // total debt payments this month
	Investments float64            // forced investments this month
	NetCashflow float64            // income - expenses - debts - investments
	Balances    map[string]float64 // account balances at end of month
	Cashflows   []*CashflowDetail  // detailed cashflow items for this month
}

// CashflowDetail represents a single cashflow occurrence
type CashflowDetail struct {
	ID       string
	Label    string
	Kind     domain.CashflowKind
	Amount   float64
	Account  string
	Category []string
}

// ScheduledPurchase represents when a purchase can be made
type ScheduledPurchase struct {
	PurchaseID  string
	Label       string
	Cost        float64
	Priority    int
	ScheduledAt *int    // month index, nil if can't afford
	Reason      string  // why it's scheduled here or why it can't be scheduled
}

// ProjectionSummary contains high-level statistics
type ProjectionSummary struct {
	TotalIncome          float64
	TotalExpenses        float64
	TotalDebts           float64
	TotalInvestments     float64
	FinalBalances        map[string]float64
	PurchasesAffordable  int
	PurchasesUnaffordable int
}

// evaluateCashflowForMonth determines if a cashflow occurs in a given month
func (e *Engine) evaluateCashflowForMonth(cf *domain.Cashflow, monthIndex int, model *domain.Model) (bool, error) {
	schedule := cf.Schedule
	currentMonth := addMonths(model.Config.StartMonth, monthIndex)

	// Check if cashflow is triggered by an event
	if schedule.TriggeredBy != nil {
		event, exists := model.Events[*schedule.TriggeredBy]
		if !exists {
			return false, fmt.Errorf("event %s not found", *schedule.TriggeredBy)
		}
		// Calculate trigger month with offset
		triggerMonth := addMonths(event.Month, schedule.OffsetMonths)

		// For event-triggered cashflows, check if we're past the trigger
		if currentMonth.Before(triggerMonth) {
			return false, nil
		}

		// If it's a recurring triggered cashflow, check frequency from trigger month
		if schedule.Kind == domain.ScheduleKindRecurring {
			monthsSinceTrigger := monthDiff(triggerMonth, currentMonth)
			return matchesFrequency(monthsSinceTrigger, schedule.Frequency), nil
		}

		// For once schedules, only trigger on the exact month
		return currentMonth.Equal(triggerMonth), nil
	}

	// Check if before start month
	if currentMonth.Before(schedule.StartMonth) {
		return false, nil
	}

	// Check if after end month (if specified)
	if schedule.EndMonth != nil && currentMonth.After(*schedule.EndMonth) {
		return false, nil
	}

	// Calculate months since start
	monthsSinceStart := monthDiff(schedule.StartMonth, currentMonth)

	switch schedule.Kind {
	case domain.ScheduleKindRecurring:
		return matchesFrequency(monthsSinceStart, schedule.Frequency), nil

	case domain.ScheduleKindOnce:
		// Occurs only in the start month
		return currentMonth.Equal(schedule.StartMonth), nil

	case domain.ScheduleKindParcelado:
		// Installments occur every month for Count months
		if schedule.Count > 0 && monthsSinceStart < schedule.Count {
			return true, nil
		}
		return false, nil

	default:
		return false, fmt.Errorf("unknown schedule kind: %s", schedule.Kind)
	}
}

// matchesFrequency checks if the given number of months matches the frequency pattern
func matchesFrequency(monthsSinceStart int, freq *domain.Frequency) bool {
	if freq == nil {
		return false
	}

	switch freq.Unit {
	case domain.FrequencyUnitMonth:
		return monthsSinceStart%freq.Every == 0
	case domain.FrequencyUnitYear:
		return monthsSinceStart%(freq.Every*12) == 0
	default:
		return false
	}
}

// evaluateInvestment calculates forced investment amount for this month
func (e *Engine) evaluateInvestment(model *domain.Model, balances map[string]float64, monthIdx int) (float64, error) {
	inv := model.Investments
	if inv == nil || !inv.Enabled {
		return 0, nil
	}

	// Check if investment should occur this month based on frequency
	if !matchesFrequency(monthIdx, &inv.Frequency) {
		return 0, nil
	}

	// If there's a trigger condition, evaluate it
	if inv.TriggerAccount != "" {
		balance := balances[inv.TriggerAccount]
		conditionMet := false

		switch inv.TriggerOp {
		case domain.ComparisonOpGTE:
			conditionMet = balance >= inv.TriggerValue
		case domain.ComparisonOpLTE:
			conditionMet = balance <= inv.TriggerValue
		case domain.ComparisonOpGT:
			conditionMet = balance > inv.TriggerValue
		case domain.ComparisonOpLT:
			conditionMet = balance < inv.TriggerValue
		case domain.ComparisonOpEQ:
			conditionMet = balance == inv.TriggerValue
		}

		if !conditionMet {
			return 0, nil
		}
	}

	// Calculate investment amount
	var amount float64
	switch inv.AmountMode {
	case domain.InvestmentAmountModeFixed:
		amount = inv.AmountValue
	case domain.InvestmentAmountModePercentOf:
		// For MVP, assume "income" or specific cashflow reference
		// Simplified: use percentage of total balance
		if inv.AmountRef != "" {
			// Reference-based percentage calculation would go here
			// For now, use simplified approach
			amount = balances[inv.TriggerAccount] * (inv.AmountValue / 100)
		}
	}

	return amount, nil
}

// schedulePurchases determines when each purchase can be made based on priority and available funds
func (e *Engine) schedulePurchases(model *domain.Model, months []*MonthResult) ([]*ScheduledPurchase, error) {
	if len(model.Purchases) == 0 {
		return nil, nil
	}

	// Sort purchases by priority (higher priority first)
	sortedPurchases := make([]*domain.Purchase, len(model.Purchases))
	copy(sortedPurchases, model.Purchases)
	sortByPriority(sortedPurchases)

	var scheduled []*ScheduledPurchase

	// Track cumulative balances across months for scheduling
	for _, purchase := range sortedPurchases {
		sp := &ScheduledPurchase{
			PurchaseID: purchase.ID,
			Label:      purchase.Label,
			Cost:       purchase.Cost,
			Priority:   purchase.EffectivePriority,
		}

		// Find first month where we can afford this purchase
		affordableMonth := -1
		for i, month := range months {
			// Check if the target account has enough balance
			accountBalance := month.Balances[purchase.Account]
			if accountBalance >= purchase.Cost {
				affordableMonth = i
				break
			}
		}

		if affordableMonth >= 0 {
			sp.ScheduledAt = &affordableMonth
			sp.Reason = fmt.Sprintf("Affordable in month %d", affordableMonth)
		} else {
			sp.Reason = "Insufficient funds within projection horizon"
		}

		scheduled = append(scheduled, sp)
	}

	return scheduled, nil
}

// Helper functions for date manipulation
func formatMonth(t time.Time) string {
	return t.Format("2006-01")
}

func addMonths(t time.Time, months int) time.Time {
	return t.AddDate(0, months, 0)
}

func monthDiff(from, to time.Time) int {
	years := to.Year() - from.Year()
	months := int(to.Month()) - int(from.Month())
	return years*12 + months
}

func sortByPriority(purchases []*domain.Purchase) {
	// Sort by effective priority descending (higher priority first)
	for i := 0; i < len(purchases)-1; i++ {
		for j := i + 1; j < len(purchases); j++ {
			if purchases[i].EffectivePriority < purchases[j].EffectivePriority {
				purchases[i], purchases[j] = purchases[j], purchases[i]
			}
		}
	}
}
