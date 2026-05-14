package engine

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/yfernandes/uyuni/internal/domain"
)

// Engine is the core simulation engine
// It's pure - no I/O, only depends on interfaces
type Engine struct {
	deps Dependencies
}

// Dependencies are the interfaces the engine needs
// These are satisfied by plugins or built-in implementations
type Dependencies struct {
	FXProvider   FXProvider
	TaxProviders map[string]TaxProvider
}

// FXProvider interface for getting exchange rates
type FXProvider interface {
	GetRates(ctx context.Context, base string, symbols []string, atMonth string) (map[string]float64, error)
}

// TaxProvider interface for delegating tax calculation to a plugin
type TaxProvider interface {
	CalculateTax(ctx context.Context, req TaxRequest) (*TaxResult, error)
}

// TaxRequest carries the income amount (post-FX, in base currency) to the provider
type TaxRequest struct {
	GrossAmountBase float64
	AnnualRevenue   float64
	Params          map[string]interface{}
}

// TaxResult carries the breakdown returned by the provider
type TaxResult struct {
	LineItems []TaxLineItem
}

// TaxLineItem is a single tax component (e.g. DAS, INSS, IRPF)
type TaxLineItem struct {
	Label  string
	Amount float64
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

	// 1. Initialize timeline and account balances
	horizonMonths := model.Config.HorizonMonths
	if horizonMonths <= 0 {
		horizonMonths = 12 // Default to 1 year
	}

	// Initialize balances from start balances
	balances := make(map[string]float64)
	for id, acc := range model.Accounts {
		balances[id] = acc.StartBalance
	}

	// Initialize debt principals
	debtPrincipals := make(map[string]float64)
	for _, cf := range model.Cashflows {
		if cf.Kind == domain.CashflowKindDebt {
			debtPrincipals[cf.ID] = cf.Principal
		}
	}

	// Initialize FX rate cache for this run
	fxRateCache := make(map[string]map[string]float64) // month -> currency -> rate

	// 2. Simulate month by month
	months := make([]*MonthResult, 0, horizonMonths)
	totalIncome := 0.0
	totalExpenses := 0.0
	totalDebts := 0.0
	totalTaxes := 0.0
	totalInvestments := 0.0

	for monthIdx := 0; monthIdx < horizonMonths; monthIdx++ {
		monthResult := &MonthResult{
			Index:     monthIdx,
			Month:     formatMonth(addMonths(model.Config.StartMonth, monthIdx)),
			Balances:  make(map[string]float64),
			Cashflows: []*CashflowDetail{},
		}

		// Evaluate all cashflows for this month
		for _, cf := range model.Cashflows {
			occurs, err := e.evaluateCashflowForMonth(cf, monthIdx, model)
			if err != nil {
				return nil, fmt.Errorf("month %d: failed to evaluate cashflow %s: %w", monthIdx, cf.ID, err)
			}

			if occurs {
				// Convert currency if needed
				amount := cf.Amount
				if cf.Currency != "" && cf.Currency != model.Config.BaseCurrency {
					converted, err := e.convertToBase(ctx, cf.Currency, cf.OriginalAmount, model, monthResult.Month, fxRateCache)
					if err != nil {
						return nil, fmt.Errorf("month %d: FX conversion for cashflow %s: %w", monthIdx, cf.ID, err)
					}
					amount = converted
				}

				// Record cashflow detail
				detail := &CashflowDetail{
					ID:             cf.ID,
					Label:          cf.Label,
					Kind:           cf.Kind,
					Amount:         amount,
					Account:        cf.Account,
					Category:       cf.CategoryPath,
					Currency:       cf.Currency,
					OriginalAmount: cf.OriginalAmount,
				}
				monthResult.Cashflows = append(monthResult.Cashflows, detail)

				// Update account balance based on cashflow kind
				switch cf.Kind {
				case domain.CashflowKindIncome:
					balances[cf.Account] += amount
					monthResult.Income += amount
					totalIncome += amount
					// Apply tax deductions immediately after income (amount is already in base currency)
					if cf.Tax != nil {
						lineItems, err := e.calculateTax(ctx, cf, amount, monthIdx)
						if err != nil {
							return nil, err
						}
						for _, item := range lineItems {
							balances[cf.Account] -= item.Amount
							monthResult.Taxes += item.Amount
							totalTaxes += item.Amount
							monthResult.Cashflows = append(monthResult.Cashflows, &CashflowDetail{
								ID:      cf.ID + ".tax." + item.Label,
								Label:   item.Label,
								Kind:    domain.CashflowKindTax,
								Amount:  item.Amount,
								Account: cf.Account,
							})
						}
					}
				case domain.CashflowKindExpense:
					balances[cf.Account] -= amount // Expenses reduce balance
					monthResult.Expenses += amount
					totalExpenses += amount
				case domain.CashflowKindDebt:
					// Check if debt is already paid off
					principal := debtPrincipals[cf.ID]
					if principal <= 0 && cf.Principal > 0 { // Only skip if it started with principal
						continue
					}

					// Calculate interest for this month
					interest := 0.0
					if principal > 0 {
						rate := cf.InterestRate / 100.0
						if cf.InterestPeriod == "year" {
							rate = rate / 12.0
						}
						interest = principal * rate
					}

					// Calculate total payment required to clear debt
					totalDue := principal + interest
					
					// Determine actual payment
					payment := amount
					if payment > totalDue {
						payment = totalDue
					}

					// Apply payment
					interestPayment := interest
					if payment < interest {
						interestPayment = payment
					}
					principalPayment := payment - interestPayment
					
					debtPrincipals[cf.ID] -= principalPayment
					
					// Update balances
					balances[cf.Account] -= payment
					monthResult.Debts += payment
					totalDebts += payment
					
					// Update detail amount to reflect actual payment
					detail.Amount = payment
				}
			}
		}

		// Apply forced investments (if enabled)
		if model.Investments != nil && model.Investments.Enabled {
			investment, err := e.evaluateInvestment(model.Investments, monthIdx, balances)
			if err != nil {
				return nil, fmt.Errorf("month %d: failed to evaluate investment: %w", monthIdx, err)
			}
			if investment > 0 {
				monthResult.Investments = investment
				totalInvestments += investment
				// Move money to target account (if specified)
				if model.Investments.TriggerAccount != "" && model.Investments.TargetAccount != "" {
					balances[model.Investments.TriggerAccount] -= investment
					balances[model.Investments.TargetAccount] += investment
				}
			}
		}

		// Calculate net cashflow
		monthResult.NetCashflow = monthResult.Income - monthResult.Expenses - monthResult.Debts - monthResult.Taxes - monthResult.Investments

		// Copy current balances to month result
		for id, bal := range balances {
			monthResult.Balances[id] = bal
		}

		months = append(months, monthResult)
	}

	// 3. Schedule purchases: greedy placement into earliest affordable month.
	// Reads baseline balances from months[]; each scheduled purchase forward-deducts
	// from all subsequent months so later purchases see reduced availability.
	scheduledPurchases := schedulePurchases(model.Purchases, months, model.Config.PriorityOrder)

	// 4. Apply the purchase schedule back onto month balances.
	applyPurchaseSchedule(scheduledPurchases, model.Purchases, months, balances)

	// 5. Build summary
	affordable := 0
	unaffordable := 0
	for _, sp := range scheduledPurchases {
		if sp.ScheduledAt != nil {
			affordable++
		} else {
			unaffordable++
		}
	}

	summary := ProjectionSummary{
		TotalIncome:           totalIncome,
		TotalExpenses:         totalExpenses,
		TotalDebts:            totalDebts,
		TotalTaxes:            totalTaxes,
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
	Months             []*MonthResult
	ScheduledPurchases []*ScheduledPurchase
	Summary            ProjectionSummary
}

// MonthResult represents the state for a single month
type MonthResult struct {
	Index       int                // month index (0 = start_month)
	Month       string             // YYYY-MM
	Income      float64            // total income this month
	Expenses    float64            // total expenses this month
	Debts       float64            // total debt payments this month
	Taxes       float64            // total tax deductions this month
	Investments float64            // forced investments this month
	NetCashflow float64            // income - expenses - debts - taxes - investments
	Balances    map[string]float64 // account balances at end of month
	Cashflows   []*CashflowDetail  // detailed cashflow items for this month
}

// CashflowDetail represents a single cashflow occurrence
type CashflowDetail struct {
	ID             string
	Label          string
	Kind           domain.CashflowKind
	Amount         float64 // in base currency
	Account        string
	Category       []string
	Currency       string  // original currency code; empty means base currency
	OriginalAmount float64 // amount in original currency
}

// ScheduledPurchase represents when a purchase can be made
type ScheduledPurchase struct {
	PurchaseID  string
	Label       string
	Cost        float64
	Priority    int
	ScheduledAt *int   // month index, nil if can't afford
	Reason      string // why it's scheduled here or why it can't be scheduled
}

// ProjectionSummary contains high-level statistics
type ProjectionSummary struct {
	TotalIncome           float64
	TotalExpenses         float64
	TotalDebts            float64
	TotalTaxes            float64
	TotalInvestments      float64
	FinalBalances         map[string]float64
	PurchasesAffordable   int
	PurchasesUnaffordable int
}

// convertToBase converts a foreign-currency amount to base currency
// Resolution order:
// 1. If FXProvider is available, use live rates from plugin
// 2. Else if static rates configured in model, use those
// 3. Else return error
func (e *Engine) convertToBase(ctx context.Context, currency string, amount float64, model *domain.Model, atMonth string, cache map[string]map[string]float64) (float64, error) {
	// Check if rate is already cached
	if monthCache, ok := cache[atMonth]; ok {
		if rate, ok := monthCache[currency]; ok {
			return amount * rate, nil
		}
	}

	var rate float64
	var found bool

	// Try FX provider first
	if e.deps.FXProvider != nil {
		rates, err := e.deps.FXProvider.GetRates(ctx, model.Config.BaseCurrency, []string{currency}, atMonth)
		if err == nil && rates != nil {
			if r, ok := rates[currency]; ok {
				rate = r
				found = true
			}
		}
	}

	// Fall back to static rates from config
	if !found {
		if r, ok := model.Config.FXRates[currency]; ok {
			rate = r
			found = true
		}
	}

	if !found {
		return 0, fmt.Errorf("no FX rate for %s (set fx: in config or configure an fx plugin)", currency)
	}

	// Cache the rate for this month
	if _, ok := cache[atMonth]; !ok {
		cache[atMonth] = make(map[string]float64)
	}
	cache[atMonth][currency] = rate

	return amount * rate, nil
}

// evaluateCashflowForMonth determines if a cashflow occurs in a given month
func (e *Engine) evaluateCashflowForMonth(cf *domain.Cashflow, monthIndex int, model *domain.Model) (bool, error) {
	schedule := cf.Schedule
	currentMonth := addMonths(model.Config.StartMonth, monthIndex)

	// Check if we're before start month
	if currentMonth.Before(schedule.StartMonth) {
		return false, nil
	}

	// Check if we're after end month (if specified)
	if schedule.EndMonth != nil && currentMonth.After(*schedule.EndMonth) {
		return false, nil
	}

	// Handle event-triggered schedules
	if schedule.TriggeredBy != nil {
		event, ok := model.Events[*schedule.TriggeredBy]
		if !ok {
			return false, fmt.Errorf("event not found: %s", *schedule.TriggeredBy)
		}
		triggerMonth := addMonths(event.Month, schedule.OffsetMonths)

		// For triggered schedules, treat as recurring from trigger month
		if currentMonth.Before(triggerMonth) {
			return false, nil
		}
		// Adjust schedule to start from trigger month
		if schedule.Kind == domain.ScheduleKindRecurring {
			// Check if this month matches the frequency from trigger month
			monthsSinceTrigger := monthDiff(triggerMonth, currentMonth)
			return e.matchesFrequency(monthsSinceTrigger, schedule.Frequency), nil
		}
		// Once or parcelado triggered at exact month (or offset)
		return currentMonth.Equal(triggerMonth), nil
	}

	// Handle schedule kinds
	switch schedule.Kind {
	case domain.ScheduleKindOnce:
		// Occurs only at start month
		return currentMonth.Equal(schedule.StartMonth), nil

	case domain.ScheduleKindRecurring:
		// Check frequency
		monthsSinceStart := monthDiff(schedule.StartMonth, currentMonth)
		return e.matchesFrequency(monthsSinceStart, schedule.Frequency), nil

	case domain.ScheduleKindParcelado:
		// Occurs for 'count' months starting from start month
		monthsSinceStart := monthDiff(schedule.StartMonth, currentMonth)
		if monthsSinceStart < 0 {
			return false, nil
		}
		if schedule.Count > 0 && monthsSinceStart >= schedule.Count {
			return false, nil
		}
		// Check frequency (installments might not be every month)
		return e.matchesFrequency(monthsSinceStart, schedule.Frequency), nil

	default:
		return false, fmt.Errorf("unknown schedule kind: %s", schedule.Kind)
	}
}

// matchesFrequency checks if the given month offset matches the frequency pattern
func (e *Engine) matchesFrequency(monthsFromStart int, freq *domain.Frequency) bool {
	if freq == nil {
		return true // No frequency means every occurrence
	}

	switch freq.Unit {
	case domain.FrequencyUnitMonth:
		// Every N months
		return monthsFromStart%freq.Every == 0

	case domain.FrequencyUnitYear:
		// Every N years (convert to months)
		monthInterval := freq.Every * 12
		return monthsFromStart%monthInterval == 0

	default:
		return false
	}
}

// evaluateInvestment determines if and how much to invest this month
func (e *Engine) evaluateInvestment(policy *domain.InvestmentPolicy, monthIndex int, balances map[string]float64) (float64, error) {
	if policy == nil || !policy.Enabled {
		return 0, nil
	}

	// Check frequency - only invest on matching months
	if !e.matchesFrequency(monthIndex, &policy.Frequency) {
		return 0, nil
	}

	// Check trigger condition (if specified)
	if policy.TriggerAccount != "" {
		balance := balances[policy.TriggerAccount]
		triggered := false

		switch policy.TriggerOp {
		case domain.ComparisonOpGTE:
			triggered = balance >= policy.TriggerValue
		case domain.ComparisonOpLTE:
			triggered = balance <= policy.TriggerValue
		case domain.ComparisonOpGT:
			triggered = balance > policy.TriggerValue
		case domain.ComparisonOpLT:
			triggered = balance < policy.TriggerValue
		case domain.ComparisonOpEQ:
			triggered = balance == policy.TriggerValue
		}

		if !triggered {
			return 0, nil
		}
	}

	// Calculate investment amount
	switch policy.AmountMode {
	case domain.InvestmentAmountModeFixed:
		return policy.AmountValue, nil

	case domain.InvestmentAmountModePercentOf:
		// For MVP, percent_of is not fully implemented (would need income reference)
		// Just use the value as a fixed amount for now
		return policy.AmountValue, nil

	default:
		return 0, fmt.Errorf("unknown investment amount mode: %s", policy.AmountMode)
	}
}

// calculateTax computes tax line items for an income cashflow.
// amount must already be in base currency (FX conversion precedes tax).
// Simple mode: percentage deductions declared in config — no external call needed.
// Plugin mode: delegates to the registered TaxProvider for jurisdiction-specific rules.
func (e *Engine) calculateTax(ctx context.Context, cf *domain.Cashflow, amount float64, monthIdx int) ([]TaxLineItem, error) {
	switch cf.Tax.Mode {
	case domain.TaxModeSimple:
		items := make([]TaxLineItem, 0, len(cf.Tax.Deductions))
		for _, d := range cf.Tax.Deductions {
			items = append(items, TaxLineItem{
				Label:  d.Label,
				Amount: amount * d.Percent / 100.0,
			})
		}
		return items, nil

	case domain.TaxModePlugin:
		provider, ok := e.deps.TaxProviders[cf.Tax.PluginID]
		if !ok {
			return nil, fmt.Errorf("month %d: income %s requires tax plugin '%s' which is not registered", monthIdx, cf.ID, cf.Tax.PluginID)
		}
		result, err := provider.CalculateTax(ctx, TaxRequest{
			GrossAmountBase: amount,
			AnnualRevenue:   amount * 12,
			Params:          cf.Tax.Params,
		})
		if err != nil {
			return nil, fmt.Errorf("month %d: tax plugin '%s' error: %w", monthIdx, cf.Tax.PluginID, err)
		}
		return result.LineItems, nil

	default:
		return nil, fmt.Errorf("month %d: income %s has unknown tax mode '%s'", monthIdx, cf.ID, cf.Tax.Mode)
	}
}

// schedulePurchases determines when each purchase can be afforded.
// Pure function: reads baseline month balances, returns a schedule without mutating anything.
// Each scheduled purchase forward-deducts from availableCash so subsequent purchases
// see the reduced availability (purchase at month 2 shadows months 3..N).
func schedulePurchases(purchases []*domain.Purchase, months []*MonthResult, priorityOrder string) []*ScheduledPurchase {
	if len(purchases) == 0 {
		return nil
	}

	sortedPurchases := make([]*domain.Purchase, len(purchases))
	copy(sortedPurchases, purchases)
	sortByPriority(sortedPurchases, priorityOrder)

	scheduled := make([]*ScheduledPurchase, 0, len(purchases))

	// Snapshot baseline balances; mutated locally as purchases are slotted in.
	availableCash := make(map[string]map[int]float64)
	if len(months) > 0 {
		for accountID := range months[0].Balances {
			availableCash[accountID] = make(map[int]float64)
			for idx, month := range months {
				availableCash[accountID][idx] = month.Balances[accountID]
			}
		}
	}

	// Try to schedule each purchase
	for _, purchase := range sortedPurchases {
		account := purchase.Account
		if account == "" {
			// Skip purchases without account
			scheduled = append(scheduled, &ScheduledPurchase{
				PurchaseID:  purchase.ID,
				Label:       purchase.Label,
				Cost:        purchase.Cost,
				Priority:    purchase.EffectivePriority,
				ScheduledAt: nil,
				Reason:      "no account specified",
			})
			continue
		}

		// Find the first month where we can afford this purchase
		var scheduledMonth *int
		for monthIdx := range months {
			if availableCash[account][monthIdx] >= purchase.Cost {
				scheduledMonth = &monthIdx
				// Deduct cost from this and all future months
				for futureIdx := monthIdx; futureIdx < len(months); futureIdx++ {
					availableCash[account][futureIdx] -= purchase.Cost
				}
				break
			}
		}

		reason := ""
		if scheduledMonth == nil {
			reason = "insufficient funds in projection horizon"
		}

		scheduled = append(scheduled, &ScheduledPurchase{
			PurchaseID:  purchase.ID,
			Label:       purchase.Label,
			Cost:        purchase.Cost,
			Priority:    purchase.EffectivePriority,
			ScheduledAt: scheduledMonth,
			Reason:      reason,
		})
	}

	return scheduled
}

// applyPurchaseSchedule back-applies scheduled purchase costs onto month balances.
// A purchase scheduled at month M reduces balances for M..N (the "shadow" effect on the output).
func applyPurchaseSchedule(scheduled []*ScheduledPurchase, purchases []*domain.Purchase, months []*MonthResult, finalBalances map[string]float64) {
	for _, sp := range scheduled {
		if sp.ScheduledAt == nil {
			continue
		}
		monthIdx := *sp.ScheduledAt
		for _, purchase := range purchases {
			if purchase.ID != sp.PurchaseID {
				continue
			}
			account := purchase.Account
			for futureIdx := monthIdx; futureIdx < len(months); futureIdx++ {
				months[futureIdx].Balances[account] -= sp.Cost
			}
			finalBalances[account] -= sp.Cost
			break
		}
	}
}

// Helper functions for date manipulation and formatting

// formatMonth formats a time.Time as "YYYY-MM"
func formatMonth(t time.Time) string {
	return t.Format("2006-01")
}

// addMonths adds N months to a time.Time
func addMonths(t time.Time, months int) time.Time {
	return t.AddDate(0, months, 0)
}

// monthDiff returns the number of months between two times
func monthDiff(from, to time.Time) int {
	years := to.Year() - from.Year()
	months := int(to.Month()) - int(from.Month())
	return years*12 + months
}

// sortByPriority sorts purchases by effective priority
func sortByPriority(purchases []*domain.Purchase, order string) {
	sort.Slice(purchases, func(i, j int) bool {
		if order == "desc" {
			return purchases[i].EffectivePriority > purchases[j].EffectivePriority
		}
		// Default to ascending
		return purchases[i].EffectivePriority < purchases[j].EffectivePriority
	})
}
