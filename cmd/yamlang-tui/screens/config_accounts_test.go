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
    
    // Default selection should be 0, which corresponds to the only row
    // Note: iterating map order is random, so we just check if it returns *an* ID
    id := screen.GetSelectedID()
    if id == "" {
        t.Error("Expected selected ID, got empty string")
    }
}
