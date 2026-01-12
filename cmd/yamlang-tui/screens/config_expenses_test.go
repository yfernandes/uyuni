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

func TestExpensesScreen_Search(t *testing.T) {
	cfg := &config.Config{
		Expenses: map[string]config.ExpenseNode{
			"housing": {
				Label: "Housing",
				Children: map[string]config.ExpenseNode{
					"rent": {Label: "Rent"},
				},
			},
			"food": {
				Label: "Food",
				Children: map[string]config.ExpenseNode{
					"groceries": {Label: "Groceries"},
				},
			},
		},
	}
	screen := NewExpensesScreen(cfg, 100, 50)

	// Enable search
	screen.isSearching = true
	screen.searchBar.SetActive(true)
	
	// Set query to "rent"
	screen.searchBar.SetValue("rent")
	screen.performSearch()

	// Should match "housing.rent" and include ancestor "housing"
	// Should NOT match "food" or "food.groceries"
	if len(screen.filteredItems) != 2 {
		t.Errorf("Expected 2 filtered items (housing, rent), got %d", len(screen.filteredItems))
	}
	
	foundHousing := false
	foundRent := false
	foundFood := false
	
	for _, item := range screen.filteredItems {
		if item.fullID == "housing" { foundHousing = true }
		if item.fullID == "housing.rent" { foundRent = true }
		if item.fullID == "food" { foundFood = true }
	}
	
	if !foundHousing { t.Error("Expected ancestor 'housing' to be present") }
	if !foundRent { t.Error("Expected match 'housing.rent' to be present") }
	if foundFood { t.Error("Did not expect 'food' to be present") }
}
