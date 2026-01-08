package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

const (
	pluginFieldID = iota
	pluginFieldCommand
	pluginFieldCapabilities
	pluginFieldArgs // Advanced
	pluginFieldCount
)

type PluginModalModel struct {
	BaseModal
	itemID string
}

func NewPluginModal(mode ModalMode, plugin *config.PluginConfig, pluginID string, width, height int) PluginModalModel {
	inputs := make([]textinput.Model, pluginFieldCount)

	// ID field
	inputs[pluginFieldID] = textinput.New()
	inputs[pluginFieldID].Placeholder = "ID (e.g., currency_converter)"
	inputs[pluginFieldID].CharLimit = 50
	inputs[pluginFieldID].Width = 40
	if mode == ModalEdit {
		inputs[pluginFieldID].SetValue(pluginID)
	}

	// Command field
	inputs[pluginFieldCommand] = textinput.New()
	inputs[pluginFieldCommand].Placeholder = "Command (e.g., python scripts/convert.py)"
	inputs[pluginFieldCommand].CharLimit = 100
	inputs[pluginFieldCommand].Width = 40
	if plugin != nil {
		inputs[pluginFieldCommand].SetValue(plugin.Command)
	}

	// Capabilities field
	inputs[pluginFieldCapabilities] = textinput.New()
	inputs[pluginFieldCapabilities].Placeholder = "Capabilities (comma-sep: fx_rates, i18n, storage)"
	inputs[pluginFieldCapabilities].CharLimit = 100
	inputs[pluginFieldCapabilities].Width = 40
	if plugin != nil {
		inputs[pluginFieldCapabilities].SetValue(strings.Join(plugin.Capabilities, ", "))
	}

	// Args field (advanced)
	inputs[pluginFieldArgs] = textinput.New()
	inputs[pluginFieldArgs].Placeholder = "Args (comma-separated)"
	inputs[pluginFieldArgs].CharLimit = 200
	inputs[pluginFieldArgs].Width = 40
	if plugin != nil {
		inputs[pluginFieldArgs].SetValue(strings.Join(plugin.Args, ", "))
	}

	return PluginModalModel{
		BaseModal: NewBaseModal(mode, inputs, pluginFieldArgs, width, height),
		itemID:    pluginID,
	}
}

func (m PluginModalModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m PluginModalModel) Update(msg tea.Msg) (PluginModalModel, tea.Cmd) {
	var cmd tea.Cmd
	m.BaseModal, cmd = m.BaseModal.Update(msg)
	return m, cmd
}

func (m PluginModalModel) View() string {
	var title string
	if m.GetMode() == ModalCreate {
		title = "Add Plugin"
	} else {
		title = "Edit Plugin"
	}

	inputs := m.GetInputs()

	// Build field views
	fields := []string{
		RenderField("ID", inputs[pluginFieldID]),
		"",
		RenderField("Command", inputs[pluginFieldCommand]),
		"",
		RenderField("Capabilities", inputs[pluginFieldCapabilities]),
	}

	// Add advanced fields if showing
	if m.IsShowingAdvanced() {
		fields = append(fields, "")
		fields = append(fields, RenderField("Args (optional)", inputs[pluginFieldArgs]))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	return m.RenderBox(title, content)
}

func (m *PluginModalModel) Validate() error {
	inputs := m.GetInputs()

	if inputs[pluginFieldID].Value() == "" {
		return fmt.Errorf("ID cannot be empty")
	}
	if inputs[pluginFieldCommand].Value() == "" {
		return fmt.Errorf("command cannot be empty")
	}
	if inputs[pluginFieldCapabilities].Value() == "" {
		return fmt.Errorf("capabilities cannot be empty")
	}

	return nil
}

func (m *PluginModalModel) GetValues() (string, config.PluginConfig, error) {
	inputs := m.GetInputs()

	id := inputs[pluginFieldID].Value()

	// Parse capabilities
	capsStr := inputs[pluginFieldCapabilities].Value()
	var capabilities []string
	for _, c := range strings.Split(capsStr, ",") {
		c = strings.TrimSpace(c)
		if c != "" {
			capabilities = append(capabilities, c)
		}
	}

	// Parse args
	argsStr := inputs[pluginFieldArgs].Value()
	var args []string
	if argsStr != "" {
		for _, a := range strings.Split(argsStr, ",") {
			a = strings.TrimSpace(a)
			if a != "" {
				args = append(args, a)
			}
		}
	}

	plugin := config.PluginConfig{
		ID:           id,
		Command:      inputs[pluginFieldCommand].Value(),
		Capabilities: capabilities,
		Args:         args,
	}

	return id, plugin, nil
}

func (m *PluginModalModel) SetSize(width, height int) {
	m.BaseModal.SetSize(width, height)
}

func (m *PluginModalModel) GetItemID() string {
	return m.itemID
}
