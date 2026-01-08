package components

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// EditorModel represents an inline editor for a field
type EditorModel struct {
	field     string // Field name (e.g., "horizon")
	textInput textinput.Model
	err       error
	validator func(string) error
}

// NewEditor creates a new editor for a specific field
func NewEditor(field string, initialValue string, validator func(string) error) EditorModel {
	ti := textinput.New()
	ti.Placeholder = field
	ti.SetValue(initialValue)
	ti.Focus()
	ti.CharLimit = 50
	ti.Width = 30

	return EditorModel{
		field:     field,
		textInput: ti,
		validator: validator,
	}
}

// Init initializes the editor
func (m EditorModel) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles editor events
func (m EditorModel) Update(msg tea.Msg) (EditorModel, tea.Cmd) {
	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

// View renders the editor
func (m EditorModel) View() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(1)

	errorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("9")).
		Bold(true)

	title := titleStyle.Render(fmt.Sprintf("Edit %s:", m.field))
	input := m.textInput.View()

	var errorMsg string
	if m.err != nil {
		errorMsg = "\n" + errorStyle.Render(fmt.Sprintf("Error: %s", m.err.Error()))
	}

	hints := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Render("\nEnter: save | Esc: cancel")

	return lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		input,
		errorMsg,
		hints,
	)
}

// Value returns the current input value
func (m EditorModel) Value() string {
	return m.textInput.Value()
}

// Validate validates the current input
func (m EditorModel) Validate() error {
	if m.validator == nil {
		return nil
	}
	err := m.validator(m.textInput.Value())
	return err
}

// SetError sets an error message to display
func (m *EditorModel) SetError(err error) {
	m.err = err
}

// Validators

// ValidateHorizon validates horizon input (must be 1-600)
func ValidateHorizon(s string) error {
	n, err := strconv.Atoi(s)
	if err != nil {
		return fmt.Errorf("must be a number")
	}
	if n <= 0 || n > 600 {
		return fmt.Errorf("must be between 1 and 600")
	}
	return nil
}

// ValidateStartMonth validates start month input (must be YYYY-MM format)
func ValidateStartMonth(s string) error {
	// Simple validation - just check format
	if len(s) != 7 {
		return fmt.Errorf("must be YYYY-MM format")
	}
	if s[4] != '-' {
		return fmt.Errorf("must be YYYY-MM format")
	}
	// Try to parse year
	_, err := strconv.Atoi(s[:4])
	if err != nil {
		return fmt.Errorf("invalid year")
	}
	// Try to parse month
	month, err := strconv.Atoi(s[5:])
	if err != nil {
		return fmt.Errorf("invalid month")
	}
	if month < 1 || month > 12 {
		return fmt.Errorf("month must be 1-12")
	}
	return nil
}
