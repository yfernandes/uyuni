package components

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestAccountModal(t *testing.T) {
	acc := &config.Account{
		Label:        "Checking",
		Type:         "checking",
		StartBalance: 1000,
	}
	m := NewAccountModal(ModalEdit, acc, "ch1", 80, 24)

	if m.itemID != "ch1" {
		t.Errorf("Expected itemID ch1, got %s", m.itemID)
	}

	// Test validation
	if err := m.Validate(); err != nil {
		t.Errorf("Validation failed for valid account: %v", err)
	}

	// Test invalid ID
	m.inputs[accountFieldID].SetValue("")
	if err := m.Validate(); err == nil {
		t.Error("Expected error for empty ID")
	}
	m.inputs[accountFieldID].SetValue("ch1")

	// Test invalid type
	m.inputs[accountFieldType].SetValue("invalid")
	if err := m.Validate(); err == nil {
		t.Error("Expected error for invalid account type")
	}
	m.inputs[accountFieldType].SetValue("checking")

	// Test GetValues
	id, val, err := m.GetValues()
	if err != nil {
		t.Fatalf("GetValues failed: %v", err)
	}
	if id != "ch1" || val.Label != "Checking" {
		t.Error("GetValues returned incorrect data")
	}
}
