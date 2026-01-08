package screens

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestNewConfigPurchasesScreen(t *testing.T) {
	level := 1
	cfg := &config.Config{
		Purchases: config.PurchasesSection{
			Items: map[string]config.PurchaseNode{
				"gadgets": {
					Label:    "Gadgets",
					Quantity: 1,
					Children: map[string]config.PurchaseNode{
						"laptop": {
							Label:    "Laptop",
							Cost:     4500.00,
							Priority: &config.Priority{Level: level, Mode: "absolute"},
							Account:  "savings",
							Quantity: 1,
						},
					},
				},
			},
		},
	}

	screen := NewConfigPurchasesScreen(cfg, 100, 50)
	if screen == nil {
		t.Fatal("NewConfigPurchasesScreen returned nil")
	}

	// Verify rows
	// Should have "gadgets" and "gadgets.laptop"
	if len(screen.table.Rows()) != 2 {
		t.Errorf("Expected 2 rows, got %d", len(screen.table.Rows()))
	}
}

func TestConfigPurchasesScreen_GetSelectedID(t *testing.T) {
	cfg := &config.Config{
		Purchases: config.PurchasesSection{
			Items: map[string]config.PurchaseNode{
				"gadgets": {Label: "Gadgets"},
			},
		},
	}
	screen := NewConfigPurchasesScreen(cfg, 100, 50)
    
    id := screen.GetSelectedID()
    if id == "" {
        t.Error("Expected selected ID, got empty string")
    }
}
