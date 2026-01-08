package components

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

const (
	invFieldEnabled = iota
	invFieldFreqUnit
	invFieldFreqEvery
	invFieldAmountMode
	invFieldAmountValue
	invFieldAmountPercentOf
	invFieldTriggerAccount
	invFieldTriggerOp
	invFieldTriggerValue
	invFieldTargetAccount
	invFieldCount
)

type InvestmentsModalModel struct {
	BaseModal
}

func NewInvestmentsModal(fi *config.ForcedInvestments, width, height int) InvestmentsModalModel {
	inputs := make([]textinput.Model, invFieldCount)

	// Defaults if nil
	if fi == nil {
		fi = &config.ForcedInvestments{
			Enabled: true,
			Frequency: config.Frequency{
				Unit: "month",
				Every: 1,
			},
			Amount: config.InvestmentAmount{
				Mode: "fixed",
			},
			Trigger: &config.InvestmentTrigger{
				Condition: config.TriggerCondition{
					Op: ">=",
				},
			},
		}
	}
	// Ensure nested structs exist if parent exists but children don't (defensive)
	if fi.Trigger == nil {
		fi.Trigger = &config.InvestmentTrigger{Condition: config.TriggerCondition{Op: ">="}}
	}

	// Enabled
	inputs[invFieldEnabled] = textinput.New()
	inputs[invFieldEnabled].Placeholder = "true/false"
	inputs[invFieldEnabled].SetValue(strconv.FormatBool(fi.Enabled))
	inputs[invFieldEnabled].Width = 40

	// Frequency
	inputs[invFieldFreqUnit] = textinput.New()
	inputs[invFieldFreqUnit].Placeholder = "Unit (month/year)"
	inputs[invFieldFreqUnit].SetValue(fi.Frequency.Unit)
	inputs[invFieldFreqUnit].Width = 40

	inputs[invFieldFreqEvery] = textinput.New()
	inputs[invFieldFreqEvery].Placeholder = "Every (int)"
	inputs[invFieldFreqEvery].SetValue(strconv.Itoa(fi.Frequency.Every))
	inputs[invFieldFreqEvery].Width = 40

	// Amount
	inputs[invFieldAmountMode] = textinput.New()
	inputs[invFieldAmountMode].Placeholder = "Mode (fixed/percent_of)"
	inputs[invFieldAmountMode].SetValue(fi.Amount.Mode)
	inputs[invFieldAmountMode].Width = 40

	inputs[invFieldAmountValue] = textinput.New()
	inputs[invFieldAmountValue].Placeholder = "Value (amount or %)"
	inputs[invFieldAmountValue].SetValue(fmt.Sprintf("%g", fi.Amount.Value))
	inputs[invFieldAmountValue].Width = 40

	inputs[invFieldAmountPercentOf] = textinput.New()
	inputs[invFieldAmountPercentOf].Placeholder = "Percent Of (income ID) - optional if fixed"
	inputs[invFieldAmountPercentOf].SetValue(fi.Amount.PercentOf)
	inputs[invFieldAmountPercentOf].Width = 40

	// Trigger (Advanced)
	inputs[invFieldTriggerAccount] = textinput.New()
	inputs[invFieldTriggerAccount].Placeholder = "Source Account"
	inputs[invFieldTriggerAccount].SetValue(fi.Trigger.Condition.Account)
	inputs[invFieldTriggerAccount].Width = 40

	inputs[invFieldTriggerOp] = textinput.New()
	inputs[invFieldTriggerOp].Placeholder = "Operator (>=, <=, >, <, ==)"
	inputs[invFieldTriggerOp].SetValue(fi.Trigger.Condition.Op)
	inputs[invFieldTriggerOp].Width = 40

	inputs[invFieldTriggerValue] = textinput.New()
	inputs[invFieldTriggerValue].Placeholder = "Threshold Value"
	inputs[invFieldTriggerValue].SetValue(fmt.Sprintf("%g", fi.Trigger.Condition.Value))
	inputs[invFieldTriggerValue].Width = 40

	inputs[invFieldTargetAccount] = textinput.New()
	inputs[invFieldTargetAccount].Placeholder = "Target Account"
	inputs[invFieldTargetAccount].SetValue(fi.Trigger.TargetAccount)
	inputs[invFieldTargetAccount].Width = 40

	return InvestmentsModalModel{
		BaseModal: NewBaseModal(ModalEdit, inputs, invFieldTriggerAccount, width, height),
	}
}

func (m InvestmentsModalModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m InvestmentsModalModel) Update(msg tea.Msg) (InvestmentsModalModel, tea.Cmd) {
	var cmd tea.Cmd
	m.BaseModal, cmd = m.BaseModal.Update(msg)
	return m, cmd
}

func (m InvestmentsModalModel) View() string {
	title := "Configure Investments"

	inputs := m.GetInputs()

	fields := []string{
		RenderField("Enabled", inputs[invFieldEnabled]),
		"",
		RenderField("Freq Unit", inputs[invFieldFreqUnit]),
		RenderField("Freq Every", inputs[invFieldFreqEvery]),
		"",
		RenderField("Amount Mode", inputs[invFieldAmountMode]),
		RenderField("Value", inputs[invFieldAmountValue]),
		RenderField("Percent Of", inputs[invFieldAmountPercentOf]),
	}

	if m.IsShowingAdvanced() {
		fields = append(fields, "", "--- Trigger (Advanced) ---")
		fields = append(fields, RenderField("Source Account", inputs[invFieldTriggerAccount]))
		fields = append(fields, RenderField("Operator", inputs[invFieldTriggerOp]))
		fields = append(fields, RenderField("Threshold", inputs[invFieldTriggerValue]))
		fields = append(fields, RenderField("Target Account", inputs[invFieldTargetAccount]))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	return m.RenderBox(title, content)
}

func (m *InvestmentsModalModel) Validate() error {
	inputs := m.GetInputs()

	// Enabled
	if _, err := strconv.ParseBool(inputs[invFieldEnabled].Value()); err != nil {
		return fmt.Errorf("enabled must be true or false")
	}

	// Frequency
	unit := inputs[invFieldFreqUnit].Value()
	if unit != "month" && unit != "year" {
		return fmt.Errorf("frequency unit must be 'month' or 'year'")
	}
	if _, err := strconv.Atoi(inputs[invFieldFreqEvery].Value()); err != nil {
		return fmt.Errorf("frequency every must be an integer")
	}

	// Amount
	mode := inputs[invFieldAmountMode].Value()
	if mode != "fixed" && mode != "percent_of" {
		return fmt.Errorf("mode must be 'fixed' or 'percent_of'")
	}
	if _, err := strconv.ParseFloat(inputs[invFieldAmountValue].Value(), 64); err != nil {
		return fmt.Errorf("value must be a number")
	}
	if mode == "percent_of" && inputs[invFieldAmountPercentOf].Value() == "" {
		return fmt.Errorf("percent_of requires an income ID")
	}

	// Trigger (only validate if Advanced fields are somewhat filled or required?)
	// For MVP, if they are visible, we validate them.
	// Or simplistic: Trigger is optional in struct, but in this modal we edit it flat.
	// If User leaves TargetAccount empty, maybe we should complain?
	if inputs[invFieldTargetAccount].Value() == "" {
		return fmt.Errorf("target account required")
	}
	if inputs[invFieldTriggerAccount].Value() == "" {
		return fmt.Errorf("source account required")
	}
	
	return nil
}

func (m *InvestmentsModalModel) GetValues() (*config.ForcedInvestments, error) {
	inputs := m.GetInputs()

	enabled, _ := strconv.ParseBool(inputs[invFieldEnabled].Value())
	every, _ := strconv.Atoi(inputs[invFieldFreqEvery].Value())
	val, _ := strconv.ParseFloat(inputs[invFieldAmountValue].Value(), 64)
	thresh, _ := strconv.ParseFloat(inputs[invFieldTriggerValue].Value(), 64)

	fi := &config.ForcedInvestments{
		Enabled: enabled,
		Frequency: config.Frequency{
			Unit:  inputs[invFieldFreqUnit].Value(),
			Every: every,
		},
		Amount: config.InvestmentAmount{
			Mode:      inputs[invFieldAmountMode].Value(),
			Value:     val,
			PercentOf: inputs[invFieldAmountPercentOf].Value(),
		},
		Trigger: &config.InvestmentTrigger{
			TargetAccount: inputs[invFieldTargetAccount].Value(),
			Condition: config.TriggerCondition{
				Account: inputs[invFieldTriggerAccount].Value(),
				Op:      inputs[invFieldTriggerOp].Value(),
				Value:   thresh,
			},
		},
	}

	return fi, nil
}

func (m *InvestmentsModalModel) SetSize(width, height int) {
	m.BaseModal.SetSize(width, height)
}
