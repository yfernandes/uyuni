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
	purchaseAddFieldLabel = iota
	purchaseAddFieldID
	purchaseAddFieldCost
	purchaseAddFieldAccount
	purchaseAddFieldPriority
	purchaseAddFieldQuantity
	purchaseAddFieldCount
)

type PurchaseAddModalModel struct {
	BaseModal

	// Context from selection
	parentID   string
	parentNode *config.PurchaseNode

	// Selectors
	relationshipIdx int // 0=child, 1=sibling
	typeIdx        int // 0=category, 1=item

	// ID management
	manualIDEdit   bool
	lastLabelValue string
}

func NewPurchaseAddModal(selectedID string, selectedNode *config.PurchaseNode, width, height int, typeIdx int) PurchaseAddModalModel {
	inputs := make([]textinput.Model, purchaseAddFieldCount)

	// Label field
	inputs[purchaseAddFieldLabel] = textinput.New()
	inputs[purchaseAddFieldLabel].Placeholder = "Label (required)"
	inputs[purchaseAddFieldLabel].CharLimit = 100
	inputs[purchaseAddFieldLabel].Width = 40

	// ID field (auto-generated, editable with preview)
	inputs[purchaseAddFieldID] = textinput.New()
	inputs[purchaseAddFieldID].Placeholder = "ID (auto-generated from label)"
	inputs[purchaseAddFieldID].CharLimit = 100
	inputs[purchaseAddFieldID].Width = 40

	// Cost field
	inputs[purchaseAddFieldCost] = textinput.New()
	inputs[purchaseAddFieldCost].Placeholder = "Cost"
	inputs[purchaseAddFieldCost].CharLimit = 15
	inputs[purchaseAddFieldCost].Width = 40

	// Account field
	inputs[purchaseAddFieldAccount] = textinput.New()
	inputs[purchaseAddFieldAccount].Placeholder = "Account (optional)"
	inputs[purchaseAddFieldAccount].CharLimit = 50
	inputs[purchaseAddFieldAccount].Width = 40

	// Priority field
	inputs[purchaseAddFieldPriority] = textinput.New()
	inputs[purchaseAddFieldPriority].Placeholder = "Priority (optional)"
	inputs[purchaseAddFieldPriority].CharLimit = 10
	inputs[purchaseAddFieldPriority].Width = 40

	// Quantity field
	inputs[purchaseAddFieldQuantity] = textinput.New()
	inputs[purchaseAddFieldQuantity].Placeholder = "Quantity (default: 1)"
	inputs[purchaseAddFieldQuantity].CharLimit = 10
	inputs[purchaseAddFieldQuantity].Width = 40

	modal := PurchaseAddModalModel{
		BaseModal: BaseModal{
			mode:         ModalCreate,
			inputs:       inputs,
			focused:      0, // Start on label field
			err:          nil,
			width:        width,
			height:       height,
			showAdvanced: false,
			advancedFrom: purchaseAddFieldCount, // All fields visible; advanced fields start after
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

func (m PurchaseAddModalModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m PurchaseAddModalModel) Update(msg tea.Msg) (PurchaseAddModalModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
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
	if oldFocused == purchaseAddFieldLabel && m.focused != purchaseAddFieldLabel {
		currentLabel := m.inputs[purchaseAddFieldLabel].Value()
		if currentLabel != "" && !m.manualIDEdit && m.inputs[purchaseAddFieldID].Value() == "" {
			idSuffix := utils.LabelToID(currentLabel)
			relationships := []string{"child", "sibling"}
			parentPath, _ := utils.InferParentPath(m.parentID, relationships[m.relationshipIdx])
			fullID := utils.BuildFullID(parentPath, idSuffix)
			m.inputs[purchaseAddFieldID].SetValue(fullID)
		}
	}

	// Detect manual ID edits when user is in the ID field
	if m.focused == purchaseAddFieldID {
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			// Any keystroke while focused on ID field means manual edit
			switch keyMsg.String() {
			case "up", "down", "tab", "shift+tab", "esc":
				// Navigation doesn't count as edit
			default:
				if m.inputs[purchaseAddFieldID].Value() != "" {
					m.manualIDEdit = true
				}
			}
		}
	}

	return m, cmd
}

func (m PurchaseAddModalModel) View() string {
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
	fields = append(fields, RenderField("Label", m.inputs[purchaseAddFieldLabel]))
	fields = append(fields, "")

	// ID field (always visible, with hint)
	idFieldView := RenderField("ID", m.inputs[purchaseAddFieldID])
	if m.manualIDEdit {
		idFieldView += " (edited)"
	} else {
		idFieldView += " (auto)"
	}
	fields = append(fields, idFieldView)

	// Item-specific fields (shown only if type is Item)
	if m.typeIdx == 1 {
		fields = append(fields, "")
		fields = append(fields, RenderField("Cost", m.inputs[purchaseAddFieldCost]))
		fields = append(fields, "")
		fields = append(fields, RenderField("Account", m.inputs[purchaseAddFieldAccount]))
		fields = append(fields, "")
		fields = append(fields, RenderField("Priority", m.inputs[purchaseAddFieldPriority]))
		fields = append(fields, "")
		fields = append(fields, RenderField("Quantity", m.inputs[purchaseAddFieldQuantity]))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	return m.RenderBox("Add Purchase", content)
}

func (m PurchaseAddModalModel) renderSelector(options []string, selectedIdx int, focused bool) string {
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

func (m PurchaseAddModalModel) Validate() error {
	// Label required
	label := m.inputs[purchaseAddFieldLabel].Value()
	if label == "" {
		return fmt.Errorf("label is required")
	}

	// ID required and valid format
	id := m.inputs[purchaseAddFieldID].Value()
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
		costStr := m.inputs[purchaseAddFieldCost].Value()
		if costStr == "" {
			return fmt.Errorf("cost is required for items")
		}

		cost, err := strconv.ParseFloat(costStr, 64)
		if err != nil || cost <= 0 {
			return fmt.Errorf("cost must be a positive number")
		}

		qtyStr := m.inputs[purchaseAddFieldQuantity].Value()
		if qtyStr != "" {
			qty, err := strconv.Atoi(qtyStr)
			if err != nil || qty < 1 {
				return fmt.Errorf("quantity must be at least 1")
			}
		}
	}

	return nil
}

func (m PurchaseAddModalModel) GetValues() (string, config.PurchaseNode, error) {
	fullID := m.inputs[purchaseAddFieldID].Value()

	purchase := config.PurchaseNode{
		Label: m.inputs[purchaseAddFieldLabel].Value(),
	}

	if m.typeIdx == 0 {
		// Category mode: initialize children map, cost = 0
		purchase.Children = make(map[string]config.PurchaseNode)
		purchase.Cost = 0
	} else {
		// Item mode: parse cost and optional fields
		cost, _ := strconv.ParseFloat(m.inputs[purchaseAddFieldCost].Value(), 64)
		purchase.Cost = cost

		if account := m.inputs[purchaseAddFieldAccount].Value(); account != "" {
			purchase.Account = account
		}

		// Priority field
		if priorityStr := m.inputs[purchaseAddFieldPriority].Value(); priorityStr != "" {
			priority, err := strconv.Atoi(priorityStr)
			if err == nil {
				purchase.P = &priority
			}
		}

		if qtyStr := m.inputs[purchaseAddFieldQuantity].Value(); qtyStr != "" {
			qty, _ := strconv.Atoi(qtyStr)
			purchase.Quantity = qty
		} else {
			purchase.Quantity = 1
		}
	}

	return fullID, purchase, nil
}

func (m PurchaseAddModalModel) SetError(err error) {
	m.err = err
}

func (m PurchaseAddModalModel) GetError() error {
	return m.err
}
