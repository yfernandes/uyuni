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
	purchaseConfigFieldID = iota
	purchaseConfigFieldLabel
	purchaseConfigFieldCost
	purchaseConfigFieldPriority
	purchaseConfigFieldAccount
	purchaseConfigFieldQuantity
	purchaseConfigFieldPlannedMonth
	purchaseConfigFieldCount
)

type PurchaseConfigModalModel struct {
	BaseModal
	itemID string
}

func NewPurchaseConfigModal(mode ModalMode, purchase *config.PurchaseNode, purchaseID string, width, height int) PurchaseConfigModalModel {
	inputs := make([]textinput.Model, purchaseConfigFieldCount)

	// ID
	inputs[purchaseConfigFieldID] = textinput.New()
	inputs[purchaseConfigFieldID].Placeholder = "ID Path (e.g., gadgets.laptop)"
	inputs[purchaseConfigFieldID].CharLimit = 100
	inputs[purchaseConfigFieldID].Width = 40
	if mode == ModalEdit {
		inputs[purchaseConfigFieldID].SetValue(purchaseID)
	}

	// Label
	inputs[purchaseConfigFieldLabel] = textinput.New()
	inputs[purchaseConfigFieldLabel].Placeholder = "Label"
	inputs[purchaseConfigFieldLabel].CharLimit = 100
	inputs[purchaseConfigFieldLabel].Width = 40
	if purchase != nil {
		inputs[purchaseConfigFieldLabel].SetValue(purchase.Label)
	}

	// Cost
	inputs[purchaseConfigFieldCost] = textinput.New()
	inputs[purchaseConfigFieldCost].Placeholder = "Cost (0 for categories)"
	inputs[purchaseConfigFieldCost].CharLimit = 20
	inputs[purchaseConfigFieldCost].Width = 40
	if purchase != nil {
		inputs[purchaseConfigFieldCost].SetValue(fmt.Sprintf("%.2f", purchase.Cost))
	} else {
		inputs[purchaseConfigFieldCost].SetValue("0.00")
	}

	// Priority
	inputs[purchaseConfigFieldPriority] = textinput.New()
	inputs[purchaseConfigFieldPriority].Placeholder = "Priority Level (e.g., 1)"
	inputs[purchaseConfigFieldPriority].CharLimit = 5
	inputs[purchaseConfigFieldPriority].Width = 40
	if purchase != nil {
		if purchase.Priority != nil {
			inputs[purchaseConfigFieldPriority].SetValue(strconv.Itoa(purchase.Priority.Level))
		} else if purchase.P != nil {
			inputs[purchaseConfigFieldPriority].SetValue(strconv.Itoa(*purchase.P))
		}
	}

	// Account
	inputs[purchaseConfigFieldAccount] = textinput.New()
	inputs[purchaseConfigFieldAccount].Placeholder = "Account (optional)"
	inputs[purchaseConfigFieldAccount].CharLimit = 50
	inputs[purchaseConfigFieldAccount].Width = 40
	if purchase != nil {
		inputs[purchaseConfigFieldAccount].SetValue(purchase.Account)
	}

	// Quantity
	inputs[purchaseConfigFieldQuantity] = textinput.New()
	inputs[purchaseConfigFieldQuantity].Placeholder = "Quantity (default 1)"
	inputs[purchaseConfigFieldQuantity].CharLimit = 5
	inputs[purchaseConfigFieldQuantity].Width = 40
	if purchase != nil && purchase.Quantity > 0 {
		inputs[purchaseConfigFieldQuantity].SetValue(strconv.Itoa(purchase.Quantity))
	} else {
		inputs[purchaseConfigFieldQuantity].SetValue("1")
	}

	// Planned Month (Advanced)
	inputs[purchaseConfigFieldPlannedMonth] = textinput.New()
	inputs[purchaseConfigFieldPlannedMonth].Placeholder = "Planned Month (YYYY-MM)"
	inputs[purchaseConfigFieldPlannedMonth].CharLimit = 7
	inputs[purchaseConfigFieldPlannedMonth].Width = 40
	if purchase != nil {
		inputs[purchaseConfigFieldPlannedMonth].SetValue(purchase.PlannedMonth)
	}

	return PurchaseConfigModalModel{
		BaseModal: NewBaseModal(mode, inputs, purchaseConfigFieldPlannedMonth, width, height),
		itemID:    purchaseID,
	}
}

func (m PurchaseConfigModalModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m PurchaseConfigModalModel) Update(msg tea.Msg) (PurchaseConfigModalModel, tea.Cmd) {
	var cmd tea.Cmd
	m.BaseModal, cmd = m.BaseModal.Update(msg)
	return m, cmd
}

func (m PurchaseConfigModalModel) View() string {
	var title string
	if m.GetMode() == ModalCreate {
		title = "Add Purchase"
	} else {
		title = "Edit Purchase"
	}

	inputs := m.GetInputs()

	fields := []string{
		RenderField("ID (Path)", inputs[purchaseConfigFieldID]),
		"",
		RenderField("Label", inputs[purchaseConfigFieldLabel]),
		"",
		RenderField("Cost", inputs[purchaseConfigFieldCost]),
		"",
		RenderField("Priority", inputs[purchaseConfigFieldPriority]),
		"",
		RenderField("Account", inputs[purchaseConfigFieldAccount]),
		"",
		RenderField("Quantity", inputs[purchaseConfigFieldQuantity]),
	}

	if m.IsShowingAdvanced() {
		fields = append(fields, "")
		fields = append(fields, RenderField("Planned Month (optional)", inputs[purchaseConfigFieldPlannedMonth]))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	return m.RenderBox(title, content)
}

func (m *PurchaseConfigModalModel) Validate() error {
	inputs := m.GetInputs()

	if inputs[purchaseConfigFieldID].Value() == "" {
		return fmt.Errorf("ID cannot be empty")
	}
	if strings.HasPrefix(inputs[purchaseConfigFieldID].Value(), ".") || strings.HasSuffix(inputs[purchaseConfigFieldID].Value(), ".") {
		return fmt.Errorf("ID cannot start or end with '.'")
	}

	costStr := inputs[purchaseConfigFieldCost].Value()
	cost, err := strconv.ParseFloat(costStr, 64)
	if err != nil || cost < 0 {
		return fmt.Errorf("cost must be a non-negative number")
	}

	qtyStr := inputs[purchaseConfigFieldQuantity].Value()
	qty, err := strconv.Atoi(qtyStr)
	if err != nil || qty < 1 {
		return fmt.Errorf("quantity must be at least 1")
	}

	priorityStr := inputs[purchaseConfigFieldPriority].Value()
	if priorityStr != "" {
		_, err := strconv.Atoi(priorityStr)
		if err != nil {
			return fmt.Errorf("priority must be an integer")
		}
	}

	return nil
}

func (m *PurchaseConfigModalModel) GetValues() (string, config.PurchaseNode, error) {
	inputs := m.GetInputs()

	id := inputs[purchaseConfigFieldID].Value()
	cost, _ := strconv.ParseFloat(inputs[purchaseConfigFieldCost].Value(), 64)
	qty, _ := strconv.Atoi(inputs[purchaseConfigFieldQuantity].Value())

	var priority *config.Priority
	priorityStr := inputs[purchaseConfigFieldPriority].Value()
	if priorityStr != "" {
		level, _ := strconv.Atoi(priorityStr)
		priority = &config.Priority{
			Level: level,
			Mode:  "absolute", // Default to absolute for config editing
		}
	}

	purchase := config.PurchaseNode{
		Label:        inputs[purchaseConfigFieldLabel].Value(),
		Cost:         cost,
		Quantity:     qty,
		Priority:     priority,
		Account:      inputs[purchaseConfigFieldAccount].Value(),
		PlannedMonth: inputs[purchaseConfigFieldPlannedMonth].Value(),
	}

	return id, purchase, nil
}

func (m *PurchaseConfigModalModel) SetSize(width, height int) {
	m.BaseModal.SetSize(width, height)
}

func (m *PurchaseConfigModalModel) GetItemID() string {
	return m.itemID
}
