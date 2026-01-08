# CRUD Quick Reference Card

Copy-paste these exact snippets when implementing each subsection. Replace `<SUBSECTION>`, `<Type>`, and field names as needed.

## Example: Accounts Subsection

This is a complete working example. Copy this pattern for Events, Income, Debts, and Plugins.

---

## 1. Screen File: `cmd/yamlang-tui/screens/config_accounts.go`

```go
package screens

import (
	"fmt"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

type AccountsScreen struct {
	config *config.Config
	table  table.Model
	width  int
	height int
}

func NewAccountsScreen(cfg *config.Config, width, height int) *AccountsScreen {
	columns := []table.Column{
		{Title: "ID", Width: 20},
		{Title: "Label", Width: 30},
		{Title: "Type", Width: 15},
		{Title: "Balance", Width: 15},
	}

	rows := buildAccountRows(cfg)

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(height-10),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)

	return &AccountsScreen{
		config: cfg,
		table:  t,
		width:  width,
		height: height,
	}
}

func buildAccountRows(cfg *config.Config) []table.Row {
	var rows []table.Row
	for id, account := range cfg.Accounts {
		rows = append(rows, table.Row{
			id,
			account.Label,
			account.Type,
			fmt.Sprintf("%.2f", account.StartBalance),
		})
	}
	return rows
}

func (s *AccountsScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s *AccountsScreen) View() string {
	baseStyle := lipgloss.NewStyle().
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(1)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		MarginTop(1)

	title := titleStyle.Render("Accounts")
	hints := hintsStyle.Render("a: add | e: edit | d: delete | j/k: navigate | Esc: back")

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		s.table.View(),
		"",
		hints,
	)

	return baseStyle.Render(content)
}

func (s *AccountsScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
	s.table.SetHeight(height - 10)
}

func (s *AccountsScreen) GetSelectedID() string {
	cursor := s.table.Cursor()
	rows := s.table.Rows()
	if cursor < 0 || cursor >= len(rows) {
		return ""
	}
	return rows[cursor][0]
}

func (s *AccountsScreen) UpdateData(cfg *config.Config) {
	s.config = cfg
	s.table.SetRows(buildAccountRows(cfg))
}
```

---

## 2. Modal File: `cmd/yamlang-tui/components/account_modal.go`

```go
package components

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

const (
	accountFieldID = iota
	accountFieldLabel
	accountFieldType
	accountFieldBalance
	accountFieldCurrency // Advanced field starts here
	accountFieldCount
)

type AccountModalModel struct {
	BaseModal
	itemID string
}

func NewAccountModal(mode ModalMode, account *config.Account, accountID string, width, height int) AccountModalModel {
	inputs := make([]textinput.Model, accountFieldCount)

	// ID field
	inputs[accountFieldID] = textinput.New()
	inputs[accountFieldID].Placeholder = "ID (e.g., checking)"
	inputs[accountFieldID].CharLimit = 50
	inputs[accountFieldID].Width = 40
	if mode == ModalEdit {
		inputs[accountFieldID].SetValue(accountID)
	}

	// Label field
	inputs[accountFieldLabel] = textinput.New()
	inputs[accountFieldLabel].Placeholder = "Account Label"
	inputs[accountFieldLabel].CharLimit = 100
	inputs[accountFieldLabel].Width = 40
	if account != nil {
		inputs[accountFieldLabel].SetValue(account.Label)
	}

	// Type field
	inputs[accountFieldType] = textinput.New()
	inputs[accountFieldType].Placeholder = "Type (checking/savings/investment/cash/credit)"
	inputs[accountFieldType].CharLimit = 20
	inputs[accountFieldType].Width = 40
	if account != nil {
		inputs[accountFieldType].SetValue(account.Type)
	}

	// Balance field
	inputs[accountFieldBalance] = textinput.New()
	inputs[accountFieldBalance].Placeholder = "Start Balance (e.g., 1000.00)"
	inputs[accountFieldBalance].CharLimit = 20
	inputs[accountFieldBalance].Width = 40
	if account != nil {
		inputs[accountFieldBalance].SetValue(fmt.Sprintf("%.2f", account.StartBalance))
	} else {
		inputs[accountFieldBalance].SetValue("0.00")
	}

	// Currency field (advanced)
	inputs[accountFieldCurrency] = textinput.New()
	inputs[accountFieldCurrency].Placeholder = "Currency (e.g., BRL, USD)"
	inputs[accountFieldCurrency].CharLimit = 3
	inputs[accountFieldCurrency].Width = 40
	if account != nil && account.Currency != "" {
		inputs[accountFieldCurrency].SetValue(account.Currency)
	}

	return AccountModalModel{
		BaseModal: NewBaseModal(mode, inputs, accountFieldCurrency, width, height),
		itemID:    accountID,
	}
}

func (m AccountModalModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m AccountModalModel) Update(msg tea.Msg) (AccountModalModel, tea.Cmd) {
	var cmd tea.Cmd
	m.BaseModal, cmd = m.BaseModal.Update(msg)
	return m, cmd
}

func (m AccountModalModel) View() string {
	var title string
	if m.GetMode() == ModalCreate {
		title = "Add Account"
	} else {
		title = "Edit Account"
	}

	inputs := m.GetInputs()

	// Build field views
	fields := []string{
		RenderField("ID", inputs[accountFieldID]),
		"",
		RenderField("Label", inputs[accountFieldLabel]),
		"",
		RenderField("Type", inputs[accountFieldType]),
		"",
		RenderField("Start Balance", inputs[accountFieldBalance]),
	}

	// Add advanced fields if showing
	if m.IsShowingAdvanced() {
		fields = append(fields, "")
		fields = append(fields, RenderField("Currency (optional)", inputs[accountFieldCurrency]))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	return m.RenderBox(title, content)
}

func (m *AccountModalModel) Validate() error {
	inputs := m.GetInputs()

	// Validate ID
	id := inputs[accountFieldID].Value()
	if id == "" {
		return fmt.Errorf("ID cannot be empty")
	}

	// Validate Label
	if inputs[accountFieldLabel].Value() == "" {
		return fmt.Errorf("label cannot be empty")
	}

	// Validate Type
	accountType := inputs[accountFieldType].Value()
	validTypes := map[string]bool{
		"checking":   true,
		"savings":    true,
		"investment": true,
		"cash":       true,
		"credit":     true,
	}
	if !validTypes[accountType] {
		return fmt.Errorf("type must be one of: checking, savings, investment, cash, credit")
	}

	// Validate Balance
	balanceStr := inputs[accountFieldBalance].Value()
	balance, err := strconv.ParseFloat(balanceStr, 64)
	if err != nil {
		return fmt.Errorf("balance must be a valid number")
	}
	if balance < 0 {
		return fmt.Errorf("balance cannot be negative")
	}

	// Validate Currency (optional)
	currency := inputs[accountFieldCurrency].Value()
	if currency != "" && len(currency) != 3 {
		return fmt.Errorf("currency must be a 3-letter code (e.g., BRL, USD)")
	}

	return nil
}

func (m *AccountModalModel) GetValues() (string, config.Account, error) {
	inputs := m.GetInputs()

	id := inputs[accountFieldID].Value()

	balance, err := strconv.ParseFloat(inputs[accountFieldBalance].Value(), 64)
	if err != nil {
		return "", config.Account{}, err
	}

	account := config.Account{
		Label:        inputs[accountFieldLabel].Value(),
		Type:         inputs[accountFieldType].Value(),
		StartBalance: balance,
		Currency:     inputs[accountFieldCurrency].Value(),
	}

	return id, account, nil
}

func (m *AccountModalModel) SetSize(width, height int) {
	m.BaseModal.SetSize(width, height)
}

func (m *AccountModalModel) GetItemID() string {
	return m.itemID
}
```

---

## 3. Model Updates: `cmd/yamlang-tui/model.go`

Add these fields to the Model struct:

```go
type Model struct {
	// ... existing fields

	// Accounts subsection
	accountsScreen   *screens.AccountsScreen
	accountModalOpen bool
	accountModal     components.AccountModalModel

	// Events subsection
	eventsScreen   *screens.EventsScreen
	eventModalOpen bool
	eventModal     components.EventModalModel

	// Income subsection
	incomeScreen   *screens.IncomeScreen
	incomeModalOpen bool
	incomeModal     components.IncomeModalModel

	// Debts subsection
	debtsScreen   *screens.DebtsScreen
	debtModalOpen bool
	debtModal     components.DebtModalModel

	// Plugins subsection
	pluginsScreen   *screens.PluginsScreen
	pluginModalOpen bool
	pluginModal     components.PluginModalModel
}
```

---

## 4. Update Routing: `cmd/yamlang-tui/update.go`

### A. Initialize screens (in WindowSizeMsg handler):

```go
if !m.ready {
	m.timeline = screens.NewTimelineScreen(m.projection, msg.Width, msg.Height)
	m.purchases = screens.NewPurchasesScreen(m.projection, msg.Width, msg.Height)
	m.configScreen = screens.NewConfigScreen(msg.Width, msg.Height)

	// Add subsection screens
	m.accountsScreen = screens.NewAccountsScreen(m.config, msg.Width, msg.Height)
	m.eventsScreen = screens.NewEventsScreen(m.config, msg.Width, msg.Height)
	m.incomeScreen = screens.NewIncomeScreen(m.config, msg.Width, msg.Height)
	m.debtsScreen = screens.NewDebtsScreen(m.config, msg.Width, msg.Height)
	m.pluginsScreen = screens.NewPluginsScreen(m.config, msg.Width, msg.Height)

	m.ready = true
}
```

### B. Add subsection routing (in updateCurrentScreen):

```go
case ScreenConfig:
	if m.configScreen != nil {
		subsection := m.configScreen.GetSubsection()

		switch subsection {
		case screens.SubsectionAccounts:
			return m.updateAccountsScreen(msg)
		case screens.SubsectionEvents:
			return m.updateEventsScreen(msg)
		case screens.SubsectionIncome:
			return m.updateIncomeScreen(msg)
		case screens.SubsectionDebts:
			return m.updateDebtsScreen(msg)
		case screens.SubsectionPlugins:
			return m.updatePluginsScreen(msg)
		default:
			var configModel tea.Model
			configModel, cmd = m.configScreen.Update(msg)
			m.configScreen = configModel.(*screens.ConfigScreen)
		}
	}
```

### C. Add screen handler:

```go
func (m Model) updateAccountsScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle modal if open
	if m.accountModalOpen {
		return m.updateAccountModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a":
		// Open create modal
		m.accountModalOpen = true
		m.accountModal = components.NewAccountModal(
			components.ModalCreate,
			nil,
			"",
			m.windowWidth,
			m.windowHeight,
		)
		return m, m.accountModal.Init()

	case "e":
		// Open edit modal
		selectedID := m.accountsScreen.GetSelectedID()
		if selectedID != "" {
			if account, exists := m.config.Accounts[selectedID]; exists {
				m.accountModalOpen = true
				m.accountModal = components.NewAccountModal(
					components.ModalEdit,
					&account,
					selectedID,
					m.windowWidth,
					m.windowHeight,
				)
				return m, m.accountModal.Init()
			}
		}

	case "d":
		// Delete with validation
		selectedID := m.accountsScreen.GetSelectedID()
		if selectedID != "" {
			// Check if can delete
			if can, reason := CanDeleteAccount(m.config, selectedID); !can {
				m.err = fmt.Errorf("cannot delete: %s", reason)
				return m, nil
			}

			// Delete from config
			delete(m.config.Accounts, selectedID)

			// Save and re-simulate
			if err := config.Save(m.config, m.configPath); err != nil {
				m.err = fmt.Errorf("failed to save: %w", err)
				return m, nil
			}

			m.loading = true
			return m, runSimulation(m.config)
		}
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.accountsScreen.Update(msg)
	m.accountsScreen = screenModel.(*screens.AccountsScreen)
	return m, cmd
}
```

### D. Add modal handler:

```go
func (m Model) updateAccountModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.accountModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.accountModal.Validate(); err != nil {
			m.accountModal.SetError(err)
			return m, nil
		}

		// Get values
		accountID, account, err := m.accountModal.GetValues()
		if err != nil {
			m.accountModal.SetError(err)
			return m, nil
		}

		// For create mode, check if ID already exists
		if m.accountModal.GetMode() == components.ModalCreate {
			if _, exists := m.config.Accounts[accountID]; exists {
				m.accountModal.SetError(fmt.Errorf("account '%s' already exists", accountID))
				return m, nil
			}
		}

		// Update config
		m.config.Accounts[accountID] = account

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.accountModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.accountModalOpen = false
		m.err = nil

		// Update screen data
		m.accountsScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.accountModal, cmd = m.accountModal.Update(msg)
	return m, cmd
}
```

---

## 5. View Updates: `cmd/yamlang-tui/view.go`

### A. Add subsection rendering (in View function):

```go
case ScreenConfig:
	if m.configScreen != nil {
		subsection := m.configScreen.GetSubsection()

		switch subsection {
		case screens.SubsectionAccounts:
			if m.accountsScreen != nil {
				content = m.accountsScreen.View()
			}
		case screens.SubsectionEvents:
			if m.eventsScreen != nil {
				content = m.eventsScreen.View()
			}
		case screens.SubsectionIncome:
			if m.incomeScreen != nil {
				content = m.incomeScreen.View()
			}
		case screens.SubsectionDebts:
			if m.debtsScreen != nil {
				content = m.debtsScreen.View()
			}
		case screens.SubsectionPlugins:
			if m.pluginsScreen != nil {
				content = m.pluginsScreen.View()
			}
		default:
			content = m.configScreen.View()
		}
	}
```

### B. Add modal overlays (after the main view building, before return):

```go
// Show modal overlays
if m.accountModalOpen {
	return m.renderAccountModal(view)
}
if m.eventModalOpen {
	return m.renderEventModal(view)
}
if m.incomeModalOpen {
	return m.renderIncomeModal(view)
}
if m.debtModalOpen {
	return m.renderDebtModal(view)
}
if m.pluginModalOpen {
	return m.renderPluginModal(view)
}
```

### C. Add modal render functions:

```go
func (m Model) renderAccountModal(background string) string {
	modalView := m.accountModal.View()
	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		modalView,
		lipgloss.WithWhitespaceChars("░"),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("240")),
	)
}

// Repeat for other modals...
```

---

## 6. Validation: Add to `cmd/yamlang-tui/validation.go`

See the full validation.go content in the PHASE2_IMPLEMENTATION_GUIDE.md.

---

## Testing Checklist

After implementing each subsection:

```bash
# Clean build
make clean && make build

# Run TUI
./bin/yamlang-tui examples/configs/minimal.yaml

# Test sequence:
1. Tab to Config screen
2. Press number key for subsection (e.g., 2 for Accounts)
3. Press 'a' → Fill form → Enter → Verify item added
4. Press 'e' on item → Modify → Enter → Verify changes saved
5. Press 'd' on item → Verify deletion
6. Try to delete referenced item → Verify error shown
7. Press 'x' in modal → Verify advanced fields toggle

# Verify YAML
cat examples/configs/minimal.yaml
# Check that changes persisted correctly
```

---

## Copy-Paste Checklist for Each Subsection

Replace `Accounts/Account` with your subsection name:

- [ ] Copy screen file, replace `Accounts` → `Events`
- [ ] Update table columns for Event fields
- [ ] Update `buildAccountRows` → `buildEventRows` with Event fields
- [ ] Copy modal file, replace `Account` → `Event`
- [ ] Update field constants for Event fields
- [ ] Update textinput initialization with Event fields
- [ ] Update Validate() for Event-specific rules
- [ ] Update GetValues() to return Event struct
- [ ] Add screen/modal fields to model.go
- [ ] Add screen initialization in update.go
- [ ] Add subsection case in routing
- [ ] Copy updateAccountsScreen → updateEventsScreen
- [ ] Copy updateAccountModal → updateEventModal
- [ ] Add subsection case in view.go
- [ ] Add modal overlay in view.go
- [ ] Add CanDeleteEvent to validation.go
- [ ] Test create/edit/delete operations
- [ ] Verify YAML persistence

**Time estimate per subsection**: 30-60 minutes for an experienced developer, 1-2 hours for cheaper agents.
