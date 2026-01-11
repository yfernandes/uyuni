package components

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/utils"
	"github.com/yfernandes/yamlang/internal/config"
)

const (
	expenseAddFieldLabel = iota
	expenseAddFieldID
	expenseAddFieldCost
	expenseAddFieldAccount
	expenseAddFieldQuantity
	expenseAddFieldCount
)

type ExpenseAddModalModel struct {
	BaseModal

	// Context from selection
	parentID   string
	parentNode *config.ExpenseNode

	// Selectors
	relationshipIdx int // 0=child, 1=sibling
	typeIdx        int // 0=category, 1=item

	// ID management
	manualIDEdit  bool
	lastLabelValue string
}

func NewExpenseAddModal(selectedID string, selectedNode *config.ExpenseNode, width, height int, typeIdx int) ExpenseAddModalModel {
	inputs := make([]textinput.Model, expenseAddFieldCount)

	// Label field
	inputs[expenseAddFieldLabel] = textinput.New()
	inputs[expenseAddFieldLabel].Placeholder = "Label (required)"
	inputs[expenseAddFieldLabel].CharLimit = 100
	inputs[expenseAddFieldLabel].Width = 40

	// ID field (auto-generated, editable with preview)
	inputs[expenseAddFieldID] = textinput.New()
	inputs[expenseAddFieldID].Placeholder = "ID (auto-generated from label)"
	inputs[expenseAddFieldID].CharLimit = 100
	inputs[expenseAddFieldID].Width = 40

	// Cost field
	inputs[expenseAddFieldCost] = textinput.New()
	inputs[expenseAddFieldCost].Placeholder = "Cost"
	inputs[expenseAddFieldCost].CharLimit = 15
	inputs[expenseAddFieldCost].Width = 40

	// Account field
	inputs[expenseAddFieldAccount] = textinput.New()
	inputs[expenseAddFieldAccount].Placeholder = "Account (optional)"
	inputs[expenseAddFieldAccount].CharLimit = 50
	inputs[expenseAddFieldAccount].Width = 40

	// Quantity field
	inputs[expenseAddFieldQuantity] = textinput.New()
	inputs[expenseAddFieldQuantity].Placeholder = "Quantity (default: 1)"
	inputs[expenseAddFieldQuantity].CharLimit = 10
	inputs[expenseAddFieldQuantity].Width = 40

	modal := ExpenseAddModalModel{
		BaseModal: BaseModal{
			mode:         ModalCreate,
			inputs:       inputs,
			focused:      0, // Start on label field
			err:          nil,
			width:        width,
			height:       height,
			showAdvanced: false,
			advancedFrom: expenseAddFieldCount, // All fields visible; advanced fields start after
		},
		parentID:        selectedID,
		parentNode:      selectedNode,
		relationshipIdx: 0, // Default to child
		typeIdx:         typeIdx, // Passed from caller (0=category, 1=item)
		manualIDEdit:    false,
		lastLabelValue:  "",
	}


	// Focus the label field
	if len(modal.inputs) > 0 {
		modal.inputs[0].Focus()
	}

	return modal
}

func (m ExpenseAddModalModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m ExpenseAddModalModel) Update(msg tea.Msg) (ExpenseAddModalModel, tea.Cmd) {
	var cmd tea.Cmd


	switch msg := msg.(type) {
	case tea.KeyMsg:
		keyStr := msg.String()
		switch keyStr {
		case "left":
			// Cycle selectors with left arrow
			m.relationshipIdx = (m.relationshipIdx + 1) % 2
			return m, nil

		case "right":
			// Cycle selectors with right arrow
			m.typeIdx = (m.typeIdx + 1) % 2
			return m, nil
		}
	}

	// Delegate to BaseModal for input handling (Tab, navigation, etc.)
	oldFocused := m.focused
	m.BaseModal, cmd = m.BaseModal.Update(msg)

	// Generate ID when user first fills in the label and leaves that field
	if oldFocused == expenseAddFieldLabel && m.focused != expenseAddFieldLabel {
		currentLabel := m.inputs[expenseAddFieldLabel].Value()
		if currentLabel != "" && !m.manualIDEdit && m.inputs[expenseAddFieldID].Value() == "" {
			idSuffix := utils.LabelToID(currentLabel)
			relationships := []string{"child", "sibling"}
			parentPath, _ := utils.InferParentPath(m.parentID, relationships[m.relationshipIdx])
			fullID := utils.BuildFullID(parentPath, idSuffix)
			m.inputs[expenseAddFieldID].SetValue(fullID)
		}
	}

	// Detect manual ID edits when user is in the ID field
	if m.focused == expenseAddFieldID {
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			// Any keystroke while focused on ID field means manual edit
			switch keyMsg.String() {
			case "up", "down", "tab", "shift+tab", "esc":
				// Navigation doesn't count as edit
			default:
				if m.inputs[expenseAddFieldID].Value() != "" {
					m.manualIDEdit = true
				}
			}
		}
	}

	return m, cmd
}

func (m ExpenseAddModalModel) View() string {

	relationships := []string{"Child", "Sibling"}
	types := []string{"Category", "Item"}

	// Build field list based on type
	var fields []string

	// Relationship selector - render as custom text
	relDisplay := m.renderSelector(relationships, m.relationshipIdx, false)
	catppuccinSapphire := lipgloss.Color("#74c7ec")
	labelStyle := lipgloss.NewStyle().Foreground(catppuccinSapphire).Bold(true).Width(20)
	fields = append(fields, lipgloss.JoinHorizontal(lipgloss.Left, labelStyle.Render("Add as:"), " ", relDisplay))
	fields = append(fields, "")

	// Type selector - render as custom text
	typeDisplay := m.renderSelector(types, m.typeIdx, false)
	fields = append(fields, lipgloss.JoinHorizontal(lipgloss.Left, labelStyle.Render("Type:"), " ", typeDisplay))
	fields = append(fields, "")

	// Label field (always visible)
	fields = append(fields, RenderField("Label", m.inputs[expenseAddFieldLabel]))
	fields = append(fields, "")

	// ID field (always visible, with hint)
	idFieldView := RenderField("ID", m.inputs[expenseAddFieldID])
	if m.manualIDEdit {
		idFieldView += " (edited)"
	} else {
		idFieldView += " (auto)"
	}
	fields = append(fields, idFieldView)

	// Item-specific fields (shown only if type is Item)
	if m.typeIdx == 1 {
		fields = append(fields, "")
		fields = append(fields, RenderField("Cost", m.inputs[expenseAddFieldCost]))
		fields = append(fields, "")
		fields = append(fields, RenderField("Account", m.inputs[expenseAddFieldAccount]))
		fields = append(fields, "")
		fields = append(fields, RenderField("Quantity", m.inputs[expenseAddFieldQuantity]))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	return m.RenderBox("Add Expense", content)
}

func (m ExpenseAddModalModel) renderSelector(options []string, selectedIdx int, focused bool) string {
	var parts []string
	for i, opt := range options {
		if i == selectedIdx {
			if focused {
				parts = append(parts, fmt.Sprintf("[%s]", opt))
			} else {
				parts = append(parts, fmt.Sprintf("<%s>", opt))
			}
		} else {
			parts = append(parts, opt)
		}
	}

	result := strings.Join(parts, " | ")
	if focused {
		result = "◀ " + result + " ▶"
	}
	return result
}

func (m ExpenseAddModalModel) Validate() error {
	// Label required
	label := m.inputs[expenseAddFieldLabel].Value()
	if label == "" {
		return fmt.Errorf("label is required")
	}

	// ID required and valid format
	id := m.inputs[expenseAddFieldID].Value()
	if id == "" {
		return fmt.Errorf("ID is required")
	}
	if strings.HasPrefix(id, ".") || strings.HasSuffix(id, ".") {
		return fmt.Errorf("ID cannot start or end with '.'")
	}
	if strings.Contains(id, "..") {
		return fmt.Errorf("ID cannot contain consecutive dots")
	}

	// Item-specific validation
	if m.typeIdx == 1 {
		costStr := m.inputs[expenseAddFieldCost].Value()
		if costStr == "" {
			return fmt.Errorf("cost is required for items")
		}

		cost, err := strconv.ParseFloat(costStr, 64)
		if err != nil || cost <= 0 {
			return fmt.Errorf("cost must be a positive number")
		}

		qtyStr := m.inputs[expenseAddFieldQuantity].Value()
		if qtyStr != "" {
			qty, err := strconv.Atoi(qtyStr)
			if err != nil || qty < 1 {
				return fmt.Errorf("quantity must be at least 1")
			}
		}
	}

	return nil
}

func (m ExpenseAddModalModel) GetValues() (string, config.ExpenseNode, error) {
	fullID := m.inputs[expenseAddFieldID].Value()

	expense := config.ExpenseNode{
		Label: m.inputs[expenseAddFieldLabel].Value(),
	}

	if m.typeIdx == 0 {
		// Category mode: initialize children map, cost = 0
		expense.Children = make(map[string]config.ExpenseNode)
		expense.Cost = 0
	} else {
		// Item mode: parse cost and optional fields
		cost, _ := strconv.ParseFloat(m.inputs[expenseAddFieldCost].Value(), 64)
		expense.Cost = cost

		if account := m.inputs[expenseAddFieldAccount].Value(); account != "" {
			expense.Account = account
		}

		if qtyStr := m.inputs[expenseAddFieldQuantity].Value(); qtyStr != "" {
			qty, _ := strconv.Atoi(qtyStr)
			expense.Quantity = qty
		} else {
			expense.Quantity = 1
		}
	}

	return fullID, expense, nil
}

func (m ExpenseAddModalModel) SetError(err error) {
	m.err = err
}

func (m ExpenseAddModalModel) GetError() error {
	return m.err
}
