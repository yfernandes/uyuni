package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/components"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
	"github.com/yfernandes/yamlang/internal/config"
)

func (m Model) updatePluginsScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle modal if open
	if m.pluginModalOpen {
		return m.updatePluginModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a":
		// Open create modal
		m.pluginModalOpen = true
		m.pluginModal = components.NewPluginModal(
			components.ModalCreate,
			nil,
			"",
			m.windowWidth,
			m.windowHeight,
		)
		return m, m.pluginModal.Init()

	case "e":
		// Open edit modal
		selectedID := m.pluginsScreen.GetSelectedID()
		if selectedID != "" {
			// Find plugin by ID
			for _, p := range m.config.Plugins {
				if p.ID == selectedID {
					m.pluginModalOpen = true
					m.pluginModal = components.NewPluginModal(
						components.ModalEdit,
						&p,
						selectedID,
						m.windowWidth,
						m.windowHeight,
					)
					return m, m.pluginModal.Init()
				}
			}
		}

	case "d":
		// Delete
		selectedID := m.pluginsScreen.GetSelectedID()
		if selectedID != "" {
			// Find index
			index := -1
			for i, p := range m.config.Plugins {
				if p.ID == selectedID {
					index = i
					break
				}
			}

			if index != -1 {
				// Remove from slice
				m.config.Plugins = append(m.config.Plugins[:index], m.config.Plugins[index+1:]...)

				// Save and re-simulate
				if err := config.Save(m.config, m.configPath); err != nil {
					m.err = fmt.Errorf("failed to save: %w", err)
					return m, nil
				}

				// Update screen data
				m.pluginsScreen.UpdateData(m.config)

				m.loading = true
				return m, runSimulation(m.config)
			}
		}
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.pluginsScreen.Update(msg)
	m.pluginsScreen = screenModel.(*screens.PluginsScreen)
	return m, cmd
}

func (m Model) updatePluginModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.pluginModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.pluginModal.Validate(); err != nil {
			m.pluginModal.SetError(err)
			return m, nil
		}

		// Get values
		pluginID, plugin, err := m.pluginModal.GetValues()
		if err != nil {
			m.pluginModal.SetError(err)
			return m, nil
		}

		// Check for duplicate ID if creating
		if m.pluginModal.GetMode() == components.ModalCreate {
			for _, p := range m.config.Plugins {
				if p.ID == pluginID {
					m.pluginModal.SetError(fmt.Errorf("plugin '%s' already exists", pluginID))
					return m, nil
				}
			}
			// Add new plugin
			m.config.Plugins = append(m.config.Plugins, plugin)
		} else {
			// Update existing plugin
			// If ID changed, we need to handle that, but GetValues returns new ID and updated struct
			// We find the original item by the ID passed to modal (GetItemID)
			originalID := m.pluginModal.GetItemID()
			found := false
			for i, p := range m.config.Plugins {
				if p.ID == originalID {
					m.config.Plugins[i] = plugin
					found = true
					break
				}
			}
			if !found {
				// Should not happen, but safe fallback: append
				m.config.Plugins = append(m.config.Plugins, plugin)
			}
		}

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.pluginModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.pluginModalOpen = false
		m.err = nil

		// Update screen data
		m.pluginsScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.pluginModal, cmd = m.pluginModal.Update(msg)
	return m, cmd
}
