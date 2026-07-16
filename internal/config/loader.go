package config

import (
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Loader handles reading and parsing YAML configuration files
type Loader struct {
	// validation options could be added here for future extensibility
}

// NewLoader creates a new configuration loader
func NewLoader() *Loader {
	return &Loader{}
}

// Load reads a YAML file and unmarshals it into a Config struct
func (l *Loader) Load(ctx context.Context, path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	return l.LoadFromReader(ctx, file)
}

// LoadFromReader loads configuration from an io.Reader
func (l *Loader) LoadFromReader(ctx context.Context, reader interface{}) (*Config, error) {
	r, ok := reader.(io.Reader)
	if !ok {
		return nil, fmt.Errorf("reader must implement io.Reader")
	}

	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Replace @now decorators with actual start_month from config
	l.replaceDecorators(&cfg)

	// Normalize config (merge aliases like frequency->schedule, starts->start_month)
	l.normalize(&cfg)
	l.replaceDecorators(&cfg)

	if err := l.Validate(&cfg); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// Validate checks if a Config is valid according to the spec
func (l *Loader) Validate(cfg *Config) error {
	// Check required version
	if cfg.Version == "" {
		return fmt.Errorf("version field is required")
	}

	// Check general section
	if err := l.validateGeneral(cfg); err != nil {
		return err
	}

	// Check accounts
	if len(cfg.Accounts) == 0 {
		return fmt.Errorf("at least one account is required")
	}
	if err := l.validateAccounts(cfg); err != nil {
		return err
	}

	// Check income
	if len(cfg.Income) == 0 {
		return fmt.Errorf("at least one income source is required")
	}
	if err := l.validateIncome(cfg); err != nil {
		return err
	}

	// Check expenses
	if len(cfg.Expenses) == 0 {
		return fmt.Errorf("at least one expense is required")
	}
	if err := l.validateExpenses(cfg); err != nil {
		return err
	}

	// Check events if present
	if err := l.validateEvents(cfg); err != nil {
		return err
	}

	// Check purchases if present
	if err := l.validatePurchases(cfg); err != nil {
		return err
	}

	// Check debts if present
	if err := l.validateDebts(cfg); err != nil {
		return err
	}

	// Check forced investments if present
	if cfg.ForcedInvestments != nil {
		if err := l.validateForcedInvestments(cfg); err != nil {
			return err
		}
	}

	// Check plugins if present
	if err := l.validatePlugins(cfg); err != nil {
		return err
	}

	// Check references
	if err := l.validateReferences(cfg); err != nil {
		return err
	}

	return nil
}

func (l *Loader) validateGeneral(cfg *Config) error {
	if cfg.General.User == "" {
		return fmt.Errorf("general.user is required")
	}

	if cfg.General.BaseCurrency == "" {
		return fmt.Errorf("general.base_currency is required")
	}

	if !isValidCurrencyCode(cfg.General.BaseCurrency) {
		return fmt.Errorf("general.base_currency '%s' is not a valid ISO 4217 code", cfg.General.BaseCurrency)
	}

	if cfg.General.StartMonth == "" {
		return fmt.Errorf("general.start_month is required")
	}

	if !isValidYYYYMM(cfg.General.StartMonth) {
		return fmt.Errorf("general.start_month '%s' must be in YYYY-MM format", cfg.General.StartMonth)
	}

	if cfg.General.HorizonMonths <= 0 {
		return fmt.Errorf("general.horizon_months must be greater than 0")
	}

	if cfg.General.Locale != "" && !isValidLocale(cfg.General.Locale) {
		return fmt.Errorf("general.locale '%s' is not a valid BCP47 locale", cfg.General.Locale)
	}

	// Validate FX rates
	for currency, rate := range cfg.General.FX {
		if !isValidCurrencyCode(currency) {
			return fmt.Errorf("general.fx: '%s' is not a valid ISO 4217 code", currency)
		}
		if rate <= 0 {
			return fmt.Errorf("general.fx: rate for '%s' must be positive", currency)
		}
	}

	return nil
}

func (l *Loader) validateAccounts(cfg *Config) error {
	for id, account := range cfg.Accounts {
		if account.Label == "" {
			return fmt.Errorf("account '%s': label is required", id)
		}

		if account.Type == "" {
			return fmt.Errorf("account '%s': type is required", id)
		}

		validTypes := map[string]bool{"checking": true, "savings": true, "investment": true, "cash": true, "credit": true}
		if !validTypes[account.Type] {
			return fmt.Errorf("account '%s': type '%s' is invalid (must be one of: checking, savings, investment, cash, credit)", id, account.Type)
		}

		if account.Currency != "" && !isValidCurrencyCode(account.Currency) {
			return fmt.Errorf("account '%s': currency '%s' is not a valid ISO 4217 code", id, account.Currency)
		}

		if account.Yield != nil {
			if account.Yield.Rate < 0 {
				return fmt.Errorf("account '%s': yield.rate cannot be negative", id)
			}
			if account.Yield.Per == "" {
				account.Yield.Per = "year"
			}
			if account.Yield.Per != "year" && account.Yield.Per != "month" {
				return fmt.Errorf("account '%s': yield.per must be 'year' or 'month'", id)
			}
			if account.Yield.Paid == "" {
				account.Yield.Paid = "monthly"
			}
			if account.Yield.Paid != "monthly" {
				return fmt.Errorf("account '%s': yield.paid currently supports only 'monthly'", id)
			}
		}
		cfg.Accounts[id] = account
	}
	return nil
}

func (l *Loader) validateIncome(cfg *Config) error {
	for id, income := range cfg.Income {
		if income.Label == "" {
			return fmt.Errorf("income '%s': label is required", id)
		}

		if income.Kind == "" {
			return fmt.Errorf("income '%s': kind is required", id)
		}

		if income.Kind != "base" && income.Kind != "derived" {
			return fmt.Errorf("income '%s': kind '%s' is invalid (must be 'base' or 'derived')", id, income.Kind)
		}

		if income.Kind == "base" {
			if income.Account == "" {
				return fmt.Errorf("income '%s': account is required for base income", id)
			}
			if income.Amount <= 0 {
				return fmt.Errorf("income '%s': amount must be positive", id)
			}
		}

		if income.Currency != "" && !isValidCurrencyCode(income.Currency) {
			return fmt.Errorf("income '%s': currency '%s' is not a valid ISO 4217 code", id, income.Currency)
		}

		if income.Schedule != nil {
			if err := l.validateSchedule("income."+id, income.Schedule); err != nil {
				return err
			}
		}

		if income.Kind == "derived" {
			if income.Formula == nil {
				return fmt.Errorf("income '%s': formula is required for derived income", id)
			}
			if err := l.validateFormula("income."+id, income.Formula, cfg); err != nil {
				return err
			}
		}

		if income.Formula != nil {
			if income.Kind != "derived" {
				return fmt.Errorf("income '%s': formula is only valid for derived income", id)
			}
		}

		if income.Tax != nil {
			if err := l.validateTaxConfig("income."+id, income.Tax); err != nil {
				return err
			}
		}
	}
	return nil
}

func (l *Loader) validateTaxConfig(path string, tax *TaxConfig) error {
	if tax.Mode != "simple" && tax.Mode != "plugin" {
		return fmt.Errorf("%s.tax.mode '%s' is invalid (must be 'simple' or 'plugin')", path, tax.Mode)
	}

	if tax.Mode == "simple" {
		hasDeductions := len(tax.Deductions) > 0
		if tax.Percent != 0 && hasDeductions {
			return fmt.Errorf("%s.tax: cannot specify both percent and deductions", path)
		}
		if tax.Percent <= 0 && !hasDeductions {
			return fmt.Errorf("%s.tax.percent must be > 0 (or use deductions instead)", path)
		}
		if tax.Percent > 100 {
			return fmt.Errorf("%s.tax.percent must be <= 100", path)
		}
	}

	if tax.Mode == "plugin" {
		if tax.Plugin == "" {
			return fmt.Errorf("%s.tax.plugin is required for plugin mode", path)
		}
	}

	return nil
}

func (l *Loader) validateFormula(path string, f *Formula, cfg *Config) error {
	if f.Type != "sum" && f.Type != "percent_of" {
		return fmt.Errorf("%s.formula.type '%s' is invalid (must be 'sum' or 'percent_of')", path, f.Type)
	}
	if len(f.Inputs) == 0 {
		return fmt.Errorf("%s.formula.inputs must not be empty", path)
	}
	for _, input := range f.Inputs {
		inc, ok := cfg.Income[input]
		if !ok {
			return fmt.Errorf("%s.formula: input '%s' references unknown income", path, input)
		}
		if inc.Kind != "base" {
			return fmt.Errorf("%s.formula: input '%s' must be base income (got '%s')", path, input, inc.Kind)
		}
	}
	if f.Type == "percent_of" {
		if len(f.Inputs) != 1 {
			return fmt.Errorf("%s.formula: percent_of requires exactly 1 input", path)
		}
		if f.Rate <= 0 || f.Rate > 100 {
			return fmt.Errorf("%s.formula.rate must be between 0 and 100", path)
		}
	}
	return nil
}

func (l *Loader) validateExpenses(cfg *Config) error {
	for id, node := range cfg.Expenses {
		if err := l.validateExpenseNode("expenses."+id, &node); err != nil {
			return err
		}
	}
	return nil
}

func (l *Loader) validateExpenseNode(path string, node *ExpenseNode) error {
	// Check if this is a leaf (expense item) or branch (category)
	hasChildren := len(node.Children) > 0
	hasCost := node.CostSet || node.Cost != 0

	if !hasChildren && !hasCost {
		return fmt.Errorf("%s: must have either children (category) or cost (item)", path)
	}

	if hasCost {
		if node.Cost < 0 {
			return fmt.Errorf("%s: cost cannot be negative", path)
		}
		if node.QuantitySet && node.Quantity <= 0 {
			return fmt.Errorf("%s: quantity must be positive", path)
		}
		if node.Currency != "" && !isValidCurrencyCode(node.Currency) {
			return fmt.Errorf("%s: currency '%s' is not valid", path, node.Currency)
		}
		if node.Schedule != nil {
			if err := l.validateSchedule(path, node.Schedule); err != nil {
				return err
			}
		}
	}

	// Validate children recursively
	for childID, child := range node.Children {
		if err := l.validateExpenseNode(path+"."+childID, &child); err != nil {
			return err
		}
	}

	return nil
}

func (l *Loader) validateEvents(cfg *Config) error {
	for id, event := range cfg.Events {
		if event.Label == "" {
			return fmt.Errorf("event '%s': label is required", id)
		}

		if event.Month == "" {
			if event.Status == "planned" || event.Status == "cancelled" {
				continue
			}
			return fmt.Errorf("event '%s': month is required", id)
		}

		if !isValidYYYYMM(event.Month) {
			return fmt.Errorf("event '%s': month '%s' must be in YYYY-MM format", id, event.Month)
		}
	}
	return nil
}

func (l *Loader) validatePurchases(cfg *Config) error {
	if cfg.Purchases.BaseMonth != "" && !isValidYYYYMM(cfg.Purchases.BaseMonth) {
		return fmt.Errorf("purchases.base_month '%s' must be in YYYY-MM format", cfg.Purchases.BaseMonth)
	}

	// Validate defaults
	if cfg.Purchases.Defaults.Frequency.Kind != "" {
		if err := l.validateSchedule("purchases.defaults.frequency", &cfg.Purchases.Defaults.Frequency); err != nil {
			return err
		}
	}

	if cfg.Purchases.Defaults.Priority.Mode != "" && cfg.Purchases.Defaults.Priority.Mode != "relative" && cfg.Purchases.Defaults.Priority.Mode != "absolute" {
		return fmt.Errorf("purchases.defaults.priority_mode must be 'relative' or 'absolute'")
	}

	if cfg.Purchases.Defaults.PriorityMode != "" && cfg.Purchases.Defaults.PriorityMode != "relative" && cfg.Purchases.Defaults.PriorityMode != "absolute" {
		return fmt.Errorf("purchases.defaults.priority_mode must be 'relative' or 'absolute'")
	}

	if cfg.Purchases.Defaults.PriorityOrder != "asc" && cfg.Purchases.Defaults.PriorityOrder != "desc" {
		return fmt.Errorf("purchases.defaults.priority_order must be 'asc' or 'desc'")
	}

	// Validate purchase items
	for id, node := range cfg.Purchases.Items {
		if err := l.validatePurchaseNode("purchases."+id, &node); err != nil {
			return err
		}
	}
	return nil
}

func (l *Loader) validatePurchaseNode(path string, node *PurchaseNode) error {
	// Check if this is a leaf or branch
	hasChildren := len(node.Children) > 0
	hasCost := node.CostSet || node.Cost != 0

	if !hasChildren && !hasCost {
		return fmt.Errorf("%s: must have either children (category) or cost (item)", path)
	}

	if node.Bundle != "" && node.Bundle != "none" && node.Bundle != "all" && node.Bundle != "same_priority" {
		return fmt.Errorf("%s.bundle '%s' is invalid (must be 'none', 'all', or 'same_priority')", path, node.Bundle)
	}

	if node.PriorityMode != "" && node.PriorityMode != "relative" && node.PriorityMode != "absolute" {
		return fmt.Errorf("%s.priority_mode must be 'relative' or 'absolute'", path)
	}

	if hasCost {
		if node.Cost < 0 {
			return fmt.Errorf("%s: cost cannot be negative", path)
		}
		if node.QuantitySet && node.Quantity <= 0 {
			return fmt.Errorf("%s: quantity must be positive", path)
		}
		if node.Currency != "" && !isValidCurrencyCode(node.Currency) {
			return fmt.Errorf("%s: currency '%s' is not valid", path, node.Currency)
		}
		if node.Schedule != nil {
			if err := l.validateSchedule(path, node.Schedule); err != nil {
				return err
			}
		}
		if node.Payment != nil {
			if err := l.validatePayment(path, node.Payment); err != nil {
				return err
			}
		}
	}

	// Validate children recursively
	for childID, child := range node.Children {
		if err := l.validatePurchaseNode(path+"."+childID, &child); err != nil {
			return err
		}
	}

	return nil
}

func (l *Loader) validatePayment(path string, p *Payment) error {
	validMethods := map[string]bool{"cash": true, "installments": true, "financing_price": true, "financing_sac": true}
	if !validMethods[p.Method] {
		return fmt.Errorf("%s.payment.method '%s' is invalid (must be 'cash', 'installments', 'financing_price', or 'financing_sac')", path, p.Method)
	}
	if p.Method == "installments" || p.Method == "financing_price" || p.Method == "financing_sac" {
		if p.Count <= 0 {
			return fmt.Errorf("%s.payment.count must be positive for %s", path, p.Method)
		}
	}
	if p.Method == "financing_price" || p.Method == "financing_sac" {
		if p.Rate <= 0 {
			return fmt.Errorf("%s.payment.rate must be positive for %s", path, p.Method)
		}
	}
	if p.DownPayment < 0 {
		return fmt.Errorf("%s.payment.down_payment cannot be negative", path)
	}
	if p.StartMonth != "" && !isValidYYYYMM(p.StartMonth) {
		return fmt.Errorf("%s.payment.start_month '%s' must be in YYYY-MM format", path, p.StartMonth)
	}
	return nil
}

func (l *Loader) validateDebts(cfg *Config) error {
	for id, debt := range cfg.Debts {
		if debt.Label == "" {
			return fmt.Errorf("debt '%s': label is required", id)
		}

		if debt.Principal <= 0 {
			return fmt.Errorf("debt '%s': principal must be positive", id)
		}

		if debt.Currency != "" && !isValidCurrencyCode(debt.Currency) {
			return fmt.Errorf("debt '%s': currency is not valid", id)
		}

		if debt.Account == "" {
			return fmt.Errorf("debt '%s': account is required", id)
		}

		if debt.Interest != nil {
			if debt.Interest.Rate < 0 {
				return fmt.Errorf("debt '%s': interest rate cannot be negative", id)
			}
			if debt.Interest.Period != "year" && debt.Interest.Period != "month" {
				return fmt.Errorf("debt '%s': interest period must be 'year' or 'month'", id)
			}
		}

		if err := l.validateSchedule("debt."+id+".repayment", &debt.Repayment.Schedule); err != nil {
			return err
		}
	}
	return nil
}

func (l *Loader) validateForcedInvestments(cfg *Config) error {
	if err := l.validateFrequency("forced_investments.frequency", &cfg.ForcedInvestments.Frequency); err != nil {
		return err
	}

	if cfg.ForcedInvestments.Amount.Mode == "" {
		return fmt.Errorf("forced_investments.amount.mode is required")
	}

	if cfg.ForcedInvestments.Amount.Mode != "percent_of" && cfg.ForcedInvestments.Amount.Mode != "fixed" {
		return fmt.Errorf("forced_investments.amount.mode must be 'percent_of' or 'fixed'")
	}

	if cfg.ForcedInvestments.Amount.Value <= 0 {
		return fmt.Errorf("forced_investments.amount.value must be positive")
	}

	return nil
}

func (l *Loader) validatePlugins(cfg *Config) error {
	for i, plugin := range cfg.Plugins {
		if plugin.ID == "" {
			return fmt.Errorf("plugin %d: id is required", i)
		}

		if plugin.Command == "" {
			return fmt.Errorf("plugin %s: command is required", plugin.ID)
		}

		// Note: We don't validate that the command path exists to allow
		// for flexible development/testing environments. The plugin system
		// will handle runtime errors if the command is not found.

		if len(plugin.Capabilities) == 0 {
			return fmt.Errorf("plugin %s: at least one capability is required", plugin.ID)
		}

		validCapabilities := map[string]bool{"fx_rates": true, "i18n": true, "storage": true, "tax_calculation": true}
		for _, cap := range plugin.Capabilities {
			if !validCapabilities[cap] {
				return fmt.Errorf("plugin %s: capability '%s' is unknown", plugin.ID, cap)
			}
		}
	}
	return nil
}

func (l *Loader) validateSchedule(path string, schedule *Schedule) error {
	if schedule.EveryText != "" {
		return fmt.Errorf("%s.every '%s' is invalid (expected duration like '6 months')", path, schedule.EveryText)
	}

	if schedule.Kind == "" {
		return fmt.Errorf("%s.kind is required", path)
	}

	if schedule.Kind != "recurring" && schedule.Kind != "once" && schedule.Kind != "parcelado" {
		return fmt.Errorf("%s.kind '%s' is invalid (must be 'recurring', 'once', or 'parcelado')", path, schedule.Kind)
	}

	// Validate pattern
	if schedule.Pattern != "" {
		validPatterns := map[string]bool{"bimonthly": true, "quarterly": true, "semiannually": true}
		if !validPatterns[schedule.Pattern] {
			return fmt.Errorf("%s.pattern '%s' is invalid (must be 'bimonthly', 'quarterly', or 'semiannually')", path, schedule.Pattern)
		}
		if schedule.Frequency != nil {
			return fmt.Errorf("%s: cannot specify both pattern and frequency", path)
		}
	}

	if schedule.Kind == "recurring" && schedule.Frequency == nil && schedule.Pattern == "" {
		return fmt.Errorf("%s: frequency or pattern is required for recurring schedules", path)
	}

	if schedule.Frequency != nil {
		if err := l.validateFrequency(path, schedule.Frequency); err != nil {
			return err
		}

		// For non-monthly recurring schedules, start_month is required
		// because we need to know when the first occurrence happens
		if schedule.Frequency.Every != 1 || schedule.Frequency.Unit != "month" {
			if schedule.StartMonth == "" {
				return fmt.Errorf("%s: start_month is required for non-monthly recurring schedules (every %d %s)", path, schedule.Frequency.Every, schedule.Frequency.Unit)
			}
		}
	}

	// Pattern-based schedules are always non-monthly, so start_month is required
	if schedule.Pattern != "" && schedule.StartMonth == "" {
		return fmt.Errorf("%s: start_month is required for pattern-based schedules (pattern: %s)", path, schedule.Pattern)
	}

	if schedule.StartMonth != "" && !isDecorator(schedule.StartMonth) && !isValidYYYYMM(schedule.StartMonth) {
		return fmt.Errorf("%s.start_month '%s' must be in YYYY-MM format or a valid decorator like @now", path, schedule.StartMonth)
	}

	if schedule.EndMonth != "" && !isDecorator(schedule.EndMonth) && !isValidYYYYMM(schedule.EndMonth) {
		return fmt.Errorf("%s.end_month '%s' must be in YYYY-MM format or a valid decorator like @now", path, schedule.EndMonth)
	}

	if schedule.Count < 0 {
		return fmt.Errorf("%s.count cannot be negative", path)
	}

	if schedule.TriggeredBy != nil {
		if schedule.TriggeredBy.Event == "" {
			return fmt.Errorf("%s.triggered_by.event is required", path)
		}
	}

	return nil
}

func (l *Loader) validateFrequency(path string, freq *Frequency) error {
	if freq.Unit == "" {
		return fmt.Errorf("%s.unit is required", path)
	}

	if freq.Unit != "month" && freq.Unit != "year" && freq.Unit != "week" {
		return fmt.Errorf("%s.unit '%s' is invalid (must be 'month', 'year', or 'week')", path, freq.Unit)
	}

	if freq.Every <= 0 {
		return fmt.Errorf("%s.every must be positive", path)
	}

	return nil
}

func (l *Loader) validateReferences(cfg *Config) error {
	accountIDs := make(map[string]bool)
	eventIDs := make(map[string]bool)
	incomeIDs := make(map[string]bool)

	// Collect all valid IDs
	for id := range cfg.Accounts {
		accountIDs[id] = true
	}
	for id := range cfg.Events {
		eventIDs[id] = true
	}
	for id := range cfg.Income {
		incomeIDs[id] = true
	}

	// Check income references
	for id, income := range cfg.Income {
		if income.Account != "" && !accountIDs[income.Account] {
			return fmt.Errorf("income '%s': references unknown account '%s'", id, income.Account)
		}
	}

	// Check expense references
	for _, expenses := range cfg.Expenses {
		if err := l.validateExpenseReferences(&expenses, accountIDs, eventIDs); err != nil {
			return err
		}
	}

	// Check purchase references
	for _, purchases := range cfg.Purchases.Items {
		if err := l.validatePurchaseReferences(&purchases, accountIDs, eventIDs); err != nil {
			return err
		}
	}

	// Check debt references
	for id, debt := range cfg.Debts {
		if !accountIDs[debt.Account] {
			return fmt.Errorf("debt '%s': references unknown account '%s'", id, debt.Account)
		}
	}

	// Check event trigger references in schedules
	if err := l.validateEventTriggers(cfg, eventIDs); err != nil {
		return err
	}

	return nil
}

func (l *Loader) validateExpenseReferences(node *ExpenseNode, accountIDs, eventIDs map[string]bool) error {
	if node.Account != "" && !accountIDs[node.Account] {
		return fmt.Errorf("expense: references unknown account '%s'", node.Account)
	}

	if node.TriggeredBy != "" && !eventIDs[node.TriggeredBy] {
		return fmt.Errorf("expense: starts_after references unknown event '%s'", node.TriggeredBy)
	}

	for _, child := range node.Children {
		if err := l.validateExpenseReferences(&child, accountIDs, eventIDs); err != nil {
			return err
		}
	}

	return nil
}

func (l *Loader) validatePurchaseReferences(node *PurchaseNode, accountIDs, eventIDs map[string]bool) error {
	if node.Account != "" && !accountIDs[node.Account] {
		return fmt.Errorf("purchase: references unknown account '%s'", node.Account)
	}

	if node.TriggeredBy != "" && !eventIDs[node.TriggeredBy] {
		return fmt.Errorf("purchase: starts_after references unknown event '%s'", node.TriggeredBy)
	}

	for _, child := range node.Children {
		if err := l.validatePurchaseReferences(&child, accountIDs, eventIDs); err != nil {
			return err
		}
	}

	return nil
}

func (l *Loader) validateEventTriggers(cfg *Config, eventIDs map[string]bool) error {
	// Check income schedule triggers
	for id, income := range cfg.Income {
		if income.Schedule != nil && income.Schedule.TriggeredBy != nil {
			if !eventIDs[income.Schedule.TriggeredBy.Event] {
				return fmt.Errorf("income '%s': triggered_by references unknown event '%s'", id, income.Schedule.TriggeredBy.Event)
			}
		}
	}

	// Check expense triggers
	for id, expenses := range cfg.Expenses {
		if err := l.validateExpenseTriggers(&expenses, eventIDs, "expenses."+id); err != nil {
			return err
		}
	}

	// Check purchase triggers
	for id, purchases := range cfg.Purchases.Items {
		if err := l.validatePurchaseTriggers(&purchases, eventIDs, "purchases."+id); err != nil {
			return err
		}
	}

	return nil
}

func (l *Loader) validateExpenseTriggers(node *ExpenseNode, eventIDs map[string]bool, path string) error {
	if node.Schedule != nil && node.Schedule.TriggeredBy != nil {
		if !eventIDs[node.Schedule.TriggeredBy.Event] {
			return fmt.Errorf("%s: triggered_by references unknown event '%s'", path, node.Schedule.TriggeredBy.Event)
		}
	}

	for childID, child := range node.Children {
		if err := l.validateExpenseTriggers(&child, eventIDs, path+"."+childID); err != nil {
			return err
		}
	}

	return nil
}

func (l *Loader) validatePurchaseTriggers(node *PurchaseNode, eventIDs map[string]bool, path string) error {
	if node.Schedule != nil && node.Schedule.TriggeredBy != nil {
		if !eventIDs[node.Schedule.TriggeredBy.Event] {
			return fmt.Errorf("%s: triggered_by references unknown event '%s'", path, node.Schedule.TriggeredBy.Event)
		}
	}

	for childID, child := range node.Children {
		if err := l.validatePurchaseTriggers(&child, eventIDs, path+"."+childID); err != nil {
			return err
		}
	}

	return nil
}

// Helper functions

// isValidYYYYMM checks if a string is in YYYY-MM format
func isValidYYYYMM(s string) bool {
	pattern := `^\d{4}-\d{2}$`
	re := regexp.MustCompile(pattern)
	return re.MatchString(s)
}

// isDecorator checks if a string is a valid decorator like @now, !now, or @now()
func isDecorator(s string) bool {
	return s == "@now" || s == "!now" || s == "@now()"
}

// isValidCurrencyCode checks if a string is a valid ISO 4217 currency code
func isValidCurrencyCode(code string) bool {
	// ISO 4217 codes are 3 uppercase letters
	if len(code) != 3 {
		return false
	}
	for _, c := range code {
		if c < 'A' || c > 'Z' {
			return false
		}
	}
	return true
}

// isValidLocale checks if a string is a valid BCP47 locale code (simplified)
func isValidLocale(locale string) bool {
	// Simple validation: language-region format (e.g., "en-US", "pt-BR")
	parts := strings.Split(locale, "-")
	if len(parts) < 1 || len(parts) > 2 {
		return false
	}

	// Language part (2-3 lowercase letters)
	langPattern := `^[a-z]{2,3}$`
	langRe := regexp.MustCompile(langPattern)
	if !langRe.MatchString(parts[0]) {
		return false
	}

	// Region part if present (2 uppercase letters)
	if len(parts) == 2 {
		regionPattern := `^[A-Z]{2}$`
		regionRe := regexp.MustCompile(regionPattern)
		if !regionRe.MatchString(parts[1]) {
			return false
		}
	}

	return true
}

// normalize handles config aliases and merges (frequency->schedule, starts->start_month, etc)
// replaceDecorators replaces decorator syntax like @now with actual values
// @now is replaced with the config's start_month
func (l *Loader) replaceDecorators(cfg *Config) {
	if cfg.General.StartMonth == "" {
		return // Can't replace @now without a start month
	}

	replaceDecoratorInExpenses(cfg.Expenses, cfg.General.StartMonth)
	replaceDecoratorInPurchases(cfg.Purchases.Items, cfg.General.StartMonth)
	replaceDecoratorInIncome(cfg.Income, cfg.General.StartMonth)

	// Handle debts
	for id, debt := range cfg.Debts {
		replaceDecoratorInSchedule(&debt.Repayment.Schedule, cfg.General.StartMonth)
		cfg.Debts[id] = debt
	}

	// Handle forced investments
	if cfg.ForcedInvestments != nil && cfg.ForcedInvestments.Trigger != nil &&
		cfg.ForcedInvestments.Trigger.TargetAccount == "@now" {
		cfg.ForcedInvestments.Trigger.TargetAccount = cfg.General.StartMonth
	}
}

// replaceDecoratorInExpenses recursively replaces @now in expense schedules
func replaceDecoratorInExpenses(nodes map[string]ExpenseNode, baseMonth string) {
	for key, node := range nodes {
		if node.Schedule != nil {
			replaceDecoratorInSchedule(node.Schedule, baseMonth)
		}
		if len(node.Children) > 0 {
			replaceDecoratorInExpenses(node.Children, baseMonth)
		}
		nodes[key] = node
	}
}

// replaceDecoratorInPurchases recursively replaces @now in purchase schedules
func replaceDecoratorInPurchases(nodes map[string]PurchaseNode, baseMonth string) {
	for key, node := range nodes {
		if node.Schedule != nil {
			replaceDecoratorInSchedule(node.Schedule, baseMonth)
		}
		if len(node.Children) > 0 {
			replaceDecoratorInPurchases(node.Children, baseMonth)
		}
		nodes[key] = node
	}
}

// replaceDecoratorInIncome replaces @now in income schedules
func replaceDecoratorInIncome(incomes map[string]Income, baseMonth string) {
	for key, income := range incomes {
		if income.Schedule != nil {
			replaceDecoratorInSchedule(income.Schedule, baseMonth)
		}
		incomes[key] = income
	}
}

// replaceDecoratorInSchedule replaces @now with the base month in a schedule
func replaceDecoratorInSchedule(sched *Schedule, baseMonth string) {
	if sched.Start == "@now" || sched.Start == "!now" || sched.Start == "@now()" {
		sched.Start = baseMonth
	}
	if sched.StartMonth == "@now" || sched.StartMonth == "!now" || sched.StartMonth == "@now()" {
		sched.StartMonth = baseMonth
	}
	if sched.EndMonth == "@now" || sched.EndMonth == "!now" || sched.EndMonth == "@now()" {
		sched.EndMonth = baseMonth
	}
}

func (l *Loader) normalize(cfg *Config) {
	normalizePurchaseDefaults(&cfg.Purchases)

	// Normalize expenses
	normalizeExpenseNodes(cfg.Expenses)

	// Normalize purchases
	normalizePurchaseNodes(cfg.Purchases.Items)

	// Normalize income
	for id, income := range cfg.Income {
		if income.Schedule != nil {
			normalizeSchedule(income.Schedule)
		}
		cfg.Income[id] = income
	}

	// Normalize debts
	for id, debt := range cfg.Debts {
		normalizeSchedule(&debt.Repayment.Schedule)
		cfg.Debts[id] = debt
	}
}

// normalizeExpenseNodes recursively normalizes expense nodes
func normalizeExpenseNodes(nodes map[string]ExpenseNode) {
	for key, node := range nodes {
		// Merge frequency into schedule
		if node.Frequency != nil && node.Schedule == nil {
			node.Schedule = node.Frequency
			node.Frequency = nil
		}

		// Normalize schedule (flatten frequency format if needed)
		if node.Schedule != nil {
			normalizeSchedule(node.Schedule)
		}

		// Merge starts into schedule.start_month
		start := firstNonEmpty(node.StartsOn, node.Starts)
		if start != "" {
			if node.Schedule == nil {
				node.Schedule = &Schedule{}
			}
			if node.Schedule.StartMonth == "" {
				node.Schedule.StartMonth = start
			}
			if node.Schedule.Kind == "" {
				node.Schedule.Kind = "recurring"
			}
			if node.Schedule.Frequency == nil && node.Schedule.Pattern == "" {
				node.Schedule.Frequency = &Frequency{Unit: "month", Every: 1}
			}
			node.Starts = ""
			node.StartsOn = ""
		}

		if node.StartsAfter != "" {
			node.TriggeredBy = node.StartsAfter
			node.StartsAfter = ""
		}

		// Default quantity to 1 if not set
		if node.Quantity == 0 {
			node.Quantity = 1
		}

		// Recursively normalize children
		if len(node.Children) > 0 {
			for childKey, child := range node.Children {
				if node.TriggeredBy != "" && child.TriggeredBy == "" && child.StartsAfter == "" {
					child.TriggeredBy = node.TriggeredBy
				}
				node.Children[childKey] = child
			}
			normalizeExpenseNodes(node.Children)
		}

		nodes[key] = node
	}
}

// normalizePurchaseNodes recursively normalizes purchase nodes
func normalizePurchaseNodes(nodes map[string]PurchaseNode) {
	for key, node := range nodes {
		// Merge frequency into schedule
		if node.Frequency != nil && node.Schedule == nil {
			node.Schedule = node.Frequency
			node.Frequency = nil
		}

		// Normalize schedule (flatten frequency format if needed)
		if node.Schedule != nil {
			normalizeSchedule(node.Schedule)
		}

		// Merge starts into schedule.start_month
		start := firstNonEmpty(node.StartsOn, node.Starts)
		if start != "" {
			if node.Schedule == nil {
				node.Schedule = &Schedule{}
			}
			if node.Schedule.StartMonth == "" {
				node.Schedule.StartMonth = start
			}
			if node.Schedule.Kind == "" {
				node.Schedule.Kind = "once"
			}
			node.Starts = ""
			node.StartsOn = ""
		}

		if node.StartsAfter != "" {
			node.TriggeredBy = node.StartsAfter
			node.StartsAfter = ""
		}

		if node.Priority != nil && node.PriorityMode != "" {
			node.Priority.Mode = node.PriorityMode
		}

		// Default quantity to 1 if not set
		if node.Quantity == 0 {
			node.Quantity = 1
		}

		// Recursively normalize children
		if len(node.Children) > 0 {
			for childKey, child := range node.Children {
				if node.TriggeredBy != "" && child.TriggeredBy == "" && child.StartsAfter == "" {
					child.TriggeredBy = node.TriggeredBy
				}
				if node.Bundle == "all" && child.Priority != nil {
					// Warning-worthy, but tolerated: priorities inside bundle: all are ignored by the compiler.
					child.Priority = nil
					child.P = nil
				}
				node.Children[childKey] = child
			}
			normalizePurchaseNodes(node.Children)
		}

		nodes[key] = node
	}
}

// normalizeSchedule converts flat frequency format (kind, unit, every) to nested (kind, frequency: {unit, every})
func normalizePurchaseDefaults(section *PurchasesSection) {
	if section.Defaults.Frequency.Kind == "" {
		section.Defaults.Frequency.Kind = "once"
	}
	if section.BaseMonth != "" && section.Defaults.Frequency.StartMonth == "" {
		section.Defaults.Frequency.StartMonth = section.BaseMonth
	}
	if section.Defaults.Priority.Mode == "" {
		section.Defaults.Priority.Mode = firstNonEmpty(section.Defaults.PriorityMode, "relative")
	}
	if section.Defaults.PriorityMode != "" {
		section.Defaults.Priority.Mode = section.Defaults.PriorityMode
	}
	if section.Defaults.PriorityOrder == "" {
		section.Defaults.PriorityOrder = "asc"
	}
	normalizeSchedule(&section.Defaults.Frequency)
}

// normalizeSchedule converts flat frequency format (kind, unit, every) to nested (kind, frequency: {unit, every})
func normalizeSchedule(sched *Schedule) {
	if sched.Start != "" && sched.StartMonth == "" {
		sched.StartMonth = sched.Start
		sched.Start = ""
	}

	if sched.EveryText != "" {
		unit, every, ok := parseDurationString(sched.EveryText)
		if ok {
			if sched.Frequency == nil {
				sched.Frequency = &Frequency{}
			}
			sched.Frequency.Unit = unit
			sched.Frequency.Every = every
			sched.EveryText = ""
			if sched.Kind == "" {
				sched.Kind = "recurring"
			}
		}
	}

	// If unit or every are set at schedule level, create a frequency and move them there
	if sched.Unit != "" || sched.Every != 0 {
		if sched.Frequency == nil {
			sched.Frequency = &Frequency{}
		}
		if sched.Unit != "" {
			sched.Frequency.Unit = sched.Unit
			sched.Unit = ""
		}
		if sched.Every != 0 {
			sched.Frequency.Every = sched.Every
			sched.Every = 0
		}
		if sched.Kind == "" {
			sched.Kind = "recurring"
		}
	}
}

func parseDurationString(raw string) (string, int, bool) {
	parts := strings.Fields(strings.TrimSpace(raw))
	if len(parts) != 2 {
		return "", 0, false
	}
	every, err := strconv.Atoi(parts[0])
	if err != nil || every <= 0 {
		return "", 0, false
	}
	unit := strings.ToLower(parts[1])
	unit = strings.TrimSuffix(unit, "s")
	switch unit {
	case "month", "year", "week":
		return unit, every, true
	default:
		return "", 0, false
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

// LoadFile is a convenience function that loads a config from a file path
func LoadFile(path string) (*Config, error) {
	loader := NewLoader()
	ctx := context.Background()
	return loader.Load(ctx, path)
}

// FormatYAML takes a Config and returns it as formatted YAML bytes
func FormatYAML(cfg *Config) ([]byte, error) {
	return yaml.Marshal(cfg)
}
