package transactions

import (
	"strings"
	"testing"
)

func TestLoadCSVFromReader(t *testing.T) {
	csvData := `id,date,from,to,amount,currency,type,config_path,installment,description
txn-001,2025-09-05,checking,expenses.groceries,127.32,BRL,expense,expenses.groceries.basic_food,,Supermarket
txn-002,2025-09-01,external,checking,5000.00,BRL,income,income.salary,,Monthly salary
txn-003,2025-09-10,checking,purchases.laptop,500.00,BRL,purchase,purchases.tech.laptop,0,Laptop down payment
`

	loader := NewLoader()
	txs, err := loader.LoadCSVFromReader(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("Failed to load CSV: %v", err)
	}

	if len(txs) != 3 {
		t.Fatalf("Expected 3 transactions, got %d", len(txs))
	}

	// Verify first tx
	tx1 := txs[0]
	if tx1.ID != "txn-001" {
		t.Errorf("Expected ID txn-001, got %s", tx1.ID)
	}
	if tx1.Amount != 127.32 {
		t.Errorf("Expected amount 127.32, got %.2f", tx1.Amount)
	}
	if tx1.LinkedTo == nil || tx1.LinkedTo.Type != "expense" {
		t.Errorf("Expected linked type expense")
	}

	// Verify third tx (installment)
	tx3 := txs[2]
	if tx3.LinkedTo.Installment != 0 {
		t.Errorf("Expected installment 0, got %d", tx3.LinkedTo.Installment)
	}
}
