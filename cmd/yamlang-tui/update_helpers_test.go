package main

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestGetPurchaseFromConfig(t *testing.T) {
	level := 1
	items := map[string]config.PurchaseNode{
		"tech": {
			Label: "Tech",
			Children: map[string]config.PurchaseNode{
				"laptop": {
					Label:    "Laptop",
					Cost:     1000,
					Priority: &config.Priority{Level: level},
				},
			},
		},
	}

	tests := []struct {
		id    string
		want  bool
		label string
	}{
		{"tech", true, "Tech"},
		{"tech.laptop", true, "Laptop"},
		{"tech.mouse", false, ""},
		{"food", false, ""},
		{"", false, ""},
	}

	for _, tt := range tests {
		got := getPurchaseFromConfig(items, tt.id)
		if tt.want {
			if got == nil {
				t.Errorf("getPurchaseFromConfig(%q) = nil, want node", tt.id)
			} else if got.Label != tt.label {
				t.Errorf("getPurchaseFromConfig(%q).Label = %q, want %q", tt.id, got.Label, tt.label)
			}
		} else {
			if got != nil {
				t.Errorf("getPurchaseFromConfig(%q) = node, want nil", tt.id)
			}
		}
	}
}

func TestSetPurchaseInConfig(t *testing.T) {
	items := make(map[string]config.PurchaseNode)

	// Add root
	setPurchaseInConfig(items, "tech", config.PurchaseNode{Label: "Tech"})
	if items["tech"].Label != "Tech" {
		t.Error("Failed to set root node")
	}

	// Add child
	setPurchaseInConfig(items, "tech.laptop", config.PurchaseNode{Label: "Laptop", Cost: 1000})
	if items["tech"].Children["laptop"].Label != "Laptop" {
		t.Error("Failed to set child node")
	}

	// Add deep child
	setPurchaseInConfig(items, "tech.laptop.case", config.PurchaseNode{Label: "Case", Cost: 50})
	if items["tech"].Children["laptop"].Children["case"].Label != "Case" {
		t.Error("Failed to set deep child node")
	}

	// Implicit parent creation (if we support it, currently implementation creates empty parents if missing)
	setPurchaseInConfig(items, "food.groceries", config.PurchaseNode{Label: "Groceries"})
	if items["food"].Children["groceries"].Label != "Groceries" {
		t.Error("Failed to create implicit parent")
	}
}

func TestDeletePurchaseFromConfig(t *testing.T) {
	items := map[string]config.PurchaseNode{
		"tech": {
			Label: "Tech",
			Children: map[string]config.PurchaseNode{
				"laptop": {
					Label: "Laptop",
				},
			},
		},
	}

	// Delete child
	deletePurchaseFromConfig(items, "tech.laptop")
	if _, exists := items["tech"].Children["laptop"]; exists {
		t.Error("Failed to delete child node")
	}

	// Delete root
	deletePurchaseFromConfig(items, "tech")
	if _, exists := items["tech"]; exists {
		t.Error("Failed to delete root node")
	}
}

func TestGetExpenseFromConfig(t *testing.T) {
	expenses := map[string]config.ExpenseNode{
		"housing": {
			Label: "Housing",
			Children: map[string]config.ExpenseNode{
				"rent": {
					Label: "Rent",
					Cost:  1000,
				},
			},
		},
	}

	tests := []struct {
		id    string
		want  bool
		label string
	}{
		{"housing", true, "Housing"},
		{"housing.rent", true, "Rent"},
		{"housing.water", false, ""},
		{"food", false, ""},
	}

	for _, tt := range tests {
		got := getExpenseFromConfig(expenses, tt.id)
		if tt.want {
			if got == nil {
				t.Errorf("getExpenseFromConfig(%q) = nil, want node", tt.id)
			} else if got.Label != tt.label {
				t.Errorf("getExpenseFromConfig(%q).Label = %q, want %q", tt.id, got.Label, tt.label)
			}
		} else {
			if got != nil {
				t.Errorf("getExpenseFromConfig(%q) = node, want nil", tt.id)
			}
		}
	}
}
