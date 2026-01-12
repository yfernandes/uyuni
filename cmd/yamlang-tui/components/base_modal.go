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

// ModalInputMode indicates whether we are navigating (Normal) or editing (Insert)
type ModalInputMode int

const (
	ModalInputNormal ModalInputMode = iota
	ModalInputInsert
)

// BaseModal provides common modal functionality
type BaseModal struct {
	mode         ModalMode
	inputMode    ModalInputMode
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
	// Initialize inputs but don't focus yet (wait for Insert mode or explicit focus)
	// Actually, we want to see which field is selected in Normal mode, so "Focus" in bubbletea terms
	// usually means the cursor is blinking. We might want to simulate "Selected" vs "Focused".
	// But to keep it simple with existing textinput component:
	// Normal Mode: Focused textinput but Blink disabled? Or just highlight the label?
	// Let's try: Normal Mode = Focused textinput (so we know which one), but ignore text input.
	
	if len(inputs) > 0 {
		inputs[0].Focus()
	}

	return BaseModal{
		mode:         mode,
		inputMode:    ModalInputNormal,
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

		// Global modal toggle (Advanced fields)
		if keyStr == "x" && m.inputMode == ModalInputNormal {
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

		if m.inputMode == ModalInputNormal {
			// --- NORMAL MODE ---
			switch keyStr {
			case "j", "down", "tab":
				m = m.moveFocus(1)
				return m, nil
			case "k", "up", "shift+tab":
				m = m.moveFocus(-1)
				return m, nil
			case "enter", "i":
				// Enter Insert Mode
				m.inputMode = ModalInputInsert
				m.inputs[m.focused].Focus()
				return m, textinput.Blink
			case "esc":
				// Let parent handle "Close Modal" via checking key in its own Update
				// or we can return a specialized tea.Msg if we wanted to be pure.
				// For now, parent sees "esc" too if we don't capture it?
				// Actually, we are consuming it here if we match.
				// If we want parent to handle 'esc' to close modal, we should NOT return here
				// if we are in Normal mode.
				// But we are in a helper function.
				// Let's assume parent calls this. If we don't handle it, we return the msg?
				// But we are returning updated model.
				// The pattern in `update_*.go` is: check `Update` result.
				// Wait, `update_*.go` usually delegates to `m.BaseModal.Update`.
				// If `BaseModal.Update` handles `esc`, parent won't see it?
				// Actually bubbletea events broadcast? No, they flow down.
				// We need to decide: does BaseModal consume 'esc' in Normal mode?
				// If yes, how does parent know to close?
				// Current `update_*.go` checks `msg.String() == "esc"` BEFORE calling modal.Update.
				// So parent handles global Esc. We only need to handle Esc to exit Insert mode.
				return m, nil
			}
		} else {
			// --- INSERT MODE ---
			switch keyStr {
			case "esc":
				// Exit Insert Mode
				m.inputMode = ModalInputNormal
				m.inputs[m.focused].Blur() // Stop blinking
				// We keep "Focus" logic for selection, but Blur prevents typing?
				// textinput.Model.Blur() stops it from accepting input usually.
				// But we want it visually selected.
				// Let's just set inputMode to Normal. We'll handle visual "Selection" in View.
				// And strictly only call inputs[i].Update() if in Insert mode.
				return m, nil
			case "enter":
				// Often Enter in a form means "Save" or "Next".
				// Vim: Enter usually just new line or move down.
				// Let's stick to: Enter = Save (handled by parent checking 'enter')?
				// Or Enter = Next Field?
				// If we want "Enter to Save" in Insert mode, we should bubble it up?
				// Users often expect Enter to submit a single-line form.
				// But multi-field form? Maybe Enter -> Next Field?
				// Let's keep it simple: Enter in Insert mode does nothing special (consumed by textinput?)
				// OR we treat it as "Exit Insert Mode" (unlikely).
				// Let's allow textinput to handle it (unlikely for single line).
				// Best UX for TUI forms: Enter = Submit.
				// So if user presses Enter in Insert mode, maybe we Submit?
				// Parent checks for 'enter'. If we are in Insert mode, does parent see it?
				// Parent calls `m.Update`. `m.Update` calls `BaseModal.Update`.
				// If `BaseModal.Update` handles it, returns updated model.
				// Parent then checks msg? No, parent checks msg FIRST.
				// See `update_accounts.go`: `case "enter": ... Validate ... Save`.
				// This implies Enter ALWAYS saves, even in Insert mode.
				// Ideally, Enter in Insert mode should probably just save too.
				// So we don't trap Enter in Insert mode here.
			}
		}
	}

	// Update the focused input ONLY if in Insert Mode
	if m.inputMode == ModalInputInsert {
		var cmd tea.Cmd
		m.inputs[m.focused], cmd = m.inputs[m.focused].Update(msg)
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

	// In Normal mode, we just move the "selection".
	// We might Blur the old one if we want to ensure no blinking artifacts.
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

	// In Normal mode, we conceptually "focus" the field to highlight it,
	// but we don't call .Focus() on the component to avoid blinking cursor if possible,
	// OR we call Focus() but rely on `Update` not passing keys to avoid typing.
	// `textinput.Focus()` enables the cursor.
	// If we want Vim style, Normal mode usually implies block cursor or no cursor, just highlighting.
	// Let's call Focus() so we can use the component's internal state for styling,
	// but we won't pass KeyMsg to it in Update() when in Normal mode.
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
	catppuccinGreen := lipgloss.Color("#a6e3a1")

	// Border color depends on mode
	borderColor := catppuccinMauve
	modeIndicator := ""
	if m.inputMode == ModalInputInsert {
		borderColor = catppuccinGreen
		modeIndicator = lipgloss.NewStyle().Foreground(catppuccinGreen).Bold(true).Render("-- INSERT --")
	} else {
		modeIndicator = lipgloss.NewStyle().Foreground(catppuccinSapphire).Bold(true).Render("-- NORMAL --")
	}

	// Modal box with rounded borders and subtle gradient effect
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Background(catppuccinBase).
		Padding(2, 3).
		Width(65).
		Align(lipgloss.Left).
		Foreground(catppuccinText)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(borderColor). // Match border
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
	hints := ""
	if m.inputMode == ModalInputNormal {
		hints = "j/k: nav | i/Enter: edit | Esc: close | Enter: save"
	} else {
		hints = "Esc: normal mode | Enter: save"
	}
	
	if advancedToggle != "" && m.inputMode == ModalInputNormal {
		hints = "x: adv | " + hints
	}

	// Combine all parts with better spacing
	fullContent := lipgloss.JoinVertical(
		lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Left, titleStyle.Render(title), "  ", modeIndicator),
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
	catppuccinGreen := lipgloss.Color("#a6e3a1")
	catppuccinMantle := lipgloss.Color("#181825")
	catppuccinText := lipgloss.Color("#cdd6f4")

	labelStyle := lipgloss.NewStyle().
		Foreground(catppuccinSapphire).
		Bold(true).
		Width(20)

	// Enhance the input field appearance
	inputView := input.View()
	
	if input.Focused() {
		// Highlight color depends on mode? 
		// Actually input.Focused() is true for the selected field in both modes (per our logic above).
		// We can try to guess mode? No, this function doesn't know mode directly.
		// However, in Normal mode, we aren't passing Update messages, so cursor might be static or hidden if we configured it so.
		// But visually, let's just highlight the background.
		
		// If we wanted to distinguish Normal vs Insert visual on the field itself, we'd need to pass the mode to RenderField.
		// For now, let's just stick to a unified focus style.
		
		// Optional: Change label color if focused
		labelStyle = labelStyle.Foreground(catppuccinGreen)

		inputView = lipgloss.NewStyle().
			Background(catppuccinMantle).
			Foreground(catppuccinText).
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
	catppuccinGreen := lipgloss.Color("#a6e3a1")
	catppuccinMantle := lipgloss.Color("#181825")
	catppuccinText := lipgloss.Color("#cdd6f4")

	labelStyle := lipgloss.NewStyle().
		Foreground(catppuccinSapphire).
		Bold(true).
		Width(20)

	// Enhance the input field appearance
	inputView := input.View()
	if input.Focused() {
		labelStyle = labelStyle.Foreground(catppuccinGreen)
		inputView = lipgloss.NewStyle().
			Background(catppuccinMantle).
			Foreground(catppuccinText).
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
