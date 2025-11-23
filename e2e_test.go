package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
	"github.com/yfernandes/yamlang/internal/domain"
	"github.com/yfernandes/yamlang/internal/engine"
)

func TestEndToEndWithCSVOutput(t *testing.T) {
	// 1. Load the minimal.yaml config
	loader := config.NewLoader()
	cfg, err := loader.Load(context.Background(), "examples/configs/minimal.yaml")
	// cfg, err := loader.Load(context.Background(), "examples/configs/comprehensive.yaml")
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}
	t.Logf("✓ Loaded config for user: %s", cfg.General.User)

	// 2. Compile to domain model
	compiler := domain.NewCompiler()
	model, err := compiler.Compile(cfg)
	if err != nil {
		t.Fatalf("Failed to compile: %v", err)
	}
	t.Logf("✓ Compiled model: %d accounts, %d cashflows, %d purchases",
		len(model.Accounts), len(model.Cashflows), len(model.Purchases))

	// 3. Run simulation
	eng := engine.NewEngine(engine.Dependencies{})
	result, err := eng.Run(context.Background(), model)
	if err != nil {
		t.Fatalf("Failed to run simulation: %v", err)
	}
	t.Logf("✓ Simulated %d months", len(result.Months))

	// 4. Create output directory
	outputDir := "output"
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		t.Fatalf("Failed to create output directory: %v", err)
	}

	// 5. Write monthly results to CSV
	monthlyFile := filepath.Join(outputDir, "simulation_results.csv")
	f, err := os.Create(monthlyFile)
	if err != nil {
		t.Fatalf("Failed to create CSV file: %v", err)
	}
	defer f.Close()

	if err := engine.WriteCSV(f, result); err != nil {
		t.Fatalf("Failed to write CSV: %v", err)
	}
	t.Logf("✓ Wrote monthly results to: %s", monthlyFile)

	// 6. Write purchases to CSV
	purchasesFile := filepath.Join(outputDir, "purchases.csv")
	pf, err := os.Create(purchasesFile)
	if err != nil {
		t.Fatalf("Failed to create purchases CSV file: %v", err)
	}
	defer pf.Close()

	if err := engine.WritePurchasesCSV(pf, result.ScheduledPurchases); err != nil {
		t.Fatalf("Failed to write purchases CSV: %v", err)
	}
	t.Logf("✓ Wrote purchases to: %s", purchasesFile)

	// 7. Print summary
	t.Logf("\n=== SIMULATION SUMMARY ===")
	t.Logf("Total Income:       %10.2f %s", result.Summary.TotalIncome, cfg.General.BaseCurrency)
	t.Logf("Total Expenses:     %10.2f %s", result.Summary.TotalExpenses, cfg.General.BaseCurrency)
	t.Logf("Total Debts:        %10.2f %s", result.Summary.TotalDebts, cfg.General.BaseCurrency)
	t.Logf("Total Investments:  %10.2f %s", result.Summary.TotalInvestments, cfg.General.BaseCurrency)
	netCashflow := result.Summary.TotalIncome - result.Summary.TotalExpenses - result.Summary.TotalDebts - result.Summary.TotalInvestments
	t.Logf("Net Cashflow:       %10.2f %s", netCashflow, cfg.General.BaseCurrency)
	t.Logf("\nFinal Account Balances:")
	for id, balance := range result.Summary.FinalBalances {
		t.Logf("  %s: %.2f %s", id, balance, cfg.General.BaseCurrency)
	}
	t.Logf("\nPurchases:")
	t.Logf("  Affordable:       %d", result.Summary.PurchasesAffordable)
	t.Logf("  Unaffordable:     %d", result.Summary.PurchasesUnaffordable)

	// Show first few months
	t.Logf("\n=== FIRST 3 MONTHS ===")
	for i := 0; i < 3 && i < len(result.Months); i++ {
		month := result.Months[i]
		t.Logf("\n%s (Month %d):", month.Month, month.Index)
		t.Logf("  Income:      %8.2f", month.Income)
		t.Logf("  Expenses:    %8.2f", month.Expenses)
		t.Logf("  Net:         %8.2f", month.NetCashflow)
		for id, bal := range month.Balances {
			t.Logf("  %s balance: %.2f", id, bal)
		}
	}
}
