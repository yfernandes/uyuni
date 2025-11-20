package domain

import (
	"fmt"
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
func (c *Compiler) flattenExpenses(expenses map[string]config.ExpenseNode, parentPath []string) ([]*Cashflow, error) {
	// TODO: Implement expense flattening
	// Walk the tree, collect all nodes with "cost" field
	// Build category path from tree position
	// Handle $triggeredBy sugar
	return nil, fmt.Errorf("not implemented")
}

// flattenPurchases recursively flattens the purchase tree and computes effective priorities
func (c *Compiler) flattenPurchases(purchases map[string]config.PurchaseNode, defaults config.PurchaseDefaults, parentPath []string, parentPriority int) ([]*Purchase, error) {
	// TODO: Implement purchase flattening and priority resolution
	// Walk the tree, collect all nodes with "cost" field
	// Compute effective priority for each item:
	//   - If node has priority.mode = "absolute" -> eff = priority.level
	//   - If node has priority.mode = "relative" -> eff = parentEff + priority.level
	//   - If node has no priority -> eff = parentEff
	// Handle $P sugar (shorthand for priority)
	return nil, fmt.Errorf("not implemented")
}

// parseMonth converts "YYYY-MM" string to time.Time (first day of month)
func parseMonth(s string) (time.Time, error) {
	// TODO: Implement date parsing
	// Parse "YYYY-MM" format
	// Return time.Time normalized to first day of month in UTC
	return time.Time{}, fmt.Errorf("not implemented")
}

// resolveEventMonth resolves an event reference to its month
func (c *Compiler) resolveEventMonth(eventID string, events map[string]*Event) (time.Time, error) {
	// TODO: Implement event lookup
	return time.Time{}, fmt.Errorf("not implemented")
}
