package components

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestDebtModal(t *testing.T) {
	debt := &config.Debt{
		Label:     "Loan",
		Principal: 5000,
		Account:   "checking",
	}
	m := NewDebtModal(ModalEdit, debt, "loan1", 80, 24)

	if err := m.Validate(); err != nil {
		t.Errorf("Validation failed for valid debt: %v", err)
	}

	m.inputs[debtFieldPrincipal].SetValue("invalid")
	if err := m.Validate(); err == nil {
		t.Error("Expected error for invalid principal")
	}
}
