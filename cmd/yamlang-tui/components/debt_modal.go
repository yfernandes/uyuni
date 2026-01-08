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
	debtFieldID = iota
	debtFieldLabel
	debtFieldPrincipal
	debtFieldAccount
	debtFieldCurrency // Advanced
	debtFieldCount
)

type DebtModalModel struct {
	BaseModal
	itemID string
}

func NewDebtModal(mode ModalMode, debt *config.Debt, debtID string, width, height int) DebtModalModel {
	inputs := make([]textinput.Model, debtFieldCount)

	// ID field
	inputs[debtFieldID] = textinput.New()
	inputs[debtFieldID].Placeholder = "ID (e.g., car_loan)"
	inputs[debtFieldID].CharLimit = 50
	inputs[debtFieldID].Width = 40
	if mode == ModalEdit {
		inputs[debtFieldID].SetValue(debtID)
	}

	// Label field
	inputs[debtFieldLabel] = textinput.New()
	inputs[debtFieldLabel].Placeholder = "Label"
	inputs[debtFieldLabel].CharLimit = 100
	inputs[debtFieldLabel].Width = 40
	if debt != nil {
		inputs[debtFieldLabel].SetValue(debt.Label)
	}

	// Principal field
	inputs[debtFieldPrincipal] = textinput.New()
	inputs[debtFieldPrincipal].Placeholder = "Principal (e.g., 15000.00)"
	inputs[debtFieldPrincipal].CharLimit = 20
	inputs[debtFieldPrincipal].Width = 40
	if debt != nil {
		inputs[debtFieldPrincipal].SetValue(fmt.Sprintf("%.2f", debt.Principal))
	} else {
		inputs[debtFieldPrincipal].SetValue("0.00")
	}

	// Account field
	inputs[debtFieldAccount] = textinput.New()
	inputs[debtFieldAccount].Placeholder = "Account (e.g., checking)"
	inputs[debtFieldAccount].CharLimit = 50
	inputs[debtFieldAccount].Width = 40
	if debt != nil {
		inputs[debtFieldAccount].SetValue(debt.Account)
	}

	// Currency field (advanced)
	inputs[debtFieldCurrency] = textinput.New()
	inputs[debtFieldCurrency].Placeholder = "Currency (e.g., BRL)"
	inputs[debtFieldCurrency].CharLimit = 3
	inputs[debtFieldCurrency].Width = 40
	if debt != nil && debt.Currency != "" {
		inputs[debtFieldCurrency].SetValue(debt.Currency)
	}

	return DebtModalModel{
		BaseModal: NewBaseModal(mode, inputs, debtFieldCurrency, width, height),
		itemID:    debtID,
	}
}

func (m DebtModalModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m DebtModalModel) Update(msg tea.Msg) (DebtModalModel, tea.Cmd) {
	var cmd tea.Cmd
	m.BaseModal, cmd = m.BaseModal.Update(msg)
	return m, cmd
}

func (m DebtModalModel) View() string {
	var title string
	if m.GetMode() == ModalCreate {
		title = "Add Debt"
	} else {
		title = "Edit Debt"
	}

	inputs := m.GetInputs()

	// Build field views
	fields := []string{
		RenderField("ID", inputs[debtFieldID]),
		"",
		RenderField("Label", inputs[debtFieldLabel]),
		"",
		RenderField("Principal", inputs[debtFieldPrincipal]),
		"",
		RenderField("Account", inputs[debtFieldAccount]),
	}

	// Add advanced fields if showing
	if m.IsShowingAdvanced() {
		fields = append(fields, "")
		fields = append(fields, RenderField("Currency (optional)", inputs[debtFieldCurrency]))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	return m.RenderBox(title, content)
}

func (m *DebtModalModel) Validate() error {
	inputs := m.GetInputs()

	if inputs[debtFieldID].Value() == "" {
		return fmt.Errorf("ID cannot be empty")
	}
	if inputs[debtFieldLabel].Value() == "" {
		return fmt.Errorf("label cannot be empty")
	}

	principalStr := inputs[debtFieldPrincipal].Value()
	principal, err := strconv.ParseFloat(principalStr, 64)
	if err != nil {
		return fmt.Errorf("principal must be a number")
	}
	if principal <= 0 {
		return fmt.Errorf("principal must be positive")
	}

	if inputs[debtFieldAccount].Value() == "" {
		return fmt.Errorf("account cannot be empty")
	}

	return nil
}

func (m *DebtModalModel) GetValues() (string, config.Debt, error) {
	inputs := m.GetInputs()

	id := inputs[debtFieldID].Value()
	principal, _ := strconv.ParseFloat(inputs[debtFieldPrincipal].Value(), 64)

	debt := config.Debt{
		Label:     inputs[debtFieldLabel].Value(),
		Principal: principal,
		Account:   inputs[debtFieldAccount].Value(),
		Currency:  inputs[debtFieldCurrency].Value(),
		// Note: For MVP we are not editing Repayment/Interest in the modal
		// We initialize with a default Repayment to satisfy schema if it's new
		Repayment: config.Repayment{
			Schedule: config.Schedule{
				Kind: "recurring",
				Frequency: &config.Frequency{
					Unit:  "month",
					Every: 1,
				},
			},
			Amount: config.RepaymentAmount{
				Mode:  "fixed",
				Value: 0, // Placeholder
			},
		},
	}

	return id, debt, nil
}

func (m *DebtModalModel) SetSize(width, height int) {
	m.BaseModal.SetSize(width, height)
}

func (m *DebtModalModel) GetItemID() string {
	return m.itemID
}
