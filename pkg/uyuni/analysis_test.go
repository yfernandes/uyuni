package uyuni

import (
	"testing"
	"time"

	"github.com/yfernandes/uyuni/internal/engine"
	"github.com/yfernandes/uyuni/internal/transactions"
)

func TestCompareMonths(t *testing.T) {
	// Create sample projection with two months
	projection := &engine.ProjectionResult{
		Months: []*engine.MonthResult{
			{
				Month:     "2025-01",
				Income:    5000.0,
				Expenses:  2000.0,
				Balances:  map[string]float64{"checking": 10000},
				Cashflows: []*engine.CashflowDetail{},
			},
			{
				Month:     "2025-02",
				Income:    5000.0,
				Expenses:  2000.0,
				Balances:  map[string]float64{"checking": 13000},
				Cashflows: []*engine.CashflowDetail{},
			},
		},
	}

	// Create sample transactions
	txs := []*transactions.Transaction{
		{
			ID:         "25-01-05-001-salary",
			Date:       "2025-01-05",
			ParsedDate: time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC),
			From:       "external",
			To:         "checking",
			Amount:     5100.0,
			Currency:   "BRL",
			LinkedTo: &transactions.TransactionLink{
				Type: transactions.LinkTypeIncome,
			},
		},
		{
			ID:         "25-01-10-002-groceries",
			Date:       "2025-01-10",
			ParsedDate: time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC),
			From:       "checking",
			To:         "expenses.groceries",
			Amount:     500.0,
			Currency:   "BRL",
		},
		{
			ID:         "25-02-05-003-salary",
			Date:       "2025-02-05",
			ParsedDate: time.Date(2025, 2, 5, 0, 0, 0, 0, time.UTC),
			From:       "external",
			To:         "checking",
			Amount:     5100.0,
			Currency:   "BRL",
			LinkedTo: &transactions.TransactionLink{
				Type: transactions.LinkTypeIncome,
			},
		},
	}

	comparisons := CompareMonths(projection, txs)

	if len(comparisons) != 2 {
		t.Fatalf("expected 2 comparisons, got %d", len(comparisons))
	}

	// Check January
	jan := comparisons[0]
	if jan.Month != "2025-01" {
		t.Errorf("expected month 2025-01, got %s", jan.Month)
	}
	if jan.ProjectedIncome != 5000.0 {
		t.Errorf("expected projected income 5000, got %f", jan.ProjectedIncome)
	}
	if jan.ActualIncome != 5100.0 {
		t.Errorf("expected actual income 5100, got %f", jan.ActualIncome)
	}
	if jan.ProjectedExpenses != 2000.0 {
		t.Errorf("expected projected expenses 2000, got %f", jan.ProjectedExpenses)
	}
	if jan.ActualExpenses != 500.0 {
		t.Errorf("expected actual expenses 500, got %f", jan.ActualExpenses)
	}
}

func TestCompareMonthsEmptyProjection(t *testing.T) {
	comparisons := CompareMonths(nil, []*transactions.Transaction{})
	if len(comparisons) != 0 {
		t.Errorf("expected 0 comparisons for nil projection, got %d", len(comparisons))
	}
}

func TestVariance(t *testing.T) {
	// Create sample projection with one month containing expenses
	projection := &engine.ProjectionResult{
		Months: []*engine.MonthResult{
			{
				Month: "2025-01",
				Cashflows: []*engine.CashflowDetail{
					{
						ID:       "groceries",
						Kind:     "expense",
						Amount:   -1000.0,
						Category: []string{"expenses", "groceries"},
					},
					{
						ID:       "rent",
						Kind:     "expense",
						Amount:   -2000.0,
						Category: []string{"expenses", "housing"},
					},
				},
			},
		},
	}

	// Create sample transactions
	txs := []*transactions.Transaction{
		{
			ID:         "25-01-10-001-groceries",
			Date:       "2025-01-10",
			ParsedDate: time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC),
			From:       "checking",
			To:         "expenses.groceries",
			Amount:     1200.0,
			Currency:   "BRL",
			LinkedTo: &transactions.TransactionLink{
				Type: transactions.LinkTypeExpense,
				Path: "expenses.groceries",
			},
		},
		{
			ID:         "25-01-01-002-rent",
			Date:       "2025-01-01",
			ParsedDate: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			From:       "checking",
			To:         "expenses.housing",
			Amount:     2000.0,
			Currency:   "BRL",
			LinkedTo: &transactions.TransactionLink{
				Type: transactions.LinkTypeExpense,
				Path: "expenses.housing",
			},
		},
	}

	variances := Variance(projection, txs, "2025-01")

	if len(variances) < 2 {
		t.Fatalf("expected at least 2 variances, got %d", len(variances))
	}

	// Find groceries variance
	var groceries *CategoryVariance
	for i := range variances {
		if variances[i].Category == "expenses.groceries" {
			groceries = &variances[i]
			break
		}
	}

	if groceries == nil {
		t.Fatalf("groceries variance not found")
	}

	if groceries.Budget != 1000.0 {
		t.Errorf("expected budget 1000, got %f", groceries.Budget)
	}
	if groceries.Actual != 1200.0 {
		t.Errorf("expected actual 1200, got %f", groceries.Actual)
	}
	if groceries.Status != "▲ Over" {
		t.Errorf("expected status '▲ Over', got '%s'", groceries.Status)
	}
}

func TestVarianceEmptyProjection(t *testing.T) {
	variances := Variance(nil, []*transactions.Transaction{}, "2025-01")
	if len(variances) != 0 {
		t.Errorf("expected 0 variances for nil projection, got %d", len(variances))
	}
}

func TestSafeToSpend(t *testing.T) {
	// Create sample projection
	projection := &engine.ProjectionResult{
		Months: []*engine.MonthResult{
			{
				Month:     "2025-01",
				Income:    5000.0,
				Expenses:  2000.0,
				Balances:  map[string]float64{"checking": 10000},
				Cashflows: []*engine.CashflowDetail{},
			},
		},
	}

	// Create sample transactions (some actual spending)
	txs := []*transactions.Transaction{
		{
			ID:         "25-01-05-001-salary",
			Date:       "2025-01-05",
			ParsedDate: time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC),
			From:       "external",
			To:         "checking",
			Amount:     5000.0,
			Currency:   "BRL",
			LinkedTo: &transactions.TransactionLink{
				Type: transactions.LinkTypeIncome,
			},
		},
		{
			ID:         "25-01-10-002-groceries",
			Date:       "2025-01-10",
			ParsedDate: time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC),
			From:       "checking",
			To:         "expenses.groceries",
			Amount:     500.0,
			Currency:   "BRL",
		},
	}

	report, err := SafeToSpend(projection, txs, "2025-01")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if report.Month != "2025-01" {
		t.Errorf("expected month 2025-01, got %s", report.Month)
	}
	if report.ProjectedIncome != 5000.0 {
		t.Errorf("expected projected income 5000, got %f", report.ProjectedIncome)
	}
	if report.ActualIncome != 5000.0 {
		t.Errorf("expected actual income 5000, got %f", report.ActualIncome)
	}
	if report.ProjectedExpenses != 2000.0 {
		t.Errorf("expected projected expenses 2000, got %f", report.ProjectedExpenses)
	}
	if report.AlreadySpent != 500.0 {
		t.Errorf("expected already spent 500, got %f", report.AlreadySpent)
	}
	if report.RemainingBudget != 1500.0 {
		t.Errorf("expected remaining budget 1500, got %f", report.RemainingBudget)
	}
	if report.SafeToSpend != 1500.0 {
		t.Errorf("expected safe to spend 1500, got %f", report.SafeToSpend)
	}
}

func TestSafeToSpendMonthNotFound(t *testing.T) {
	projection := &engine.ProjectionResult{
		Months: []*engine.MonthResult{
			{
				Month:    "2025-01",
				Income:   5000.0,
				Expenses: 2000.0,
			},
		},
	}

	_, err := SafeToSpend(projection, []*transactions.Transaction{}, "2025-99")
	if err == nil {
		t.Errorf("expected error for non-existent month, got nil")
	}
}

func TestSafeToSpendNilProjection(t *testing.T) {
	_, err := SafeToSpend(nil, []*transactions.Transaction{}, "2025-01")
	if err == nil {
		t.Errorf("expected error for nil projection, got nil")
	}
}
