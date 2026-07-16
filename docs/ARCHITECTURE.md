# Uyuni Architecture

This document describes the internal architecture of Uyuni.

## Overview

Uyuni follows a clean, layered architecture with clear separation of concerns:

```
┌─────────────────────────────────────────┐
│         Presentation Layer              │
│  (CLI, TUI - user-facing interfaces)    │
└──────────────┬──────────────────────────┘
               │
┌──────────────▼──────────────────────────┐
│         Public API (pkg/uyuni)        │
│    (Stable interface for external use)  │
└──────────────┬──────────────────────────┘
               │
┌──────────────▼──────────────────────────┐
│         Internal Packages               │
│                                         │
│  ┌────────────────────────────────┐     │
│  │  Config Layer                  │     │
│  │  - YAML parsing                │     │
│  │  - Validation                  │     │
│  │  - DTOs (schema.go)            │     │
│  └────────────┬───────────────────┘     │
│               │                         │
│  ┌────────────▼───────────────────┐     │
│  │  Domain Layer                  │     │
│  │  - Domain model (model.go)     │     │
│  │  - Compilation (compile.go)    │     │
│  │  - Tree flattening             │     │
│  │  - Priority resolution         │     │
│  └────────────┬───────────────────┘     │
│               │                         │
│  ┌────────────▼───────────────────┐     │
│  │  Engine Layer                  │     │
│  │  - Simulation (simulate.go)    │     │
│  │  - Purchase planning           │     │
│  │  - Pure logic, no I/O          │     │
│  └────────────┬───────────────────┘     │
│               │                         │
│  ┌────────────▼───────────────────┐     │
│  │  Cross-cutting Concerns        │     │
│  │  - i18n (translation)          │     │
│  │  - Plugins (extensibility)     │     │
│  └────────────────────────────────┘     │
└─────────────────────────────────────────┘
```

## Layer Responsibilities

### Config Layer (`internal/config`)

**Purpose**: Parse YAML and validate structure

**Key Components**:

- `schema.go` - Go structs that mirror YAML structure (DTOs)
- `loader.go` - YAML loading and validation

**Dependencies**: Only `gopkg.in/yaml.v3`

**Output**: `*config.Config` struct

### Domain Layer (`internal/domain`)

**Purpose**: Transform config into executable domain model

**Key Components**:

- `model.go` - Core domain types (Account, Cashflow, Purchase, etc.)
- `compile.go` and `compile_*.go` - Config → Model compilation

**Key Operations**:

- Flatten expense tree into list of cashflows
- Flatten purchase tree and compute effective priorities
- Resolve all references (accounts, events)
- Normalize dates to time.Time
- Apply FX conversions

**Dependencies**: Only `internal/config`

**Output**: `*domain.Model` struct

### Engine Layer (`internal/engine`)

**Purpose**: Run the simulation

**Key Components**:

- `simulate.go` - Month-by-month projection
- `simulate.go` purchase helpers - Purchase scheduling ("when can I buy cool shit?")
- `occurrence.go` - Context-sensitive cashflow occurrence and pro-forma expense evaluation

**Dependencies**:

- `internal/domain` for types
- Interfaces only (no concrete implementations):
  - `FXProvider` - for exchange rates
  - Future: `Logger`, `Clock`, etc.

**Output**: `*engine.ProjectionResult`

### Plugin Layer (`internal/plugins`)

**Purpose**: Extensibility via external processes

**Key Components**:

- `protocol.go` - JSON-RPC-ish envelope definitions
- `client.go` - Plugin process management
- `registry.go` - Plugin discovery and routing
- `fx.go` - FXProvider implementation using plugins

**Plugin Protocol**:

- Transport: stdin/stdout
- Format: Line-delimited JSON
- Capabilities: `fx_rates`, `tax_calculation`; future capabilities may include `i18n` and `storage`

### i18n Layer (`internal/i18n`)

**Purpose**: Internationalization and localization

**Key Components**:

- `catalog.go` - Message catalog loading
- `translate.go` - Translation and formatting

**Features**:

- Message translation
- Currency formatting per locale
- Date/number formatting

### Public API (`pkg/uyuni`)

**Purpose**: Stable, documented API for external use

**Key Components**:

- `engine.go` - High-level engine API
- `types.go` - Public type definitions

**Design Principles**:

- Stable across versions
- Hides internal complexity
- Well-documented
- Wraps internal types to prevent leakage

## Data Flow

1. **Load**: CLI reads YAML file → `config.Loader` parses → `*config.Config`
2. **Compile**: `domain.Compiler` transforms → `*domain.Model`
3. **Simulate**: `engine.Engine` runs projection → `*engine.ProjectionResult`
4. **Present**: CLI/TUI formats and displays results

Transaction history (`internal/transactions`) is intentionally separate from projections. It loads actual historical movements and powers CLI commands such as `compare`, `variance`, `safe-to-spend`, and `tx`.

## Event-Gated Cashflows

Event-gated cashflows are inactive on the main projection branch, but still available to scenario/pro-forma evaluators.

An undated planned event is a known event without an assigned date. It is not modeled as a fake date outside the horizon. Cashflows gated by `starts_after: SomeEvent` remain first-class domain objects with their activation condition preserved.

- Config/domain compiler: preserve event-gated cashflows, validate referenced events, and do not invent dates for planned/undated events.
- Main projection engine: applies only cashflows whose activation conditions are satisfied in the main branch. Planned/undated events do not satisfy `starts_after`.
- Scenario/pro-forma evaluators: may evaluate alternate contexts where selected events are assumed active, without mutating event status, event month, balances, or the main projection timeline.
- Balances: only the main projection branch mutates balances; scenario/pro-forma calculations produce derived values only.

## Design Principles

### 1. Pure Core

The engine is **pure** - no side effects:

- No file I/O
- No network calls
- No global state
- Deterministic output

All I/O happens at the edges (CLI, plugins).

### 2. Dependency Inversion

Engine depends on **interfaces**, not concrete implementations:

```go
type Engine struct {
    deps Dependencies
}

type Dependencies struct {
    FXProvider FXProvider  // interface
}
```

CLI/TUI wires up concrete implementations.

### 3. Plugin Extensibility

Anything that touches the outside world can be a plugin:

- FX rate providers
- i18n translation
- AI categorization
- Cloud storage

Core doesn't know or care - it just sees interfaces.

### 4. i18n from Day 1

All user-facing strings are translatable:

- Engine returns **structured data** (numbers, IDs)
- Presentation layer handles formatting per locale
- No hardcoded strings in engine

### 5. Testability

Each layer is independently testable:

- Config layer: test YAML parsing
- Domain layer: test compilation and flattening
- Engine layer: test simulation with mock dependencies
- No need for real files, network, or plugins

## Key Algorithms

### Expense Flattening

Recursive tree walk:

1. Visit each node
2. If node has `cost` → it's an expense item
3. Build category path from tree position
4. Collect into flat list

### Purchase Priority Resolution

```
effectivePriority(node):
  parent_eff = effectivePriority(parent) or 0

  if node has no priority:
    return parent_eff

  if node.priority.mode == "absolute":
    return node.priority.level

  # mode == "relative"
  return parent_eff + node.priority.level
```

### Purchase Scheduling

```
sort purchases by effective priority

for each purchase:
  for each month in projection:
    available = shadow_balance_for_purchase_account(month)
    if available >= purchase.cost:
      schedule purchase here
      subtract the purchase from this and all later shadow balances
      break
```

## Plugin Protocol

### Request Envelope

```json
{
  "version": "0.1",
  "id": "req-123",
  "capability": "fx_rates",
  "method": "GetRates",
  "locale": "pt-BR",
  "params": {
    "base": "BRL",
    "symbols": ["USD", "EUR"],
    "at_month": "2025-09"
  }
}
```

### Response Envelope

```json
{
  "version": "0.1",
  "id": "req-123",
  "ok": true,
  "result": {
    "base": "BRL",
    "rates": {
      "USD": 5.6,
      "EUR": 6.1
    }
  }
}
```

## Future Enhancements

- [ ] Web UI (in addition to TUI)
- [ ] Real-time collaboration (shared configs)
- [ ] Scenario comparison ("what if" analysis)
- [ ] Machine learning for expense prediction
- [ ] Integration with actual bank APIs
- [ ] Mobile app

## References

- [Minimal config](../examples/configs/minimal.yaml) - Small working example
- [Comprehensive config](../examples/configs/comprehensive.yaml) - Broader YAML example
- [Transaction docs](TRANSACTIONS.md) - Actuals format and comparison workflow
- [Plugin guide](PLUGIN_GUIDE.md) - Plugin protocol and examples
