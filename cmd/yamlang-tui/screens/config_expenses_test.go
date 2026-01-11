package screens

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestNewExpensesScreen(t *testing.T) {
	cfg := &config.Config{
		Expenses: map[string]config.ExpenseNode{
			"housing": {
				Label:    "Housing",
				Quantity: 1,
				Children: map[string]config.ExpenseNode{
					"rent": {
						Label:    "Rent",
						Cost:     1500.00,
						Account:  "checking",
						Quantity: 1,
					},
				},
			},
		},
	}

	screen := NewExpensesScreen(cfg, 100, 50)
	if screen == nil {
		t.Fatal("NewExpensesScreen returned nil")
	}

	// Verify items
	// Should have "housing" and "housing.rent"
	if len(screen.items) != 2 {
		t.Errorf("Expected 2 items, got %d", len(screen.items))
	}
}

func TestExpensesScreen_GetSelectedID(t *testing.T) {
	cfg := &config.Config{
		Expenses: map[string]config.ExpenseNode{
			"housing": {Label: "Housing"},
		},
	}
	screen := NewExpensesScreen(cfg, 100, 50)
    
    id := screen.GetSelectedID()
    if id == "" {
        t.Error("Expected selected ID, got empty string")
    }
}
