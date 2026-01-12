package main

import (
	"fmt"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/internal/config"
)

// updateEditMode handles events when in edit mode
func (m Model) updateEditMode(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		// Cancel edit mode
		m.editMode = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate and save
		if err := m.editor.Validate(); err != nil {
			m.editor.SetError(err)
			return m, nil
		}

		// Update config based on field
		value := m.editor.Value()
		switch m.editField {
		case FieldHorizon:
			horizon, err := strconv.Atoi(value)
			if err != nil {
				m.editor.SetError(fmt.Errorf("invalid number: %w", err))
				return m, nil
			}
			m.config.General.HorizonMonths = horizon

		case FieldStartMonth:
			m.config.General.StartMonth = value
		}

		// Exit edit mode
		m.editMode = false
		m.err = nil

		// Trigger re-simulation asynchronously
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to editor
	var cmd tea.Cmd
	m.editor, cmd = m.editor.Update(msg)
	return m, cmd
}

// updateGeneralModal handles events when general settings modal is active
func (m Model) updateGeneralModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.generalModalOpen = false
		m.configScreen.ClearSubsection()
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.generalModal.Validate(); err != nil {
			m.generalModal.SetError(err)
			return m, nil
		}

		// Get values
		general, err := m.generalModal.GetValues()
		if err != nil {
			m.generalModal.SetError(err)
			return m, nil
		}

		// Update config
		m.config.General = general

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.generalModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal and return to config menu
		m.generalModalOpen = false
		m.configScreen.ClearSubsection()
		m.err = nil

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.generalModal, cmd = m.generalModal.Update(msg)
	return m, cmd
}