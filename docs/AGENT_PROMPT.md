# Prompt for Cheaper Agents (Haiku, Gemini, Copilot)

Copy-paste this prompt when assigning Phase 2 tasks to cheaper agents:

---

# Task: Implement CRUD for [SUBSECTION_NAME] in YAMLANG TUI

## Context

You are implementing CRUD (Create, Read, Update, Delete) functionality for the **[SUBSECTION_NAME]** subsection in the YAMLANG TUI application. This is part of Phase 2 of the Config Layer implementation.

The infrastructure is already in place:
- ✅ Base modal framework exists
- ✅ Config screen navigation works
- ✅ Auto-save to YAML is implemented
- ✅ Purchase editing works as a reference example

## Your Task

Implement full CRUD for the **[SUBSECTION_NAME]** subsection by following the existing patterns.

**Subsection Details**:
- **Accounts**: Bank accounts and financial buckets (fields: ID, Label, Type, StartBalance, Currency)
- **Events**: Named lifecycle events (fields: ID, Label, Month, Tags)
- **Income**: Income sources (fields: ID, Label, Kind, Account, Amount, Currency, Schedule)
- **Debts**: Loans and obligations (fields: ID, Label, Principal, Account, Repayment, Interest)
- **Plugins**: External integrations (fields: ID, Command, Capabilities, Args)

## Step-by-Step Instructions

### 1. Read the Documentation (5 minutes)

Read these files in order:
1. `docs/CRUD_QUICK_REFERENCE.md` - Your main copy-paste source
2. `docs/PHASE2_IMPLEMENTATION_GUIDE.md` - Detailed patterns and explanations
3. Look at the existing `cmd/yamlang-tui/components/modal.go` (PurchaseModal) as a reference

### 2. Implement the Screen (15-20 minutes)

**File**: `cmd/yamlang-tui/screens/config_[subsection].go`

1. Copy the **AccountsScreen** example from `CRUD_QUICK_REFERENCE.md`
2. Find and replace:
   - `Accounts` → `[YourSubsection]` (e.g., `Events`)
   - `Account` → `[YourType]` (e.g., `Event`)
   - `account` → `[yourtype]` (e.g., `event`)
3. Update the table columns to match your subsection's fields (see field mappings in the guide)
4. Update `buildAccountRows` to `build[Subsection]Rows` with the correct fields
5. Save the file

**Example fields by subsection**:
- **Accounts**: ID, Label, Type, Balance
- **Events**: ID, Label, Month
- **Income**: ID, Label, Kind, Amount
- **Debts**: ID, Label, Principal, Account
- **Plugins**: ID, Command, Capabilities

### 3. Implement the Modal (20-30 minutes)

**File**: `cmd/yamlang-tui/components/[subsection]_modal.go`

1. Copy the **AccountModal** example from `CRUD_QUICK_REFERENCE.md`
2. Find and replace same as above
3. Update field constants with your subsection's fields
4. Update textinput initialization in `New[Subsection]Modal()`:
   - Set correct placeholders
   - Pre-fill values for edit mode
   - Mark which fields are advanced (if any)
5. Update `Validate()` with subsection-specific validation rules
6. Update `GetValues()` to return the correct config struct
7. Update `View()` to render all fields

**Validation rules by subsection**:
- **Accounts**: Type must be one of: checking, savings, investment, cash, credit
- **Events**: Month must be YYYY-MM format
- **Income**: If kind="base", account and amount are required
- **Debts**: Principal must be > 0
- **Plugins**: Capabilities must be one of: fx_rates, i18n, storage

### 4. Wire to the Model (10-15 minutes)

**File**: `cmd/yamlang-tui/model.go`

Add these fields to the `Model` struct:
```go
// [Subsection] subsection
[subsection]Screen   *screens.[Subsection]Screen
[subsection]ModalOpen bool
[subsection]Modal     components.[Subsection]ModalModel
```

### 5. Add Update Handlers (20-30 minutes)

**File**: `cmd/yamlang-tui/update.go`

#### A. Initialize screen (in `tea.WindowSizeMsg` handler, around line 90):
```go
m.[subsection]Screen = screens.New[Subsection]Screen(m.config, msg.Width, msg.Height)
```

#### B. Add subsection routing (in `updateCurrentScreen`, in the `ScreenConfig` case):
```go
case screens.Subsection[Name]:
	return m.update[Subsection]Screen(msg)
```

#### C. Add screen handler (copy from `CRUD_QUICK_REFERENCE.md`):
```go
func (m Model) update[Subsection]Screen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Copy the updateAccountsScreen example
	// Update all references to your subsection
}
```

#### D. Add modal handler (copy from `CRUD_QUICK_REFERENCE.md`):
```go
func (m Model) update[Subsection]Modal(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Copy the updateAccountModal example
	// Update all references to your subsection
}
```

**Important**:
- For maps (Accounts, Events, Income, Debts): Use `m.config.[Subsection][id] = item` to update
- For arrays (Plugins): Append to `m.config.Plugins = append(...)`
- Always call `config.Save(m.config, m.configPath)` after updating
- Always call `runSimulation(m.config)` after saving

### 6. Update the View (10 minutes)

**File**: `cmd/yamlang-tui/view.go`

#### A. Add subsection rendering (in the `ScreenConfig` case, around line 43):
```go
case screens.Subsection[Name]:
	if m.[subsection]Screen != nil {
		content = m.[subsection]Screen.View()
	}
```

#### B. Add modal overlay (after main view building, around line 64):
```go
if m.[subsection]ModalOpen {
	return m.render[Subsection]Modal(view)
}
```

#### C. Add modal render function:
```go
func (m Model) render[Subsection]Modal(background string) string {
	modalView := m.[subsection]Modal.View()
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

### 7. Add Validation (10-15 minutes) - ONLY if needed

**File**: `cmd/yamlang-tui/validation.go`

**Add validation ONLY for**:
- **Accounts**: `CanDeleteAccount()` - Check if used by income/debts/expenses/purchases
- **Events**: `CanDeleteEvent()` - Check if referenced by triggeredBy
- **Income**: `CanDeleteIncome()` - Check if last income, or used by derived income/debts

**Skip validation for**:
- **Debts**: No special validation needed
- **Plugins**: No special validation needed

Copy the validation functions from `PHASE2_IMPLEMENTATION_GUIDE.md` if needed.

### 8. Test Your Implementation (15 minutes)

```bash
# 1. Clean build
make clean && make build

# 2. Run TUI
./bin/yamlang-tui examples/configs/minimal.yaml

# 3. Navigate to your subsection
# - Press Tab twice to get to Config screen
# - Press the number key for your subsection (2=Accounts, 3=Events, etc.)

# 4. Test Create
# - Press 'a' to add
# - Fill all required fields
# - Press 'x' to see advanced fields (if any)
# - Press Enter to save
# - Verify item appears in the list

# 5. Test Edit
# - Use j/k to select an item
# - Press 'e' to edit
# - Change some values
# - Press Enter to save
# - Verify changes appear in the list

# 6. Test Delete
# - Select an item with j/k
# - Press 'd' to delete
# - Verify item is removed

# 7. Test Validation (if applicable)
# - Try to delete a referenced item (e.g., account used by income)
# - Verify error message is shown

# 8. Verify YAML persistence
cat examples/configs/minimal.yaml
# Check that your changes are saved correctly

# 9. Test simulation refresh
# - Make a change
# - Verify the Timeline screen updates (Tab back to Timeline)
```

## Quality Checklist

Before marking your task as complete, verify:

- [ ] Screen displays correct columns with data from config
- [ ] Pressing 'a' opens modal in create mode (empty fields)
- [ ] Pressing 'e' opens modal in edit mode (pre-filled fields)
- [ ] Pressing 'd' deletes item (with validation if applicable)
- [ ] Modal validates all required fields
- [ ] Modal shows error messages for invalid input
- [ ] Pressing 'x' in modal toggles advanced fields (if any)
- [ ] Pressing Enter in modal saves to YAML file
- [ ] Changes persist after restarting TUI
- [ ] Simulation refreshes after changes
- [ ] All screens navigate correctly with Esc
- [ ] No compilation errors
- [ ] No runtime panics or crashes

## Common Mistakes to Avoid

1. **Wrong struct access**: Use `m.config.Accounts[id]` not `m.config.accounts[id]` (capital A)
2. **Forgetting to initialize screen**: Screen is nil → panic. Initialize in WindowSizeMsg handler.
3. **Wrong modal open flag**: Using wrong flag → modal doesn't show. Use `m.[subsection]ModalOpen`.
4. **Not calling config.Save()**: Changes don't persist. Always save after updating config.
5. **Not calling runSimulation()**: UI doesn't refresh. Always re-simulate after save.
6. **Wrong field indices**: Modal fields get mixed up. Count carefully: basic fields first, advanced fields after.
7. **Edit mode with wrong ID**: Passing wrong ID or nil → panic. Pass both the item AND the ID separately.

## Expected Deliverables

When you complete the task, you should have created/modified these files:

1. **Created**: `cmd/yamlang-tui/screens/config_[subsection].go` (~150 lines)
2. **Created**: `cmd/yamlang-tui/components/[subsection]_modal.go` (~200-250 lines)
3. **Modified**: `cmd/yamlang-tui/model.go` (added 3 fields)
4. **Modified**: `cmd/yamlang-tui/update.go` (added ~150 lines - init + 2 handlers)
5. **Modified**: `cmd/yamlang-tui/view.go` (added ~20 lines)
6. **Created** (if needed): Validation functions in `cmd/yamlang-tui/validation.go` (~50 lines)

**Total code**: ~550-650 lines, mostly copy-paste with find-replace.

## Getting Help

If you get stuck:

1. **Compare with existing code**: Look at `components/modal.go` (PurchaseModal) for reference
2. **Check the patterns**: Re-read `PHASE2_IMPLEMENTATION_GUIDE.md` Pattern sections
3. **Compilation errors**: Usually wrong type or missing import - check the error message carefully
4. **Runtime errors**: Usually nil pointer - check that screens are initialized
5. **Ask the user**: If truly stuck after 30 minutes, ask for help with specific error message

## Success Criteria

Your implementation is successful when:
1. ✅ All code compiles without errors
2. ✅ All 9 test steps pass
3. ✅ All 14 quality checklist items are checked
4. ✅ Changes persist to YAML correctly
5. ✅ No crashes or panics during testing

## Time Estimate

- **Fast track** (copy-paste + minimal changes): 1-1.5 hours
- **Normal track** (understanding patterns): 1.5-2 hours
- **Learning track** (first time seeing the codebase): 2-3 hours

Good luck! This is a straightforward copy-paste task if you follow the patterns exactly. 🚀
