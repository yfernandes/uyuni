package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/components"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
	"github.com/yfernandes/yamlang/internal/config"
	"github.com/yfernandes/yamlang/pkg/yamlang"
)

// Screen represents different views in the TUI
type Screen string

const (
	ScreenTimeline  Screen = "timeline"
	ScreenPurchases Screen = "purchases"
	ScreenConfig    Screen = "config"
	ScreenHelp      Screen = "help"
)

// Model is the root Bubble Tea model
type Model struct {
	// Core Data
	configPath string
	config     *config.Config
	projection *yamlang.ProjectionResult

	// UI State
	currentScreen Screen
	timeline      *screens.TimelineScreen
	purchases     *screens.PurchasesScreen
	configScreen  *screens.ConfigScreen

	// Edit Mode
	editMode  bool
	editField EditableField
	editor    components.EditorModel

	// Purchase Modal
	purchaseModalOpen bool
	purchaseModal     components.PurchaseModalModel

	// General subsection
	generalScreen    *screens.GeneralScreen
	generalModalOpen bool
	generalModal     components.GeneralModalModel

	// Accounts subsection
	accountsScreen   *screens.AccountsScreen
	accountModalOpen bool
	accountModal     components.AccountModalModel

	// Events subsection
	eventsScreen   *screens.EventsScreen
	eventModalOpen bool
	eventModal     components.EventModalModel

	// Income subsection
	incomeScreen    *screens.IncomeScreen
	incomeModalOpen bool
	incomeModal     components.IncomeModalModel

	// Expenses subsection
	expensesScreen   *screens.ExpensesScreen
	expenseModalOpen bool
	expenseModal     components.ExpenseModalModel

	// Purchases subsection (Config)
	configPurchasesScreen   *screens.ConfigPurchasesScreen
	configPurchaseModalOpen bool
	configPurchaseModal     components.PurchaseConfigModalModel

	// Debts subsection
	debtsScreen   *screens.DebtsScreen
	debtModalOpen bool
	debtModal     components.DebtModalModel

	// Investments subsection
	investmentsScreen   *screens.InvestmentsScreen
	investmentModalOpen bool
	investmentModal     components.InvestmentsModalModel

	// Plugins subsection
	pluginsScreen   *screens.PluginsScreen
	pluginModalOpen bool
	pluginModal     components.PluginModalModel

	// Meta subsection
	metaScreen    *screens.MetaScreen
	metaModalOpen bool
	metaModal     components.MetaModalModel

	// Window dimensions
	windowWidth  int
	windowHeight int

	// Keybindings
	keys KeyMap

	// State
	err     error
	loading bool
	ready   bool
}

// NewModel creates a new root model
func NewModel(configPath string, cfg *config.Config, projection *yamlang.ProjectionResult) Model {
	return Model{
		configPath:    configPath,
		config:        cfg,
		projection:    projection,
		currentScreen: ScreenTimeline,
		keys:          DefaultKeyMap(),
		editMode:      false,
		ready:         false,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return nil
}

// IsAnyModalOpen checks if any modal is currently open
func (m Model) IsAnyModalOpen() bool {
	return m.purchaseModalOpen ||
		m.generalModalOpen ||
		m.accountModalOpen ||
		m.eventModalOpen ||
		m.incomeModalOpen ||
		m.expenseModalOpen ||
		m.configPurchaseModalOpen ||
		m.debtModalOpen ||
		m.investmentModalOpen ||
		m.pluginModalOpen ||
		m.metaModalOpen
}