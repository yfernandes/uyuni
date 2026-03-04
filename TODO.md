# YAMLANG Implementation TODO

This file tracks upcoming work. See `PROGRESS.md` for completed tasks.

## Phase 3: Supporting Features

### i18n ✅

- [x] `internal/i18n/`
  - [x] Load message catalogs from YAML files
  - [x] Implement `T()` translator with fallback
  - [x] Locale-specific number/date/currency formatting (golang.org/x/text)
  - [x] Add `en-US`, `pt-BR`, `es-ES` locale catalogs

### Plugin System ✅

- [x] `internal/plugins/client.go`
  - [x] Process management (Start/Stop)
  - [x] RPC implementation (stdin/stdout)
- [x] `internal/plugins/registry.go`
  - [x] Register/StartAll/StopAll
- [x] `internal/plugins/fx.go`
  - [x] Connect `GetRates` to plugin client
  - [x] Static rate fallback
- [x] Example Plugins
  - [x] Go FX static rate plugin (`examples/plugins/fx-static/`)

---

## Phase 4: Polish & Advanced

### TUI (`cmd/yamlang-tui/`)

- [x] Bubble Tea implementation
- [x] Monthly timeline view
- [x] Purchase list view
- [x] Configuration CRUD (Accounts, Events, Income, Debts, Plugins)
- [ ] Interactive "What If" scenario editing

### Advanced Spec

- [x] **Derived Income**: Sum formulas, % of other income
- [x] **Schedule Patterns**: Quarterly, Semiannually, Bimonthly
- [x] **Advanced Payments**: PRICE/SAC financing tables
- [ ] **Scenario Comparison**: Compare multiple config files side-by-side
- [ ] **Web UI**: Optional REST API + React frontend

---

## Phase 5: Future Spec Enhancements

- [ ] **Variable Tracking**: Historical averages for variable expenses
- [ ] **Bank Integration**: Open Banking / Plaid / OFX integration

