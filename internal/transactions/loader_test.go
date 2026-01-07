package transactions

import (
	"strings"
	"testing"
	"time"
)

func TestLoadFromReader(t *testing.T) {
	validYaml := `
- id: "25-01-01-001-salary"
  date: "2025-01-01"
  from: "external"
  to: "checking"
  amount: 5000.00
  currency: "BRL"
  description: "Monthly Salary"
  tags: ["income"]
  linked_to:
    type: "income"
    path: "income.salary"

- id: "25-01-05-001-groceries"
  date: "2025-01-05"
  from: "checking"
  to: "expenses.food"
  amount: 150.50
  currency: "BRL"
`

	loader := NewLoader()
	txs, err := loader.LoadFromReader(strings.NewReader(validYaml))
	if err != nil {
		t.Fatalf("Failed to load valid YAML: %v", err)
	}

	if len(txs) != 2 {
		t.Fatalf("Expected 2 transactions, got %d", len(txs))
	}

	// Verify parsing of first tx
	tx1 := txs[0]
	if tx1.ID != "25-01-01-001-salary" {
		t.Errorf("Unexpected ID: %s", tx1.ID)
	}
	expectedDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	if !tx1.ParsedDate.Equal(expectedDate) {
		t.Errorf("Expected date %v, got %v", expectedDate, tx1.ParsedDate)
	}
	if tx1.LinkedTo == nil || tx1.LinkedTo.Type != "income" {
		t.Errorf("Failed to parse linked_to")
	}

	// Verify second tx
	tx2 := txs[1]
	if tx2.Amount != 150.50 {
		t.Errorf("Expected amount 150.50, got %.2f", tx2.Amount)
	}
}

func TestValidateErrors(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr string
	}{
		{
			name: "duplicate id",
			yaml: `
- id: "dup"
  date: "2025-01-01"
  from: "a"
  to: "b"
  amount: 10
  currency: "USD"
- id: "dup"
  date: "2025-01-02"
  from: "a"
  to: "b"
  amount: 10
  currency: "USD"
`,
			wantErr: "duplicate transaction id",
		},
		{
			name: "invalid date",
			yaml: `
- id: "1"
  date: "2025-13-01"
  from: "a"
  to: "b"
  amount: 10
  currency: "USD"
`,
			wantErr: "invalid date format",
		},
		{
			name: "missing amount",
			yaml: `
- id: "1"
  date: "2025-01-01"
  from: "a"
  to: "b"
  amount: 0
  currency: "USD"
`,
			wantErr: "amount must be positive",
		},
		{
			name: "invalid link type",
			yaml: `
- id: "1"
  date: "2025-01-01"
  from: "a"
  to: "b"
  amount: 10
  currency: "USD"
  linked_to:
    type: "invalid"
    path: "foo"
`,
			wantErr: "invalid link type",
		},
	}

	loader := NewLoader()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loader.LoadFromReader(strings.NewReader(tt.yaml))
			if err == nil {
				t.Error("Expected error but got none")
			} else if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Expected error containing '%s', got '%v'", tt.wantErr, err)
			}
		})
	}
}

func TestValidateIDFormat(t *testing.T) {
	valid := []string{
		"25-01-01-001-label",
		"25-12-31-999-my-tx",
	}
	invalid := []string{
		"label",
		"2025-01-01",
		"25-01-01-1-label", // sequence too short
	}

	for _, id := range valid {
		if !ValidateIDFormat(id) {
			t.Errorf("ID should be valid: %s", id)
		}
	}
	for _, id := range invalid {
		if ValidateIDFormat(id) {
			t.Errorf("ID should be invalid: %s", id)
		}
	}
}
