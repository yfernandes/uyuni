package components

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestIncomeModal(t *testing.T) {
	inc := &config.Income{
		Label:   "Salary",
		Kind:    "base",
		Account: "checking",
		Amount:  5000,
	}
	m := NewIncomeModal(ModalEdit, inc, "sal", 80, 24)

	if err := m.Validate(); err != nil {
		t.Errorf("Validation failed: %v", err)
	}

	m.inputs[incomeFieldKind].SetValue("derived")
	m.inputs[incomeFieldInputs].SetValue("sal")
	if err := m.Validate(); err != nil {
		t.Errorf("Validation failed for derived: %v", err)
	}
}
