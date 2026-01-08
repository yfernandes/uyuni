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
	accountFieldID = iota
	accountFieldLabel
	accountFieldType
	accountFieldBalance
	accountFieldCurrency // Advanced field starts here
	accountFieldCount
)

type AccountModalModel struct {
	BaseModal
	itemID string
}

func NewAccountModal(mode ModalMode, account *config.Account, accountID string, width, height int) AccountModalModel {
	inputs := make([]textinput.Model, accountFieldCount)

	// ID field
	inputs[accountFieldID] = textinput.New()
	inputs[accountFieldID].Placeholder = "ID (e.g., checking)"
	inputs[accountFieldID].CharLimit = 50
	inputs[accountFieldID].Width = 40
	if mode == ModalEdit {
		inputs[accountFieldID].SetValue(accountID)
	}

	// Label field
	inputs[accountFieldLabel] = textinput.New()
	inputs[accountFieldLabel].Placeholder = "Account Label"
	inputs[accountFieldLabel].CharLimit = 100
	inputs[accountFieldLabel].Width = 40
	if account != nil {
		inputs[accountFieldLabel].SetValue(account.Label)
	}

	// Type field
	inputs[accountFieldType] = textinput.New()
	inputs[accountFieldType].Placeholder = "Type (checking/savings/investment/cash/credit)"
	inputs[accountFieldType].CharLimit = 20
	inputs[accountFieldType].Width = 40
	if account != nil {
		inputs[accountFieldType].SetValue(account.Type)
	}

	// Balance field
	inputs[accountFieldBalance] = textinput.New()
	inputs[accountFieldBalance].Placeholder = "Start Balance (e.g., 1000.00)"
	inputs[accountFieldBalance].CharLimit = 20
	inputs[accountFieldBalance].Width = 40
	if account != nil {
		inputs[accountFieldBalance].SetValue(fmt.Sprintf("%.2f", account.StartBalance))
	} else {
		inputs[accountFieldBalance].SetValue("0.00")
	}

	// Currency field (advanced)
	inputs[accountFieldCurrency] = textinput.New()
	inputs[accountFieldCurrency].Placeholder = "Currency (e.g., BRL, USD)"
	inputs[accountFieldCurrency].CharLimit = 3
	inputs[accountFieldCurrency].Width = 40
	if account != nil && account.Currency != "" {
		inputs[accountFieldCurrency].SetValue(account.Currency)
	}

	return AccountModalModel{
		BaseModal: NewBaseModal(mode, inputs, accountFieldCurrency, width, height),
		itemID:    accountID,
	}
}

func (m AccountModalModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m AccountModalModel) Update(msg tea.Msg) (AccountModalModel, tea.Cmd) {
	var cmd tea.Cmd
	m.BaseModal, cmd = m.BaseModal.Update(msg)
	return m, cmd
}

func (m AccountModalModel) View() string {
	var title string
	if m.GetMode() == ModalCreate {
		title = "Add Account"
	} else {
		title = "Edit Account"
	}

	inputs := m.GetInputs()

	// Build field views
	fields := []string{
		RenderField("ID", inputs[accountFieldID]),
		"",
		RenderField("Label", inputs[accountFieldLabel]),
		"",
		RenderField("Type", inputs[accountFieldType]),
		"",
		RenderField("Start Balance", inputs[accountFieldBalance]),
	}

	// Add advanced fields if showing
	if m.IsShowingAdvanced() {
		fields = append(fields, "")
		fields = append(fields, RenderField("Currency (optional)", inputs[accountFieldCurrency]))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	return m.RenderBox(title, content)
}

func (m *AccountModalModel) Validate() error {
	inputs := m.GetInputs()

	// Validate ID
	id := inputs[accountFieldID].Value()
	if id == "" {
		return fmt.Errorf("ID cannot be empty")
	}

	// Validate Label
	if inputs[accountFieldLabel].Value() == "" {
		return fmt.Errorf("label cannot be empty")
	}

	// Validate Type
	accountType := inputs[accountFieldType].Value()
	validTypes := map[string]bool{
		"checking":   true,
		"savings":    true,
		"investment": true,
		"cash":       true,
		"credit":     true,
	}
	if !validTypes[accountType] {
		return fmt.Errorf("type must be one of: checking, savings, investment, cash, credit")
	}

	// Validate Balance
	balanceStr := inputs[accountFieldBalance].Value()
	balance, err := strconv.ParseFloat(balanceStr, 64)
	if err != nil {
		return fmt.Errorf("balance must be a valid number")
	}
	if balance < 0 {
		return fmt.Errorf("balance cannot be negative")
	}

	// Validate Currency (optional)
	currency := inputs[accountFieldCurrency].Value()
	if currency != "" && len(currency) != 3 {
		return fmt.Errorf("currency must be a 3-letter code (e.g., BRL, USD)")
	}

	return nil
}

func (m *AccountModalModel) GetValues() (string, config.Account, error) {
	inputs := m.GetInputs()

	id := inputs[accountFieldID].Value()

	balance, err := strconv.ParseFloat(inputs[accountFieldBalance].Value(), 64)
	if err != nil {
		return "", config.Account{}, err
	}

	account := config.Account{
		Label:        inputs[accountFieldLabel].Value(),
		Type:         inputs[accountFieldType].Value(),
		StartBalance: balance,
		Currency:     inputs[accountFieldCurrency].Value(),
	}

	return id, account, nil
}

func (m *AccountModalModel) SetSize(width, height int) {
	m.BaseModal.SetSize(width, height)
}

func (m *AccountModalModel) GetItemID() string {
	return m.itemID
}
