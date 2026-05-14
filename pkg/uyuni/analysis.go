package uyuni

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/yfernandes/uyuni/internal/engine"
	"github.com/yfernandes/uyuni/internal/transactions"
)

// MonthComparison represents projected vs actual financials for a month
type MonthComparison struct {
	Month                string
	ProjectedIncome     float64
	ActualIncome        float64
	IncomeDifference    float64
	ProjectedExpenses   float64
	ActualExpenses      float64
	ExpenseDifference   float64
}

// CategoryVariance represents budget vs actual for a category in a month
type CategoryVariance struct {
	Month    string
	Category string
	Budget   float64
	Actual   float64
	Variance float64
	Status   string // "✓ On track", "▲ Over", "▼ Under"
}

// SpendReport shows how much is safe to spend in a month
type SpendReport struct {
	Month                string
	ProjectedIncome      float64
	ActualIncome         float64
	IncomeAdjustment     float64
	ProjectedExpenses    float64
	AlreadySpent         float64
	RemainingBudget      float64
	SafeToSpend          float64
}

// Transaction is re-exported from internal/transactions for public API
type Transaction = transactions.Transaction

// LinkedTransaction is re-exported from internal/transactions for public API
type LinkedTransaction = transactions.TransactionLink

// CompareMonths compares projected income and expenses against actual transactions
// for each month in the projection.
//
// Returns a slice of MonthComparison, one for each month in the projection.
// Transactions are aggregated by month (YYYY-MM format) to match projection months.
func CompareMonths(projection *engine.ProjectionResult, txs []*transactions.Transaction) []MonthComparison {
	if projection == nil || len(projection.Months) == 0 {
		return []MonthComparison{}
	}

	// Aggregate transactions by month
	actuals := make(map[string]*monthlyAgg)
	for _, tx := range txs {
		month := tx.ParsedDate.Format("2006-01")
		if _, ok := actuals[month]; !ok {
			actuals[month] = &monthlyAgg{}
		}

		if tx.IsIncome() {
			actuals[month].Income += tx.Amount
		} else {
			actuals[month].Expenses += tx.Amount
		}
	}

	// Build comparisons for each projected month
	var comparisons []MonthComparison
	for _, m := range projection.Months {
		act := actuals[m.Month]
		if act == nil {
			act = &monthlyAgg{}
		}

		incDiff := act.Income - m.Income
		expDiff := act.Expenses - m.Expenses

		comparisons = append(comparisons, MonthComparison{
			Month:              m.Month,
			ProjectedIncome:    m.Income,
			ActualIncome:       act.Income,
			IncomeDifference:   incDiff,
			ProjectedExpenses:  m.Expenses,
			ActualExpenses:     act.Expenses,
			ExpenseDifference:  expDiff,
		})
	}

	return comparisons
}

// Variance calculates budget vs actual variance for each expense category in a specific month.
//
// If month is empty, variance is computed across all months.
// Returns a slice of CategoryVariance sorted by month and category.
func Variance(projection *engine.ProjectionResult, txs []*transactions.Transaction, month string) []CategoryVariance {
	if projection == nil {
		return []CategoryVariance{}
	}

	type catMonth struct {
		month    string
		category string
	}

	// Build projected category totals per month
	projected := make(map[catMonth]float64)
	for _, m := range projection.Months {
		if month != "" && m.Month != month {
			continue
		}
		for _, cf := range m.Cashflows {
			// Only process expenses (negative cashflows)
			if cf.Kind == "expense" || (cf.Kind != "income" && cf.Amount < 0) {
				cat := strings.Join(cf.Category, ".")
				if cat == "" {
					cat = cf.ID
				}
				projected[catMonth{m.Month, cat}] += math.Abs(cf.Amount)
			}
		}
	}

	// Build actual category totals per month from transactions
	actual := make(map[catMonth]float64)
	for _, tx := range txs {
		txMonth := tx.ParsedDate.Format("2006-01")
		if month != "" && txMonth != month {
			continue
		}
		if tx.IsIncome() {
			continue
		}
		cat := tx.To
		if tx.LinkedTo != nil && tx.LinkedTo.Path != "" {
			cat = tx.LinkedTo.Path
		}
		actual[catMonth{txMonth, cat}] += tx.Amount
	}

	// Collect all month+category combos
	allKeys := make(map[catMonth]bool)
	for k := range projected {
		allKeys[k] = true
	}
	for k := range actual {
		allKeys[k] = true
	}

	// Sort by month then category
	var sorted []catMonth
	for k := range allKeys {
		sorted = append(sorted, k)
	}
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].month != sorted[j].month {
			return sorted[i].month < sorted[j].month
		}
		return sorted[i].category < sorted[j].category
	})

	// Build variance results
	var results []CategoryVariance
	for _, k := range sorted {
		budget := projected[k]
		act := actual[k]
		variance := act - budget
		status := "✓ On track"
		if variance > 0 {
			status = "▲ Over"
		} else if variance < -0.01 {
			status = "▼ Under"
		}

		results = append(results, CategoryVariance{
			Month:    k.month,
			Category: k.category,
			Budget:   budget,
			Actual:   act,
			Variance: variance,
			Status:   status,
		})
	}

	return results
}

// SafeToSpend calculates how much is safe to spend in a given month based on
// projected income/expenses and actual spending to date.
//
// Returns an error if the month is not found in the projection.
func SafeToSpend(projection *engine.ProjectionResult, txs []*transactions.Transaction, month string) (*SpendReport, error) {
	if projection == nil {
		return nil, fmt.Errorf("projection is required")
	}

	// Find projected month
	var projMonth *engine.MonthResult
	for _, m := range projection.Months {
		if m.Month == month {
			projMonth = m
			break
		}
	}
	if projMonth == nil {
		return nil, fmt.Errorf("month '%s' not found in projection", month)
	}

	// Sum actual spending for target month
	var actualIncome, actualExpenses float64
	for _, tx := range txs {
		txMonth := tx.ParsedDate.Format("2006-01")
		if txMonth != month {
			continue
		}
		if tx.IsIncome() {
			actualIncome += tx.Amount
		} else {
			actualExpenses += tx.Amount
		}
	}

	// Calculate safe-to-spend
	// Projected budget for remaining expenses = projected total - already spent
	projectedBudget := projMonth.Expenses
	remainingBudget := math.Abs(projectedBudget) - actualExpenses

	// Also factor in actual vs projected income
	incomeAdjustment := actualIncome - projMonth.Income

	safeToSpend := remainingBudget + incomeAdjustment

	return &SpendReport{
		Month:                month,
		ProjectedIncome:      projMonth.Income,
		ActualIncome:         actualIncome,
		IncomeAdjustment:     incomeAdjustment,
		ProjectedExpenses:    math.Abs(projectedBudget),
		AlreadySpent:         actualExpenses,
		RemainingBudget:      remainingBudget,
		SafeToSpend:          safeToSpend,
	}, nil
}

// monthlyAgg is a helper struct for aggregating monthly transactions
type monthlyAgg struct {
	Income   float64
	Expenses float64
}
