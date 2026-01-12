package components

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestNewPurchaseAddModal(t *testing.T) {
	modal := NewPurchaseAddModal("gadgets", nil, 100, 50, 1)

	if modal.parentID != "gadgets" {
		t.Errorf("Expected parentID 'gadgets', got '%s'", modal.parentID)
	}
	if modal.typeIdx != 1 {
		t.Errorf("Expected typeIdx 1, got %d", modal.typeIdx)
	}
	if len(modal.inputs) != purchaseAddFieldCount {
		t.Errorf("Expected %d inputs, got %d", purchaseAddFieldCount, len(modal.inputs))
	}
}

func TestPurchaseAddModal_Validate(t *testing.T) {
	tests := []struct {
		name      string
		label     string
		id        string
		cost      string
		typeIdx   int
		expectErr bool
	}{
		// Category (typeIdx 0)
		{"Valid Category", "Laptops", "gadgets.laptops", "", 0, false},
		{"Category Missing Label", "", "gadgets.laptops", "", 0, true},
		{"Category Missing ID", "Laptops", "", "", 0, true},
		{"Category Invalid ID", "Laptops", ".invalid", "", 0, true},

		// Item (typeIdx 1)
		{"Valid Item", "MacBook", "gadgets.laptops.macbook", "2000.00", 1, false},
		{"Item Missing Cost", "MacBook", "gadgets.laptops.macbook", "", 1, true},
		{"Item Invalid Cost", "MacBook", "gadgets.laptops.macbook", "abc", 1, true},
		{"Item Negative Cost", "MacBook", "gadgets.laptops.macbook", "-10", 1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modal := NewPurchaseAddModal("gadgets", nil, 100, 50, tt.typeIdx)
			modal.inputs[purchaseAddFieldLabel].SetValue(tt.label)
			modal.inputs[purchaseAddFieldID].SetValue(tt.id)
			modal.inputs[purchaseAddFieldCost].SetValue(tt.cost)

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

func TestPurchaseAddModal_GetValues(t *testing.T) {
	// Test Item Creation
	modal := NewPurchaseAddModal("gadgets", nil, 100, 50, 1) // Item
	modal.inputs[purchaseAddFieldLabel].SetValue("MacBook")
	modal.inputs[purchaseAddFieldID].SetValue("gadgets.macbook")
	modal.inputs[purchaseAddFieldCost].SetValue("2000.00")
	modal.inputs[purchaseAddFieldAccount].SetValue("savings")
	modal.inputs[purchaseAddFieldPriority].SetValue("5")
	modal.inputs[purchaseAddFieldQuantity].SetValue("1")

	id, purchase, err := modal.GetValues()
	if err != nil {
		t.Fatalf("GetValues failed: %v", err)
	}

	if id != "gadgets.macbook" {
		t.Errorf("Expected ID 'gadgets.macbook', got '%s'", id)
	}
	if purchase.Label != "MacBook" {
		t.Errorf("Expected label 'MacBook', got '%s'", purchase.Label)
	}
	if purchase.Cost != 2000.00 {
		t.Errorf("Expected cost 2000.00, got %f", purchase.Cost)
	}
	if purchase.Account != "savings" {
		t.Errorf("Expected account 'savings', got '%s'", purchase.Account)
	}
	if purchase.P == nil || *purchase.P != 5 {
		t.Errorf("Expected priority 5, got %v", purchase.P)
	}

	// Test Category Creation
	modalCat := NewPurchaseAddModal("gadgets", nil, 100, 50, 0) // Category
	modalCat.inputs[purchaseAddFieldLabel].SetValue("Phones")
	modalCat.inputs[purchaseAddFieldID].SetValue("gadgets.phones")

	idCat, purchaseCat, err := modalCat.GetValues()
	if err != nil {
		t.Fatalf("GetValues (Category) failed: %v", err)
	}

	if idCat != "gadgets.phones" {
		t.Errorf("Expected ID 'gadgets.phones', got '%s'", idCat)
	}
	if purchaseCat.Cost != 0 {
		t.Errorf("Expected cost 0 for category, got %f", purchaseCat.Cost)
	}
	if purchaseCat.Children == nil {
		t.Error("Expected Children map initialized for category")
	}
}

// Mocking config structures if needed (already imported)
var _ = config.PurchaseNode{}
