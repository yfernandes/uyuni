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
		keyStr := msg.String()
		switch keyStr {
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
	if len(m.inputs) == 0 {
		return m
	}

	// Ensure focused is within valid range before accessing
	if m.focused < 0 || m.focused >= len(m.inputs) {
		m.focused = 0
	}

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

	if m.focused < 0 || m.focused >= len(m.inputs) {
		return m
	}

	m.inputs[m.focused].Focus()
	return m
}

// RenderBox renders a styled modal box with title and content using Catppuccin theme
func (m BaseModal) RenderBox(title string, content string) string {
	// Define Catppuccin colors for modal
	catppuccinMauve := lipgloss.Color("#cba6f7")
	catppuccinBase := lipgloss.Color("#1e1e2e")
	catppuccinText := lipgloss.Color("#cdd6f4")
	catppuccinSubtext0 := lipgloss.Color("#a6adc8")
	catppuccinRed := lipgloss.Color("#f38ba8")
	catppuccinSapphire := lipgloss.Color("#74c7ec")

	// Modal box with rounded borders and subtle gradient effect
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(catppuccinMauve).
		Background(catppuccinBase).
		Padding(2, 3).
		Width(65).
		Align(lipgloss.Left).
		Foreground(catppuccinText)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(catppuccinMauve).
		MarginBottom(2)

	errorStyle := lipgloss.NewStyle().
		Foreground(catppuccinRed).
		Bold(true)

	hintsStyle := lipgloss.NewStyle().
		Foreground(catppuccinSubtext0).
		MarginTop(2).
		Italic(true)

	advancedToggle := ""
	if m.advancedFrom < len(m.inputs) {
		advToggleStyle := lipgloss.NewStyle().
			Foreground(catppuccinSapphire)
		toggleSymbol := "◯"
		if m.showAdvanced {
			toggleSymbol = "◉"
		}
		advancedToggle = advToggleStyle.Render(toggleSymbol + " Show advanced fields (press x)")
	}

	// Build error message
	errorMsg := ""
	if m.err != nil {
		errorMsg = "\n" + errorStyle.Render("✗ Error: "+m.err.Error())
	}

	// Build hints with better formatting
	hints := "Tab/↓: next | Shift+Tab/↑: prev | Enter: save | Esc: cancel"
	if advancedToggle != "" {
		hints = "x: toggle advanced | " + hints
	}

	// Combine all parts with better spacing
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

	// Create dimmed backdrop effect with centered box
	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		box,
		lipgloss.WithWhitespaceChars("·"),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("#313244")),
	)
}

// RenderField renders a labeled input field with Catppuccin styling
func RenderField(label string, input textinput.Model) string {
	catppuccinSapphire := lipgloss.Color("#74c7ec")
	catppuccinMantle := lipgloss.Color("#181825")

	labelStyle := lipgloss.NewStyle().
		Foreground(catppuccinSapphire).
		Bold(true).
		Width(20)

	// Enhance the input field appearance
	inputView := input.View()
	if input.Focused() {
		inputView = lipgloss.NewStyle().
			Background(catppuccinMantle).
			Foreground(lipgloss.Color("#cdd6f4")).
			Padding(0, 1).
			Render(inputView)
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		labelStyle.Render(label+":"),
		inputView,
	)
}

// RenderFieldInline renders a label and input on the same line with Catppuccin styling
func RenderFieldInline(label string, input textinput.Model) string {
	catppuccinSapphire := lipgloss.Color("#74c7ec")
	catppuccinMantle := lipgloss.Color("#181825")

	labelStyle := lipgloss.NewStyle().
		Foreground(catppuccinSapphire).
		Bold(true).
		Width(20)

	// Enhance the input field appearance
	inputView := input.View()
	if input.Focused() {
		inputView = lipgloss.NewStyle().
			Background(catppuccinMantle).
			Foreground(lipgloss.Color("#cdd6f4")).
			Padding(0, 1).
			Render(inputView)
	}

	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		labelStyle.Render(label+":"),
		" ",
		inputView,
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

// GetFocused returns the currently focused field index
func (m BaseModal) GetFocused() int {
	return m.focused
}

// GetAdvancedFrom returns the index where advanced fields start
func (m BaseModal) GetAdvancedFrom() int {
	return m.advancedFrom
}
