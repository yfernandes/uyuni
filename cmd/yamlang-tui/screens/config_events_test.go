package screens

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestNewEventsScreen(t *testing.T) {
	cfg := &config.Config{
		Events: map[string]config.Event{
			"job_change": {
				Label: "Job Change",
				Month: "2025-09",
				Tags:  []string{"career", "income"},
			},
		},
	}

	screen := NewEventsScreen(cfg, 100, 50)
	if screen == nil {
		t.Fatal("NewEventsScreen returned nil")
	}

	// Verify rows
	if len(screen.table.Rows()) != 1 {
		t.Errorf("Expected 1 row, got %d", len(screen.table.Rows()))
	}
}

func TestEventsScreen_GetSelectedID(t *testing.T) {
	cfg := &config.Config{
		Events: map[string]config.Event{
			"job_change": {Label: "Job Change"},
		},
	}
	screen := NewEventsScreen(cfg, 100, 50)
    
    id := screen.GetSelectedID()
    if id == "" {
        t.Error("Expected selected ID, got empty string")
    }
}
