package domain

import (
	"fmt"

	"github.com/yfernandes/uyuni/internal/config"
)

// Compiler transforms config DTOs into the domain model
type Compiler struct {
	// TODO: Add options for strict mode, validation level, etc.
}

// NewCompiler creates a new domain model compiler
func NewCompiler() *Compiler {
	return &Compiler{}
}

// Compile transforms a Config into a Model
func (c *Compiler) Compile(cfg *config.Config) (*Model, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is required")
	}

	// 1. Parse and normalize start date
	startMonth, err := parseMonth(cfg.General.StartMonth)
	if err != nil {
		return nil, fmt.Errorf("invalid start_month: %w", err)
	}

	// 2. Compile accounts
	accounts, err := c.compileAccounts(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to compile accounts: %w", err)
	}

	// 3. Compile events
	events, err := c.compileEvents(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to compile events: %w", err)
	}

	// 4. Flatten and compile cashflows (income + expenses + debts)
	var cashflows []*Cashflow

	// Compile income
	incomeCashflows, err := c.compileIncome(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to compile income: %w", err)
	}
	cashflows = append(cashflows, incomeCashflows...)

	// Flatten expenses
	expenseCashflows, err := c.flattenExpenses(cfg, cfg.Expenses, []string{"expenses"}, 1)
	if err != nil {
		return nil, fmt.Errorf("failed to flatten expenses: %w", err)
	}
	cashflows = append(cashflows, expenseCashflows...)

	// Compile debts
	debtCashflows, err := c.compileDebts(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to compile debts: %w", err)
	}
	cashflows = append(cashflows, debtCashflows...)

	// 5. Flatten and compile purchases with effective priorities
	var purchases []*Purchase
	if cfg.Purchases.Items != nil {
		var purchaseCashflows []*Cashflow
		purchases, purchaseCashflows, err = c.flattenPurchases(cfg, cfg.Purchases.Items, cfg.Purchases.Defaults, []string{"purchases"}, 0, 1)
		if err != nil {
			return nil, fmt.Errorf("failed to flatten purchases: %w", err)
		}
		cashflows = append(cashflows, purchaseCashflows...)
	}

	// 6. Compile investment policy
	var investments *InvestmentPolicy
	if cfg.ForcedInvestments != nil && cfg.ForcedInvestments.Enabled {
		investments, err = c.compileInvestmentPolicy(cfg)
		if err != nil {
			return nil, fmt.Errorf("failed to compile investment policy: %w", err)
		}
	}

	// Build the model
	model := &Model{
		Config: ModelConfig{
			BaseCurrency:  cfg.General.BaseCurrency,
			StartMonth:    startMonth,
			HorizonMonths: cfg.General.HorizonMonths,
			Locale:        cfg.General.Locale,
			FXRates:       cfg.General.FX,
			PriorityOrder: cfg.Purchases.Defaults.PriorityOrder,
		},
		Accounts:    accounts,
		Events:      events,
		Cashflows:   cashflows,
		Purchases:   purchases,
		Investments: investments,
	}

	return model, nil
}
