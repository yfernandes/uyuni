# YAMLANG Project Progress

This file tracks completed work and project history.

## Completed Milestones

### ✅ Phase 1: Core Functionality (Completed Jan 2026)

The core engine is fully implemented, tested, and functional.

#### 1. Config Layer (`internal/config/`)
- **Status**: 100% Complete
- **Features**: 
  - YAML loading and validation
  - Schema definition (DTOs)
  - Custom unmarshaling for flexible types (Priority, Schedule)
  - Recursive tree validation
- **Testing**: 59% coverage, 53 tests

#### 2. Domain Layer (`internal/domain/`)
- **Status**: 100% Complete
- **Features**:
  - Compiler orchestrator
  - Tree flattening (Expenses, Purchases)
  - Priority resolution (Absolute, Relative, Inheritance)
  - Schedule normalization
  - Reference resolution
- **Testing**: 87% coverage, 105 tests

#### 3. Engine Layer (`internal/engine/`)
- **Status**: 100% Complete
- **Features**:
  - Pure simulation loop
  - Month-by-month projection
  - Cashflow evaluation
  - Priority-based purchase scheduling
  - Forced investment rules
- **Testing**: 46% coverage, 35+ tests

#### 4. Public API (`pkg/yamlang/`)
- **Status**: 100% Complete
- **Features**:
  - High-level `LoadAndRun` workflow
  - Stable types for consumers
  - Result helpers
- **Testing**: 5 integration tests

#### 5. CLI (`cmd/yamlang-cli/`)
- **Status**: 100% Complete (Phase 1)
- **Commands**:
  - `run`: Generate projections (CSV output)
  - `validate`: Check config validity
  - `compare`: Compare projection vs actual transactions
  - `tx summary`: Analyze transaction files
  - `format`: Reformat YAML files

---

## Detailed Task History

### Phase 1: Core Functionality

#### Config Layer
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

#### Domain Layer
- [x] `internal/domain/compile.go`
  - [x] Implement `parseMonth()` - YYYY-MM string → time.Time
  - [x] Implement `Compile()` - Main compilation orchestrator
  - [x] Implement `compileAccounts()`
  - [x] Implement `compileEvents()`
  - [x] Implement `compileIncome()`
  - [x] Implement `compileDebts()`
  - [x] Implement `compileInvestmentPolicy()`
  - [x] Implement `compileSchedule()`
  - [x] Implement `flattenExpenses()`
  - [x] Implement `flattenPurchases()`
  - [x] Implement `resolveEventMonth()`
  - [x] Write comprehensive tests

#### Engine Layer
- [x] `internal/engine/simulate.go`
  - [x] Implement `Run()` - Main simulation loop
  - [x] Implement `evaluateCashflowForMonth()`
  - [x] Implement `matchesFrequency()`
  - [x] Implement `evaluateInvestment()`
  - [x] Implement `schedulePurchases()`
  - [x] Write comprehensive tests

- [x] `internal/engine/purchases.go`
  - [x] Implement purchase scheduling
  - [x] Helper functions

#### Public API
- [x] `pkg/yamlang/engine.go`
  - [x] Implement `NewEngine()`
  - [x] Implement `LoadAndRun()`
  - [x] Implement `LoadAndRunFromReader()`
  - [x] Implement `Validate()`
  - [x] Implement `ValidateReader()`
  - [x] Add result transformation helpers
  - [x] Write integration tests

#### CLI
- [x] `cmd/yamlang-cli/main.go`
  - [x] Implement command structure
    - [x] `run`
    - [x] `validate`
    - [x] `compare`
    - [x] `tx summary`
    - [x] `version`
    - [x] `help`
  - [x] Implement output formatting
    - [x] Summary view
    - [x] Account balances
    - [x] Variance report

---

### ✅ Phase 1.5: Missing Features (Completed)

Core logic support for features parsed in config but previously ignored by the engine.

#### 1. Quantity Multipliers
- `flattenExpenses()` and `flattenPurchases()` multiply `cost × quantity`
- Validation: quantity must be > 0
- Tests for expense/purchase/nested quantity

#### 2. Purchase Defaults
- `purchases.defaults` applied to items missing priority/schedule/frequency
- `priority_order` (asc/desc) stored in domain model and used by engine
- Tests for priority inheritance and sorting direction

#### 3. Debt Interest Calculation
- Principal and interest settings parsed in domain
- Engine tracks remaining principal, calculates monthly simple interest
- Payments split: interest first, then principal; stops at payoff
- Tests for interest calculation, principal reduction, payoff completion

---

### ✅ Phase 2: Transactions & Reconciliation (Partial - Core Done)

Moved from "projection only" to "projection vs reality".

#### Completed
- Transaction loader & validation (`internal/transactions/`)
- Domain model for transactions
- CLI `tx summary` command
- CLI `compare` command (projection vs actuals)
- CLI `tx import` - CSV import

#### Phase 2 Advanced (Completed)
- CLI `tx add` - interactive transaction wizard (prompts for fields, auto-generates ID, appends to file)
- CLI `variance` - budget vs actual variance report by category per month
- CLI `safe-to-spend` - remaining spending allowance based on projection vs actuals

---

### ✅ Phase 3: Supporting Features (Completed Mar 2026)

#### i18n (`internal/i18n/`)
- YAML-based message catalogs with `T()` translator and fallback
- Locale-specific number/date/currency formatting (golang.org/x/text)
- Locale catalogs: `en-US`, `pt-BR`, `es-ES`

#### Plugin System
Full implementation of the JSON-RPC plugin protocol over stdin/stdout.

#### Plugin Client (`internal/plugins/client.go`)
- Subprocess management with stdin/stdout pipes
- Mutex-protected RPC calls with auto-incrementing request IDs
- Graceful shutdown with 5-second timeout before force kill

#### Plugin Registry (`internal/plugins/registry.go`)
- Registration with duplicate ID detection
- Capability-based plugin lookup
- Batch start with rollback on failure, batch stop with error collection

#### FX Provider (`internal/plugins/fx.go`)
- Plugin-first rate retrieval with static rate fallback
- JSON re-marshal for typed response parsing

#### Example Plugin (`examples/plugins/fx-static/`)
- Standalone Go binary implementing the protocol
- Hardcoded BRL/USD/EUR rates for testing

#### Testing
- Protocol marshal/unmarshal round-trip tests
- Client subprocess tests (bash-based mock plugins)
- FX provider tests (static fallback + plugin delegation)
- Registry registration and lookup tests

---

### ✅ Phase 4: Engine Enhancements (Completed Mar 2026)

Config/domain layer additions — zero engine changes. All features compile to existing engine primitives.

#### Schedule Patterns
- Named shorthands in `Schedule.Pattern`: `bimonthly` → every 2 months, `quarterly` → every 3, `semiannually` → every 6
- Validation: rejects unknown patterns, rejects `pattern` + `frequency` together, requires `start_month`
- Compilation: `resolvePattern()` converts to `Frequency` before existing schedule logic

#### Derived Income
- `kind: "derived"` income with `formula.type: "sum"` or `"percent_of"` resolved at compile time
- Two-pass `compileIncome()`: base income first → collect amounts, then derived → `evaluateFormula()`
- Validation: formula required, inputs must reference base (not derived) income, `percent_of` needs 1 input + rate 0–100

#### Advanced Payment Methods
- Purchases with `payment` field expand to `Cashflow` entries at compile time instead of joining the priority scheduling queue
- Methods: `cash` (one-time), `installments` (equal, 0% interest → parcelado), `financing_price` (PMT formula → parcelado), `financing_sac` (constant amortization → N individual once cashflows)
- Optional `down_payment` creates a separate `once` cashflow; principal reduced accordingly
- Pure math functions in `internal/domain/payment.go`: `installmentAmount()`, `pricePayment()`, `sacPayments()`
- `flattenPurchases()` now returns `([]*Purchase, []*Cashflow, error)`
