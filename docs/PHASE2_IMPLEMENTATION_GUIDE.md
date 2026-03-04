# Phase 2: Flat Subsections CRUD Implementation Guide

This guide provides step-by-step instructions for implementing CRUD functionality for flat config subsections. Each task is independent and can be implemented by following the patterns below.

## Architecture Overview

```
User presses '2' on Config screen
    ↓
ConfigScreen sets subsection = SubsectionAccounts
    ↓
update.go delegates to AccountsScreen.Update()
    ↓
User presses 'a' (add), 'e' (edit), or 'd' (delete)
    ↓
Modal opens (AccountModal)
    ↓
User fills form and presses Enter
    ↓
Update config map → config.Save() → runSimulation()
    ↓
Screen refreshes with new data
```

## Common Patterns

### Pattern 1: List View Screen

**File**: `cmd/yamlang-tui/screens/config_<subsection>.go`

**Template**:

```go
package screens

import (
 "github.com/charmbracelet/bubbles/table"
 tea "github.com/charmbracelet/bubbletea"
 "github.com/charmbracelet/lipgloss"
 "github.com/yfernandes/yamlang/internal/config"
)

type <Subsection>Screen struct {
 config   *config.Config
 table    table.Model
 width    int
 height   int
 selected int
}

func New<Subsection>Screen(cfg *config.Config, width, height int) *<Subsection>Screen {
 // Define columns
 columns := []table.Column{
  {Title: "ID", Width: 20},
  {Title: "Label", Width: 30},
  {Title: "<Field>", Width: 20},
  // Add more columns as needed
 }

 // Build rows from config
 var rows []table.Row
 for id, item := range cfg.<Subsection> {
  rows = append(rows, table.Row{
   id,
   item.Label,
   item.<Field>,
   // Add more fields
  })
 }

 t := table.New(
  table.WithColumns(columns),
  table.WithRows(rows),
  table.WithFocused(true),
  table.WithHeight(height - 10),
 )

 return &<Subsection>Screen{
  config: cfg,
  table:  t,
  width:  width,
  height: height,
 }
}

func (s *<Subsection>Screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 var cmd tea.Cmd
 s.table, cmd = s.table.Update(msg)
 return s, cmd
}

func (s *<Subsection>Screen) View() string {
 style := lipgloss.NewStyle().
  Padding(1, 2)

 hintsStyle := lipgloss.NewStyle().
  Foreground(lipgloss.Color("241")).
  MarginTop(1)

 hints := "a: add | e: edit | d: delete | j/k: navigate | Esc: back"

 return style.Render(
  lipgloss.JoinVertical(
   lipgloss.Left,
   s.table.View(),
   hintsStyle.Render(hints),
  ),
 )
}

func (s *<Subsection>Screen) SetSize(width, height int) {
 s.width = width
 s.height = height
 s.table.SetHeight(height - 10)
}

func (s *<Subsection>Screen) GetSelectedID() string {
 cursor := s.table.Cursor()
 if cursor < 0 || cursor >= len(s.table.Rows()) {
  return ""
 }
 return s.table.Rows()[cursor][0] // First column is ID
}

func (s *<Subsection>Screen) UpdateData(cfg *config.Config) {
 s.config = cfg
 // Rebuild rows (same as in constructor)
 var rows []table.Row
 for id, item := range cfg.<Subsection> {
  rows = append(rows, table.Row{
   id,
   item.Label,
   // ... fields
  })
 }
 s.table.SetRows(rows)
}
```

**Example**: See `cmd/yamlang-tui/screens/timeline.go` for table usage patterns.

---

### Pattern 2: Modal Component

**File**: `cmd/yamlang-tui/components/<subsection>_modal.go`

**Template**:

```go
package components

import (
 "fmt"
 "github.com/charmbracelet/bubbles/textinput"
 tea "github.com/charmbracelet/bubbletea"
 "github.com/charmbracelet/lipgloss"
 "github.com/yfernandes/yamlang/internal/config"
)

const (
 field<Field1> = iota
 field<Field2>
 field<Field3>
 // Basic fields come first
 field<AdvancedStart> // First advanced field index
 field<AdvancedField1>
 field<AdvancedField2>
 fieldCount
)

type <Subsection>ModalModel struct {
 BaseModal
 itemID string // For edit mode (empty for create)
}

func New<Subsection>Modal(mode ModalMode, item *config.<Type>, width, height int) <Subsection>ModalModel {
 inputs := make([]textinput.Model, fieldCount)

 // Field 1 - ID
 inputs[field<Field1>] = textinput.New()
 inputs[field<Field1>].Placeholder = "ID (e.g., checking)"
 inputs[field<Field1>].CharLimit = 50
 inputs[field<Field1>].Width = 40
 if item != nil {
  // Edit mode - ID is read-only, show in a different way
  inputs[field<Field1>].SetValue(item.ID)
 }

 // Field 2 - Label
 inputs[field<Field2>] = textinput.New()
 inputs[field<Field2>].Placeholder = "Label"
 inputs[field<Field2>].CharLimit = 100
 inputs[field<Field2>].Width = 40
 if item != nil {
  inputs[field<Field2>].SetValue(item.Label)
 }

 // Continue for all fields...

 // Advanced fields start at field<AdvancedStart>

 var itemID string
 if item != nil {
  itemID = item.ID
 }

 return <Subsection>ModalModel{
  BaseModal: NewBaseModal(mode, inputs, field<AdvancedStart>, width, height),
  itemID:    itemID,
 }
}

func (m <Subsection>ModalModel) Init() tea.Cmd {
 return textinput.Blink
}

func (m <Subsection>ModalModel) Update(msg tea.Msg) (<Subsection>ModalModel, tea.Cmd) {
 var cmd tea.Cmd
 m.BaseModal, cmd = m.BaseModal.Update(msg)
 return m, cmd
}

func (m <Subsection>ModalModel) View() string {
 var title string
 if m.GetMode() == ModalCreate {
  title = "Add <Type>"
 } else {
  title = "Edit <Type>"
 }

 inputs := m.GetInputs()
 content := lipgloss.JoinVertical(
  lipgloss.Left,
  RenderField("ID", inputs[field<Field1>]),
  "",
  RenderField("Label", inputs[field<Field2>]),
  "",
  // Add more fields...
 )

 return m.RenderBox(title, content)
}

func (m *<Subsection>ModalModel) Validate() error {
 inputs := m.GetInputs()

 // Validate ID
 if inputs[field<Field1>].Value() == "" {
  return fmt.Errorf("ID cannot be empty")
 }

 // Validate Label
 if inputs[field<Field2>].Value() == "" {
  return fmt.Errorf("label cannot be empty")
 }

 // Add more validation...

 return nil
}

func (m *<Subsection>ModalModel) GetValues() (config.<Type>, error) {
 inputs := m.GetInputs()

 return config.<Type>{
  // Map input values to config struct
  ID:    inputs[field<Field1>].Value(),
  Label: inputs[field<Field2>].Value(),
  // ... more fields
 }, nil
}

func (m *<Subsection>ModalModel) SetSize(width, height int) {
 m.BaseModal.SetSize(width, height)
}
```

**Example**: See `cmd/yamlang-tui/components/modal.go` (PurchaseModal).

---

### Pattern 3: Wiring to ConfigScreen

**File**: `cmd/yamlang-tui/model.go`

Add screen and modal fields:

```go
type Model struct {
 // ... existing fields

 // Subsection screens
 accountsScreen *screens.AccountsScreen
 eventsScreen   *screens.EventsScreen
 // ... add more

 // Subsection modals
 accountModalOpen bool
 accountModal     components.AccountModalModel
 // ... add more
}
```

**File**: `cmd/yamlang-tui/update.go`

1. **Initialize screen** in `tea.WindowSizeMsg` handler:

```go
if !m.ready {
 // ... existing screens
 m.accountsScreen = screens.NewAccountsScreen(m.config, msg.Width, msg.Height)
}
```

1. **Handle subsection in updateCurrentScreen**:

```go
case ScreenConfig:
 if m.configScreen != nil {
  // Check which subsection is active
  subsection := m.configScreen.GetSubsection()

  switch subsection {
  case screens.SubsectionAccounts:
   return m.updateAccountsScreen(msg)
  case screens.SubsectionEvents:
   return m.updateEventsScreen(msg)
  // ... more subsections
  default:
   // Delegate to config menu
   var configModel tea.Model
   configModel, cmd = m.configScreen.Update(msg)
   m.configScreen = configModel.(*screens.ConfigScreen)
  }
 }
```

1. **Add subsection update handler**:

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
   m.windowWidth,
   m.windowHeight,
  )
  return m, m.accountModal.Init()

 case "e":
  // Open edit modal
  selectedID := m.accountsScreen.GetSelectedID()
  if selectedID != "" {
   if item, exists := m.config.Accounts[selectedID]; exists {
    m.accountModalOpen = true
    m.accountModal = components.NewAccountModal(
     components.ModalEdit,
     &item,
     m.windowWidth,
     m.windowHeight,
    )
    return m, m.accountModal.Init()
   }
  }

 case "d":
  // Delete with confirmation
  selectedID := m.accountsScreen.GetSelectedID()
  if selectedID != "" {
   // Check if can delete
   if can, reason := CanDeleteAccount(m.config, selectedID); !can {
    m.err = fmt.Errorf("cannot delete account: %s", reason)
    return m, nil
   }

   // Delete from config
   delete(m.config.Accounts, selectedID)

   // Save and re-simulate
   if err := config.Save(m.config, m.configPath); err != nil {
    m.err = err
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

1. **Add modal update handler**:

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
  account, err := m.accountModal.GetValues()
  if err != nil {
   m.accountModal.SetError(err)
   return m, nil
  }

  // Update config
  if m.accountModal.GetMode() == components.ModalCreate {
   // Check if ID already exists
   if _, exists := m.config.Accounts[account.ID]; exists {
    m.accountModal.SetError(fmt.Errorf("account '%s' already exists", account.ID))
    return m, nil
   }
  }

  // Update map
  m.config.Accounts[account.ID] = account

  // Save to YAML
  if err := config.Save(m.config, m.configPath); err != nil {
   m.accountModal.SetError(fmt.Errorf("failed to save: %w", err))
   return m, nil
  }

  // Close modal
  m.accountModalOpen = false
  m.err = nil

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

### Pattern 4: Rendering Modal in View

**File**: `cmd/yamlang-tui/view.go`

Update the ScreenConfig case to check for subsection and modals:

```go
case ScreenConfig:
 if m.configScreen != nil {
  subsection := m.configScreen.GetSubsection()

  switch subsection {
  case screens.SubsectionAccounts:
   if m.accountsScreen != nil {
    content = m.accountsScreen.View()
   }
  // ... more subsections
  default:
   content = m.configScreen.View()
  }
 }
```

After the main view building, add modal overlays:

```go
// Show modals as overlays
if m.accountModalOpen {
 return m.renderAccountModal(view)
}
// ... more modals
```

Add modal render function:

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
```

---

### Pattern 5: Validation Functions

**File**: `cmd/yamlang-tui/validation.go` (new file)

```go
package main

import (
 "fmt"
 "github.com/yfernandes/yamlang/internal/config"
)

// CanDeleteAccount checks if an account can be safely deleted
func CanDeleteAccount(cfg *config.Config, accountID string) (bool, string) {
 // Check if only one account left
 if len(cfg.Accounts) <= 1 {
  return false, "cannot delete last account"
 }

 // Check if used by income
 for id, income := range cfg.Income {
  if income.Account == accountID {
   return false, fmt.Sprintf("used by income: %s", id)
  }
 }

 // Check if used by debts
 for id, debt := range cfg.Debts {
  if debt.Account == accountID {
   return false, fmt.Sprintf("used by debt: %s", id)
  }
 }

 // Check if used by expenses (need to traverse tree)
 if usedByExpense := checkExpensesUseAccount(cfg.Expenses, accountID); usedByExpense != "" {
  return false, fmt.Sprintf("used by expense: %s", usedByExpense)
 }

 // Check if used by purchases (need to traverse tree)
 if usedByPurchase := checkPurchasesUseAccount(cfg.Purchases.Items, accountID); usedByPurchase != "" {
  return false, fmt.Sprintf("used by purchase: %s", usedByPurchase)
 }

 return true, ""
}

func checkExpensesUseAccount(expenses map[string]config.ExpenseNode, accountID string) string {
 for id, expense := range expenses {
  if expense.Account == accountID {
   return id
  }
  if len(expense.Children) > 0 {
   if found := checkExpensesUseAccount(expense.Children, accountID); found != "" {
    return found
   }
  }
 }
 return ""
}

func checkPurchasesUseAccount(purchases map[string]config.PurchaseNode, accountID string) string {
 for id, purchase := range purchases {
  if purchase.Account == accountID {
   return id
  }
  if len(purchase.Children) > 0 {
   if found := checkPurchasesUseAccount(purchase.Children, accountID); found != "" {
    return found
   }
  }
 }
 return ""
}

// CanDeleteEvent checks if an event can be safely deleted
func CanDeleteEvent(cfg *config.Config, eventID string) (bool, string) {
 // Check expenses for triggered_by
 if usedBy := checkExpensesUseEvent(cfg.Expenses, eventID); usedBy != "" {
  return false, fmt.Sprintf("used by expense: %s", usedBy)
 }

 // Check purchases for triggered_by
 if usedBy := checkPurchasesUseEvent(cfg.Purchases.Items, eventID); usedBy != "" {
  return false, fmt.Sprintf("used by purchase: %s", usedBy)
 }

 return true, ""
}

func checkExpensesUseEvent(expenses map[string]config.ExpenseNode, eventID string) string {
 for id, expense := range expenses {
  if expense.TriggeredBy == eventID {
   return id
  }
  if len(expense.Children) > 0 {
   if found := checkExpensesUseEvent(expense.Children, eventID); found != "" {
    return found
   }
  }
 }
 return ""
}

func checkPurchasesUseEvent(purchases map[string]config.PurchaseNode, eventID string) string {
 for id, purchase := range purchases {
  if purchase.TriggeredBy == eventID {
   return id
  }
  if len(purchase.Children) > 0 {
   if found := checkPurchasesUseEvent(purchase.Children, eventID); found != "" {
    return found
   }
  }
 }
 return ""
}

// CanDeleteIncome checks if an income source can be safely deleted
func CanDeleteIncome(cfg *config.Config, incomeID string) (bool, string) {
 // Check if only one income left
 if len(cfg.Income) <= 1 {
  return false, "cannot delete last income source"
 }

 // Check if used by derived income formulas
 for id, income := range cfg.Income {
  if income.Formula != nil {
   for _, inputID := range income.Formula.Inputs {
    if inputID == incomeID {
     return false, fmt.Sprintf("used by derived income: %s", id)
    }
   }
  }
 }

 // Check if used by debt repayment
 for id, debt := range cfg.Debts {
  if debt.Repayment.Amount.PercentOf == incomeID {
   return false, fmt.Sprintf("used by debt repayment: %s", id)
  }
 }

 return true, ""
}
```

---

## Implementation Checklist

For each subsection (Accounts, Events, Income, Debts, Plugins):

### 1. Create Screen

- [ ] Create `cmd/yamlang-tui/screens/config_<subsection>.go`
- [ ] Define table columns matching config fields
- [ ] Implement `New<Subsection>Screen()` constructor
- [ ] Implement `Update()` with table navigation
- [ ] Implement `View()` with hints
- [ ] Implement `GetSelectedID()` helper
- [ ] Implement `UpdateData()` for refresh after save

### 2. Create Modal

- [ ] Create `cmd/yamlang-tui/components/<subsection>_modal.go`
- [ ] Define field constants (basic first, then advanced)
- [ ] Create textinput fields for all config fields
- [ ] Implement `New<Subsection>Modal()` with pre-filled values for edit
- [ ] Implement `Update()` delegating to BaseModal
- [ ] Implement `View()` with field rendering
- [ ] Implement `Validate()` with all validation rules
- [ ] Implement `GetValues()` returning config struct

### 3. Wire to Model

- [ ] Add screen field to `Model` in `model.go`
- [ ] Add modal fields (open flag + model) to `Model`
- [ ] Initialize screen in `WindowSizeMsg` handler
- [ ] Add subsection case in `updateCurrentScreen()`
- [ ] Create `update<Subsection>Screen()` handler
- [ ] Create `update<Subsection>Modal()` handler
- [ ] Handle 'a' (add), 'e' (edit), 'd' (delete) keys
- [ ] Handle Enter (save), Esc (cancel) in modal

### 4. Update View

- [ ] Add subsection case to view.go ScreenConfig handler
- [ ] Add modal overlay rendering function
- [ ] Add modal check after main view building

### 5. Add Validation

- [ ] Implement `CanDelete<Type>()` function in validation.go
- [ ] Check reference integrity (used by other config items)
- [ ] Check minimum requirements (last account/income)
- [ ] Return clear error messages

### 6. Test

- [ ] Test create: Add new item → Verify in YAML
- [ ] Test edit: Modify item → Verify changes persisted
- [ ] Test delete: Remove item → Verify removed from YAML
- [ ] Test validation: Try to delete referenced item → Verify error shown
- [ ] Test advanced fields: Toggle with 'x' → Verify shown/hidden

---

## Field Mappings by Subsection

### Accounts

```go
config.Account {
    Label        string
    Type         string // checking, savings, investment, cash, credit
    StartBalance float64
    Currency     string // ADVANCED
    Meta         map[string]interface{} // ADVANCED (skip for MVP)
}
```

### Events

```go
config.Event {
    Label string
    Month string // YYYY-MM format
    Tags  []string // ADVANCED
    Meta  map[string]interface{} // ADVANCED (skip for MVP)
}
```

### Income

```go
config.Income {
    Label    string
    Kind     string // "base" or "derived"
    Account  string // required if base
    Amount   float64 // required if base
    Currency string // ADVANCED
    Schedule *Schedule // ADVANCED (skip for MVP)
    Formula  *Formula // ADVANCED - required if derived
    Meta     map[string]interface{} // ADVANCED (skip for MVP)
}
```

### Debts

```go
config.Debt {
    Label     string
    Principal float64
    Account   string
    Currency  string // ADVANCED
    Interest  *Interest // ADVANCED
    Repayment Repayment // Required (schedule + amount mode)
    Meta      map[string]interface{} // ADVANCED (skip for MVP)
}
```

### Plugins

```go
config.PluginConfig {
    ID           string
    Command      string
    Capabilities []string // fx_rates, i18n, storage
    Args         []string // ADVANCED
}
```

---

## Tips for Cheaper Agents

1. **Copy-paste is your friend**: Use the PurchaseModal and existing screens as templates
2. **Test incrementally**: Build one subsection completely before moving to the next
3. **Don't skip validation**: Reference integrity is critical for data consistency
4. **Follow the patterns exactly**: The architecture is designed to be repetitive for a reason
5. **Use `make clean && make build`**: Always do a clean build after changes
6. **Check the YAML**: After each operation, verify the file was updated correctly

---

## Common Errors and Fixes

### Error: "field undefined"

- Missing import in the file
- Wrong struct type (config.Account vs Account)

### Error: "cannot use ... as type"

- Check if field is a pointer (*Type) vs value (Type)
- Config uses pointers for optional fields

### Error: Modal doesn't show

- Forgot to add modal overlay in view.go
- Modal open flag not set to true
- Modal not initialized before opening

### Error: Changes don't persist

- Missing `config.Save()` call
- Wrong file path passed to Save
- Not calling `runSimulation()` after save

### Error: Screen is blank

- Screen not initialized in WindowSizeMsg
- Forgot to add subsection case in view.go
- Table has no rows (check config data)
