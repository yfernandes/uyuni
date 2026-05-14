# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**Uyuni** (Yago's Auxiliary Money Language) is a deterministic, plugin-based financial projection engine written in Go. It takes a human-readable YAML configuration describing income, expenses, debts, and purchases, and projects your financial future month by month.

The project follows a clean layered architecture with strong separation of concerns and zero I/O dependencies in the core engine.

## Build & Test Commands

```bash
# Run all tests
go test ./...
make test

# Run single package tests
go test ./internal/config
go test ./internal/domain
go test ./internal/engine

# Run specific test
go test -run TestFlattenExpenses ./internal/domain

# Run tests with verbose output
go test -v ./...
make test-v

# Generate coverage report
make coverage
# Opens coverage.html with detailed line-by-line coverage

# Build binaries
make build  # Outputs to bin/uyuni-cli and bin/uyuni-tui

# Format code
make fmt
go fmt ./...

# Lint (requires golangci-lint)
make lint

# Run CLI
make run
```

## Architecture Layers

The codebase is organized into 5 distinct layers that must remain cleanly separated:

### 1. Config Layer (`internal/config/`)
**Status: ✅ COMPLETE (59.1% coverage, 53 passing tests)**

- **Purpose**: Parse and validate YAML configuration files
- **Key Files**:
  - `loader.go` (686 lines) - Reads YAML, unmarshals, validates with 20+ validation methods
  - `schema.go` (220 lines) - DTOs mirroring YAML structure, includes custom `UnmarshalYAML` for `Priority` type
  - `*_test.go` (1,241 lines total) - Comprehensive tests for loading and schema unmarshaling

**Important Details**:
- Plugin validation is **intentionally relaxed** - we don't validate command paths exist to allow flexible dev environments
- Priority type supports both shorthand (`priority: 5`) and full form (`priority: {mode: "absolute", level: 5}`)
- Validation includes: required fields, date formats (YYYY-MM), currency codes (ISO 4217), reference validity, circular dependencies

### 2. Domain Layer (`internal/domain/`)
**Status: ✅ COMPLETE (functional MVP)**

- **Purpose**: Transform config DTOs into domain model with flattened structures and resolved priorities
- **Key Files**:
  - `model.go` - Domain types (Model, Account, Event, Cashflow, Purchase, etc.)
  - `compile.go` (316 lines) - Compilation logic
  - `compile_test.go` (266 lines) - 6 passing tests, 5 skipped TODOs

**Implemented Functions**:
1. `parseMonth()` - Converts "YYYY-MM" strings to time.Time
2. `resolveEventMonth()` - Resolves event IDs to their month
3. `flattenExpenses()` - Recursively flattens expense tree, handles `$triggeredBy` sugar, validates costs, builds category paths
4. `flattenPurchases()` - Recursively flattens purchase tree, resolves priorities (absolute vs relative), handles `$P` shorthand, computes effective priorities with inheritance
5. `Compile()` - Main compilation orchestrator (implemented and functional)
6. `compileAccounts()` - Convert config accounts to domain accounts
7. `compileEvents()` - Convert config events to domain events
8. `compileIncome()` - Convert config income to domain cashflows
9. Helper functions: `compileSchedule()`, `compileExpenseSchedule()`, `resolveAccount()`, `defaultRecurringSchedule()`, `firstNonEmpty()`

**Refinements**:
- See `TODO.md` for remaining advanced features (e.g. quantity multipliers, debt interest)

**Key Concepts**:
- **Tree Flattening**: Expenses and purchases are hierarchical trees in YAML, but get flattened to lists with category paths
- **Priority Resolution**: Purchases support absolute priorities (ignore parent) or relative priorities (parent + offset)
- **Schedule Compilation**: Converts schedule specs to `RecurrenceSchedule` with defaults (monthly recurring from start_month)
- **Account Resolution**: If no explicit account, deterministically picks first account (sorted lexicographically)

### 3. Engine Layer (`internal/engine/`)
**Status: ✅ COMPLETE (functional MVP)**

- **Purpose**: Pure simulation logic with zero I/O dependencies
- **Key Concepts**:
  - Month-by-month simulation loop
  - Cashflow evaluation (recurring, one-time, parcelado, event-triggered)
  - Purchase scheduling algorithm (priority-based with free cash calculation)
  - Balance tracking across accounts
  - Forced investment rules

### 4. Plugin Layer (`internal/plugins/`)
**Status: ✅ COMPLETE (scaffolded and tested)**

- **Purpose**: Plugin protocol and registry for external integrations (FX rates, AI categorization, etc.)
- **Protocol**: JSON-RPC over stdin/stdout
- **Note**: Validation is relaxed - command paths don't need to exist for development

### 5. Presentation Layer
- **CLI** (`cmd/uyuni-cli/`) - ✅ FUNCTIONAL (basic run command)
- **TUI** (`cmd/uyuni-tui/`) - Bubble Tea TUI (future)
- **i18n** (`internal/i18n/`) - Internationalization with catalog-based translation

## Critical Design Principles

1. **Deterministic**: Same config always produces same results. No randomness, no current-date dependency (except for CLI output formatting).

2. **Pure Core - Zero I/O in Engine**: The engine layer has zero side effects:
   - No file I/O
   - No network calls
   - No global state
   - Deterministic output
   - All I/O happens at the edges (CLI, plugins)
   - Engine depends on **interfaces**, not concrete implementations

3. **No Over-Engineering**:
   - Don't add features beyond what's requested
   - Don't add error handling for impossible scenarios
   - Three similar lines > premature abstraction
   - Trust internal code, only validate at system boundaries

4. **Tree Flattening**: YAML supports nested categories for expenses/purchases, but domain model works with flat lists. Compilation phase handles this transformation while preserving category paths.

5. **Priority Inheritance**: Purchases in nested trees inherit parent priority unless explicitly set to absolute mode.

6. **Dependency Inversion**: Engine uses interfaces (FXProvider, etc.) that plugins implement. CLI/TUI wires up concrete implementations.

7. **i18n from Day 1**: Engine returns structured data (numbers, IDs). Presentation layer handles formatting per locale. No hardcoded strings in engine.

## YAML Spec Notes

The YAML specification is documented in:
- `src/spec.yaml` - Full annotated spec
- `examples/configs/minimal.yaml` - Minimal working example
- `examples/configs/comprehensive.yaml` - Shows all features

**Sugar Syntax**:
- `$triggeredBy: event_id` - Shorthand for `triggeredBy: {event: event_id, offsetMonths: 0}`
- `$P: 5` - Shorthand for `priority: {mode: "relative", level: 5}`
- `priority: 5` - Shorthand for `priority: {mode: "absolute", level: 5}` (via custom UnmarshalYAML)

**Key Concepts**:
- **Purchases vs Cashflows**: A purchase is a contract/acquisition that **generates** cashflow(s). A laptop purchase might generate 1 down payment + 12 installment cashflows.
- **Payment Methods** (MVP): `cash` (pay full amount at once) or `installments` (equal payments over time, 0% interest for MVP)
- **Variable Amounts**: Some expenses have known frequency but unknown cost (electricity, water). Use `variable: true` flag as metadata in MVP.

## Transaction History

**Philosophy**: Config is "the plan", transactions are "the reality". Keep them separate for comparison.

Transactions are tracked in YAML files (human-readable, consistent with config format) with the ID format:
```
YY-MM-DD-SEQ-LABEL
```
Examples: `25-09-01-001-salary`, `25-09-05-002-groceries`, `25-12-31-150-emergency`

This allows:
- Chronologically sortable
- Globally unique across all files
- Self-documenting with label hint
- Works in single file or split by month

**Special Account Names**:
- `external` - Money from outside the system (income source)
- `void` - Money disappearing (fees, losses)

**Transaction Schema**:
```yaml
- id: "25-09-05-001-groceries"
  date: "2025-09-05"
  from: "checking"                    # Source account
  to: "expenses.groceries"            # Destination (account or category path)
  amount: 127.32
  currency: "BRL"
  linked_to:                          # Optional link to config
    type: "expense"                   # expense | income | purchase | transfer | unplanned
    path: "expenses.groceries.basic_food"
    installment: 0                    # For purchases: 0=down, 1-N=installment number
  description: "Supermarket - Weekly shopping"
  tags: ["food", "essential"]
```

**File Organization**: Start with single `transactions.yaml` for MVP/testing. Split by month later when unwieldy.

**Schema Evolution**: When config structure changes (e.g., splitting `cat_food` into `dry_food` + `wet_food`), use migration files to map old paths to new. MVP ignores this - old paths are just strings.

## Testing Philosophy

- **Pragmatic Coverage**: Config layer has 59.1% coverage and is considered complete. Don't obsess over 100% coverage.
- **Unit Tests First**: Test packages in isolation before integration tests
- **Fast Tests**: All tests run in milliseconds (`ok ... (cached)` or `0.002s`)
- **Comprehensive Test Cases**: Config layer has 53 tests covering edge cases, nested structures, all account types, schedules, priorities
- **Independent Layers**: Each layer is independently testable without real files, network, or plugins

## Key Algorithms

### Data Flow
```
YAML file → Config Loader → *config.Config (DTOs)
          ↓
    Domain Compiler → *domain.Model (flattened, resolved)
          ↓
    Engine Simulator → *engine.ProjectionResult (month-by-month)
          ↓
    Presentation → Formatted output (CLI/TUI)
```

### Expense Flattening
Recursive tree walk:
1. Visit each node in expense tree
2. If node has `cost` → it's an expense item
3. Build category path from tree position (e.g., `["expenses", "home", "utilities", "electric"]`)
4. Collect into flat list of Cashflow objects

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

### Purchase Scheduling (Engine)
```
for each month in projection:
  free_cash = balance - expenses - debts - safety_margin

  for each purchase in priority order:
    if free_cash >= purchase.cost:
      schedule purchase here
      free_cash -= purchase.cost
```

## Current Status

**Phase 1 - Config Layer**: ✅ 100% COMPLETE
**Phase 1 - Domain Layer**: ✅ 100% COMPLETE (functional MVP)
**Phase 1 - Engine Layer**: ✅ 100% COMPLETE (functional MVP)
**Phase 1 - CLI**: ✅ FUNCTIONAL (basic run command)
**Phase 1.5+**: See `TODO.md` for remaining tasks.

See `TODO.md` for detailed implementation roadmap.

## Git Workflow Notes

The project recently used git worktrees to parallelize domain layer work across multiple AI agents. Worktrees are located in `.worktree/` directory. When merging parallel branches that modify the same functions, expect conflicts and resolve by manually combining implementations.

## Common Pitfalls

1. **Don't use bash for file operations** - Use Read, Write, Edit, Glob, Grep tools instead
2. **Don't validate plugin paths** - Plugin system handles runtime errors
3. **Don't add backwards-compatibility hacks** - If unused, delete it completely
4. **Don't commit personal finance data** - Files like `example.yaml` and `founding-notes.md` are in `.gitignore`
5. **Test file corruption during merges** - When merging parallel work on tests, carefully preserve all test cases

## Plugin System

**Protocol**: JSON-RPC-ish over stdin/stdout (line-delimited JSON)

**Request Envelope** (engine → plugin):
```json
{
  "version": "0.1",
  "id": "unique-request-id",
  "capability": "fx_rates",
  "method": "GetRates",
  "locale": "pt-BR",
  "params": { "base": "BRL", "symbols": ["USD", "EUR"], "at_month": "2025-09" }
}
```

**Response Envelope** (plugin → engine):
```json
{
  "version": "0.1",
  "id": "same-as-request",
  "ok": true,
  "result": { "base": "BRL", "rates": { "USD": 5.6, "EUR": 6.1 }, "as_of": "2025-09" }
}
```

**Capabilities**: `fx_rates` (implemented), `i18n` (future), `storage` (future)

**Language-Agnostic**: Plugins can be written in any language (Go, Python, JavaScript, Shell, etc.)

**Best Practices**:
- Always flush stdout after writing a response
- Validate input - check required fields
- Handle errors gracefully - return proper error responses
- Log to stderr (stdout is for protocol only)
- Be stateless - treat each request independently

See `docs/PLUGIN_GUIDE.md` for full development guide.

## Future Extensions (Deferred)

### Phase 2+
- Non-integer frequency intervals (e.g., "every 45 days")
- Advanced payment methods (PRICE/SAC financing tables with interest)
- Down payments with interest calculations
- Variable amount tracking with historical averages
- Multi-currency purchases with FX conversion
- Explicit schedule patterns (quarterly, semiannually)
- Week-based frequency
- Transaction import from CSV
- Auto-categorization based on patterns
- Budget vs actual reporting

### Phase 3+
- Bank API integration (OFX, Open Banking)
- Machine learning for expense prediction
- Real-time reconciliation

## Agent skills

### Issue tracker

Issues live in GitHub Issues (`github.com/yfernandes/uyuni`). See `docs/agents/issue-tracker.md`.

### Triage labels

Uses default label vocabulary (needs-triage, needs-info, ready-for-agent, ready-for-human, wontfix). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context repo — one `CONTEXT.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.
- Web UI and mobile app
