package components

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestNewExpenseAddModal(t *testing.T) {
	modal := NewExpenseAddModal("housing", nil, 100, 50, 1)

	if modal.parentID != "housing" {
		t.Errorf("Expected parentID 'housing', got '%s'", modal.parentID)
	}
	if modal.typeIdx != 1 {
		t.Errorf("Expected typeIdx 1, got %d", modal.typeIdx)
	}
	if len(modal.inputs) != expenseAddFieldCount {
		t.Errorf("Expected %d inputs, got %d", expenseAddFieldCount, len(modal.inputs))
	}
}

func TestExpenseAddModal_Validate(t *testing.T) {
	tests := []struct {
		name      string
		label     string
		id        string
		cost      string
		typeIdx   int
		expectErr bool
	}{
		// Category (typeIdx 0)
		{"Valid Category", "Utilities", "housing.utilities", "", 0, false},
		{"Category Missing Label", "", "housing.utilities", "", 0, true},
		{"Category Missing ID", "Utilities", "", "", 0, true},
		{"Category Invalid ID", "Utilities", ".invalid", "", 0, true},

		// Item (typeIdx 1)
		{"Valid Item", "Rent", "housing.rent", "1500.00", 1, false},
		{"Item Missing Cost", "Rent", "housing.rent", "", 1, true},
		{"Item Invalid Cost", "Rent", "housing.rent", "abc", 1, true},
		{"Item Negative Cost", "Rent", "housing.rent", "-10", 1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modal := NewExpenseAddModal("housing", nil, 100, 50, tt.typeIdx)
			modal.inputs[expenseAddFieldLabel].SetValue(tt.label)
			modal.inputs[expenseAddFieldID].SetValue(tt.id)
			modal.inputs[expenseAddFieldCost].SetValue(tt.cost)

			err := modal.Validate()
			if tt.expectErr && err == nil {
				t.Errorf("Expected error, got nil")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Expected no error, got: %v", err)
			}
		})
	}
}

func TestExpenseAddModal_GetValues(t *testing.T) {
	// Test Item Creation
	modal := NewExpenseAddModal("housing", nil, 100, 50, 1) // Item
	modal.inputs[expenseAddFieldLabel].SetValue("Rent")
	modal.inputs[expenseAddFieldID].SetValue("housing.rent")
	modal.inputs[expenseAddFieldCost].SetValue("1500.00")
	modal.inputs[expenseAddFieldAccount].SetValue("checking")
	modal.inputs[expenseAddFieldQuantity].SetValue("1")

	id, expense, err := modal.GetValues()
	if err != nil {
		t.Fatalf("GetValues failed: %v", err)
	}

	if id != "housing.rent" {
		t.Errorf("Expected ID 'housing.rent', got '%s'", id)
	}
	if expense.Label != "Rent" {
		t.Errorf("Expected label 'Rent', got '%s'", expense.Label)
	}
	if expense.Cost != 1500.00 {
		t.Errorf("Expected cost 1500.00, got %f", expense.Cost)
	}
	if expense.Account != "checking" {
		t.Errorf("Expected account 'checking', got '%s'", expense.Account)
	}

	// Test Category Creation
	modalCat := NewExpenseAddModal("housing", nil, 100, 50, 0) // Category
	modalCat.inputs[expenseAddFieldLabel].SetValue("Utilities")
	modalCat.inputs[expenseAddFieldID].SetValue("housing.utilities")

	idCat, expenseCat, err := modalCat.GetValues()
	if err != nil {
		t.Fatalf("GetValues (Category) failed: %v", err)
	}

	if idCat != "housing.utilities" {
		t.Errorf("Expected ID 'housing.utilities', got '%s'", idCat)
	}
	if expenseCat.Cost != 0 {
		t.Errorf("Expected cost 0 for category, got %f", expenseCat.Cost)
	}
	if expenseCat.Children == nil {
		t.Error("Expected Children map initialized for category")
	}
}

// Mocking config structures if needed (already imported)
var _ = config.ExpenseNode{}
