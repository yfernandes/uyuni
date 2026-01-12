package screens

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestConfigPurchasesScreen_Search(t *testing.T) {
	level := 1
	cfg := &config.Config{
		Purchases: config.PurchasesSection{
			Items: map[string]config.PurchaseNode{
				"gadgets": {
					Label:    "Gadgets",
					Children: map[string]config.PurchaseNode{
						"laptop": {
							Label:    "Laptop",
							Cost:     1000,
							Priority: &config.Priority{Level: level},
						},
					},
				},
				"furniture": {
					Label: "Furniture",
					Children: map[string]config.PurchaseNode{
						"desk": {Label: "Desk"},
					},
				},
			},
		},
	}
	screen := NewConfigPurchasesScreen(cfg, 100, 50)

	// Enable search
	screen.isSearching = true
	screen.searchBar.SetActive(true)
	
	// Set query to "lap"
	screen.searchBar.SetValue("lap")
	screen.performSearch()

	// Should match "gadgets.laptop" and include ancestor "gadgets"
	// Should NOT match "furniture" or "furniture.desk"
	if len(screen.filteredItems) != 2 {
		t.Errorf("Expected 2 filtered items, got %d", len(screen.filteredItems))
	}
	
	foundGadgets := false
	foundLaptop := false
	foundFurniture := false
	
	for _, item := range screen.filteredItems {
		if item.fullID == "gadgets" { foundGadgets = true }
		if item.fullID == "gadgets.laptop" { foundLaptop = true }
		if item.fullID == "furniture" { foundFurniture = true }
	}
	
	if !foundGadgets { t.Error("Expected ancestor 'gadgets' to be present") }
	if !foundLaptop { t.Error("Expected match 'gadgets.laptop' to be present") }
	if foundFurniture { t.Error("Did not expect 'furniture' to be present") }
}
