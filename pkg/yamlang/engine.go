package yamlang

import (
	"context"
	"fmt"

	"github.com/yagofernandes/yamlang/internal/config"
	"github.com/yagofernandes/yamlang/internal/domain"
	"github.com/yagofernandes/yamlang/internal/engine"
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
	// TODO: Implement high-level workflow
	// 1. Load config from file
	// 2. Validate config
	// 3. Compile to domain model
	// 4. Run simulation
	// 5. Return results

	return nil, fmt.Errorf("not implemented")
}

// Validate checks if a configuration file is valid
func (e *Engine) Validate(ctx context.Context, configPath string) error {
	// TODO: Implement validation-only workflow
	// 1. Load config
	// 2. Run validation
	// 3. Return errors if any

	return fmt.Errorf("not implemented")
}

// ProjectionResult is the public result type (wraps internal engine.ProjectionResult)
type ProjectionResult struct {
	// Re-export or transform internal types as needed
	// This provides a stable public API even if internal types change

	Months            []*MonthResult
	ScheduledPurchases []*ScheduledPurchase
	Summary           Summary
}

// MonthResult represents one month in the projection
type MonthResult struct {
	Month       string
	Income      float64
	Expenses    float64
	NetCashflow float64
	Balances    map[string]float64
}

// ScheduledPurchase represents a purchase and when it can be bought
type ScheduledPurchase struct {
	Label       string
	Cost        float64
	Priority    int
	ScheduledAt *int    // month index or nil
	Reason      string
}

// Summary contains high-level statistics
type Summary struct {
	TotalIncome      float64
	TotalExpenses    float64
	FinalBalances    map[string]float64
	PurchasesScheduled int
}
