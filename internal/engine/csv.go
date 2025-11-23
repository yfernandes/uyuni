package engine

import (
	"encoding/csv"
	"fmt"
	"io"
)

// WriteCSV writes the projection result to CSV format (transposed - months as columns)
func WriteCSV(w io.Writer, result *ProjectionResult) error {
	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Build header: Category | Month1 | Month2 | ... | TOTAL
	header := []string{"Category"}
	for _, month := range result.Months {
		header = append(header, month.Month)
	}
	header = append(header, "TOTAL")

	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	// Income row
	incomeRow := []string{"Income"}
	for _, month := range result.Months {
		incomeRow = append(incomeRow, fmt.Sprintf("%.2f", month.Income))
	}
	incomeRow = append(incomeRow, fmt.Sprintf("%.2f", result.Summary.TotalIncome))
	if err := writer.Write(incomeRow); err != nil {
		return fmt.Errorf("failed to write income row: %w", err)
	}

	// Expenses row
	expensesRow := []string{"Expenses"}
	for _, month := range result.Months {
		expensesRow = append(expensesRow, fmt.Sprintf("%.2f", month.Expenses))
	}
	expensesRow = append(expensesRow, fmt.Sprintf("%.2f", result.Summary.TotalExpenses))
	if err := writer.Write(expensesRow); err != nil {
		return fmt.Errorf("failed to write expenses row: %w", err)
	}

	// Debts row
	debtsRow := []string{"Debts"}
	for _, month := range result.Months {
		debtsRow = append(debtsRow, fmt.Sprintf("%.2f", month.Debts))
	}
	debtsRow = append(debtsRow, fmt.Sprintf("%.2f", result.Summary.TotalDebts))
	if err := writer.Write(debtsRow); err != nil {
		return fmt.Errorf("failed to write debts row: %w", err)
	}

	// Investments row
	investmentsRow := []string{"Investments"}
	for _, month := range result.Months {
		investmentsRow = append(investmentsRow, fmt.Sprintf("%.2f", month.Investments))
	}
	investmentsRow = append(investmentsRow, fmt.Sprintf("%.2f", result.Summary.TotalInvestments))
	if err := writer.Write(investmentsRow); err != nil {
		return fmt.Errorf("failed to write investments row: %w", err)
	}

	// Purchases rows - show when each purchase is scheduled
	// Also track total purchases per month for net cashflow calculation
	purchasesByMonth := make(map[int]float64)
	totalPurchases := 0.0

	for _, purchase := range result.ScheduledPurchases {
		purchaseRow := []string{fmt.Sprintf("Purchase: %s", purchase.Label)}
		for i := range result.Months {
			if purchase.ScheduledAt != nil && *purchase.ScheduledAt == i {
				purchaseRow = append(purchaseRow, fmt.Sprintf("%.2f", purchase.Cost))
				purchasesByMonth[i] += purchase.Cost
				totalPurchases += purchase.Cost
			} else {
				purchaseRow = append(purchaseRow, "-")
			}
		}
		purchaseRow = append(purchaseRow, fmt.Sprintf("%.2f", purchase.Cost))
		if err := writer.Write(purchaseRow); err != nil {
			return fmt.Errorf("failed to write purchase row: %w", err)
		}
	}

	// Net Cashflow row (includes purchases)
	netCashflowRow := []string{"Net Cashflow"}
	totalNet := 0.0
	for i, month := range result.Months {
		// Net = Income - Expenses - Debts - Investments - Purchases
		monthPurchases := purchasesByMonth[i]
		netForMonth := month.NetCashflow - monthPurchases
		netCashflowRow = append(netCashflowRow, fmt.Sprintf("%.2f", netForMonth))
		totalNet += netForMonth
	}
	netCashflowRow = append(netCashflowRow, fmt.Sprintf("%.2f", totalNet))
	if err := writer.Write(netCashflowRow); err != nil {
		return fmt.Errorf("failed to write net cashflow row: %w", err)
	}

	// Account balances row (end of month)
	for accountID := range result.Summary.FinalBalances {
		balanceRow := []string{fmt.Sprintf("Balance: %s", accountID)}
		for _, month := range result.Months {
			if balance, ok := month.Balances[accountID]; ok {
				balanceRow = append(balanceRow, fmt.Sprintf("%.2f", balance))
			} else {
				balanceRow = append(balanceRow, "0.00")
			}
		}
		if finalBalance, ok := result.Summary.FinalBalances[accountID]; ok {
			balanceRow = append(balanceRow, fmt.Sprintf("%.2f", finalBalance))
		}
		if err := writer.Write(balanceRow); err != nil {
			return fmt.Errorf("failed to write balance row: %w", err)
		}
	}

	return nil
}

// WritePurchasesCSV writes the scheduled purchases to CSV format
func WritePurchasesCSV(w io.Writer, purchases []*ScheduledPurchase) error {
	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Write header
	header := []string{
		"ID",
		"Label",
		"Cost",
		"Priority",
		"ScheduledMonth",
		"Status",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	// Write each purchase
	for _, purchase := range purchases {
		scheduledMonth := "Not Affordable"
		if purchase.ScheduledAt != nil {
			scheduledMonth = fmt.Sprintf("%d", *purchase.ScheduledAt)
		}

		status := "✓ Scheduled"
		if purchase.ScheduledAt == nil {
			status = "✗ " + purchase.Reason
		}

		row := []string{
			purchase.PurchaseID,
			purchase.Label,
			fmt.Sprintf("%.2f", purchase.Cost),
			fmt.Sprintf("%d", purchase.Priority),
			scheduledMonth,
			status,
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("failed to write purchase %s: %w", purchase.PurchaseID, err)
		}
	}

	return nil
}
