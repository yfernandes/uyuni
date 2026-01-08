# YAMLANG Implementation TODO

This file tracks upcoming work. See `PROGRESS.md` for completed tasks.

## 🚀 Immediate Focus: Phase 1.5 - Missing Features

These features are parsed in the config but ignored by the engine. Implementing them will complete the core logic support for `yago-full.yaml`.

### 1. Quantity Multipliers (HIGH PRIORITY)
**Goal:** Support `quantity: N` in expenses and purchases (default to 1).

- [x] `internal/domain/compile.go`
  - [x] Update `flattenExpenses()` to multiply `cost × quantity`
  - [x] Update `flattenPurchases()` to multiply `cost × quantity`
  - [x] Add validation: quantity must be > 0
- [x] Tests
  - [x] Test expense with quantity > 1
  - [x] Test purchase with quantity > 1
  - [x] Test nested items multiplication

### 2. Purchase Defaults (HIGH PRIORITY)
**Goal:** Apply `purchases.defaults` to items that don't specify them.

- [x] `internal/domain/compile.go`
  - [x] Pass `purchases.defaults` to `flattenPurchases()`
  - [x] Apply default priority if missing
  - [x] Apply default schedule/frequency if missing
  - [x] Store `priority_order` in domain model
- [x] `internal/engine/simulate.go`
  - [x] Use `priority_order` (asc/desc) for scheduling (currently hardcoded asc)
- [x] Tests
  - [x] Test priority inheritance from defaults
  - [x] Test sorting direction (asc vs desc)

### 3. Debt Interest Calculation (MEDIUM PRIORITY)
**Goal:** Support `interest` and `principal` tracking for debts.

- [x] `internal/domain/compile.go`
  - [x] Parse/Store principal and interest settings
- [x] `internal/engine/simulate.go`
  - [x] Track remaining principal per debt
  - [x] Calculate monthly interest (Simple Interest MVP)
  - [x] Split payments (Interest first, then Principal)
  - [x] Stop payments when principal is 0
- [x] Tests
  - [x] Test interest calculation
  - [x] Test principal reduction
  - [x] Test payoff completion

---

## Phase 2: Transactions & Reconcilation

The goal is to move from "projection only" to "projection vs reality".

- [x] **Transaction Loading** (Done)
  - [x] Loader & Validation
  - [x] Domain Model
  - [x] CLI `tx summary`
  - [x] CLI `compare`

- [ ] **Advanced Reconciliation**
  - [ ] CLI `tx add` - Add transaction manually via wizard
  - [x] CLI `tx import` - Import from CSV/OFX (CSV only)
  - [ ] Variance reports (Budget vs Actual) by category
  - [ ] "Safe to Spend" adjustments based on actuals

---

## Phase 3: Supporting Features

### i18n
- [ ] `internal/i18n/`
  - [ ] Load message catalogs
  - [ ] Implement `T()` translator
  - [ ] Locale-specific number/date formatting
  - [ ] Add `es-ES`, `fr-FR` locales

### Plugin System
- [ ] `internal/plugins/client.go`
  - [ ] Process management (Start/Stop)
  - [ ] RPC implementation (stdin/stdout)
- [ ] `internal/plugins/fx.go`
  - [ ] Connect `GetRates` to plugin client
- [ ] Example Plugins
  - [ ] Python FX rate fetcher

---

## Phase 4: Polish & Advanced

### TUI (`cmd/yamlang-tui/`)
- [x] Bubble Tea implementation
- [x] Monthly timeline view
- [x] Purchase list view
- [x] Configuration CRUD (Accounts, Events, Income, Debts, Plugins)
- [ ] Interactive "What If" scenario editing

### Advanced Spec
- [ ] **Derived Income**: Sum formulas, % of other income
- [ ] **Scenario Comparison**: Compare multiple config files side-by-side
- [ ] **Web UI**: Optional REST API + React frontend

---

## Phase 5: Future Spec Enhancements

- [ ] **Advanced Payments**: PRICE/SAC financing tables
- [ ] **Schedule Patterns**: Quarterly, Semiannually, Custom dates
- [ ] **Variable Tracking**: Historical averages for variable expenses
- [ ] **Bank Integration**: Open Banking / Plaid / OFX integration