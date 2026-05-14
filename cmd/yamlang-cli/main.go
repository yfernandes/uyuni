package main

import (
	"context"
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/yfernandes/yamlang/internal/config"
	"github.com/yfernandes/yamlang/internal/domain"
	"github.com/yfernandes/yamlang/internal/engine"
	"github.com/yfernandes/yamlang/internal/plugins"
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
	case "variance":
		cmdVariance(os.Args[2:])
	case "safe-to-spend":
		cmdSafeToSpend(os.Args[2:])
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

	ctx := context.Background()

	// 3. Load plugins and build TaxProviders map
	registry := plugins.NewRegistry()
	for _, pc := range cfg.Plugins {
		client := plugins.NewClient(plugins.PluginConfig{
			ID:           pc.ID,
			Command:      pc.Command,
			Args:         pc.Args,
			Capabilities: pc.Capabilities,
		})
		if err := registry.Register(client); err != nil {
			fmt.Fprintf(os.Stderr, "Error registering plugin %s: %v\n", pc.ID, err)
			os.Exit(1)
		}
	}
	if err := registry.StartAll(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting plugins: %v\n", err)
		os.Exit(1)
	}
	defer registry.StopAll(ctx)

	taxProviders := make(map[string]engine.TaxProvider)
	for _, client := range registry.GetByCapability("tax_calculation") {
		taxProviders[client.ID()] = plugins.NewTaxPluginProvider(client)
	}

	// 4. Initialize Engine
	eng := engine.NewEngine(engine.Dependencies{
		FXProvider:   &StaticFXProvider{},
		TaxProviders: taxProviders,
	})

	// 5. Run Simulation
	result, err := eng.Run(ctx, model)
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
	case "add":
		cmdTxAdd(subArgs)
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

func cmdTxAdd(args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: tx add requires an output file path\n")
		fmt.Fprintf(os.Stderr, "Usage: yamlang-cli tx add <transactions.yaml>\n")
		os.Exit(1)
	}

	outPath := args[0]
	reader := bufio.NewReader(os.Stdin)

	prompt := func(label, defaultVal string) string {
		if defaultVal != "" {
			fmt.Printf("%s [%s]: ", label, defaultVal)
		} else {
			fmt.Printf("%s: ", label)
		}
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "" {
			return defaultVal
		}
		return line
	}

	today := time.Now().Format("2006-01-02")
	date := prompt("Date (YYYY-MM-DD)", today)

	from := prompt("From account", "")
	to := prompt("To account/category", "")
	amountStr := prompt("Amount", "")
	currency := prompt("Currency", "BRL")
	description := prompt("Description", "")
	linkType := prompt("Type (expense/income/purchase/transfer/unplanned)", "expense")
	configPath := prompt("Config path (e.g. expenses.groceries)", "")
	tagsStr := prompt("Tags (comma-separated)", "")

	// Parse amount
	var amount float64
	if _, err := fmt.Sscanf(amountStr, "%f", &amount); err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid amount '%s'\n", amountStr)
		os.Exit(1)
	}

	// Generate ID: YY-MM-DD-001-label
	dateParts := strings.Split(date, "-")
	label := strings.ReplaceAll(strings.ToLower(to), ".", "_")
	if len(label) > 20 {
		label = label[:20]
	}
	id := fmt.Sprintf("%s-%s-%s-001-%s", dateParts[0][2:], dateParts[1], dateParts[2], label)

	tx := &transactions.Transaction{
		ID:          id,
		Date:        date,
		From:        from,
		To:          to,
		Amount:      amount,
		Currency:    currency,
		Description: description,
	}

	if configPath != "" || linkType != "" {
		tx.LinkedTo = &transactions.TransactionLink{
			Type: linkType,
			Path: configPath,
		}
	}

	if tagsStr != "" {
		for _, tag := range strings.Split(tagsStr, ",") {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				tx.Tags = append(tx.Tags, tag)
			}
		}
	}

	// Load existing transactions if file exists
	var existing []*transactions.Transaction
	if _, err := os.Stat(outPath); err == nil {
		loader := transactions.NewLoader()
		existing, err = loader.Load(outPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading existing transactions: %v\n", err)
			os.Exit(1)
		}
	}

	existing = append(existing, tx)

	bytes, err := transactions.FormatYAML(existing)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting YAML: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(outPath, bytes, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Added transaction '%s' to '%s'\n", id, filepath.Base(outPath))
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

func cmdVariance(args []string) {
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: variance requires config and transactions file paths\n")
		fmt.Fprintf(os.Stderr, "Usage: yamlang-cli variance <config.yaml> <transactions.yaml> [--month YYYY-MM]\n")
		os.Exit(1)
	}

	configPath := args[0]
	txPath := args[1]

	// Optional month filter
	var filterMonth string
	for i := 2; i < len(args)-1; i++ {
		if args[i] == "--month" || args[i] == "-m" {
			filterMonth = args[i+1]
		}
	}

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

	// 2. Build projected category totals per month
	type catMonth struct {
		month    string
		category string
	}
	projected := make(map[catMonth]float64)
	for _, m := range result.Months {
		if filterMonth != "" && m.Month != filterMonth {
			continue
		}
		for _, cf := range m.Cashflows {
			if cf.Kind == domain.CashflowKindExpense {
				cat := strings.Join(cf.Category, ".")
				if cat == "" {
					cat = cf.ID
				}
				projected[catMonth{m.Month, cat}] += math.Abs(cf.Amount)
			}
		}
	}

	// 3. Build actual category totals per month from transactions
	loader := transactions.NewLoader()
	txs, err := loader.Load(txPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading transactions: %v\n", err)
		os.Exit(1)
	}

	actual := make(map[catMonth]float64)
	for _, tx := range txs {
		month := tx.ParsedDate.Format("2006-01")
		if filterMonth != "" && month != filterMonth {
			continue
		}
		if tx.IsIncome() {
			continue
		}
		cat := tx.To
		if tx.LinkedTo != nil && tx.LinkedTo.Path != "" {
			cat = tx.LinkedTo.Path
		}
		actual[catMonth{month, cat}] += tx.Amount
	}

	// 4. Collect all month+category combos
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

	// 5. Print variance report
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "Month\tCategory\tBudget\tActual\tVariance\tStatus")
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
		fmt.Fprintf(w, "%s\t%s\t%.2f\t%.2f\t%+.2f\t%s\n",
			k.month, k.category, budget, act, variance, status)
	}
	w.Flush()
}

func cmdSafeToSpend(args []string) {
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: safe-to-spend requires config and transactions file paths\n")
		fmt.Fprintf(os.Stderr, "Usage: yamlang-cli safe-to-spend <config.yaml> <transactions.yaml> [--month YYYY-MM]\n")
		os.Exit(1)
	}

	configPath := args[0]
	txPath := args[1]

	// Default to current month
	targetMonth := time.Now().Format("2006-01")
	for i := 2; i < len(args)-1; i++ {
		if args[i] == "--month" || args[i] == "-m" {
			targetMonth = args[i+1]
		}
	}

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

	// 2. Find projected month
	var projMonth *engine.MonthResult
	for _, m := range result.Months {
		if m.Month == targetMonth {
			projMonth = m
			break
		}
	}
	if projMonth == nil {
		fmt.Fprintf(os.Stderr, "Error: month '%s' not found in projection\n", targetMonth)
		os.Exit(1)
	}

	// 3. Sum actual spending for target month
	loader := transactions.NewLoader()
	txs, err := loader.Load(txPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading transactions: %v\n", err)
		os.Exit(1)
	}

	var actualIncome, actualExpenses float64
	for _, tx := range txs {
		month := tx.ParsedDate.Format("2006-01")
		if month != targetMonth {
			continue
		}
		if tx.IsIncome() {
			actualIncome += tx.Amount
		} else {
			actualExpenses += tx.Amount
		}
	}

	// 4. Calculate safe-to-spend
	// Projected budget for remaining expenses = projected total - already spent
	projectedBudget := projMonth.Expenses
	remainingBudget := math.Abs(projectedBudget) - actualExpenses

	// Also factor in actual vs projected income
	incomeAdjustment := actualIncome - projMonth.Income

	safeToSpend := remainingBudget + incomeAdjustment

	// 5. Print report
	fmt.Printf("Safe to Spend Report — %s\n", targetMonth)
	fmt.Println(strings.Repeat("─", 40))
	fmt.Printf("  Projected Income:    %10.2f\n", projMonth.Income)
	fmt.Printf("  Actual Income:       %10.2f\n", actualIncome)
	fmt.Printf("  Income Adjustment:   %+10.2f\n", incomeAdjustment)
	fmt.Println()
	fmt.Printf("  Projected Expenses:  %10.2f\n", math.Abs(projectedBudget))
	fmt.Printf("  Already Spent:       %10.2f\n", actualExpenses)
	fmt.Printf("  Remaining Budget:    %10.2f\n", remainingBudget)
	fmt.Println(strings.Repeat("─", 40))
	if safeToSpend > 0 {
		fmt.Printf("  ✓ Safe to Spend:     %10.2f\n", safeToSpend)
	} else {
		fmt.Printf("  ✗ Over Budget by:    %10.2f\n", math.Abs(safeToSpend))
	}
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
	fmt.Println("  variance <cfg> <tx> [-m M]  Budget vs actual variance by category")
	fmt.Println("  safe-to-spend <cfg> <tx>    Show remaining safe-to-spend for a month")
	fmt.Println("    [-m YYYY-MM]              Defaults to current month")
	fmt.Println("  tx <subcommand>             Manage transactions")
	fmt.Println("    summary <file>            Show summary statistics for a transaction file")
	fmt.Println("    import <file.csv>         Import transactions from CSV")
	fmt.Println("    add <transactions.yaml>   Add a transaction interactively")
	fmt.Println("  version                     Show version information")
	fmt.Println("  help                        Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  yamlang-cli validate examples/configs/minimal.yaml")
	fmt.Println("  yamlang-cli run examples/configs/minimal.yaml -o projection.csv")
	fmt.Println("  yamlang-cli tx summary examples/transactions.yaml")
	fmt.Println("  yamlang-cli tx add examples/transactions.yaml")
	fmt.Println("  yamlang-cli compare examples/configs/minimal.yaml examples/transactions.yaml")
	fmt.Println("  yamlang-cli variance examples/configs/minimal.yaml examples/transactions.yaml")
	fmt.Println("  yamlang-cli safe-to-spend examples/configs/minimal.yaml examples/transactions.yaml")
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
