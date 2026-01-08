package components

import (
	"fmt"
	"regexp"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

const (
	eventFieldID = iota
	eventFieldLabel
	eventFieldMonth
	eventFieldTags // Advanced field starts here
	eventFieldCount
)

type EventModalModel struct {
	BaseModal
	itemID string
}

func NewEventModal(mode ModalMode, event *config.Event, eventID string, width, height int) EventModalModel {
	inputs := make([]textinput.Model, eventFieldCount)

	// ID field
	inputs[eventFieldID] = textinput.New()
	inputs[eventFieldID].Placeholder = "ID (e.g., job_change)"
	inputs[eventFieldID].CharLimit = 50
	inputs[eventFieldID].Width = 40
	if mode == ModalEdit {
		inputs[eventFieldID].SetValue(eventID)
	}

	// Label field
	inputs[eventFieldLabel] = textinput.New()
	inputs[eventFieldLabel].Placeholder = "Event Label"
	inputs[eventFieldLabel].CharLimit = 100
	inputs[eventFieldLabel].Width = 40
	if event != nil {
		inputs[eventFieldLabel].SetValue(event.Label)
	}

	// Month field
	inputs[eventFieldMonth] = textinput.New()
	inputs[eventFieldMonth].Placeholder = "Month (YYYY-MM format, e.g., 2025-09)"
	inputs[eventFieldMonth].CharLimit = 7
	inputs[eventFieldMonth].Width = 40
	if event != nil {
		inputs[eventFieldMonth].SetValue(event.Month)
	}

	// Tags field (advanced)
	inputs[eventFieldTags] = textinput.New()
	inputs[eventFieldTags].Placeholder = "Tags (comma-separated, e.g., personal, work)"
	inputs[eventFieldTags].CharLimit = 200
	inputs[eventFieldTags].Width = 40
	if event != nil && len(event.Tags) > 0 {
		tagsStr := ""
		for i, tag := range event.Tags {
			if i > 0 {
				tagsStr += ", "
			}
			tagsStr += tag
		}
		inputs[eventFieldTags].SetValue(tagsStr)
	}

	return EventModalModel{
		BaseModal: NewBaseModal(mode, inputs, eventFieldTags, width, height),
		itemID:    eventID,
	}
}

func (m EventModalModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m EventModalModel) Update(msg tea.Msg) (EventModalModel, tea.Cmd) {
	var cmd tea.Cmd
	m.BaseModal, cmd = m.BaseModal.Update(msg)
	return m, cmd
}

func (m EventModalModel) View() string {
	var title string
	if m.GetMode() == ModalCreate {
		title = "Add Event"
	} else {
		title = "Edit Event"
	}

	inputs := m.GetInputs()

	// Build field views
	fields := []string{
		RenderField("ID", inputs[eventFieldID]),
		"",
		RenderField("Label", inputs[eventFieldLabel]),
		"",
		RenderField("Month (YYYY-MM)", inputs[eventFieldMonth]),
	}

	// Add advanced fields if showing
	if m.IsShowingAdvanced() {
		fields = append(fields, "")
		fields = append(fields, RenderField("Tags (optional)", inputs[eventFieldTags]))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	return m.RenderBox(title, content)
}

func (m *EventModalModel) Validate() error {
	inputs := m.GetInputs()

	// Validate ID
	id := inputs[eventFieldID].Value()
	if id == "" {
		return fmt.Errorf("ID cannot be empty")
	}

	// Validate Label
	if inputs[eventFieldLabel].Value() == "" {
		return fmt.Errorf("label cannot be empty")
	}

	// Validate Month format (YYYY-MM)
	month := inputs[eventFieldMonth].Value()
	if month == "" {
		return fmt.Errorf("month cannot be empty")
	}
	monthRegex := regexp.MustCompile(`^\d{4}-\d{2}$`)
	if !monthRegex.MatchString(month) {
		return fmt.Errorf("month must be in YYYY-MM format (e.g., 2025-09)")
	}

	return nil
}

func (m *EventModalModel) GetValues() (string, config.Event, error) {
	inputs := m.GetInputs()

	id := inputs[eventFieldID].Value()

	// Parse tags
	var tags []string
	tagsStr := inputs[eventFieldTags].Value()
	if tagsStr != "" {
		// Split by comma and trim whitespace
		for _, tag := range splitAndTrim(tagsStr, ",") {
			if tag != "" {
				tags = append(tags, tag)
			}
		}
	}

	event := config.Event{
		Label: inputs[eventFieldLabel].Value(),
		Month: inputs[eventFieldMonth].Value(),
		Tags:  tags,
	}

	return id, event, nil
}

func (m *EventModalModel) SetSize(width, height int) {
	m.BaseModal.SetSize(width, height)
}

func (m *EventModalModel) GetItemID() string {
	return m.itemID
}

// splitAndTrim splits a string by delimiter and trims whitespace from each part
func splitAndTrim(s, delim string) []string {
	var result []string
	parts := stringFieldSplit(s, delim)
	for _, part := range parts {
		trimmed := stringFieldTrim(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// Simple string split without importing strings
func stringFieldSplit(s, sep string) []string {
	var result []string
	var current string
	for _, ch := range s {
		if string(ch) == sep {
			result = append(result, current)
			current = ""
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

// Simple string trim without importing strings
func stringFieldTrim(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}
