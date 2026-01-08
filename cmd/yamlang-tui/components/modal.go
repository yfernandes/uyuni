package components

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/pkg/yamlang"
)

// PurchaseModalModel represents a modal for editing purchase properties
type PurchaseModalModel struct {
	purchase *yamlang.ScheduledPurchase
	inputs   []textinput.Model
	focused  int
	err      error
	width    int
	height   int
}

// Field indices
const (
	fieldLabel = iota
	fieldCost
	fieldPriority
	fieldCount
)

// NewPurchaseModal creates a new purchase edit modal
func NewPurchaseModal(purchase *yamlang.ScheduledPurchase, width, height int) PurchaseModalModel {
	inputs := make([]textinput.Model, fieldCount)

	// Label input
	inputs[fieldLabel] = textinput.New()
	inputs[fieldLabel].Placeholder = "Purchase Label"
	inputs[fieldLabel].SetValue(purchase.Label)
	inputs[fieldLabel].CharLimit = 100
	inputs[fieldLabel].Width = 40
	inputs[fieldLabel].Focus()

	// Cost input
	inputs[fieldCost] = textinput.New()
	inputs[fieldCost].Placeholder = "Cost (e.g., 1299.99)"
	inputs[fieldCost].SetValue(fmt.Sprintf("%.2f", purchase.Cost))
	inputs[fieldCost].CharLimit = 20
	inputs[fieldCost].Width = 40

	// Priority input
	inputs[fieldPriority] = textinput.New()
	inputs[fieldPriority].Placeholder = "Priority (integer)"
	inputs[fieldPriority].SetValue(fmt.Sprintf("%d", purchase.Priority))
	inputs[fieldPriority].CharLimit = 5
	inputs[fieldPriority].Width = 40

	return PurchaseModalModel{
		purchase: purchase,
		inputs:   inputs,
		focused:  0,
		width:    width,
		height:   height,
	}
}

// Init initializes the modal
func (m PurchaseModalModel) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles modal events
func (m PurchaseModalModel) Update(msg tea.Msg) (PurchaseModalModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			// Move to next field
			m.inputs[m.focused].Blur()
			m.focused = (m.focused + 1) % fieldCount
			m.inputs[m.focused].Focus()
			return m, textinput.Blink

		case "shift+tab", "up":
			// Move to previous field
			m.inputs[m.focused].Blur()
			m.focused--
			if m.focused < 0 {
				m.focused = fieldCount - 1
			}
			m.inputs[m.focused].Focus()
			return m, textinput.Blink
		}
	}

	// Update all inputs
	for i := range m.inputs {
		var cmd tea.Cmd
		m.inputs[i], cmd = m.inputs[i].Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

// View renders the modal
func (m PurchaseModalModel) View() string {
	// Style definitions
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("205")).
		Padding(1, 2).
		Width(50).
		Align(lipgloss.Left)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(1)

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Width(12)

	errorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("9")).
		Bold(true)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		MarginTop(1)

	// Build content
	title := titleStyle.Render("Edit Purchase")
	
	// ID line (read-only)
	idLine := fmt.Sprintf("%s %s",
		labelStyle.Render("ID:"),
		m.purchase.ID,
	)

	// Input fields
	labelLine := fmt.Sprintf("%s\n%s",
		labelStyle.Render("Label:"),
		m.inputs[fieldLabel].View(),
	)

	costLine := fmt.Sprintf("%s\n%s",
		labelStyle.Render("Cost:"),
		m.inputs[fieldCost].View(),
	)

	priorityLine := fmt.Sprintf("%s\n%s",
		labelStyle.Render("Priority:"),
		m.inputs[fieldPriority].View(),
	)

	// Error message
	var errorMsg string
	if m.err != nil {
		errorMsg = "\n" + errorStyle.Render(fmt.Sprintf("Error: %s", m.err.Error()))
	}

	// Hints
	hints := hintsStyle.Render("Tab/↓: next field | Shift+Tab/↑: prev field\nEnter: save | Esc: cancel")

	// Combine all parts
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		idLine,
		"",
		labelLine,
		"",
		costLine,
		"",
		priorityLine,
		errorMsg,
		"",
		hints,
	)

	box := boxStyle.Render(content)

	// Center the box
	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		box,
	)
}

// Validate validates all input fields
func (m *PurchaseModalModel) Validate() error {
	// Validate label
	if m.inputs[fieldLabel].Value() == "" {
		return fmt.Errorf("label cannot be empty")
	}

	// Validate cost
	cost, err := strconv.ParseFloat(m.inputs[fieldCost].Value(), 64)
	if err != nil {
		return fmt.Errorf("cost must be a valid number")
	}
	if cost <= 0 {
		return fmt.Errorf("cost must be positive")
	}

	// Validate priority
	priority, err := strconv.Atoi(m.inputs[fieldPriority].Value())
	if err != nil {
		return fmt.Errorf("priority must be an integer")
	}
	if priority < 0 {
		return fmt.Errorf("priority cannot be negative")
	}

	return nil
}

// SetError sets an error message to display
func (m *PurchaseModalModel) SetError(err error) {
	m.err = err
}

// GetValues returns the edited values
func (m *PurchaseModalModel) GetValues() (label string, cost float64, priority int, err error) {
	label = m.inputs[fieldLabel].Value()
	
	cost, err = strconv.ParseFloat(m.inputs[fieldCost].Value(), 64)
	if err != nil {
		return "", 0, 0, err
	}

	priority, err = strconv.Atoi(m.inputs[fieldPriority].Value())
	if err != nil {
		return "", 0, 0, err
	}

	return label, cost, priority, nil
}

// SetSize updates the modal dimensions
func (m *PurchaseModalModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}
