package screens

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestNewGeneralScreen(t *testing.T) {
	cfg := &config.Config{
		General: config.General{
			User:          "Test User",
			BaseCurrency:  "USD",
			StartMonth:    "2025-01",
			HorizonMonths: 12,
		},
	}

	screen := NewGeneralScreen(cfg, 100, 50)
	if screen == nil {
		t.Fatal("NewGeneralScreen returned nil")
	}

	// Verify rows
	// User, Base Currency, Start Month, Horizon Months, Locale
	if len(screen.table.Rows()) != 5 {
		t.Errorf("Expected 5 rows, got %d", len(screen.table.Rows()))
	}
}

func TestGeneralScreen_GetSelectedID(t *testing.T) {
	cfg := &config.Config{}
	screen := NewGeneralScreen(cfg, 100, 50)
	
	id := screen.GetSelectedID()
	if id != "general" {
		t.Errorf("Expected 'general', got '%s'", id)
	}
}

func TestGeneralScreen_UpdateData(t *testing.T) {
	cfg := &config.Config{
		General: config.General{User: "Old"},
	}
	screen := NewGeneralScreen(cfg, 100, 50)
	
	cfg.General.User = "New"
	screen.UpdateData(cfg)
	
	rows := screen.table.Rows()
	if rows[0][1] != "New" {
		t.Errorf("Expected row to be updated to 'New', got %s", rows[0][1])
	}
}