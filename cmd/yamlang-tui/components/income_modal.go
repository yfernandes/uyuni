package components

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

const (
	incomeFieldID = iota
	incomeFieldLabel
	incomeFieldKind
	incomeFieldAccount // Required if kind=base
	incomeFieldAmount  // Required if kind=base
	incomeFieldInputs  // Required if kind=derived (comma separated)
	incomeFieldRate    // Optional if kind=derived
	incomeFieldCurrency // Advanced
	incomeFieldCount
)

type IncomeModalModel struct {
	BaseModal
	itemID string
}

func NewIncomeModal(mode ModalMode, income *config.Income, incomeID string, width, height int) IncomeModalModel {
	inputs := make([]textinput.Model, incomeFieldCount)

	// ID field
	inputs[incomeFieldID] = textinput.New()
	inputs[incomeFieldID].Placeholder = "ID (e.g., salary)"
	inputs[incomeFieldID].CharLimit = 50
	inputs[incomeFieldID].Width = 40
	if mode == ModalEdit {
		inputs[incomeFieldID].SetValue(incomeID)
	}

	// Label field
	inputs[incomeFieldLabel] = textinput.New()
	inputs[incomeFieldLabel].Placeholder = "Label"
	inputs[incomeFieldLabel].CharLimit = 100
	inputs[incomeFieldLabel].Width = 40
	if income != nil {
		inputs[incomeFieldLabel].SetValue(income.Label)
	}

	// Kind field
	inputs[incomeFieldKind] = textinput.New()
	inputs[incomeFieldKind].Placeholder = "Kind (base/derived)"
	inputs[incomeFieldKind].CharLimit = 20
	inputs[incomeFieldKind].Width = 40
	if income != nil {
		inputs[incomeFieldKind].SetValue(income.Kind)
	} else {
		inputs[incomeFieldKind].SetValue("base") // Default
	}

	// Account field
	inputs[incomeFieldAccount] = textinput.New()
	inputs[incomeFieldAccount].Placeholder = "Account (for base income)"
	inputs[incomeFieldAccount].CharLimit = 50
	inputs[incomeFieldAccount].Width = 40
	if income != nil {
		inputs[incomeFieldAccount].SetValue(income.Account)
	}

	// Amount field
	inputs[incomeFieldAmount] = textinput.New()
	inputs[incomeFieldAmount].Placeholder = "Amount (e.g. 5000.00)"
	inputs[incomeFieldAmount].CharLimit = 20
	inputs[incomeFieldAmount].Width = 40
	if income != nil {
		inputs[incomeFieldAmount].SetValue(fmt.Sprintf("%.2f", income.Amount))
	} else {
		inputs[incomeFieldAmount].SetValue("0.00")
	}

	// Inputs (for derived)
	inputs[incomeFieldInputs] = textinput.New()
	inputs[incomeFieldInputs].Placeholder = "Inputs (comma separated IDs)"
	inputs[incomeFieldInputs].CharLimit = 100
	inputs[incomeFieldInputs].Width = 40
	if income != nil && income.Formula != nil {
		inputs[incomeFieldInputs].SetValue(strings.Join(income.Formula.Inputs, ","))
	}

	// Rate (for derived)
	inputs[incomeFieldRate] = textinput.New()
	inputs[incomeFieldRate].Placeholder = "Rate (e.g. 0.1 for 10%)"
	inputs[incomeFieldRate].CharLimit = 20
	inputs[incomeFieldRate].Width = 40
	if income != nil && income.Formula != nil {
		inputs[incomeFieldRate].SetValue(fmt.Sprintf("%g", income.Formula.Rate))
	}

	// Currency (advanced)
	inputs[incomeFieldCurrency] = textinput.New()
	inputs[incomeFieldCurrency].Placeholder = "Currency (e.g., BRL)"
	inputs[incomeFieldCurrency].CharLimit = 3
	inputs[incomeFieldCurrency].Width = 40
	if income != nil && income.Currency != "" {
		inputs[incomeFieldCurrency].SetValue(income.Currency)
	}

	return IncomeModalModel{
		BaseModal: NewBaseModal(mode, inputs, incomeFieldCurrency, width, height),
		itemID:    incomeID,
	}
}

func (m IncomeModalModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m IncomeModalModel) Update(msg tea.Msg) (IncomeModalModel, tea.Cmd) {
	var cmd tea.Cmd
	m.BaseModal, cmd = m.BaseModal.Update(msg)
	return m, cmd
}

func (m IncomeModalModel) View() string {
	var title string
	if m.GetMode() == ModalCreate {
		title = "Add Income"
	} else {
		title = "Edit Income"
	}

	inputs := m.GetInputs()
	kind := inputs[incomeFieldKind].Value()
	isDerived := kind == "derived"

	// Basic fields
	fields := []string{
		RenderField("ID", inputs[incomeFieldID]),
		"",
		RenderField("Label", inputs[incomeFieldLabel]),
		"",
		RenderField("Kind (base/derived)", inputs[incomeFieldKind]),
	}

	// Conditional fields
	if isDerived {
		fields = append(fields, "", RenderField("Inputs (comma sep.)", inputs[incomeFieldInputs]))
		fields = append(fields, "", RenderField("Rate (optional)", inputs[incomeFieldRate]))
	} else {
		fields = append(fields, "", RenderField("Account", inputs[incomeFieldAccount]))
		fields = append(fields, "", RenderField("Amount", inputs[incomeFieldAmount]))
	}

	// Advanced fields
	if m.IsShowingAdvanced() {
		fields = append(fields, "")
		fields = append(fields, RenderField("Currency (optional)", inputs[incomeFieldCurrency]))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	return m.RenderBox(title, content)
}

func (m *IncomeModalModel) Validate() error {
	inputs := m.GetInputs()

	if inputs[incomeFieldID].Value() == "" {
		return fmt.Errorf("ID cannot be empty")
	}
	if inputs[incomeFieldLabel].Value() == "" {
		return fmt.Errorf("label cannot be empty")
	}

	kind := inputs[incomeFieldKind].Value()
	if kind != "base" && kind != "derived" {
		return fmt.Errorf("kind must be 'base' or 'derived'")
	}

	if kind == "base" {
		if inputs[incomeFieldAccount].Value() == "" {
			return fmt.Errorf("account is required for base income")
		}
		
		amountStr := inputs[incomeFieldAmount].Value()
		amount, err := strconv.ParseFloat(amountStr, 64)
		if err != nil {
			return fmt.Errorf("amount must be a number")
		}
		if amount <= 0 {
			return fmt.Errorf("amount must be positive")
		}
	}

	if kind == "derived" {
		if inputs[incomeFieldInputs].Value() == "" {
			return fmt.Errorf("inputs are required for derived income")
		}
		
		rateStr := inputs[incomeFieldRate].Value()
		if rateStr != "" {
			_, err := strconv.ParseFloat(rateStr, 64)
			if err != nil {
				return fmt.Errorf("rate must be a number")
			}
		}
	}

	return nil
}

func (m *IncomeModalModel) GetValues() (string, config.Income, error) {
	inputs := m.GetInputs()

	id := inputs[incomeFieldID].Value()
	kind := inputs[incomeFieldKind].Value()
	
	income := config.Income{
		Label:    inputs[incomeFieldLabel].Value(),
		Kind:     kind,
		Currency: inputs[incomeFieldCurrency].Value(),
	}

	if kind == "base" {
		amount, _ := strconv.ParseFloat(inputs[incomeFieldAmount].Value(), 64)
		income.Account = inputs[incomeFieldAccount].Value()
		income.Amount = amount
	} else {
		// Derived
		inputStr := inputs[incomeFieldInputs].Value()
		inputList := strings.Split(inputStr, ",")
		for i := range inputList {
			inputList[i] = strings.TrimSpace(inputList[i])
		}
		
		rate := 0.0
		if r := inputs[incomeFieldRate].Value(); r != "" {
			rate, _ = strconv.ParseFloat(r, 64)
		}

		income.Formula = &config.Formula{
			Inputs: inputList,
			Rate:   rate,
		}
	}

	return id, income, nil
}

func (m *IncomeModalModel) SetSize(width, height int) {
	m.BaseModal.SetSize(width, height)
}

func (m *IncomeModalModel) GetItemID() string {
	return m.itemID
}
