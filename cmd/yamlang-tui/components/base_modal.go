package components

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ModalMode indicates whether modal is creating or editing
type ModalMode int

const (
	ModalCreate ModalMode = iota
	ModalEdit
)

// BaseModal provides common modal functionality
type BaseModal struct {
	mode         ModalMode
	inputs       []textinput.Model
	focused      int
	showAdvanced bool
	advancedFrom int // Index where advanced fields start
	err          error
	width        int
	height       int
}

// NewBaseModal creates a new base modal
func NewBaseModal(mode ModalMode, inputs []textinput.Model, advancedFrom int, width, height int) BaseModal {
	// Focus first input
	if len(inputs) > 0 {
		inputs[0].Focus()
	}

	return BaseModal{
		mode:         mode,
		inputs:       inputs,
		focused:      0,
		showAdvanced: false,
		advancedFrom: advancedFrom,
		width:        width,
		height:       height,
	}
}

// Update handles common modal navigation
func (m BaseModal) Update(msg tea.Msg) (BaseModal, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			// Move to next visible field
			m = m.moveFocus(1)
			return m, textinput.Blink

		case "shift+tab", "up":
			// Move to previous visible field
			m = m.moveFocus(-1)
			return m, textinput.Blink

		case "x":
			// Toggle advanced fields
			m.showAdvanced = !m.showAdvanced

			// If hiding advanced fields and focused on advanced field, move to last basic field
			if !m.showAdvanced && m.focused >= m.advancedFrom {
				m.inputs[m.focused].Blur()
				m.focused = m.advancedFrom - 1
				if m.focused < 0 {
					m.focused = 0
				}
				m.inputs[m.focused].Focus()
			}
			return m, nil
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

// moveFocus moves focus by delta (1 for next, -1 for previous)
// Skips advanced fields if showAdvanced is false
func (m BaseModal) moveFocus(delta int) BaseModal {
	m.inputs[m.focused].Blur()

	maxField := len(m.inputs)
	if !m.showAdvanced && m.advancedFrom < maxField {
		maxField = m.advancedFrom
	}

	if delta > 0 {
		// Move forward
		m.focused++
		if m.focused >= maxField {
			m.focused = 0
		}
	} else {
		// Move backward
		m.focused--
		if m.focused < 0 {
			m.focused = maxField - 1
		}
	}

	m.inputs[m.focused].Focus()
	return m
}

// RenderBox renders a styled modal box with title and content
func (m BaseModal) RenderBox(title string, content string) string {
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("205")).
		Padding(1, 2).
		Width(60).
		Align(lipgloss.Left)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(1)

	errorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("9")).
		Bold(true)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		MarginTop(1)

	advancedToggle := ""
	if m.advancedFrom < len(m.inputs) {
		if m.showAdvanced {
			advancedToggle = "[x] Show advanced fields"
		} else {
			advancedToggle = "[ ] Show advanced fields (press x)"
		}
	}

	// Build error message
	errorMsg := ""
	if m.err != nil {
		errorMsg = "\n" + errorStyle.Render("Error: "+m.err.Error())
	}

	// Build hints
	hints := "Tab/↓: next | Shift+Tab/↑: prev | Enter: save | Esc: cancel"
	if advancedToggle != "" {
		hints = "x: toggle advanced | " + hints
	}

	// Combine all parts
	fullContent := lipgloss.JoinVertical(
		lipgloss.Left,
		titleStyle.Render(title),
		"",
		content,
		errorMsg,
		"",
		advancedToggle,
		"",
		hintsStyle.Render(hints),
	)

	box := boxStyle.Render(fullContent)

	// Center the box
	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		box,
	)
}

// RenderField renders a labeled input field
func RenderField(label string, input textinput.Model) string {
	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Width(20)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		labelStyle.Render(label+":"),
		input.View(),
	)
}

// RenderFieldInline renders a label and input on the same line
func RenderFieldInline(label string, input textinput.Model) string {
	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Width(20)

	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		labelStyle.Render(label+":"),
		input.View(),
	)
}

// GetMode returns the modal mode
func (m BaseModal) GetMode() ModalMode {
	return m.mode
}

// GetInputs returns the inputs slice
func (m BaseModal) GetInputs() []textinput.Model {
	return m.inputs
}

// SetError sets an error message to display
func (m *BaseModal) SetError(err error) {
	m.err = err
}

// ClearError clears the error message
func (m *BaseModal) ClearError() {
	m.err = nil
}

// SetSize updates modal dimensions
func (m *BaseModal) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// GetVisibleFieldCount returns the number of visible fields
func (m BaseModal) GetVisibleFieldCount() int {
	if m.showAdvanced {
		return len(m.inputs)
	}
	return m.advancedFrom
}

// IsShowingAdvanced returns whether advanced fields are visible
func (m BaseModal) IsShowingAdvanced() bool {
	return m.showAdvanced
}
