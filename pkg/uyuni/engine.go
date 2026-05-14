package uyuni

import (
	"context"
	"fmt"

	"github.com/yfernandes/uyuni/internal/config"
	"github.com/yfernandes/uyuni/internal/domain"
	"github.com/yfernandes/uyuni/internal/engine"
)

// Engine is the public API for the YAMLANG financial projection engine
type Engine struct {
	loader   *config.Loader
	compiler *domain.Compiler
	engine   *engine.Engine
}

// EngineOptions configure the engine behavior
type EngineOptions struct {
	// FXProvider provides exchange rate data
	FXProvider engine.FXProvider

	// StrictMode enables strict validation
	StrictMode bool

	// TODO: Add more options
	// - Logger
	// - Clock (for testing)
	// - Plugin registry
}

// NewEngine creates a new YAMLANG engine
func NewEngine(opts EngineOptions) *Engine {
	// TODO: Implement engine construction
	// Wire up all the layers with dependencies

	return &Engine{
		loader:   config.NewLoader(),
		compiler: domain.NewCompiler(),
		engine:   engine.NewEngine(engine.Dependencies{
			FXProvider: opts.FXProvider,
		}),
	}
}

// LoadAndRun loads a config file and runs the projection
func (e *Engine) LoadAndRun(ctx context.Context, configPath string) (*ProjectionResult, error) {
	// 1. Load config from file
	cfg, err := e.loader.Load(ctx, configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// 2. Validate config (loader already validates, but be explicit)
	if err := e.loader.Validate(cfg); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	// 3. Compile to domain model
	model, err := e.compiler.Compile(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to compile domain model: %w", err)
	}

	// 4. Run simulation
	result, err := e.engine.Run(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("simulation failed: %w", err)
	}

	// 5. Transform to public API types and return
	return transformResult(result), nil
}

// RunFromConfig compiles and runs a projection from an already-loaded config.
// Intended for callers (e.g. the TUI) that hold a live *config.Config in memory
// and need to re-project after an in-memory edit without re-reading from disk.
func (e *Engine) RunFromConfig(ctx context.Context, cfg *config.Config) (*ProjectionResult, error) {
	if err := e.loader.Validate(cfg); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	model, err := e.compiler.Compile(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to compile domain model: %w", err)
	}

	result, err := e.engine.Run(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("simulation failed: %w", err)
	}

	return transformResult(result), nil
}

// LoadAndRunFromReader loads a config from an io.Reader and runs the projection
func (e *Engine) LoadAndRunFromReader(ctx context.Context, reader interface{ Read([]byte) (int, error) }) (*ProjectionResult, error) {
	// 1. Load config from reader
	cfg, err := e.loader.LoadFromReader(ctx, reader)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// 2. Validate config
	if err := e.loader.Validate(cfg); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	// 3. Compile to domain model
	model, err := e.compiler.Compile(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to compile domain model: %w", err)
	}

	// 4. Run simulation
	result, err := e.engine.Run(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("simulation failed: %w", err)
	}

	// 5. Transform to public API types and return
	return transformResult(result), nil
}

// Validate checks if a configuration file is valid
func (e *Engine) Validate(ctx context.Context, configPath string) error {
	// 1. Load config
	cfg, err := e.loader.Load(ctx, configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// 2. Run validation
	if err := e.loader.Validate(cfg); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// 3. Also compile to catch any compilation errors
	_, err = e.compiler.Compile(cfg)
	if err != nil {
		return fmt.Errorf("compilation failed: %w", err)
	}

	return nil
}

// ValidateReader checks if a configuration from a reader is valid
func (e *Engine) ValidateReader(ctx context.Context, reader interface{ Read([]byte) (int, error) }) error {
	// 1. Load config
	cfg, err := e.loader.LoadFromReader(ctx, reader)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// 2. Run validation
	if err := e.loader.Validate(cfg); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// 3. Also compile to catch any compilation errors
	_, err = e.compiler.Compile(cfg)
	if err != nil {
		return fmt.Errorf("compilation failed: %w", err)
	}

	return nil
}

// transformResult converts internal engine result to public API result
func transformResult(internal *engine.ProjectionResult) *ProjectionResult {
	// Transform months
	months := make([]*MonthResult, len(internal.Months))
	for i, m := range internal.Months {
		months[i] = &MonthResult{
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
	purchases := make([]*ScheduledPurchase, len(internal.ScheduledPurchases))
	for i, p := range internal.ScheduledPurchases {
		purchases[i] = &ScheduledPurchase{
			ID:          p.PurchaseID,
			Label:       p.Label,
			Cost:        p.Cost,
			Priority:    p.Priority,
			ScheduledAt: p.ScheduledAt,
			Reason:      p.Reason,
		}
	}

	// Build summary
	summary := Summary{
		TotalIncome:           internal.Summary.TotalIncome,
		TotalExpenses:         internal.Summary.TotalExpenses,
		TotalDebts:            internal.Summary.TotalDebts,
		TotalInvestments:      internal.Summary.TotalInvestments,
		FinalBalances:         internal.Summary.FinalBalances,
		PurchasesAffordable:   internal.Summary.PurchasesAffordable,
		PurchasesUnaffordable: internal.Summary.PurchasesUnaffordable,
	}

	return &ProjectionResult{
		Months:             months,
		ScheduledPurchases: purchases,
		Summary:            summary,
	}
}

// ProjectionResult is the public result type (wraps internal engine.ProjectionResult)
type ProjectionResult struct {
	// Re-export or transform internal types as needed
	// This provides a stable public API even if internal types change

	Months             []*MonthResult
	ScheduledPurchases []*ScheduledPurchase
	Summary            Summary
}

// MonthResult represents one month in the projection
type MonthResult struct {
	Month       string             // YYYY-MM format
	Income      float64            // Total income for this month
	Expenses    float64            // Total expenses for this month
	Debts       float64            // Total debt payments for this month
	Investments float64            // Forced investments for this month
	NetCashflow float64            // income - expenses - debts - investments
	Balances    map[string]float64 // Account balances at end of month
}

// ScheduledPurchase represents a purchase and when it can be bought
type ScheduledPurchase struct {
	ID          string  // Purchase ID
	Label       string  // Human-readable label
	Cost        float64 // Total cost
	Priority    int     // Effective priority
	ScheduledAt *int    // Month index when scheduled, nil if unaffordable
	Reason      string  // Why scheduled here or why unaffordable
}

// Summary contains high-level statistics
type Summary struct {
	TotalIncome           float64            // Sum of all income across all months
	TotalExpenses         float64            // Sum of all expenses across all months
	TotalDebts            float64            // Sum of all debt payments across all months
	TotalInvestments      float64            // Sum of all investments across all months
	FinalBalances         map[string]float64 // Account balances at end of projection
	PurchasesAffordable   int                // Number of purchases that can be afforded
	PurchasesUnaffordable int                // Number of purchases that cannot be afforded
}

// Helper methods for ProjectionResult

// GetMonth returns the month result at a specific index
func (r *ProjectionResult) GetMonth(index int) *MonthResult {
	if index < 0 || index >= len(r.Months) {
		return nil
	}
	return r.Months[index]
}

// GetMonthByYearMonth returns the month result for a specific YYYY-MM string
func (r *ProjectionResult) GetMonthByYearMonth(yearMonth string) *MonthResult {
	for _, m := range r.Months {
		if m.Month == yearMonth {
			return m
		}
	}
	return nil
}

// GetAffordablePurchases returns only the purchases that were scheduled
func (r *ProjectionResult) GetAffordablePurchases() []*ScheduledPurchase {
	result := make([]*ScheduledPurchase, 0, r.Summary.PurchasesAffordable)
	for _, p := range r.ScheduledPurchases {
		if p.ScheduledAt != nil {
			result = append(result, p)
		}
	}
	return result
}

// GetUnaffordablePurchases returns only the purchases that could not be scheduled
func (r *ProjectionResult) GetUnaffordablePurchases() []*ScheduledPurchase {
	result := make([]*ScheduledPurchase, 0, r.Summary.PurchasesUnaffordable)
	for _, p := range r.ScheduledPurchases {
		if p.ScheduledAt == nil {
			result = append(result, p)
		}
	}
	return result
}

// GetTotalBalance returns the sum of all final account balances
func (r *ProjectionResult) GetTotalBalance() float64 {
	total := 0.0
	for _, balance := range r.Summary.FinalBalances {
		total += balance
	}
	return total
}

// GetNetCashflow returns total income minus total expenses, debts, and investments
func (r *ProjectionResult) GetNetCashflow() float64 {
	return r.Summary.TotalIncome - r.Summary.TotalExpenses - r.Summary.TotalDebts - r.Summary.TotalInvestments
}
