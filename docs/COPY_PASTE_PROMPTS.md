# Copy-Paste Prompts for Cheaper Agents

Use these exact prompts for each subsection. Just copy-paste and send to Haiku, Gemini, or Copilot.

---

## Prompt 1: Accounts Subsection

```
Implement CRUD functionality for the Accounts subsection in the YAMLANG TUI.

CONTEXT:
- Project: YAMLANG financial projection TUI built with Bubble Tea (Go)
- Phase 1 is complete: Navigation, base modal framework, auto-save all work
- Your task: Implement Create/Edit/Delete for Accounts

INSTRUCTIONS:
1. Read the implementation guide:
   - Main guide: docs/PHASE2_IMPLEMENTATION_GUIDE.md
   - Quick reference: docs/CRUD_QUICK_REFERENCE.md

2. Create these files by copying the AccountsScreen example from CRUD_QUICK_REFERENCE.md:
   - cmd/yamlang-tui/screens/config_accounts.go (screen with table)
   - cmd/yamlang-tui/components/account_modal.go (modal form)

3. Wire to existing code:
   - Add fields to model.go: accountsScreen, accountModalOpen, accountModal
   - Add handlers to update.go: updateAccountsScreen(), updateAccountModal()
   - Add rendering to view.go: subsection case + modal overlay
   - Add validation to validation.go: CanDeleteAccount() - check if account is used by income/debts/expenses/purchases

4. Account fields:
   - Basic: ID, Label, Type (checking/savings/investment/cash/credit), StartBalance
   - Advanced: Currency
   - Validation: Type must be one of the 5 valid types, balance >= 0

5. Test thoroughly:
   - Build: make clean && make build
   - Run: ./bin/yamlang-tui examples/configs/minimal.yaml
   - Navigate: Tab → Tab → Press '2'
   - Test: 'a' to add, 'e' to edit, 'd' to delete
   - Verify: Check examples/configs/minimal.yaml was updated

Follow the patterns EXACTLY from CRUD_QUICK_REFERENCE.md. This is a copy-paste task with find-replace (Accounts→YourType).

Deliverables:
- 2 new files (screen + modal)
- 3 modified files (model, update, view)
- 1 validation function
- All tests passing

Expected time: 1-2 hours
```

---

## Prompt 2: Events Subsection

```
Implement CRUD functionality for the Events subsection in the YAMLANG TUI.

CONTEXT:
- Project: YAMLANG financial projection TUI built with Bubble Tea (Go)
- Accounts subsection is already implemented as a reference
- Your task: Implement Create/Edit/Delete for Events

INSTRUCTIONS:
1. Read docs/CRUD_QUICK_REFERENCE.md - copy the Accounts pattern

2. Create files (copy Accounts, replace with Events):
   - cmd/yamlang-tui/screens/config_events.go
   - cmd/yamlang-tui/components/event_modal.go

3. Wire to existing code:
   - Add to model.go: eventsScreen, eventModalOpen, eventModal
   - Add to update.go: updateEventsScreen(), updateEventModal()
   - Add to view.go: SubsectionEvents case + modal overlay
   - Add to validation.go: CanDeleteEvent() - check if event is referenced by triggeredBy in expenses/purchases

4. Event fields:
   - Basic: ID, Label, Month (YYYY-MM format)
   - Advanced: Tags
   - Validation: Month must match YYYY-MM format

5. Test:
   - Build: make clean && make build
   - Navigate to Config → Press '3' (Events)
   - Test create/edit/delete
   - Verify YAML persistence

Copy pattern from Accounts exactly, just change field names.

Expected time: 1-2 hours
```

---

## Prompt 3: Income Subsection

```
Implement CRUD functionality for the Income subsection in the YAMLANG TUI.

CONTEXT:
- Project: YAMLANG financial projection TUI built with Bubble Tea (Go)
- Accounts and Events are already done as references
- Your task: Implement Create/Edit/Delete for Income

INSTRUCTIONS:
1. Read docs/CRUD_QUICK_REFERENCE.md

2. Create files:
   - cmd/yamlang-tui/screens/config_income.go
   - cmd/yamlang-tui/components/income_modal.go

3. Wire to existing code:
   - Add to model.go: incomeScreen, incomeModalOpen, incomeModal
   - Add to update.go: updateIncomeScreen(), updateIncomeModal()
   - Add to view.go: SubsectionIncome case + modal overlay
   - Add to validation.go: CanDeleteIncome() - check if last income OR used by derived income OR used by debt repayment

4. Income fields:
   - Basic: ID, Label, Kind (base/derived), Account (required if base), Amount (required if base)
   - Advanced: Currency, Schedule, Formula (required if derived)
   - Validation:
     * If kind="base": account and amount required
     * If kind="derived": formula required
     * Amount must be > 0

5. Special note: Income has conditional fields based on Kind
   - In modal validation, check kind and require appropriate fields
   - In GetValues(), handle both base and derived cases

6. Test:
   - Navigate to Config → Press '4' (Income)
   - Test both base and derived income creation
   - Verify validation prevents deleting last income

Expected time: 1.5-2 hours (slightly more complex due to conditional fields)
```

---

## Prompt 4: Debts Subsection

```
Implement CRUD functionality for the Debts subsection in the YAMLANG TUI.

CONTEXT:
- Project: YAMLANG financial projection TUI
- Follow the same pattern as Accounts/Events/Income
- Your task: Implement Create/Edit/Delete for Debts

INSTRUCTIONS:
1. Read docs/CRUD_QUICK_REFERENCE.md

2. Create files:
   - cmd/yamlang-tui/screens/config_debts.go
   - cmd/yamlang-tui/components/debt_modal.go

3. Wire to existing code:
   - Add to model.go: debtsScreen, debtModalOpen, debtModal
   - Add to update.go: updateDebtsScreen(), updateDebtModal()
   - Add to view.go: SubsectionDebts case + modal overlay
   - NO validation needed (debts can be freely deleted)

4. Debt fields:
   - Basic: ID, Label, Principal, Account
   - Advanced: Currency, Interest (rate + period), Repayment (schedule + amount mode)
   - Validation: Principal must be > 0, Account must exist
   - Note: For MVP, you can simplify Repayment to just have basic schedule fields

5. Simplification for MVP:
   - Focus on basic fields (ID, Label, Principal, Account)
   - Leave Interest and detailed Repayment for later enhancement
   - Just show repayment exists in table, don't edit it yet

6. Test:
   - Navigate to Config → Press '7' (Debts)
   - Test create/edit/delete

Expected time: 1-1.5 hours (simpler due to no validation)
```

---

## Prompt 5: Plugins Subsection

```
Implement CRUD functionality for the Plugins subsection in the YAMLANG TUI.

CONTEXT:
- Project: YAMLANG financial projection TUI
- This is the last subsection of Phase 2!
- Your task: Implement Create/Edit/Delete for Plugins

INSTRUCTIONS:
1. Read docs/CRUD_QUICK_REFERENCE.md

2. Create files:
   - cmd/yamlang-tui/screens/config_plugins.go
   - cmd/yamlang-tui/components/plugin_modal.go

3. Wire to existing code:
   - Add to model.go: pluginsScreen, pluginModalOpen, pluginModal
   - Add to update.go: updatePluginsScreen(), updatePluginModal()
   - Add to view.go: SubsectionPlugins case + modal overlay
   - NO validation needed

4. Plugin fields:
   - Basic: ID, Command, Capabilities (show as comma-separated)
   - Advanced: Args
   - Validation:
     * Capabilities must be one or more of: fx_rates, i18n, storage
     * For MVP, accept capabilities as comma-separated string (e.g., "fx_rates,i18n")

5. Special note: Plugins is an ARRAY not a MAP
   - In config: m.config.Plugins is []PluginConfig
   - To add: m.config.Plugins = append(m.config.Plugins, plugin)
   - To edit: Find by ID, update in place: m.config.Plugins[index] = plugin
   - To delete: Remove from slice: m.config.Plugins = append(m.config.Plugins[:index], m.config.Plugins[index+1:]...)
   - You'll need to search by ID to find the index

6. Test:
   - Navigate to Config → Press '9' (Plugins)
   - Test create/edit/delete
   - Verify array operations work correctly

Expected time: 1.5-2 hours (array operations slightly different)
```

---

## Prompt 6: Final Testing & Polish

```
Final testing and polish for Phase 2 CRUD implementation.

CONTEXT:
- All 5 subsections should now be implemented
- Your task: Comprehensive testing and bug fixes

INSTRUCTIONS:

1. Build and test each subsection:
   make clean && make build
   ./bin/yamlang-tui examples/configs/minimal.yaml

2. Test matrix (do this for EACH subsection):
   - Navigate to subsection
   - Create new item → verify in list → verify in YAML
   - Edit existing item → verify changes → verify in YAML
   - Delete item → verify removed → verify in YAML
   - Test validation (for Accounts, Events, Income)
   - Test advanced fields toggle ('x' key)
   - Test navigation (j/k, Esc, Tab)

3. Test cross-subsection workflows:
   - Create account → create income using that account → try to delete account → should fail
   - Create event → create expense triggered by event → try to delete event → should fail
   - Create income → try to delete when it's last one → should fail
   - Delete all validation working correctly

4. Test error handling:
   - Invalid input in modals → shows error
   - Duplicate IDs → shows error
   - Missing required fields → shows error
   - Save failures → shows error without crashing

5. Polish:
   - Fix any compilation warnings
   - Fix any lint errors
   - Ensure consistent styling across all modals
   - Check that all hints are correct
   - Verify table columns are aligned

6. Documentation:
   - Update TODO.md to mark Phase 2 as complete
   - Note any bugs or limitations found
   - Document any deviations from the original plan

7. Final verification:
   - All subsections accessible via number keys (1-9, 0)
   - All CRUD operations work for all subsections
   - All changes persist to YAML correctly
   - Simulation refreshes after changes
   - No panics or crashes
   - Clean build with no errors/warnings

Expected time: 1-2 hours
```

---

## Quick Assignment Checklist

When assigning to cheaper agents:

- [ ] Send Prompt 1 (Accounts) to Agent A
- [ ] Wait for completion, verify tests pass
- [ ] Send Prompt 2 (Events) to Agent B (or same agent)
- [ ] Send Prompt 3 (Income) to Agent C
- [ ] Send Prompt 4 (Debts) to Agent D
- [ ] Send Prompt 5 (Plugins) to Agent E
- [ ] Send Prompt 6 (Testing) to Agent F (or yourself)

**Parallel execution**: Prompts 1-5 can run in parallel if using different agents.

**Sequential execution**: If using one agent, do them in order 1→2→3→4→5→6.

**Time estimate**:
- Parallel (5 agents): ~2 hours total
- Sequential (1 agent): ~8-10 hours total
