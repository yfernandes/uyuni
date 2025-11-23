package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/yfernandes/yamlang/internal/config"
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

	// Load the config
	cfg, err := config.LoadFile(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Generate simple projection CSV
	csv := generateProjectionCSV(cfg)

	// Write output
	if outputPath == "-" {
		fmt.Print(csv)
	} else {
		if err := os.WriteFile(outputPath, []byte(csv), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✓ Projection written to '%s'\n", outputPath)
	}
}

func generateProjectionCSV(cfg *config.Config) string {
	var sb strings.Builder

	// Calculate month range
	startParts := strings.Split(cfg.General.StartMonth, "-")
	startYear, startMonth := 0, 0
	fmt.Sscanf(startParts[0], "%d", &startYear)
	fmt.Sscanf(startParts[1], "%d", &startMonth)

	// Write header
	sb.WriteString("Month,Year,Income,Expenses,Net Change\n")

	// Write projections for each month
	for i := 0; i < cfg.General.HorizonMonths; i++ {
		month := startMonth + i
		year := startYear + (month-1)/12
		displayMonth := ((month - 1) % 12) + 1

		// Calculate totals (simplified - no actual engine yet)
		var incomeTotal float64
		for _, income := range cfg.Income {
			incomeTotal += income.Amount
		}

		expenseTotal := countExpensesCost(cfg.Expenses)
		netChange := incomeTotal - expenseTotal

		sb.WriteString(fmt.Sprintf("%d,%d,%.2f,%.2f,%.2f\n", displayMonth, year, incomeTotal, expenseTotal, netChange))
	}

	return sb.String()
}

func countExpensesCost(expenses map[string]config.ExpenseNode) float64 {
	var total float64
	var walk func(map[string]config.ExpenseNode)
	walk = func(nodes map[string]config.ExpenseNode) {
		for _, node := range nodes {
			total += node.Cost
			if len(node.Children) > 0 {
				walk(node.Children)
			}
		}
	}
	walk(expenses)
	return total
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
	fmt.Println("  version                     Show version information")
	fmt.Println("  help                        Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  yamlang-cli validate examples/configs/minimal.yaml")
	fmt.Println("  yamlang-cli format examples/configs/yago-full.yaml --inplace")
	fmt.Println("  yamlang-cli run examples/configs/minimal.yaml -o projection.csv")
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
