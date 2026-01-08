package components

import (
	"testing"

	"github.com/yfernandes/yamlang/pkg/yamlang"
)

func TestNewPurchaseModal(t *testing.T) {
	purchase := &yamlang.ScheduledPurchase{
		ID:       "laptop",
		Label:    "Laptop Purchase",
		Cost:     1299.99,
		Priority: 5,
	}

	modal := NewPurchaseModal(purchase, 80, 24)

	if modal.purchase != purchase {
		t.Errorf("Expected purchase to be set correctly")
	}

	if len(modal.inputs) != fieldCount {
		t.Errorf("Expected %d inputs, got %d", fieldCount, len(modal.inputs))
	}

	if modal.inputs[fieldLabel].Value() != "Laptop Purchase" {
		t.Errorf("Expected label to be 'Laptop Purchase', got '%s'", modal.inputs[fieldLabel].Value())
	}

	if modal.inputs[fieldCost].Value() != "1299.99" {
		t.Errorf("Expected cost to be '1299.99', got '%s'", modal.inputs[fieldCost].Value())
	}

	if modal.inputs[fieldPriority].Value() != "5" {
		t.Errorf("Expected priority to be '5', got '%s'", modal.inputs[fieldPriority].Value())
	}
}

func TestPurchaseModalValidate(t *testing.T) {
	tests := []struct {
		name      string
		label     string
		cost      string
		priority  string
		expectErr bool
	}{
		{"Valid input", "Test Purchase", "100.50", "3", false},
		{"Empty label", "", "100.00", "5", true},
		{"Invalid cost", "Test", "abc", "5", true},
		{"Negative cost", "Test", "-100", "5", true},
		{"Zero cost", "Test", "0", "5", true},
		{"Invalid priority", "Test", "100", "abc", true},
		{"Negative priority", "Test", "100", "-5", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			purchase := &yamlang.ScheduledPurchase{
				ID:       "test",
				Label:    "Test",
				Cost:     100.0,
				Priority: 1,
			}

			modal := NewPurchaseModal(purchase, 80, 24)
			modal.inputs[fieldLabel].SetValue(tt.label)
			modal.inputs[fieldCost].SetValue(tt.cost)
			modal.inputs[fieldPriority].SetValue(tt.priority)

			err := modal.Validate()
			if tt.expectErr && err == nil {
				t.Errorf("Expected error, got nil")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Expected no error, got: %v", err)
			}
		})
	}
}

func TestPurchaseModalGetValues(t *testing.T) {
	purchase := &yamlang.ScheduledPurchase{
		ID:       "test",
		Label:    "Original",
		Cost:     100.0,
		Priority: 1,
	}

	modal := NewPurchaseModal(purchase, 80, 24)
	modal.inputs[fieldLabel].SetValue("Updated Label")
	modal.inputs[fieldCost].SetValue("250.75")
	modal.inputs[fieldPriority].SetValue("10")

	label, cost, priority, err := modal.GetValues()
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if label != "Updated Label" {
		t.Errorf("Expected label 'Updated Label', got '%s'", label)
	}

	if cost != 250.75 {
		t.Errorf("Expected cost 250.75, got %f", cost)
	}

	if priority != 10 {
		t.Errorf("Expected priority 10, got %d", priority)
	}
}
