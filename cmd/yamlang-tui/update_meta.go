package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/components"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
	"github.com/yfernandes/yamlang/internal/config"
)

func (m Model) updateMetaScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle modal if open
	if m.metaModalOpen {
		return m.updateMetaModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a":
		// Open create modal
		m.metaModalOpen = true
		m.metaModal = components.NewMetaModal(
			components.ModalCreate,
			"",
			nil,
			m.windowWidth,
			m.windowHeight,
		)
		return m, m.metaModal.Init()

	case "e":
		// Open edit modal
		selectedID := m.metaScreen.GetSelectedID()
		if selectedID != "" {
			if value, exists := m.config.Meta[selectedID]; exists {
				m.metaModalOpen = true
				m.metaModal = components.NewMetaModal(
					components.ModalEdit,
					selectedID,
					value,
					m.windowWidth,
					m.windowHeight,
				)
				return m, m.metaModal.Init()
			}
		}

	case "d":
		// Delete
		selectedID := m.metaScreen.GetSelectedID()
		if selectedID != "" {
			delete(m.config.Meta, selectedID)

			// Save and re-simulate
			if err := config.Save(m.config, m.configPath); err != nil {
				m.err = fmt.Errorf("failed to save: %w", err)
				return m, nil
			}

			// Update screen data
			m.metaScreen.UpdateData(m.config)

			m.loading = true
			return m, runSimulation(m.config)
		}
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.metaScreen.Update(msg)
	m.metaScreen = screenModel.(*screens.MetaScreen)
	return m, cmd
}

func (m Model) updateMetaModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.metaModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.metaModal.Validate(); err != nil {
			m.metaModal.SetError(err)
			return m, nil
		}

		// Get values
		key, value := m.metaModal.GetValues()

		// For create mode, check if ID already exists
		if m.metaModal.GetMode() == components.ModalCreate {
			if _, exists := m.config.Meta[key]; exists {
				m.metaModal.SetError(fmt.Errorf("key '%s' already exists", key))
				return m, nil
			}
		} else {
			// If renaming (key changed), delete old one first
			originalID := m.metaModal.GetItemID()
			if originalID != key {
				if _, exists := m.config.Meta[key]; exists {
					m.metaModal.SetError(fmt.Errorf("key '%s' already exists", key))
					return m, nil
				}
				delete(m.config.Meta, originalID)
			}
		}

		// Update config
		if m.config.Meta == nil {
			m.config.Meta = make(map[string]interface{})
		}
		m.config.Meta[key] = value

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.metaModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.metaModalOpen = false
		m.err = nil

		// Update screen data
		m.metaScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.metaModal, cmd = m.metaModal.Update(msg)
	return m, cmd
}
