package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/yfernandes/yamlang/internal/config"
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
	// TODO: Implement compilation
	// 1. Parse and normalize dates (YYYY-MM -> time.Time)
	// 2. Compile accounts
	// 3. Compile events
	// 4. Flatten and compile cashflows (income + expenses + debts)
	// 5. Flatten and compile purchases with effective priorities
	// 6. Compile investment policy
	// 7. Resolve all references (account IDs, event IDs, income refs)
	// 8. Validate no dangling references

	return nil, fmt.Errorf("not implemented")
}

// flattenExpenses recursively flattens the expense tree into a list of cashflows
func (c *Compiler) flattenExpenses(cfg *config.Config, expenses map[string]config.ExpenseNode, parentPath []string) ([]*Cashflow, error) {
	var cashflows []*Cashflow

	for key, node := range expenses {
		currentPath := append(parentPath, key)
		hasChildren := len(node.Children) > 0
		hasCost := node.Cost != 0

		if !hasChildren && !hasCost {
			return nil, fmt.Errorf("expense '%s' must have either children or cost", strings.Join(currentPath, "."))
		}

		if hasChildren {
			children, err := c.flattenExpenses(cfg, node.Children, currentPath)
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

			cashflows = append(cashflows, &Cashflow{
				ID:           strings.Join(currentPath, "."),
				Label:        firstNonEmpty(node.Label, key),
				Kind:         CashflowKindExpense,
				Amount:       node.Cost,
				Account:      account,
				CategoryPath: append([]string(nil), currentPath...),
				Schedule:     schedule,
				Metadata:     node.Meta,
			})
		}
	}

	return cashflows, nil
}

// flattenPurchases recursively flattens the purchase tree and computes effective priorities
func (c *Compiler) flattenPurchases(purchases map[string]config.PurchaseNode, defaults config.PurchaseDefaults, parentPath []string, parentPriority int) ([]*Purchase, error) {
	var result []*Purchase

	for key, node := range purchases {
		// Skip the defaults key - it's not a purchase item
		if key == "defaults" {
			continue
		}

		// Build the category path for this node
		currentPath := append(parentPath, key)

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
		} else {
			// 3. Default: inherit parent priority (relative 0)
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

		// If the node has children, recurse
		if len(node.Children) > 0 {
			childPurchases, err := c.flattenPurchases(node.Children, defaults, currentPath, effectivePriority)
			if err != nil {
				return nil, err
			}
			result = append(result, childPurchases...)
		}

		// If the node has a cost, it's a purchase item (not just a category)
		if node.Cost > 0 {
			// Validate cost is positive
			if node.Cost < 0 {
				return nil, fmt.Errorf("purchase item %q has negative cost: %v", strings.Join(currentPath, "."), node.Cost)
			}

			// Create the Purchase object
			purchase := &Purchase{
				ID:                "purchases." + strings.Join(currentPath, "."),
				Label:             key,
				Cost:              node.Cost,
				Account:           node.Account,
				CategoryPath:      currentPath,
				EffectivePriority: effectivePriority,
				Metadata:          node.Meta,
			}

			result = append(result, purchase)
		}

		// Validate that node has either cost or children
		if node.Cost == 0 && len(node.Children) == 0 {
			return nil, fmt.Errorf("purchase item %q has neither cost nor children", strings.Join(currentPath, "."))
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

	if schedule.Frequency != nil {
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
