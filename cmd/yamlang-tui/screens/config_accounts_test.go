package screens

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestNewAccountsScreen(t *testing.T) {
	cfg := &config.Config{
		Accounts: map[string]config.Account{
			"checking": {
				Label:        "Checking",
				Type:         "checking",
				StartBalance: 1000.00,
			},
		},
	}

	screen := NewAccountsScreen(cfg, 100, 50)
	if screen == nil {
		t.Fatal("NewAccountsScreen returned nil")
	}

	// Verify rows
	if len(screen.table.Rows()) != 1 {
		t.Errorf("Expected 1 row, got %d", len(screen.table.Rows()))
	}
}

func TestAccountsScreen_GetSelectedID(t *testing.T) {
	cfg := &config.Config{
		Accounts: map[string]config.Account{
			"checking": {Label: "Checking"},
		},
	}
	screen := NewAccountsScreen(cfg, 100, 50)
    
    id := screen.GetSelectedID()
    if id == "" {
        t.Error("Expected selected ID, got empty string")
    }
}

func TestAccountsScreen_UpdateData(t *testing.T) {
	cfg := &config.Config{
		Accounts: map[string]config.Account{
			"a1": {Label: "A1"},
		},
	}
	screen := NewAccountsScreen(cfg, 100, 50)
	
	cfg.Accounts["a2"] = config.Account{Label: "A2"}
	screen.UpdateData(cfg)
	
	if len(screen.table.Rows()) != 2 {
		t.Errorf("Expected 2 rows after update, got %d", len(screen.table.Rows()))
	}
}