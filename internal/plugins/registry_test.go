package plugins

import (
	"testing"
)

func TestRegistryRegister(t *testing.T) {
	reg := NewRegistry()
	client := NewClient(PluginConfig{
		ID:           "test-plugin",
		Capabilities: []string{"fx_rates"},
	})
	if err := reg.Register(client); err != nil {
		t.Fatalf("register: %v", err)
	}

	// Duplicate should fail
	if err := reg.Register(client); err == nil {
		t.Fatal("expected error for duplicate registration")
	}

	// Lookup by ID
	got, ok := reg.GetByID("test-plugin")
	if !ok || got != client {
		t.Error("GetByID failed")
	}

	// Lookup by capability
	clients := reg.GetByCapability("fx_rates")
	if len(clients) != 1 || clients[0] != client {
		t.Error("GetByCapability failed")
	}
}
