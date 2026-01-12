package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/components"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
	"github.com/yfernandes/yamlang/internal/config"
)

func (m Model) updateConfigPurchasesScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle add modal if open
	if m.purchaseAddModalOpen {
		return m.updatePurchaseAddModal(msg)
	}

	// Handle edit modal if open
	if m.configPurchaseModalOpen {
		return m.updateConfigPurchaseModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a":
		// Open smart add modal for ITEM (typeIdx=1)
		selectedID := m.configPurchasesScreen.GetSelectedID()
		var selectedNode *config.PurchaseNode
		if selectedID != "" {
			selectedNode = getPurchaseFromConfig(m.config.Purchases.Items, selectedID)
		}

		m.purchaseAddModalOpen = true
		m.purchaseAddModal = components.NewPurchaseAddModal(
			selectedID,
			selectedNode,
			m.windowWidth,
			m.windowHeight,
			1, // Item mode
		)
		return m, m.purchaseAddModal.Init()

	case "shift+a", "c":
		// Open smart add modal for CATEGORY (typeIdx=0)
		selectedID := m.configPurchasesScreen.GetSelectedID()
		var selectedNode *config.PurchaseNode
		if selectedID != "" {
			selectedNode = getPurchaseFromConfig(m.config.Purchases.Items, selectedID)
		}

		m.purchaseAddModalOpen = true
		m.purchaseAddModal = components.NewPurchaseAddModal(
			selectedID,
			selectedNode,
			m.windowWidth,
			m.windowHeight,
			0, // Category mode
		)
		return m, m.purchaseAddModal.Init()

	case "e":
		// Open edit modal
		selectedID := m.configPurchasesScreen.GetSelectedID()
		if selectedID != "" {
			if purchase := getPurchaseFromConfig(m.config.Purchases.Items, selectedID); purchase != nil {
				m.configPurchaseModalOpen = true
				m.configPurchaseModal = components.NewPurchaseConfigModal(
					components.ModalEdit,
					purchase,
					selectedID,
					m.windowWidth,
					m.windowHeight,
				)
				return m, m.configPurchaseModal.Init()
			}
		}

	case "d":
		// Delete
		selectedID := m.configPurchasesScreen.GetSelectedID()
		if selectedID != "" {
			deletePurchaseFromConfig(m.config.Purchases.Items, selectedID)

			// Save and re-simulate
			if err := config.Save(m.config, m.configPath); err != nil {
				m.err = fmt.Errorf("failed to save: %w", err)
				return m, nil
			}

			// Update screen data
			m.configPurchasesScreen.UpdateData(m.config)

			m.loading = true
			return m, runSimulation(m.config)
		}
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.configPurchasesScreen.Update(msg)
	m.configPurchasesScreen = screenModel.(*screens.ConfigPurchasesScreen)
	return m, cmd
}

func (m Model) updatePurchaseAddModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.purchaseAddModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.purchaseAddModal.Validate(); err != nil {
			m.purchaseAddModal.SetError(err)
			return m, nil
		}

		// Get values
		fullID, purchase, err := m.purchaseAddModal.GetValues()
		if err != nil {
			m.purchaseAddModal.SetError(err)
			return m, nil
		}

		// Check for duplicate ID
		if getPurchaseFromConfig(m.config.Purchases.Items, fullID) != nil {
			m.purchaseAddModal.SetError(fmt.Errorf("purchase '%s' already exists", fullID))
			return m, nil
		}

		// Update config tree
		if m.config.Purchases.Items == nil {
			m.config.Purchases.Items = make(map[string]config.PurchaseNode)
		}
		setPurchaseInConfig(m.config.Purchases.Items, fullID, purchase)

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.purchaseAddModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.purchaseAddModalOpen = false
		m.err = nil

		// Update screen data
		m.configPurchasesScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.purchaseAddModal, cmd = m.purchaseAddModal.Update(msg)
	return m, cmd
}

func (m Model) updateConfigPurchaseModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.configPurchaseModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.configPurchaseModal.Validate(); err != nil {
			m.configPurchaseModal.SetError(err)
			return m, nil
		}

		// Get values
		purchaseID, purchase, err := m.configPurchaseModal.GetValues()
		if err != nil {
			m.configPurchaseModal.SetError(err)
			return m, nil
		}

		// Check for duplicate ID if creating
		if m.configPurchaseModal.GetMode() == components.ModalCreate {
			if getPurchaseFromConfig(m.config.Purchases.Items, purchaseID) != nil {
				m.configPurchaseModal.SetError(fmt.Errorf("purchase '%s' already exists", purchaseID))
				return m, nil
			}
		} else {
			// If renaming (ID changed), delete old one first
			originalID := m.configPurchaseModal.GetItemID()
			if originalID != purchaseID {
				if getPurchaseFromConfig(m.config.Purchases.Items, purchaseID) != nil {
					m.configPurchaseModal.SetError(fmt.Errorf("purchase '%s' already exists", purchaseID))
					return m, nil
				}
				deletePurchaseFromConfig(m.config.Purchases.Items, originalID)
			}
		}

		// Update config
		if m.config.Purchases.Items == nil {
			m.config.Purchases.Items = make(map[string]config.PurchaseNode)
		}
		setPurchaseInConfig(m.config.Purchases.Items, purchaseID, purchase)

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.configPurchaseModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.configPurchaseModalOpen = false
		m.err = nil

		// Update screen data
		m.configPurchasesScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.configPurchaseModal, cmd = m.configPurchaseModal.Update(msg)
	return m, cmd
}
