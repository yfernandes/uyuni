package components

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	metaFieldKey = iota
	metaFieldValue
	metaFieldCount
)

type MetaModalModel struct {
	BaseModal
	itemID string
}

func NewMetaModal(mode ModalMode, key string, value interface{}, width, height int) MetaModalModel {
	inputs := make([]textinput.Model, metaFieldCount)

	// Key field
	inputs[metaFieldKey] = textinput.New()
	inputs[metaFieldKey].Placeholder = "Key"
	inputs[metaFieldKey].CharLimit = 50
	inputs[metaFieldKey].Width = 40
	if mode == ModalEdit {
		inputs[metaFieldKey].SetValue(key)
	}

	// Value field
	inputs[metaFieldValue] = textinput.New()
	inputs[metaFieldValue].Placeholder = "Value"
	inputs[metaFieldValue].CharLimit = 200
	inputs[metaFieldValue].Width = 40
	if value != nil {
		inputs[metaFieldValue].SetValue(fmt.Sprintf("%v", value))
	}

	return MetaModalModel{
		BaseModal: NewBaseModal(mode, inputs, metaFieldCount, width, height),
		itemID:    key,
	}
}

func (m MetaModalModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m MetaModalModel) Update(msg tea.Msg) (MetaModalModel, tea.Cmd) {
	var cmd tea.Cmd
	m.BaseModal, cmd = m.BaseModal.Update(msg)
	return m, cmd
}

func (m MetaModalModel) View() string {
	var title string
	if m.GetMode() == ModalCreate {
		title = "Add Metadata"
	} else {
		title = "Edit Metadata"
	}

	inputs := m.GetInputs()

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		RenderField("Key", inputs[metaFieldKey]),
		"",
		RenderField("Value", inputs[metaFieldValue]),
	)

	return m.RenderBox(title, content)
}

func (m *MetaModalModel) Validate() error {
	inputs := m.GetInputs()

	if inputs[metaFieldKey].Value() == "" {
		return fmt.Errorf("key cannot be empty")
	}

	return nil
}

func (m *MetaModalModel) GetValues() (string, interface{}) {
	inputs := m.GetInputs()
	return inputs[metaFieldKey].Value(), inputs[metaFieldValue].Value()
}

func (m *MetaModalModel) SetSize(width, height int) {
	m.BaseModal.SetSize(width, height)
}

func (m *MetaModalModel) GetItemID() string {
	return m.itemID
}
