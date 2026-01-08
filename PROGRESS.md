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
