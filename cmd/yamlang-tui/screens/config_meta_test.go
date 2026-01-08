package screens

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestNewMetaScreen(t *testing.T) {
	cfg := &config.Config{
		Meta: map[string]interface{}{
			"test_key": "test_value",
		},
	}

	screen := NewMetaScreen(cfg, 100, 50)
	if screen == nil {
		t.Fatal("NewMetaScreen returned nil")
	}

	// Verify rows
	if len(screen.table.Rows()) != 1 {
		t.Errorf("Expected 1 row, got %d", len(screen.table.Rows()))
	}
}

func TestMetaScreen_GetSelectedID(t *testing.T) {
	cfg := &config.Config{
		Meta: map[string]interface{}{
			"test_key": "test_value",
		},
	}
	screen := NewMetaScreen(cfg, 100, 50)
    
    id := screen.GetSelectedID()
    if id == "" {
        t.Error("Expected selected ID, got empty string")
    }
}
