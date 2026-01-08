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
	expenseFieldID = iota
	expenseFieldLabel
	expenseFieldCost
	expenseFieldAccount
	expenseFieldQuantity
	expenseFieldCount
)

type ExpenseModalModel struct {
	BaseModal
	itemID string
}

func NewExpenseModal(mode ModalMode, expense *config.ExpenseNode, expenseID string, width, height int) ExpenseModalModel {
	inputs := make([]textinput.Model, expenseFieldCount)

	// ID field (Path)
	inputs[expenseFieldID] = textinput.New()
	inputs[expenseFieldID].Placeholder = "ID Path (e.g., housing.rent)"
	inputs[expenseFieldID].CharLimit = 100
	inputs[expenseFieldID].Width = 40
	if mode == ModalEdit {
		inputs[expenseFieldID].SetValue(expenseID)
		// ID is usually read-only in edit, but for flattening/moving we might want to allow it?
		// For now, let's keep it editable but typically treating it as a new key if changed is complex.
		// Let's assume standard behavior: ID is key. If you change it, it's a new item? 
		// Or strictly read-only for simplicity in this MVP.
		// Actually, let's allow editing ID if we want to "rename/move", but that's hard.
		// So let's make it read-only-ish or just pre-filled.
		// If the user changes it, we create new and delete old? 
		// For now, let's stick to simple: Create = set ID. Edit = ID read-only.
		inputs[expenseFieldID].Blur() // Maybe? No, BaseModal focuses first.
	}

	// Label field
	inputs[expenseFieldLabel] = textinput.New()
	inputs[expenseFieldLabel].Placeholder = "Label"
	inputs[expenseFieldLabel].CharLimit = 100
	inputs[expenseFieldLabel].Width = 40
	if expense != nil {
		inputs[expenseFieldLabel].SetValue(expense.Label)
	}

	// Cost field
	inputs[expenseFieldCost] = textinput.New()
	inputs[expenseFieldCost].Placeholder = "Cost (0 for categories)"
	inputs[expenseFieldCost].CharLimit = 20
	inputs[expenseFieldCost].Width = 40
	if expense != nil {
		inputs[expenseFieldCost].SetValue(fmt.Sprintf("%.2f", expense.Cost))
	} else {
		inputs[expenseFieldCost].SetValue("0.00")
	}

	// Account field
	inputs[expenseFieldAccount] = textinput.New()
	inputs[expenseFieldAccount].Placeholder = "Account (e.g., checking)"
	inputs[expenseFieldAccount].CharLimit = 50
	inputs[expenseFieldAccount].Width = 40
	if expense != nil {
		inputs[expenseFieldAccount].SetValue(expense.Account)
	}

	// Quantity field
	inputs[expenseFieldQuantity] = textinput.New()
	inputs[expenseFieldQuantity].Placeholder = "Quantity (default 1)"
	inputs[expenseFieldQuantity].CharLimit = 5
	inputs[expenseFieldQuantity].Width = 40
	if expense != nil && expense.Quantity > 0 {
		inputs[expenseFieldQuantity].SetValue(strconv.Itoa(expense.Quantity))
	} else {
		inputs[expenseFieldQuantity].SetValue("1")
	}

	return ExpenseModalModel{
		BaseModal: NewBaseModal(mode, inputs, expenseFieldQuantity+1, width, height),
		itemID:    expenseID,
	}
}

func (m ExpenseModalModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m ExpenseModalModel) Update(msg tea.Msg) (ExpenseModalModel, tea.Cmd) {
	var cmd tea.Cmd
	m.BaseModal, cmd = m.BaseModal.Update(msg)
	return m, cmd
}

func (m ExpenseModalModel) View() string {
	var title string
	if m.GetMode() == ModalCreate {
		title = "Add Expense"
	} else {
		title = "Edit Expense"
	}

	inputs := m.GetInputs()

	// Build field views
	fields := []string{
		RenderField("ID (Path)", inputs[expenseFieldID]),
		"",
		RenderField("Label", inputs[expenseFieldLabel]),
		"",
		RenderField("Cost", inputs[expenseFieldCost]),
		"",
		RenderField("Account", inputs[expenseFieldAccount]),
		"",
		RenderField("Quantity", inputs[expenseFieldQuantity]),
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	return m.RenderBox(title, content)
}

func (m *ExpenseModalModel) Validate() error {
	inputs := m.GetInputs()

	id := inputs[expenseFieldID].Value()
	if id == "" {
		return fmt.Errorf("ID cannot be empty")
	}
	// Validate dot separated
	if strings.HasPrefix(id, ".") || strings.HasSuffix(id, ".") {
		return fmt.Errorf("ID cannot start or end with '.'")
	}

	costStr := inputs[expenseFieldCost].Value()
	cost, err := strconv.ParseFloat(costStr, 64)
	if err != nil || cost < 0 {
		return fmt.Errorf("cost must be a non-negative number")
	}

	qtyStr := inputs[expenseFieldQuantity].Value()
	qty, err := strconv.Atoi(qtyStr)
	if err != nil || qty < 1 {
		return fmt.Errorf("quantity must be at least 1")
	}

	return nil
}

func (m *ExpenseModalModel) GetValues() (string, config.ExpenseNode, error) {
	inputs := m.GetInputs()

	id := inputs[expenseFieldID].Value()
	cost, _ := strconv.ParseFloat(inputs[expenseFieldCost].Value(), 64)
	qty, _ := strconv.Atoi(inputs[expenseFieldQuantity].Value())

	expense := config.ExpenseNode{
		Label:    inputs[expenseFieldLabel].Value(),
		Cost:     cost,
		Account:  inputs[expenseFieldAccount].Value(),
		Quantity: qty,
		// Note: We don't handle Children here, as this modal edits a single node.
		// The update logic in update.go must preserve children if they exist.
	}

	return id, expense, nil
}

func (m *ExpenseModalModel) SetSize(width, height int) {
	m.BaseModal.SetSize(width, height)
}

func (m *ExpenseModalModel) GetItemID() string {
	return m.itemID
}
