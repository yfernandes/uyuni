package domain

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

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

// flattenExpenses recursively flattens the expense tree into a list of cashflows
func (c *Compiler) flattenExpenses(cfg *config.Config, expenses map[string]config.ExpenseNode, parentPath []string, quantityMultiplier int) ([]*Cashflow, error) {
	var cashflows []*Cashflow

	for key, node := range expenses {
		currentPath := append(parentPath, key)
		
		// Calculate effective quantity for this node
		nodeQty := node.Quantity
		if nodeQty < 1 {
			nodeQty = 1
		}
		effectiveQty := quantityMultiplier * nodeQty

		hasChildren := len(node.Children) > 0
		hasCost := node.Cost != 0

		if !hasChildren && !hasCost {
			return nil, fmt.Errorf("expense '%s' must have either children or cost", strings.Join(currentPath, "."))
		}

		if hasChildren {
			children, err := c.flattenExpenses(cfg, node.Children, currentPath, effectiveQty)
			if err != nil {
				return nil, err
			}
			cashflows = append(cashflows, children...)
		}

		if hasCost {
			if node.Cost <= 0 {
				return nil, fmt.Errorf("expense '%s' cost must be positive", strings.Join(currentPath, "."))
			}

			account, err := resolveAccount(cfg, node.Account)
			if err != nil {
				return nil, err
			}

			schedule, err := compileExpenseSchedule(cfg, node.Schedule, node.TriggeredBy)
			if err != nil {
				return nil, err
			}

			amount := node.Cost * float64(effectiveQty)
			currency := ""
			if node.Currency != "" && node.Currency != cfg.General.BaseCurrency {
				currency = node.Currency
			}

			cashflows = append(cashflows, &Cashflow{
				ID:             strings.Join(currentPath, "."),
				Label:          firstNonEmpty(node.Label, key),
				Kind:           CashflowKindExpense,
				Amount:         amount,
				Account:        account,
				CategoryPath:   append([]string(nil), currentPath...),
				Schedule:       schedule,
				Metadata:       node.Meta,
				Currency:       currency,
				OriginalAmount: amount,
			})
		}
	}

	return cashflows, nil
}

// flattenPurchases recursively flattens the purchase tree and computes effective priorities
func (c *Compiler) flattenPurchases(cfg *config.Config, purchases map[string]config.PurchaseNode, defaults config.PurchaseDefaults, parentPath []string, parentPriority int, quantityMultiplier int) ([]*Purchase, []*Cashflow, error) {
	var result []*Purchase
	var cashflows []*Cashflow

	for key, node := range purchases {
		// Skip the defaults key - it's not a purchase item
		if key == "defaults" {
			continue
		}

		// Build the category path for this node
		currentPath := append(parentPath, key)

		// Calculate effective quantity
		nodeQty := node.Quantity
		if nodeQty < 1 {
			nodeQty = 1
		}
		effectiveQty := quantityMultiplier * nodeQty

		// Determine the node's priority
		var nodePriority *config.Priority

		// Priority resolution order:
		// 1. Check for $P (shorthand for relative priority)
		if node.P != nil {
			nodePriority = &config.Priority{
				Level: *node.P,
				Mode:  "relative",
			}
		} else if node.Priority != nil {
			// 2. Use explicit Priority field
			nodePriority = node.Priority
		} else if defaults.Priority.Mode != "" {
			// 3. Use default priority if set
			// Use a copy to avoid modifying the default
			p := defaults.Priority
			nodePriority = &p
		} else {
			// 4. Default: inherit parent priority (relative 0)
			nodePriority = &config.Priority{
				Level: 0,
				Mode:  "relative",
			}
		}

		// Compute effective priority
		var effectivePriority int
		if nodePriority.Mode == "absolute" {
			// Absolute priority ignores parent
			effectivePriority = nodePriority.Level
		} else {
			// Relative priority: add to parent
			effectivePriority = parentPriority + nodePriority.Level
		}

		// Apply default schedule if missing
		schedule := node.Schedule
		if schedule == nil {
			schedule = node.Frequency // Alias
		}
		if schedule == nil && defaults.Frequency.Kind != "" {
			// Use default frequency
			// Copy to avoid modification
			s := defaults.Frequency
			schedule = &s
		}

		// If the node has children, recurse
		if len(node.Children) > 0 {
			childPurchases, childCashflows, err := c.flattenPurchases(cfg, node.Children, defaults, currentPath, effectivePriority, effectiveQty)
			if err != nil {
				return nil, nil, err
			}
			result = append(result, childPurchases...)
			cashflows = append(cashflows, childCashflows...)
		}

		// If the node has a cost, it's a purchase item (not just a category)
		if node.Cost > 0 {
			totalCost := node.Cost * float64(effectiveQty)
			purchaseID := strings.Join(currentPath, ".")

			// If payment is specified, expand to cashflows instead of purchase
			if node.Payment != nil {
				expanded, err := c.expandPurchasePayment(cfg, purchaseID, firstNonEmpty(node.Label, key), totalCost, node.Account, node.Payment, node.Meta)
				if err != nil {
					return nil, nil, fmt.Errorf("purchase item %q: %w", purchaseID, err)
				}
				cashflows = append(cashflows, expanded...)
			} else {
				compiledSchedule, err := compileSchedule(cfg, schedule)
				if err != nil {
					return nil, nil, fmt.Errorf("purchase item %q: invalid schedule: %w", purchaseID, err)
				}

				result = append(result, &Purchase{
					ID:                "purchases." + purchaseID,
					Label:             key,
					Cost:              totalCost,
					Account:           node.Account,
					CategoryPath:      currentPath,
					EffectivePriority: effectivePriority,
					Schedule:          compiledSchedule,
					Metadata:          node.Meta,
				})
			}
		}

		// Validate that node has either cost or children
		if node.Cost == 0 && len(node.Children) == 0 {
			return nil, nil, fmt.Errorf("purchase item %q has neither cost nor children", strings.Join(currentPath, "."))
		}
	}

	return result, cashflows, nil
}

func (c *Compiler) expandPurchasePayment(cfg *config.Config, id string, label string, cost float64, account string, payment *config.Payment, meta map[string]interface{}) ([]*Cashflow, error) {
	resolvedAccount, err := resolveAccount(cfg, account)
	if err != nil {
		return nil, err
	}

	startMonth := cfg.General.StartMonth
	if payment.StartMonth != "" {
		startMonth = payment.StartMonth
	}
	start, err := parseMonth(startMonth)
	if err != nil {
		return nil, err
	}

	var result []*Cashflow
	principal := cost

	if payment.DownPayment > 0 {
		principal = cost - payment.DownPayment
		result = append(result, &Cashflow{
			ID:           id + ".down_payment",
			Label:        label + " (down payment)",
			Kind:         CashflowKindExpense,
			Amount:       payment.DownPayment,
			Account:      resolvedAccount,
			CategoryPath: []string{id, "down_payment"},
			Schedule:     RecurrenceSchedule{Kind: ScheduleKindOnce, StartMonth: start},
			Metadata:     meta,
		})
	}

	switch payment.Method {
	case "cash":
		result = append(result, &Cashflow{
			ID:           id + ".payment",
			Label:        label + " (cash)",
			Kind:         CashflowKindExpense,
			Amount:       principal,
			Account:      resolvedAccount,
			CategoryPath: []string{id, "payment"},
			Schedule:     RecurrenceSchedule{Kind: ScheduleKindOnce, StartMonth: start},
			Metadata:     meta,
		})
	case "installments":
		amt := installmentAmount(principal, payment.Count)
		result = append(result, &Cashflow{
			ID:           id + ".installments",
			Label:        label + " (installments)",
			Kind:         CashflowKindExpense,
			Amount:       amt,
			Account:      resolvedAccount,
			CategoryPath: []string{id, "installments"},
			Schedule: RecurrenceSchedule{
				Kind:       ScheduleKindParcelado,
				Frequency:  &Frequency{Unit: FrequencyUnitMonth, Every: 1},
				StartMonth: start,
				Count:      payment.Count,
			},
			Metadata: meta,
		})
	case "financing_price":
		pmt := pricePayment(principal, payment.Rate, payment.Count)
		result = append(result, &Cashflow{
			ID:           id + ".financing",
			Label:        label + " (financing PRICE)",
			Kind:         CashflowKindExpense,
			Amount:       math.Round(pmt*100) / 100,
			Account:      resolvedAccount,
			CategoryPath: []string{id, "financing"},
			Schedule: RecurrenceSchedule{
				Kind:       ScheduleKindParcelado,
				Frequency:  &Frequency{Unit: FrequencyUnitMonth, Every: 1},
				StartMonth: start,
				Count:      payment.Count,
			},
			Metadata: meta,
		})
	case "financing_sac":
		payments := sacPayments(principal, payment.Rate, payment.Count)
		for i, pmt := range payments {
			monthOffset := start.AddDate(0, i, 0)
			result = append(result, &Cashflow{
				ID:           fmt.Sprintf("%s.sac.%d", id, i+1),
				Label:        fmt.Sprintf("%s (SAC %d/%d)", label, i+1, payment.Count),
				Kind:         CashflowKindExpense,
				Amount:       math.Round(pmt*100) / 100,
				Account:      resolvedAccount,
				CategoryPath: []string{id, "sac"},
				Schedule:     RecurrenceSchedule{Kind: ScheduleKindOnce, StartMonth: monthOffset},
				Metadata:     meta,
			})
		}
	}

	return result, nil
}

// parseMonth converts "YYYY-MM" string to time.Time (first day of month)
func parseMonth(s string) (time.Time, error) {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid month format '%s': %w", s, err)
	}

	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

// resolveEventMonth resolves an event reference to its month
func (c *Compiler) resolveEventMonth(cfg *config.Config, eventID string) (time.Time, error) {
	event, ok := cfg.Events[eventID]
	if !ok {
		return time.Time{}, fmt.Errorf("event not found: %s", eventID)
	}
	return parseMonth(event.Month)
}

func compileExpenseSchedule(cfg *config.Config, schedule *config.Schedule, triggeredBy string) (RecurrenceSchedule, error) {
	compiled, err := compileSchedule(cfg, schedule)
	if err != nil {
		return RecurrenceSchedule{}, err
	}

	if triggeredBy != "" {
		compiled.TriggeredBy = &triggeredBy
	}

	return compiled, nil
}

func compileSchedule(cfg *config.Config, schedule *config.Schedule) (RecurrenceSchedule, error) {
	if cfg == nil {
		return RecurrenceSchedule{}, fmt.Errorf("config is required to compile schedule")
	}

	// Default monthly recurring schedule when none provided
	if schedule == nil {
		return defaultRecurringSchedule(cfg)
	}

	compiled := RecurrenceSchedule{Count: schedule.Count}

	switch schedule.Kind {
	case "recurring":
		compiled.Kind = ScheduleKindRecurring
	case "once":
		compiled.Kind = ScheduleKindOnce
	case "parcelado":
		compiled.Kind = ScheduleKindParcelado
	default:
		return RecurrenceSchedule{}, fmt.Errorf("unsupported schedule kind '%s'", schedule.Kind)
	}

	// Resolve pattern to frequency
	if schedule.Pattern != "" {
		compiled.Frequency = resolvePattern(schedule.Pattern)
	} else if schedule.Frequency != nil {
		if schedule.Frequency.Every <= 0 {
			return RecurrenceSchedule{}, fmt.Errorf("schedule frequency.every must be positive")
		}

		freq := Frequency{Every: schedule.Frequency.Every}
		switch strings.ToLower(schedule.Frequency.Unit) {
		case "month":
			freq.Unit = FrequencyUnitMonth
		case "year":
			freq.Unit = FrequencyUnitYear
		default:
			return RecurrenceSchedule{}, fmt.Errorf("unsupported frequency unit '%s'", schedule.Frequency.Unit)
		}
		compiled.Frequency = &freq
	}

	if schedule.StartMonth != "" {
		start, err := parseMonth(schedule.StartMonth)
		if err != nil {
			return RecurrenceSchedule{}, err
		}
		compiled.StartMonth = start
	}

	if schedule.EndMonth != "" {
		end, err := parseMonth(schedule.EndMonth)
		if err != nil {
			return RecurrenceSchedule{}, err
		}
		compiled.EndMonth = &end
	}

	if schedule.TriggeredBy != nil {
		compiled.OffsetMonths = schedule.TriggeredBy.OffsetMonths
		trigger := schedule.TriggeredBy.Event
		compiled.TriggeredBy = &trigger
	}

	if compiled.Kind == ScheduleKindRecurring && compiled.Frequency == nil {
		compiled.Frequency = &Frequency{
			Unit:  FrequencyUnitMonth,
			Every: 1,
		}
	}

	if compiled.StartMonth.IsZero() {
		start, err := parseMonth(cfg.General.StartMonth)
		if err != nil {
			return RecurrenceSchedule{}, err
		}
		compiled.StartMonth = start
	}

	return compiled, nil
}

func resolvePattern(pattern string) *Frequency {
	switch pattern {
	case "bimonthly":
		return &Frequency{Unit: FrequencyUnitMonth, Every: 2}
	case "quarterly":
		return &Frequency{Unit: FrequencyUnitMonth, Every: 3}
	case "semiannually":
		return &Frequency{Unit: FrequencyUnitMonth, Every: 6}
	default:
		return nil
	}
}

func defaultRecurringSchedule(cfg *config.Config) (RecurrenceSchedule, error) {
	start, err := parseMonth(cfg.General.StartMonth)
	if err != nil {
		return RecurrenceSchedule{}, err
	}

	return RecurrenceSchedule{
		Kind: ScheduleKindRecurring,
		Frequency: &Frequency{
			Unit:  FrequencyUnitMonth,
			Every: 1,
		},
		StartMonth: start,
	}, nil
}

func resolveAccount(cfg *config.Config, explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}

	if cfg == nil || len(cfg.Accounts) == 0 {
		return "", fmt.Errorf("no accounts configured")
	}

	accountIDs := make([]string, 0, len(cfg.Accounts))
	for id := range cfg.Accounts {
		accountIDs = append(accountIDs, id)
	}
	sort.Strings(accountIDs)

	// Pick deterministic first account
	return accountIDs[0], nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// compileAccounts converts config accounts to domain accounts
func (c *Compiler) compileAccounts(cfg *config.Config) (map[string]*Account, error) {
	if len(cfg.Accounts) == 0 {
		return nil, fmt.Errorf("at least one account is required")
	}

	accounts := make(map[string]*Account, len(cfg.Accounts))
	for id, acc := range cfg.Accounts {
		// Determine account type
		var accType AccountType
		switch acc.Type {
		case "checking":
			accType = AccountTypeChecking
		case "savings":
			accType = AccountTypeSavings
		case "investment":
			accType = AccountTypeInvestment
		case "cash":
			accType = AccountTypeCash
		case "credit":
			accType = AccountTypeCredit
		default:
			return nil, fmt.Errorf("account '%s' has invalid type '%s'", id, acc.Type)
		}

		// Determine currency (default to base currency)
		currency := acc.Currency
		if currency == "" {
			currency = cfg.General.BaseCurrency
		}

		accounts[id] = &Account{
			ID:           id,
			Label:        firstNonEmpty(acc.Label, id),
			Type:         accType,
			Currency:     currency,
			StartBalance: acc.StartBalance,
			Metadata:     acc.Meta,
		}
	}

	return accounts, nil
}

// compileEvents converts config events to domain events
func (c *Compiler) compileEvents(cfg *config.Config) (map[string]*Event, error) {
	if len(cfg.Events) == 0 {
		return make(map[string]*Event), nil // Empty map is valid
	}

	events := make(map[string]*Event, len(cfg.Events))
	for id, evt := range cfg.Events {
		month, err := parseMonth(evt.Month)
		if err != nil {
			return nil, fmt.Errorf("event '%s' has invalid month: %w", id, err)
		}

		events[id] = &Event{
			ID:    id,
			Label: firstNonEmpty(evt.Label, id),
			Month: month,
			Tags:  evt.Tags,
		}
	}

	return events, nil
}

// compileIncome converts config income to domain cashflows (two-pass: base then derived)
func (c *Compiler) compileIncome(cfg *config.Config) ([]*Cashflow, error) {
	if len(cfg.Income) == 0 {
		return nil, nil
	}

	var cashflows []*Cashflow
	baseAmounts := make(map[string]float64)

	// Pass 1: base income
	for id, inc := range cfg.Income {
		if inc.Kind == "derived" {
			continue
		}

		account, err := resolveAccount(cfg, inc.Account)
		if err != nil {
			return nil, fmt.Errorf("income '%s': %w", id, err)
		}
		schedule, err := compileSchedule(cfg, inc.Schedule)
		if err != nil {
			return nil, fmt.Errorf("income '%s': %w", id, err)
		}
		if inc.Amount < 0 {
			return nil, fmt.Errorf("income '%s' amount must be positive", id)
		}

		baseAmounts[id] = inc.Amount

		currency := ""
		if inc.Currency != "" && inc.Currency != cfg.General.BaseCurrency {
			currency = inc.Currency
		}

		cashflows = append(cashflows, &Cashflow{
			ID:             "income." + id,
			Label:          firstNonEmpty(inc.Label, id),
			Kind:           CashflowKindIncome,
			Amount:         inc.Amount,
			Account:        account,
			CategoryPath:   []string{"income", id},
			Schedule:       schedule,
			Metadata:       inc.Meta,
			Currency:       currency,
			OriginalAmount: inc.Amount,
			Tax:            compileTaxConfig(inc.Tax),
		})
	}

	// Pass 2: derived income
	for id, inc := range cfg.Income {
		if inc.Kind != "derived" {
			continue
		}

		amount, err := evaluateFormula(inc.Formula, baseAmounts)
		if err != nil {
			return nil, fmt.Errorf("income '%s': %w", id, err)
		}
		account, err := resolveAccount(cfg, inc.Account)
		if err != nil {
			return nil, fmt.Errorf("income '%s': %w", id, err)
		}
		schedule, err := compileSchedule(cfg, inc.Schedule)
		if err != nil {
			return nil, fmt.Errorf("income '%s': %w", id, err)
		}

		currency := ""
		if inc.Currency != "" && inc.Currency != cfg.General.BaseCurrency {
			currency = inc.Currency
		}

		cashflows = append(cashflows, &Cashflow{
			ID:             "income." + id,
			Label:          firstNonEmpty(inc.Label, id),
			Kind:           CashflowKindIncome,
			Amount:         amount,
			Account:        account,
			CategoryPath:   []string{"income", id},
			Schedule:       schedule,
			Metadata:       inc.Meta,
			Currency:       currency,
			OriginalAmount: amount,
			Tax:            compileTaxConfig(inc.Tax),
		})
	}

	return cashflows, nil
}

func compileTaxConfig(tax *config.TaxConfig) *CompiledTaxConfig {
	if tax == nil {
		return nil
	}
	compiled := &CompiledTaxConfig{
		Mode:   TaxMode(tax.Mode),
		Params: tax.Params,
	}
	if tax.Mode == "plugin" {
		compiled.PluginID = tax.Plugin
		return compiled
	}
	// simple mode: normalise percent shorthand into single-element deductions list
	if tax.Percent != 0 {
		compiled.Deductions = []CompiledTaxDeduction{{Label: "Tax", Percent: tax.Percent}}
	} else {
		for _, d := range tax.Deductions {
			compiled.Deductions = append(compiled.Deductions, CompiledTaxDeduction{
				Label:   d.Label,
				Percent: d.Percent,
			})
		}
	}
	return compiled
}

func evaluateFormula(formula *config.Formula, baseAmounts map[string]float64) (float64, error) {
	if formula == nil {
		return 0, fmt.Errorf("formula is required for derived income")
	}
	switch formula.Type {
	case "sum":
		var total float64
		for _, input := range formula.Inputs {
			amt, ok := baseAmounts[input]
			if !ok {
				return 0, fmt.Errorf("formula input '%s' not found in base income", input)
			}
			total += amt
		}
		return total, nil
	case "percent_of":
		if len(formula.Inputs) != 1 {
			return 0, fmt.Errorf("percent_of formula requires exactly 1 input")
		}
		amt, ok := baseAmounts[formula.Inputs[0]]
		if !ok {
			return 0, fmt.Errorf("formula input '%s' not found in base income", formula.Inputs[0])
		}
		return amt * formula.Rate / 100, nil
	default:
		return 0, fmt.Errorf("unsupported formula type '%s'", formula.Type)
	}
}

// compileDebts converts config debts to domain cashflows
func (c *Compiler) compileDebts(cfg *config.Config) ([]*Cashflow, error) {
	if len(cfg.Debts) == 0 {
		return nil, nil // No debts is valid
	}

	var cashflows []*Cashflow
	for id, debt := range cfg.Debts {
		// Compile repayment schedule
		schedule, err := compileSchedule(cfg, &debt.Repayment.Schedule)
		if err != nil {
			return nil, fmt.Errorf("debt '%s': %w", id, err)
		}

		// For MVP, only support fixed repayment amounts
		if debt.Repayment.Amount.Mode != "fixed" {
			return nil, fmt.Errorf("debt '%s': only 'fixed' repayment mode is supported in MVP (got '%s')", id, debt.Repayment.Amount.Mode)
		}

		// Debt payments are negative (money going out)
		amount := debt.Repayment.Amount.Value
		if amount <= 0 {
			return nil, fmt.Errorf("debt '%s' repayment amount must be positive", id)
		}

		var interestRate float64
		var interestPeriod string
		if debt.Interest != nil {
			interestRate = debt.Interest.Rate
			interestPeriod = debt.Interest.Period
		}

		cashflows = append(cashflows, &Cashflow{
			ID:             "debts." + id,
			Label:          firstNonEmpty(debt.Label, id),
			Kind:           CashflowKindDebt,
			Amount:         amount,
			Account:        debt.Account,
			CategoryPath:   []string{"debts", id},
			Schedule:       schedule,
			Metadata:       debt.Meta,
			Principal:      debt.Principal,
			InterestRate:   interestRate,
			InterestPeriod: interestPeriod,
		})
	}

	return cashflows, nil
}

// compileInvestmentPolicy converts config forced investments to domain investment policy
func (c *Compiler) compileInvestmentPolicy(cfg *config.Config) (*InvestmentPolicy, error) {
	inv := cfg.ForcedInvestments
	if inv == nil || !inv.Enabled {
		return nil, nil
	}

	// Compile frequency
	freq := Frequency{
		Unit:  FrequencyUnit(strings.ToLower(inv.Frequency.Unit)),
		Every: inv.Frequency.Every,
	}

	// Validate frequency unit
	if freq.Unit != FrequencyUnitMonth && freq.Unit != FrequencyUnitYear {
		return nil, fmt.Errorf("forced_investments: unsupported frequency unit '%s'", inv.Frequency.Unit)
	}

	// Compile amount mode
	var amountMode InvestmentAmountMode
	var amountValue float64
	var amountRef string

	switch inv.Amount.Mode {
	case "fixed":
		amountMode = InvestmentAmountModeFixed
		amountValue = inv.Amount.Value
	case "percent_of":
		amountMode = InvestmentAmountModePercentOf
		amountValue = inv.Amount.Value // Value is used for both modes
		amountRef = inv.Amount.PercentOf
	default:
		return nil, fmt.Errorf("forced_investments: unsupported amount mode '%s'", inv.Amount.Mode)
	}

	// Compile trigger (optional)
	var triggerAccount string
	var triggerOp ComparisonOp
	var triggerValue float64
	var targetAccount string

	if inv.Trigger != nil {
		triggerAccount = inv.Trigger.Condition.Account
		triggerValue = inv.Trigger.Condition.Value

		// Parse comparison operator
		switch inv.Trigger.Condition.Op {
		case ">=":
			triggerOp = ComparisonOpGTE
		case "<=":
			triggerOp = ComparisonOpLTE
		case ">":
			triggerOp = ComparisonOpGT
		case "<":
			triggerOp = ComparisonOpLT
		case "==":
			triggerOp = ComparisonOpEQ
		default:
			return nil, fmt.Errorf("forced_investments: unsupported trigger operator '%s'", inv.Trigger.Condition.Op)
		}

		targetAccount = inv.Trigger.TargetAccount
	}

	return &InvestmentPolicy{
		Enabled:        true,
		Frequency:      freq,
		AmountMode:     amountMode,
		AmountValue:    amountValue,
		AmountRef:      amountRef,
		TriggerAccount: triggerAccount,
		TriggerOp:      triggerOp,
		TriggerValue:   triggerValue,
		TargetAccount:  targetAccount,
	}, nil
}
