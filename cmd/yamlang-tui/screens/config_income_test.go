package screens

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestNewIncomeScreen(t *testing.T) {
	cfg := &config.Config{
		Income: map[string]config.Income{
			"salary": {
				Label:   "Salary",
				Kind:    "base",
				Account: "checking",
				Amount:  5000.00,
			},
			"bonus": {
				Label: "Bonus",
				Kind:  "derived",
				Formula: &config.Formula{
					Inputs: []string{"salary"},
					Rate:   0.1,
				},
			},
		},
	}

	screen := NewIncomeScreen(cfg, 100, 50)
	if screen == nil {
		t.Fatal("NewIncomeScreen returned nil")
	}

	// Verify rows
	if len(screen.table.Rows()) != 2 {
		t.Errorf("Expected 2 rows, got %d", len(screen.table.Rows()))
	}
}

func TestIncomeScreen_GetSelectedID(t *testing.T) {
	cfg := &config.Config{
		Income: map[string]config.Income{
			"salary": {Label: "Salary"},
		},
	}
	screen := NewIncomeScreen(cfg, 100, 50)
    
    id := screen.GetSelectedID()
    if id == "" {
        t.Error("Expected selected ID, got empty string")
    }
}

func TestIncomeScreen_UpdateData(t *testing.T) {
	cfg := &config.Config{
		Income: map[string]config.Income{
			"i1": {Label: "I1"},
		},
	}
	screen := NewIncomeScreen(cfg, 100, 50)
	
	cfg.Income["i2"] = config.Income{Label: "I2"}
	screen.UpdateData(cfg)
	
	if len(screen.table.Rows()) != 2 {
		t.Errorf("Expected 2 rows after update, got %d", len(screen.table.Rows()))
	}
}