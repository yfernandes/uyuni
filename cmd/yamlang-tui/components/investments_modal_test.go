package components

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestInvestmentsModal(t *testing.T) {
	fi := &config.ForcedInvestments{
		Enabled: true,
		Frequency: config.Frequency{
			Unit:  "month",
			Every: 1,
		},
		Amount: config.InvestmentAmount{
			Mode:  "fixed",
			Value: 100,
		},
		Trigger: &config.InvestmentTrigger{
			TargetAccount: "savings",
			Condition: config.TriggerCondition{
				Account: "checking",
				Op:      ">=",
				Value:   1000,
			},
		},
	}
	m := NewInvestmentsModal(fi, 80, 24)

	if err := m.Validate(); err != nil {
		t.Errorf("Validation failed: %v", err)
	}

	m.inputs[invFieldEnabled].SetValue("not-bool")
	if err := m.Validate(); err == nil {
		t.Error("Expected error for invalid enabled value")
	}
}
