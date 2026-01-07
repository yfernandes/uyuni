package transactions

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"time"

	"gopkg.in/yaml.v3"
)

// Loader handles loading and validating transactions
type Loader struct {
	// Options for validation stringency could go here
}

// NewLoader creates a new transaction loader
func NewLoader() *Loader {
	return &Loader{}
}

// Load reads transactions from a file
func (l *Loader) Load(path string) ([]*Transaction, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open transaction file: %w", err)
	}
	defer f.Close()

	return l.LoadFromReader(f)
}

// LoadFromReader reads transactions from an io.Reader
func (l *Loader) LoadFromReader(r io.Reader) ([]*Transaction, error) {
	decoder := yaml.NewDecoder(r)
	
	var txs []*Transaction
	if err := decoder.Decode(&txs); err != nil {
		return nil, fmt.Errorf("failed to decode transactions: %w", err)
	}

	if err := l.Validate(txs); err != nil {
		return nil, err
	}

	return txs, nil
}

// Validate checks if the transactions are valid and parses dates
func (l *Loader) Validate(txs []*Transaction) error {
	ids := make(map[string]bool)

	for i, tx := range txs {
		// 1. Check ID uniqueness
		if tx.ID == "" {
			return fmt.Errorf("transaction #%d: id is required", i)
		}
		if ids[tx.ID] {
			return fmt.Errorf("duplicate transaction id: %s", tx.ID)
		}
		ids[tx.ID] = true

		// 2. Parse Date
		if tx.Date == "" {
			return fmt.Errorf("transaction %s: date is required", tx.ID)
		}
		parsedDate, err := time.Parse("2006-01-02", tx.Date)
		if err != nil {
			return fmt.Errorf("transaction %s: invalid date format (expected YYYY-MM-DD): %w", tx.ID, err)
		}
		tx.ParsedDate = parsedDate

		// 3. Check Required Fields
		if tx.From == "" {
			return fmt.Errorf("transaction %s: 'from' account is required", tx.ID)
		}
		if tx.To == "" {
			return fmt.Errorf("transaction %s: 'to' account/category is required", tx.ID)
		}
		if tx.Amount <= 0 {
			return fmt.Errorf("transaction %s: amount must be positive (got %.2f)", tx.ID, tx.Amount)
		}
		if tx.Currency == "" {
			return fmt.Errorf("transaction %s: currency is required", tx.ID)
		}

		// 4. Validate Link (if present)
		if tx.LinkedTo != nil {
			if err := l.validateLink(tx.ID, tx.LinkedTo); err != nil {
				return err
			}
		}
	}

	return nil
}

var validLinkTypes = map[string]bool{
	LinkTypeExpense:   true,
	LinkTypeIncome:    true,
	LinkTypePurchase:  true,
	LinkTypeTransfer:  true,
	LinkTypeUnplanned: true,
}

func (l *Loader) validateLink(txID string, link *TransactionLink) error {
	if !validLinkTypes[link.Type] {
		return fmt.Errorf("transaction %s: invalid link type '%s'", txID, link.Type)
	}
	if link.Path == "" {
		return fmt.Errorf("transaction %s: link path is required", txID)
	}
	if link.Type == LinkTypePurchase && link.Installment < 0 {
		return fmt.Errorf("transaction %s: purchase installment cannot be negative", txID)
	}
	return nil
}

// FormatYAML formats transactions as YAML
func FormatYAML(txs []*Transaction) ([]byte, error) {
	// Wrapper to match expected schema structure
	wrapper := struct {
		Version      string         `yaml:"version"`
		Transactions []*Transaction `yaml:"transactions"`
	}{
		Version:      "0.1",
		Transactions: txs,
	}
	return yaml.Marshal(&wrapper)
}

// ValidateIDFormat checks if the ID matches YY-MM-DD-SEQ-LABEL convention
// This is optional but recommended
func ValidateIDFormat(id string) bool {
	// Regex: 2 digits (YY) - 2 digits (MM) - 2 digits (DD) - 3+ digits (SEQ) - Label
	matched, _ := regexp.MatchString(`^\d{2}-\d{2}-\d{2}-\d{3,}-.+$`, id)
	return matched
}
