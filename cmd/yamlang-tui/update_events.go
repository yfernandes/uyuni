package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/components"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
	"github.com/yfernandes/yamlang/internal/config"
)

func (m Model) updateEventsScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle modal if open
	if m.eventModalOpen {
		return m.updateEventModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a":
		// Open create modal
		m.eventModalOpen = true
		m.eventModal = components.NewEventModal(
			components.ModalCreate,
			nil,
			"",
			m.windowWidth,
			m.windowHeight,
		)
		return m, m.eventModal.Init()

	case "e":
		// Open edit modal
		selectedID := m.eventsScreen.GetSelectedID()
		if selectedID != "" {
			if event, exists := m.config.Events[selectedID]; exists {
				m.eventModalOpen = true
				m.eventModal = components.NewEventModal(
					components.ModalEdit,
					&event,
					selectedID,
					m.windowWidth,
					m.windowHeight,
				)
				return m, m.eventModal.Init()
			}
		}

	case "d":
		// Delete with validation
		selectedID := m.eventsScreen.GetSelectedID()
		if selectedID != "" {
			// Check if can delete
			if can, reason := CanDeleteEvent(m.config, selectedID); !can {
				m.err = fmt.Errorf("cannot delete: %s", reason)
				return m, nil
			}

			// Delete from config
			delete(m.config.Events, selectedID)

			// Save and re-simulate
			if err := config.Save(m.config, m.configPath); err != nil {
				m.err = fmt.Errorf("failed to save: %w", err)
				return m, nil
			}

			// Update screen data
			m.eventsScreen.UpdateData(m.config)

			m.loading = true
			return m, runSimulation(m.config)
		}
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.eventsScreen.Update(msg)
	m.eventsScreen = screenModel.(*screens.EventsScreen)
	return m, cmd
}

func (m Model) updateEventModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.eventModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.eventModal.Validate(); err != nil {
			m.eventModal.SetError(err)
			return m, nil
		}

		// Get values
		eventID, event, err := m.eventModal.GetValues()
		if err != nil {
			m.eventModal.SetError(err)
			return m, nil
		}

		// For create mode, check if ID already exists
		if m.eventModal.GetMode() == components.ModalCreate {
			if _, exists := m.config.Events[eventID]; exists {
				m.eventModal.SetError(fmt.Errorf("event '%s' already exists", eventID))
				return m, nil
			}
		}

		// Update config
		if m.config.Events == nil {
			m.config.Events = make(map[string]config.Event)
		}
		m.config.Events[eventID] = event

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.eventModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.eventModalOpen = false
		m.err = nil

		// Update screen data
		m.eventsScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.eventModal, cmd = m.eventModal.Update(msg)
	return m, cmd
}
