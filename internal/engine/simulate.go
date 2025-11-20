package engine

import (
	"context"
	"fmt"

	"github.com/yagofernandes/yamlang/internal/domain"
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
	// TODO: Implement simulation
	// 1. Initialize timeline (start_month to start_month + horizon_months)
	// 2. For each month:
	//    a. Compute income for this month (recurring schedules)
	//    b. Compute mandatory expenses for this month
	//    c. Compute debt payments for this month
	//    d. Apply forced investment rules if enabled
	//    e. Update account balances
	//    f. Record month result
	// 3. Schedule purchases based on priority and available cash
	// 4. Return complete projection

	return nil, fmt.Errorf("not implemented")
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
	// TODO: Implement cashflow evaluation
	// Check if the cashflow's schedule matches this month
	// Handle recurring, once, parcelado schedules
	// Handle event triggers with offsets
	return false, fmt.Errorf("not implemented")
}
