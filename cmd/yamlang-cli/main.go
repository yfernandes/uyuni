package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/yfernandes/yamlang/internal/config"
	"github.com/yfernandes/yamlang/internal/domain"
	"github.com/yfernandes/yamlang/internal/engine"
	"github.com/yfernandes/yamlang/internal/transactions"
)

// Version information (set via ldflags during build)
var (
	Version   = "dev"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "validate":
		cmdValidate(os.Args[2:])
	case "format":
		cmdFormat(os.Args[2:])
	case "run":
		cmdRun(os.Args[2:])
	case "tx":
		cmdTx(os.Args[2:])
	case "compare":
		cmdCompare(os.Args[2:])
	case "version":
		cmdVersion()
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown command '%s'\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func cmdValidate(args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: validate requires a config file path\n")
		fmt.Fprintf(os.Stderr, "Usage: yamlang-cli validate <config.yaml>\n")
		os.Exit(1)
	}

	configPath := args[0]

	// Load the config
	cfg, err := config.LoadFile(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Validation failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Config file '%s' is valid\n", filepath.Base(configPath))
	fmt.Printf("  Version: %s\n", cfg.Version)
	fmt.Printf("  User: %s\n", cfg.General.User)
	fmt.Printf("  Currency: %s\n", cfg.General.BaseCurrency)
	fmt.Printf("  Start month: %s\n", cfg.General.StartMonth)
	fmt.Printf("  Horizon: %d months\n", cfg.General.HorizonMonths)
	fmt.Printf("  Accounts: %d\n", len(cfg.Accounts))
	fmt.Printf("  Events: %d\n", len(cfg.Events))
	fmt.Printf("  Income streams: %d\n", len(cfg.Income))
	fmt.Printf("  Expense items: %d\n", countExpenseNodes(cfg.Expenses))
	fmt.Printf("  Purchase items: %d\n", countPurchaseNodes(cfg.Purchases.Items))
	fmt.Printf("  Debts: %d\n", len(cfg.Debts))
}

func cmdFormat(args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: format requires a config file path\n")
		fmt.Fprintf(os.Stderr, "Usage: yamlang-cli format <config.yaml> [--inplace]\n")
		os.Exit(1)
	}

	configPath := args[0]
	inplace := len(args) > 1 && (args[1] == "--inplace" || args[1] == "-i")

	// Load and reformat
	cfg, err := config.LoadFile(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Get formatted YAML (using stdlib encoder)
	formatted, err := config.FormatYAML(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting config: %v\n", err)
		os.Exit(1)
	}

	if inplace {
		if err := os.WriteFile(configPath, formatted, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✓ Formatted '%s' in place\n", filepath.Base(configPath))
	} else {
		fmt.Print(string(formatted))
	}
}

func cmdRun(args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: run requires a config file path\n")
		fmt.Fprintf(os.Stderr, "Usage: yamlang-cli run <config.yaml> [--output output.csv]\n")
		os.Exit(1)
	}

	configPath := args[0]
	outputPath := "output.csv"

	// Check for --output flag
	for i := 1; i < len(args)-1; i++ {
		if args[i] == "--output" || args[i] == "-o" {
			outputPath = args[i+1]
			break
		}
	}

	// 1. Load the config
	cfg, err := config.LoadFile(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// 2. Compile to Domain Model
	compiler := domain.NewCompiler()
	model, err := compiler.Compile(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error compiling model: %v\n", err)
		os.Exit(1)
	}

	// 3. Initialize Engine
	eng := engine.NewEngine(engine.Dependencies{
		FXProvider: &StaticFXProvider{},
	})

	// 4. Run Simulation
	result, err := eng.Run(context.Background(), model)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running simulation: %v\n", err)
		os.Exit(1)
	}

	// 5. Generate CSV Output
	csv := generateCSV(result)

	// Write output
	if outputPath == "-" {
		fmt.Print(csv)
	} else {
		if err := os.WriteFile(outputPath, []byte(csv), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✓ Projection written to '%s'\n", outputPath)
		fmt.Printf("  Months: %d\n", len(result.Months))
		fmt.Printf("  Purchases Scheduled: %d (Affordable) / %d (Unaffordable)\n", 
			result.Summary.PurchasesAffordable, result.Summary.PurchasesUnaffordable)
	}
}

func cmdTx(args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: tx requires a subcommand\n")
		printUsage()
		os.Exit(1)
	}

	subcommand := args[0]
	subArgs := args[1:]

	switch subcommand {
	case "summary":
		cmdTxSummary(subArgs)
	case "import":
		cmdTxImport(subArgs)
	case "help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown tx subcommand '%s'\n", subcommand)
		printUsage()
		os.Exit(1)
	}
}

func cmdTxSummary(args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: tx summary requires a transactions file path\n")
		fmt.Fprintf(os.Stderr, "Usage: yamlang-cli tx summary <transactions.yaml>\n")
		os.Exit(1)
	}

	path := args[0]
	loader := transactions.NewLoader()
	txs, err := loader.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading transactions: %v\n", err)
		os.Exit(1)
	}

	if len(txs) == 0 {
		fmt.Printf("No transactions found in '%s'\n", filepath.Base(path))
		return
	}

	var minDate, maxDate time.Time
	var totalIncome, totalExpense float64
	
	// Initialize dates with first tx
	minDate = txs[0].ParsedDate
	maxDate = txs[0].ParsedDate

	for _, tx := range txs {
		if tx.ParsedDate.Before(minDate) {
			minDate = tx.ParsedDate
		}
		if tx.ParsedDate.After(maxDate) {
			maxDate = tx.ParsedDate
		}

		if tx.IsIncome() {
			totalIncome += tx.Amount
		} else {
			totalExpense += tx.Amount
		}
	}

	fmt.Printf("Transaction Summary for '%s'\n", filepath.Base(path))
	fmt.Printf("  Count:    %d\n", len(txs))
	fmt.Printf("  Period:   %s to %s\n", minDate.Format("2006-01-02"), maxDate.Format("2006-01-02"))
	fmt.Printf("  Income:   %.2f\n", totalIncome)
	fmt.Printf("  Expenses: %.2f\n", totalExpense)
	fmt.Printf("  Net:      %.2f\n", totalIncome-totalExpense)
}

func cmdTxImport(args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: tx import requires a csv file path\n")
		fmt.Fprintf(os.Stderr, "Usage: yamlang-cli tx import <file.csv>\n")
		os.Exit(1)
	}

	path := args[0]
	loader := transactions.NewLoader()
	txs, err := loader.LoadCSV(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading CSV: %v\n", err)
		os.Exit(1)
	}

	bytes, err := transactions.FormatYAML(txs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting YAML: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(string(bytes))
}

func cmdCompare(args []string) {
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: compare requires config and transactions file paths\n")
		fmt.Fprintf(os.Stderr, "Usage: yamlang-cli compare <config.yaml> <transactions.yaml>\n")
		os.Exit(1)
	}

	configPath := args[0]
	txPath := args[1]

	// 1. Run Projection
	cfg, err := config.LoadFile(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	compiler := domain.NewCompiler()
	model, err := compiler.Compile(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error compiling model: %v\n", err)
		os.Exit(1)
	}

	eng := engine.NewEngine(engine.Dependencies{FXProvider: &StaticFXProvider{}})
	result, err := eng.Run(context.Background(), model)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running simulation: %v\n", err)
		os.Exit(1)
	}

	// 2. Load Transactions
	loader := transactions.NewLoader()
	txs, err := loader.Load(txPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading transactions: %v\n", err)
		os.Exit(1)
	}

	// 3. Aggregate Transactions by Month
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

	// 4. Print Comparison
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "Month\tProj Inc\tAct Inc\tDiff\tProj Exp\tAct Exp\tDiff")

	for _, m := range result.Months {
		act := actuals[m.Month]
		if act == nil {
			act = &monthlyAgg{}
		}

		incDiff := act.Income - m.Income
		expDiff := act.Expenses - m.Expenses

		fmt.Fprintf(w, "%s\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\n",
			m.Month,
			m.Income, act.Income, incDiff,
			m.Expenses, act.Expenses, expDiff)
	}
	w.Flush()
}

type monthlyAgg struct {
	Income   float64
	Expenses float64
}

func generateCSV(result *engine.ProjectionResult) string {
	var sb strings.Builder

	// Get sorted account IDs for consistent column order
	var accountIDs []string
	if len(result.Months) > 0 {
		for id := range result.Months[0].Balances {
			accountIDs = append(accountIDs, id)
		}
		sort.Strings(accountIDs)
	}

	// Write Header
	sb.WriteString("Month,Income,Expenses,Debts,Investments,Net")
	for _, id := range accountIDs {
		sb.WriteString(fmt.Sprintf(",Bal:%s", id))
	}
	sb.WriteString("\n")

	// Write Data
	for _, m := range result.Months {
		sb.WriteString(fmt.Sprintf("%s,%.2f,%.2f,%.2f,%.2f,%.2f",
			m.Month, m.Income, m.Expenses, m.Debts, m.Investments, m.NetCashflow))
		
		for _, id := range accountIDs {
			sb.WriteString(fmt.Sprintf(",%.2f", m.Balances[id]))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// StaticFXProvider is a simple placeholder implementation
type StaticFXProvider struct{}

func (p *StaticFXProvider) GetRates(ctx context.Context, base string, symbols []string, atMonth string) (map[string]float64, error) {
	// For MVP, we can return empty map or 1:1 rates
	return map[string]float64{}, nil
}

func cmdVersion() {
	fmt.Println("YAMLANG CLI - Yago's Auxiliary Money Language")
	fmt.Printf("Version: %s\n", Version)
	fmt.Printf("Commit:  %s\n", GitCommit)
	fmt.Printf("Built:   %s\n", BuildTime)
}

func printUsage() {
	fmt.Println("YAMLANG CLI - Yago's Auxiliary Money Language")
	fmt.Println()
	fmt.Println("Usage: yamlang-cli <command> [arguments]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  validate <config>           Validate a YAML configuration file")
	fmt.Println("  format <config> [-i]        Format a YAML configuration file")
	fmt.Println("                              Use -i or --inplace to modify file in place")
	fmt.Println("  run <config> [-o output]    Run projection and output CSV")
	fmt.Println("                              Use -o or --output to specify output file (default: output.csv)")
	fmt.Println("  compare <cfg> <tx>          Compare projected vs actual transactions")
	fmt.Println("  tx <subcommand>             Manage transactions")
	fmt.Println("    summary <file>            Show summary statistics for a transaction file")
	fmt.Println("  version                     Show version information")
	fmt.Println("  help                        Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  yamlang-cli validate examples/configs/minimal.yaml")
	fmt.Println("  yamlang-cli run examples/configs/minimal.yaml -o projection.csv")
	fmt.Println("  yamlang-cli tx summary examples/transactions.yaml")
	fmt.Println("  yamlang-cli compare examples/configs/minimal.yaml examples/transactions.yaml")
}

// Helper functions to count nested items
func countExpenseNodes(expenses map[string]config.ExpenseNode) int {
	count := 0
	var walk func(map[string]config.ExpenseNode)
	walk = func(nodes map[string]config.ExpenseNode) {
		for _, node := range nodes {
			if node.Cost > 0 {
				count++
			}
			if len(node.Children) > 0 {
				walk(node.Children)
			}
		}
	}
	walk(expenses)
	return count
}

func countPurchaseNodes(purchases map[string]config.PurchaseNode) int {
	count := 0
	var walk func(map[string]config.PurchaseNode)
	walk = func(nodes map[string]config.PurchaseNode) {
		for _, node := range nodes {
			if node.Cost > 0 {
				count++
			}
			if len(node.Children) > 0 {
				walk(node.Children)
			}
		}
	}
	walk(purchases)
	return count
}
