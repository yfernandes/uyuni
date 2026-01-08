package screens

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestNewInvestmentsScreen(t *testing.T) {
	cfg := &config.Config{
		ForcedInvestments: &config.ForcedInvestments{
			Enabled: true,
			Frequency: config.Frequency{
				Unit:  "month",
				Every: 1,
			},
			Amount: config.InvestmentAmount{
				Mode:  "fixed",
				Value: 500.00,
			},
			Trigger: &config.InvestmentTrigger{
				Condition: config.TriggerCondition{
					Account: "checking",
					Op:      ">=",
					Value:   2000.00,
				},
				TargetAccount: "savings",
			},
		},
	}

	screen := NewInvestmentsScreen(cfg, 100, 50)
	if screen == nil {
		t.Fatal("NewInvestmentsScreen returned nil")
	}

	// Verify rows
	// Should have Enabled, Frequency, Amount Mode, Amount Value, Trigger Account, Trigger Condition, TargetAccount
	if len(screen.table.Rows()) != 7 {
		t.Errorf("Expected 7 rows, got %d", len(screen.table.Rows()))
	}
}

func TestInvestmentsScreen_Nil(t *testing.T) {
	cfg := &config.Config{
		ForcedInvestments: nil,
	}
	screen := NewInvestmentsScreen(cfg, 100, 50)
	
	// Should display "Status: Not Configured"
	if len(screen.table.Rows()) != 1 {
		t.Errorf("Expected 1 row, got %d", len(screen.table.Rows()))
	}
}

func TestInvestmentsScreen_GetSelectedID(t *testing.T) {
	cfg := &config.Config{}
	screen := NewInvestmentsScreen(cfg, 100, 50)
	
	id := screen.GetSelectedID()
	if id != "investments" {
		t.Errorf("Expected 'investments', got '%s'", id)
	}
}
