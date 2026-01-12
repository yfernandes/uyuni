package components

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestEventModal(t *testing.T) {
	event := &config.Event{
		Label: "Holiday",
		Month: "2025-12",
	}
	m := NewEventModal(ModalEdit, event, "hol", 80, 24)

	if err := m.Validate(); err != nil {
		t.Errorf("Validation failed: %v", err)
	}

	m.inputs[eventFieldMonth].SetValue("2025-1")
	if err := m.Validate(); err == nil {
		t.Error("Expected error for invalid month format")
	}
}
