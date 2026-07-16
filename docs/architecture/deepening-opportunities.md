# Deepening Opportunities

Architectural friction identified during `/improve-codebase-architecture` sessions.
Each item is a candidate for a future refactor conversation, not a TODO list.
Pick one, run `/improve-codebase-architecture`, and grill from there.

---

## Historical Resolved Items

### `pkg/uyuni` is a hollow seam - Done

Resolved: added `RunFromConfig(ctx, *config.Config)` to `pkg/uyuni.Engine`;
TUI's `simulation.go` and `main.go` now use it exclusively, deleting their
duplicate `transformResult`. See ADR-0003.

### Tax logic is trapped in the engine's simulation loop - Done

Resolved: extracted `calculateTax(ctx, cf, amount, monthIdx)` method on Engine.
Simple mode and plugin mode dispatch lives in one named function with an
explicit FX-before-tax contract. Simulation loop's income case reduced from 35
lines to 8. ADR-0002 intentionally keeps plugin tax calculation in the engine
because tax cashflow amounts depend on FX-converted income.

### `FXProvider` is a hypothetical seam - Done

Resolved: deleted `StaticFXProvider` stub from CLI; wired `plugins.NewFXProvider`
through the first registered `fx_rates` plugin client or static rates from
config. The seam is now real: plugin and static adapters both exist. See
ADR-0004. Known gap: the CLI's `compare`/`variance`/`safe-to-spend` commands
still do not spin up the plugin registry, so they are static-only.

### Purchase scheduler dead code and two-pass structure - Done

Resolved: deleted `PurchasePlanner` stub, extracted `schedulePurchases` as a
pure free function, named the three phases in `Run()` explicitly, fixed
`finalBalances` parameter role.

### Schedule Occurrence module - Done

Resolved: extracted Calendar Month occurrence semantics from `Engine.Run` into
`internal/engine/occurrence.go`. The engine now calls the focused occurrence
module directly, with tests covering recurring, parcelado, triggered, and
missing-event behavior.

### Canonical Projection Run module, CLI slice - Done

Resolved: added `cmd/uyuni-cli/projection.go` so CLI commands share one
plugin-aware Config -> Model -> Projection runner. `run`, `compare`, `variance`,
and `safe-to-spend` now use the same plugin startup, FXProvider, and TaxProvider
wiring. The public `pkg/uyuni` interface is unchanged.

### Transaction History analysis module, CLI slice - Done

Resolved: added `cmd/uyuni-cli/analysis.go` so `compare`, `variance`, and
`safe-to-spend` share the same Projection plus Transaction History loading
module. The public `pkg/uyuni` analysis functions are unchanged.

---

## 2026-05-14 Current Pass

### 1. Canonical Projection Run module

**Files**: `cmd/uyuni-cli/main.go`, `pkg/uyuni/engine.go`,
`docs/adr/0003-pkg-uyuni-as-pipeline-seam.md`,
`docs/adr/0004-fx-provider-seam.md`

**Problem**: `run` uses its own load -> compile -> plugin registry -> engine
path, while `compare`, `variance`, and `safe-to-spend` repeat a static-only
version. This contradicts the spirit of ADR-0003 and keeps plugin startup
knowledge in callers.

**Solution**: Deepen `pkg/uyuni` so Projection execution, plugin startup,
FXProvider wiring, and TaxProvider wiring live behind one Projection module.

**Benefits**: More locality for plugin-backed Projection behavior. More
leverage for CLI, TUI, and tests because every caller gets the same
Config-to-Projection path.

**Can start without clarification**: Yes. The smallest safe slice is to add a
shared internal helper that builds engine dependencies from Config plugins and
route CLI projection commands through it. A larger public interface change
should be grilled first.

**Progress**: The CLI helper slice is done. Remaining work, if any, is the
larger public `pkg/uyuni` interface shape.

### 2. Transaction History analysis module

**Files**: `pkg/uyuni/analysis.go`, `cmd/uyuni-cli/main.go`,
`internal/transactions/model.go`

**Problem**: Transaction History analysis is half public library, half CLI
orchestration, and it imports internal engine result types. The interface
forces callers to know how to obtain a Projection, load Transaction History,
and choose static or plugin FX behavior.

**Solution**: Deepen Transaction History comparison into a module that takes
Config plus Transaction History and returns comparison, variance, and
safe-to-spend reports.

**Benefits**: Better locality for "plan vs reality" behavior. Tests can
exercise the same interface the CLI uses, including plugin-backed Projection
and category linking.

**Can start without clarification**: Partially. Extracting duplicated CLI
orchestration is safe after the canonical Projection Run helper exists.
Changing the public `pkg/uyuni` analysis interface needs design discussion.

**Progress**: The CLI orchestration slice is done. Remaining work, if any, is
the public `pkg/uyuni` analysis interface shape.

### 3. Cashflow Evaluation module

**Files**: `internal/engine/simulate.go`, `internal/domain/model.go`

**Problem**: `Engine.Run` owns timeline iteration, Schedule evaluation, FX
conversion, Tax Cashflow generation, Debt amortization, Forced Investments,
balances, summaries, and Purchase overlay coordination. The module has useful
depth, but its implementation has weak locality: bugs in one Cashflow kind
require mentally simulating the whole loop.

**Solution**: Deepen a Cashflow pass module inside `internal/engine` that owns
"given Model and Calendar Month, produce cashflow effects and balance changes."

**Benefits**: The outer engine keeps leverage as the Two-Pass Simulation module,
while Cashflow behavior gets a smaller test surface. Debt, Tax Cashflow, FX,
and Forced Investments become easier to regression-test without full Projection
setup every time.

**Can start without clarification**: Yes, but only as a behavior-preserving
internal extraction with regression tests. Naming and final interface shape
should be grilled before a larger reshaping.

### 4. Schedule Occurrence module

**Files**: `internal/domain/compile_schedule.go`, `internal/engine/simulate.go`,
`CONTEXT.md`

**Problem**: Schedule compilation lives in domain, but occurrence semantics
live in engine. The Schedule interface includes more hidden knowledge than its
type suggests: event triggers, offsets, parcelado counts, default monthly
behavior, and Calendar Month matching.

**Solution**: Deepen Schedule into a module whose interface answers whether a
Cashflow occurs in a Calendar Month.

**Benefits**: More locality for Billing Period and Calendar Month semantics.
Tests can focus on Schedule Anchoring and Accumulate Model behavior instead of
creating full projections.

**Can start without clarification**: Yes. This is a good low-risk extraction
candidate: move occurrence matching behind a focused module and keep behavior
identical.

**Progress**: Done for `internal/engine`; occurrence matching now has a focused
module and direct tests.

### 5. TUI Config Editing module

**Files**: `cmd/uyuni-tui/update_*.go`, `cmd/uyuni-tui/update_helpers.go`,
`cmd/uyuni-tui/components/*_modal.go`

**Problem**: Each TUI subsection repeats the same edit flow: open modal,
validate, check duplicate IDs, mutate Config, save, refresh screen data, rerun
Projection. Expense and Purchase tree editing also duplicate path traversal
logic.

**Solution**: Deepen a TUI Config editing module around "apply an edit to
Config, persist it, refresh the relevant screen, rerun Projection."

**Benefits**: Better locality for config persistence bugs and tree-path edge
cases. More leverage because Accounts, Income, Expenses, Purchases, Debts,
Plugins, and Meta would share the same edit lifecycle tests.

**Can start without clarification**: Partially. Tree helper consolidation is
safe now. A generalized edit lifecycle module should be grilled because it will
shape the TUI update interface.
