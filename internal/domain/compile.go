package domain

import (
<<<<<<< HEAD
        "fmt"
        "time"
=======
	"fmt"
	"strings"
	"time"
>>>>>>> task/purchase-priorities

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
func (c *Compiler) flattenExpenses(expenses map[string]config.ExpenseNode, parentPath []string) ([]*Cashflow, error) {
        // TODO: Implement expense flattening
        // Walk the tree, collect all nodes with "cost" field
        // Build category path from tree position
        // Handle $triggeredBy sugar
        return nil, fmt.Errorf("not implemented")
}

// flattenPurchases recursively flattens the purchase tree and computes effective priorities
func (c *Compiler) flattenPurchases(purchases map[string]config.PurchaseNode, defaults config.PurchaseDefaults, parentPath []string, parentPriority int) ([]*Purchase, error) {
<<<<<<< HEAD
        // TODO: Implement purchase flattening and priority resolution
        // Walk the tree, collect all nodes with "cost" field
        // Compute effective priority for each item:
        //   - If node has priority.mode = "absolute" -> eff = priority.level
        //   - If node has priority.mode = "relative" -> eff = parentEff + priority.level
        //   - If node has no priority -> eff = parentEff
        // Handle $P sugar (shorthand for priority)
        return nil, fmt.Errorf("not implemented")
=======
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
>>>>>>> task/purchase-priorities
}

// parseMonth converts "YYYY-MM" string to time.Time (first day of month)
func parseMonth(s string) (time.Time, error) {
        t, err := time.Parse("2006-01", s)
        if err != nil {
                return time.Time{}, fmt.Errorf("invalid month format: %w", err)
        }
        return t.UTC(), nil
}

// resolveEventMonth resolves an event reference to its month
func (c *Compiler) resolveEventMonth(cfg *config.Config, eventID string) (time.Time, error) {
        event, ok := cfg.Events[eventID]
        if !ok {
                return time.Time{}, fmt.Errorf("event not found: %s", eventID)
        }
        return parseMonth(event.Month)
}