package components

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestPluginModal(t *testing.T) {
	p := &config.PluginConfig{
		ID:           "test",
		Command:      "ls",
		Capabilities: []string{"none"},
	}
	m := NewPluginModal(ModalEdit, p, "test", 80, 24)

	if err := m.Validate(); err != nil {
		t.Errorf("Validation failed: %v", err)
	}

	m.inputs[pluginFieldCommand].SetValue("")
	if err := m.Validate(); err == nil {
		t.Error("Expected error for empty command")
	}
}
