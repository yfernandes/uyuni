
  - [x] Add comprehensive error messages
  - [x] Write tests

- [x] `internal/config/schema_test.go`# YAMLANG Implementation TODO

This file tracks implementation progress. Check off items as you complete them!

## Phase 1: Core Functionality

### Config Layer

- [x] `internal/config/loader.go`
  - [x] Implement `Load()` - Read and parse YAML file
  - [x] Implement `LoadFromReader()` - Parse from io.Reader
  - [x] Implement `Validate()` - Validate config structure
    - [x] Check required fields (general, accounts, etc.)
    - [x] Validate date formats (YYYY-MM)
    - [x] Validate currency codes (ISO 4217)
    - [x] Check reference validity (account IDs, event IDs)
    - [x] Detect circular dependencies
    - [x] Validate plugin command paths
  - [x] Add comprehensive error messages
  - [x] Write tests

- [x] `internal/config/schema_test.go`
  - [x] Test YAML unmarshaling
  - [x] Test all schedule types
  - [x] Test priority parsing (both forms)
  - [x] Test expense tree structure
  - [x] Test purchase tree structure
  - [x] Test payment method parsing
    - [x] Cash payment
    - [x] Installment payment

### Domain Layer

- [ ] `internal/domain/compile.go`
  - [ ] Implement `parseMonth()` - YYYY-MM string → time.Time
  - [ ] Implement `Compile()` - Main compilation orchestrator
    - [ ] Parse dates
    - [ ] Compile accounts
    - [ ] Compile events
    - [ ] Flatten and compile cashflows
    - [ ] Flatten and compile purchases
      - [ ] Generate cashflows from purchase payment specs
      - [ ] Support cash payment method
      - [ ] Support installments (no interest for MVP)
    - [ ] Compile investment policy
    - [ ] Resolve all references
  - [ ] Implement `flattenExpenses()` - Tree → flat list
    - [ ] Recursive tree walk
    - [ ] Build category paths
    - [ ] Handle $triggeredBy sugar
    - [ ] Validate no missing costs
  - [ ] Implement `flattenPurchases()` - Tree → flat list with priorities
    - [ ] Recursive tree walk with priority tracking
    - [ ] Handle absolute vs relative priorities
    - [ ] Handle $P sugar
    - [ ] Compute effective priorities
    - [ ] Validate priority consistency
  - [ ] Implement `resolveEventMonth()` - Event ID → time.Time
  - [ ] Implement `compilePurchasePayments()` - Convert payment specs to cashflows
  - [ ] Write tests
    - [ ] Test date parsing
    - [ ] Test expense flattening with nested categories
    - [ ] Test purchase priority resolution
      - [ ] Absolute priorities
      - [ ] Relative priorities
      - [ ] Priority inheritance
    - [ ] Test reference resolution
    - [ ] Test purchase cashflow generation
      - [ ] Cash payments
      - [ ] Installment payments

### Engine Layer

- [ ] `internal/engine/simulate.go`
  - [ ] Implement `Run()` - Main simulation loop
    - [ ] Initialize timeline
    - [ ] For each month:
      - [ ] Evaluate all cashflows
      - [ ] Compute income
      - [ ] Compute expenses
      - [ ] Compute debt payments
      - [ ] Apply forced investments (if enabled)
      - [ ] Update account balances
      - [ ] Record month result
    - [ ] Call purchase planner
    - [ ] Build projection result
  - [ ] Implement `evaluateCashflowForMonth()` - Check if cashflow occurs
    - [ ] Handle recurring schedules
    - [ ] Handle one-time schedules
    - [ ] Handle parcelado schedules
    - [ ] Handle event-triggered schedules
    - [ ] Handle frequency (monthly, yearly, every N months)
  - [ ] Write tests
    - [ ] Test basic simulation
    - [ ] Test recurring cashflows
    - [ ] Test one-time cashflows
    - [ ] Test parcelado
    - [ ] Test event triggers
    - [ ] Test balance tracking
    - [ ] Test forced investments

- [ ] `internal/engine/purchases.go`
  - [ ] Implement `SchedulePurchases()` - Main scheduling algorithm
    - [ ] Sort purchases by effective priority
    - [ ] For each month:
      - [ ] Calculate free cash
      - [ ] Try to schedule purchases in priority order
      - [ ] Update balances
    - [ ] Mark unaffordable purchases
  - [ ] Implement `calculateFreeCash()` - Compute available money
    - [ ] Account for balances
    - [ ] Apply safety margins
    - [ ] Consider minimum balance requirements
  - [ ] Implement `sortPurchasesByPriority()` - Sort by priority
    - [ ] Handle ascending order
    - [ ] Handle descending order
  - [ ] Write tests
    - [ ] Test purchase scheduling
    - [ ] Test priority sorting
    - [ ] Test free cash calculation
    - [ ] Test insufficient funds handling

### Public API

- [ ] `pkg/yamlang/engine.go`
  - [ ] Implement `NewEngine()` - Wire up dependencies
  - [ ] Implement `LoadAndRun()` - High-level workflow
    - [ ] Load config
    - [ ] Validate
    - [ ] Compile to domain model
    - [ ] Run simulation
    - [ ] Transform results to public types
  - [ ] Implement `Validate()` - Validation-only workflow
  - [ ] Add result transformation helpers
  - [ ] Write integration tests

### CLI

- [ ] `cmd/yamlang-cli/main.go`
  - [ ] Implement command structure (e.g., using cobra or manual)
    - [ ] `run <config>` - Run projection
    - [ ] `validate <config>` - Validate config
    - [ ] `compare <config> <transactions>` - Compare actual vs projected
    - [ ] `tx add` - Add transaction manually
    - [ ] `tx import` - Import transactions from CSV
    - [ ] `tx summary` - Show transaction summary
    - [ ] `version` - Show version
    - [ ] `help` - Show help
  - [ ] Implement output formatting
    - [ ] Summary view
    - [ ] Monthly breakdown
    - [ ] Purchase schedule
    - [ ] Account balances
    - [ ] Variance report (actual vs projected)
  - [ ] Add flags
    - [ ] `--locale` - Override locale
    - [ ] `--output` - Output format (text, json, yaml)
    - [ ] `--verbose` - Verbose output
  - [ ] Error handling and user-friendly messages

## Phase 2: Supporting Features

### Transactions

- [ ] `internal/transactions/loader.go`
  - [ ] Implement `Load()` - Load transaction YAML
  - [ ] Implement `Validate()` - Validate transaction references
  - [ ] Implement `Migrate()` - Apply schema migrations
  - [ ] Write tests

- [ ] Transaction domain model (`internal/transactions/model.go`)
  - [ ] Define `Transaction` struct
  - [ ] Define `TransactionLink` struct
  - [ ] Define transaction types enum
  - [ ] Validation logic

- [ ] Transaction reconciliation
  - [ ] Compare actual vs projected cashflows
  - [ ] Generate variance reports
  - [ ] Support migration tracking (schema changes over time)

### i18n

- [ ] `internal/i18n/catalog.go`
  - [ ] Implement `Load()` - Load single catalog
  - [ ] Implement `LoadAll()` - Load all catalogs
  - [ ] Handle missing files gracefully
  - [ ] Write tests

- [ ] `internal/i18n/translate.go`
  - [ ] Implement `T()` - Translate message
    - [ ] Lookup in catalog
    - [ ] Fallback to default
    - [ ] Format with arguments
  - [ ] Implement `FormatCurrency()` - Locale-specific currency
  - [ ] Implement `FormatMonth()` - Locale-specific month
  - [ ] Implement `FormatNumber()` - Locale-specific number
  - [ ] Write tests

- [ ] Add more locales
  - [ ] Spanish (es-ES)
  - [ ] French (fr-FR)
  - [ ] Others as needed

### Plugin System

- [ ] `internal/plugins/client.go`
  - [ ] Implement `Start()` - Spawn plugin process
    - [ ] Create exec.Command
    - [ ] Set up stdin/stdout pipes
    - [ ] Start process
    - [ ] Handle startup errors
  - [ ] Implement `Stop()` - Graceful shutdown
    - [ ] Send shutdown signal
    - [ ] Wait for exit
    - [ ] Force kill on timeout
  - [ ] Implement `Call()` - RPC call
    - [ ] Generate request ID
    - [ ] Marshal request
    - [ ] Write to stdin
    - [ ] Read from stdout
    - [ ] Unmarshal response
    - [ ] Handle errors
  - [ ] Write tests (with mock plugins)

- [ ] `internal/plugins/fx.go`
  - [ ] Implement `GetRates()` - FXProvider interface
    - [ ] Try plugin first (if available)
    - [ ] Fallback to static rates
    - [ ] Validate all symbols present
  - [ ] Implement `getStaticRates()` - Static fallback
  - [ ] Implement `getPluginRates()` - Plugin RPC
  - [ ] Write tests

- [ ] `internal/plugins/registry.go`
  - [ ] Implement `Register()` - Add plugin to registry
  - [ ] Implement `StartAll()` - Batch plugin startup
  - [ ] Implement `StopAll()` - Batch plugin shutdown
  - [ ] Implement lookup methods
  - [ ] Write tests

- [ ] Create example plugins
  - [ ] Python FX rate plugin
  - [ ] Shell script example
  - [ ] Document how to write plugins

## Phase 3: Polish & Documentation

### Testing

- [ ] Add integration tests
  - [ ] End-to-end test with minimal.yaml
  - [ ] Test with comprehensive.yaml
  - [ ] Test error cases
  - [ ] Test edge cases

- [ ] Add benchmark tests
  - [ ] Benchmark simulation with large configs
  - [ ] Benchmark compilation
  - [ ] Optimize hot paths

- [ ] Achieve good test coverage
  - [ ] Aim for >80% coverage
  - [ ] Generate coverage reports

### Examples

- [ ] Add more example configs
  - [ ] Simple budget
  - [ ] Complex multi-account
  - [ ] With forced investments
  - [ ] With event triggers
  - [ ] With plugins

- [ ] Add example outputs
  - [ ] Show what CLI output looks like
  - [ ] Show JSON export format

### Documentation

- [ ] Complete README examples
- [ ] Add more architecture diagrams
- [ ] Document all public APIs
- [ ] Add godoc comments everywhere
- [ ] Create tutorial/walkthrough
- [ ] Add FAQ

### Build & Release

- [ ] Add CI/CD
  - [ ] GitHub Actions workflow
  - [ ] Run tests on PR
  - [ ] Run linters
  - [ ] Check coverage

- [ ] Add release automation
  - [ ] Version tagging
  - [ ] Binary builds for multiple platforms
  - [ ] Release notes generation

- [ ] Add installation options
  - [ ] Go install
  - [ ] Homebrew formula
  - [ ] APT/RPM packages

## Phase 4: Advanced Features

### TUI

- [ ] `cmd/yamlang-tui/main.go`
  - [ ] Set up Bubble Tea
  - [ ] Implement views
    - [ ] Monthly timeline view
    - [ ] Purchase list view
    - [ ] Account balance view
    - [ ] Summary view
  - [ ] Implement navigation
  - [ ] Add keyboard shortcuts
  - [ ] Add help screen

### Spec Extensions

- [ ] Implement forced investments fully
  - [ ] Goal calculation
  - [ ] Trigger conditions
  - [ ] Target account transfers

- [ ] Implement derived income
  - [ ] Sum formulas
  - [ ] Percent_of formulas
  - [ ] Validation

- [ ] Implement debt interest
  - [ ] Simple interest
  - [ ] Compound interest
  - [ ] Amortization schedules

- [ ] Add scenario comparison
  - [ ] Load multiple configs
  - [ ] Compare side-by-side
  - [ ] "What if" analysis

## Phase 4: Advanced Features

### TUI

- [ ] `cmd/yamlang-tui/main.go`
  - [ ] Set up Bubble Tea
  - [ ] Implement views
    - [ ] Monthly timeline view
    - [ ] Purchase list view
    - [ ] Account balance view
    - [ ] Summary view
  - [ ] Implement navigation
  - [ ] Add keyboard shortcuts
  - [ ] Add help screen

### Spec Extensions

- [ ] Implement forced investments fully
  - [ ] Goal calculation
  - [ ] Trigger conditions
  - [ ] Target account transfers

- [ ] Implement derived income
  - [ ] Sum formulas
  - [ ] Percent_of formulas
  - [ ] Validation

- [ ] Implement debt interest
  - [ ] Simple interest
  - [ ] Compound interest
  - [ ] Amortization schedules

- [ ] Add scenario comparison
  - [ ] Load multiple configs
  - [ ] Compare side-by-side
  - [ ] "What if" analysis

### Ecosystem

- [ ] Web UI (optional)
  - [ ] REST API server
  - [ ] React/Vue frontend
  - [ ] Live updates

- [ ] Plugin marketplace
  - [ ] Plugin discovery
  - [ ] Plugin installation
  - [ ] Plugin registry

- [ ] Community
  - [ ] Example plugin collection
  - [ ] Template configs
  - [ ] User showcase

## Phase 5: Future Spec Enhancements

### Payment Methods (from SPEC_REFINEMENTS)

- [ ] Implement advanced payment methods
  - [ ] Financing with PRICE table (constant payment, decreasing principal)
  - [ ] Financing with SAC table (decreasing payment, constant principal)
  - [ ] Custom amortization schedules
  - [ ] Interest calculation (simple, compound, amortized)
  - [ ] Down payment support with interest

### Schedule Extensions (from SPEC_REFINEMENTS)

- [ ] Implement day-based frequency
  - [ ] "every N days" schedules
  - [ ] Day-level simulation tracking (if MVP decides to include)

- [ ] Implement explicit schedule patterns
  - [ ] Explicit month lists (quarterly bills on Jan, Apr, Jul, Oct)
  - [ ] Explicit date lists
  - [ ] Pattern shortcuts (monthly, quarterly, semiannually, annually)

- [ ] Implement week-based frequency
  - [ ] "every N weeks" schedules

### Variable Amount Tracking (from SPEC_REFINEMENTS)

- [ ] Transaction-based tracking
  - [ ] Import actual transactions
  - [ ] Auto-categorize based on patterns
  - [ ] Track historical averages
  - [ ] Variance analysis (actual vs estimate)
  - [ ] Budget vs actual reporting

- [ ] Multi-currency purchases
  - [ ] Purchases in different currency than account
  - [ ] FX conversion at purchase time

- [ ] Conditional purchases
  - [ ] Purchase only if condition is met
  - [ ] Budget-dependent purchases

### Ecosystem Enhancements

- [ ] Bank API integration
  - [ ] OFX/OFXHOME support
  - [ ] Open Banking APIs
  - [ ] Real-time reconciliation

- [ ] Machine learning
  - [ ] Expense prediction
  - [ ] Anomaly detection
  - [ ] Categorization assistance

- [ ] Mobile app

## Completion Summary

### ✅ COMPLETED: Phase 1 - Config Layer

- **Config Loader Implementation** (686 lines)
  - [x] Load() - Reads and parses YAML files
  - [x] LoadFromReader() - Parses from io.Reader
  - [x] Validate() - Full validation with 20+ helper methods
  - [x] Comprehensive error messages
  - [x] Cross-reference validation
  - [x] Recursive tree validation

- **Config Layer Tests** (1,241 lines of test code)
  - [x] 14 loader validation tests (all passing)
  - [x] 39 schema tests with YAML unmarshaling (all passing)
  - [x] 53 total test cases (100% pass rate)
  - [x] 59.1% code coverage
  - [x] Tests for nested structures (3+ levels deep)
  - [x] Tests for all account types, schedules, priorities

**Status:** Ready for next phase (Domain Layer)

---

## Notes

- Tackle Phase 1 first - core functionality is essential
- Phase 2 can be done in any order
- Phase 3 is polish and can be ongoing
- Phase 4 is long-term vision

**Progress:** Phase 1 - Config Layer = ✅ 100% COMPLETE

---

Last updated: 2025-11-20 (Config Layer Complete)
