package transactions

import "time"

// Transaction represents a single financial transaction
// Matches the YAML schema:
// - id: "25-09-05-001-groceries"
//   date: "2025-09-05"
//   from: "checking"
//   to: "expenses.groceries"
//   amount: 127.32
//   currency: "BRL"
//   linked_to: ...
//   description: "..."
//   tags: ["food"]
type Transaction struct {
	ID          string           `yaml:"id"`
	Date        string           `yaml:"date"` // YYYY-MM-DD format
	From        string           `yaml:"from"`
	To          string           `yaml:"to"`
	Amount      float64          `yaml:"amount"`
	Currency    string           `yaml:"currency"`
	LinkedTo    *TransactionLink `yaml:"linked_to,omitempty"`
	Description string           `yaml:"description,omitempty"`
	Tags        []string         `yaml:"tags,omitempty"`

	// Parsed fields (not exported to YAML)
	ParsedDate time.Time `yaml:"-"`
}

// IsIncome determines if the transaction represents an income
func (t *Transaction) IsIncome() bool {
	if t.LinkedTo != nil && t.LinkedTo.Type == LinkTypeIncome {
		return true
	}
	for _, tag := range t.Tags {
		if tag == "income" {
			return true
		}
	}
	return false
}

// TransactionLink connects a transaction to a config item
type TransactionLink struct {
	Type        string `yaml:"type"` // expense, income, purchase, transfer, unplanned
	Path        string `yaml:"path"`
	Installment int    `yaml:"installment,omitempty"` // 0=down, 1..N=installment
}

const (
	LinkTypeExpense   = "expense"
	LinkTypeIncome    = "income"
	LinkTypePurchase  = "purchase"
	LinkTypeTransfer  = "transfer"
	LinkTypeUnplanned = "unplanned"
)
