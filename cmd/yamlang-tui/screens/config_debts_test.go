package screens

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestNewDebtsScreen(t *testing.T) {
	cfg := &config.Config{
		Debts: map[string]config.Debt{
			"car_loan": {
				Label:     "Car Loan",
				Principal: 15000.00,
				Account:   "checking",
			},
		},
	}

	screen := NewDebtsScreen(cfg, 100, 50)
	if screen == nil {
		t.Fatal("NewDebtsScreen returned nil")
	}

	// Verify rows
	if len(screen.table.Rows()) != 1 {
		t.Errorf("Expected 1 row, got %d", len(screen.table.Rows()))
	}
}

func TestDebtsScreen_GetSelectedID(t *testing.T) {
	cfg := &config.Config{
		Debts: map[string]config.Debt{
			"car_loan": {Label: "Car Loan"},
		},
	}
	screen := NewDebtsScreen(cfg, 100, 50)
    
    id := screen.GetSelectedID()
    if id == "" {
        t.Error("Expected selected ID, got empty string")
    }
}
