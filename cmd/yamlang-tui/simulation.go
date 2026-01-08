package main

import (
	"context"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/internal/config"
	"github.com/yfernandes/yamlang/internal/domain"
	"github.com/yfernandes/yamlang/internal/engine"
	"github.com/yfernandes/yamlang/pkg/yamlang"
)

// runSimulation runs the full simulation pipeline asynchronously
// Returns a tea.Cmd that will send either ProjectionLoadedMsg or ErrorMsg
func runSimulation(cfg *config.Config) tea.Cmd {
	return func() tea.Msg {
		// 1. Compile domain model
		compiler := domain.NewCompiler()
		model, err := compiler.Compile(cfg)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("compilation failed: %w", err)}
		}

		// 2. Run simulation
		eng := engine.NewEngine(engine.Dependencies{})
		result, err := eng.Run(context.Background(), model)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("simulation failed: %w", err)}
		}

		// 3. Transform to public API types
		return ProjectionLoadedMsg{Result: transformResult(result)}
	}
}

// transformResult converts internal engine result to yamlang types
// This mirrors the logic in pkg/yamlang/engine.go
func transformResult(internal *engine.ProjectionResult) *yamlang.ProjectionResult {
	// Transform months
	months := make([]*yamlang.MonthResult, len(internal.Months))
	for i, m := range internal.Months {
		months[i] = &yamlang.MonthResult{
			Month:       m.Month,
			Income:      m.Income,
			Expenses:    m.Expenses,
			Debts:       m.Debts,
			Investments: m.Investments,
			NetCashflow: m.NetCashflow,
			Balances:    m.Balances,
		}
	}

	// Transform purchases
	purchases := make([]*yamlang.ScheduledPurchase, len(internal.ScheduledPurchases))
	for i, p := range internal.ScheduledPurchases {
		purchases[i] = &yamlang.ScheduledPurchase{
			ID:          p.PurchaseID,
			Label:       p.Label,
			Cost:        p.Cost,
			Priority:    p.Priority,
			ScheduledAt: p.ScheduledAt,
			Reason:      p.Reason,
		}
	}

	// Build summary
	summary := yamlang.Summary{
		TotalIncome:           internal.Summary.TotalIncome,
		TotalExpenses:         internal.Summary.TotalExpenses,
		TotalDebts:            internal.Summary.TotalDebts,
		TotalInvestments:      internal.Summary.TotalInvestments,
		FinalBalances:         internal.Summary.FinalBalances,
		PurchasesAffordable:   internal.Summary.PurchasesAffordable,
		PurchasesUnaffordable: internal.Summary.PurchasesUnaffordable,
	}

	return &yamlang.ProjectionResult{
		Months:             months,
		ScheduledPurchases: purchases,
		Summary:            summary,
	}
}
