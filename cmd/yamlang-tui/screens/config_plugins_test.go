package screens

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestNewPluginsScreen(t *testing.T) {
	cfg := &config.Config{
		Plugins: []config.PluginConfig{
			{
				ID:           "fx_plugin",
				Command:      "python3 fx.py",
				Capabilities: []string{"fx_rates"},
			},
		},
	}

	screen := NewPluginsScreen(cfg, 100, 50)
	if screen == nil {
		t.Fatal("NewPluginsScreen returned nil")
	}

	// Verify rows
	if len(screen.table.Rows()) != 1 {
		t.Errorf("Expected 1 row, got %d", len(screen.table.Rows()))
	}
}

func TestPluginsScreen_GetSelectedID(t *testing.T) {
	cfg := &config.Config{
		Plugins: []config.PluginConfig{
			{ID: "fx_plugin"},
		},
	}
	screen := NewPluginsScreen(cfg, 100, 50)
    
    id := screen.GetSelectedID()
    if id == "" {
        t.Error("Expected selected ID, got empty string")
    }
}
