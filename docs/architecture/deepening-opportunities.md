# Deepening Opportunities

Architectural friction identified during a `/improve-codebase-architecture` session. Each item is a candidate for a future refactor conversation — not a TODO list. Pick one, run `/improve-codebase-architecture`, and grill from there.

---

## ~~1. `pkg/uyuni` is a hollow seam~~ ✅ Done

Resolved: added `RunFromConfig(ctx, *config.Config)` to `pkg/uyuni.Engine`; TUI's `simulation.go` and `main.go` now use it exclusively, deleting their duplicate `transformResult`. See ADR-0003.

---

## 1. `pkg/uyuni` is a hollow seam

**Files**: `pkg/uyuni/engine.go`, `analysis.go`; `cmd/uyuni-tui/simulation.go`

**Problem**: The public API adds no behavioral abstraction — it's a thin pipeline (load → compile → run → transform) with no logic of its own. Callers still import `internal/` types directly, so the seam has already failed to hold. The `transformResult()` function is duplicated between `pkg/uyuni` and the TUI's `simulation.go` and will diverge.

**Solution**: Deepen `pkg/uyuni` into a real seam — hide all `internal/` types behind its own type definitions. The pipeline + transformation become the depth behind a small `Run(configPath string) (ProjectionResult, error)` surface. Callers import only `pkg/uyuni`.

**Benefits**: One definition of `transformResult`. Internal types can be refactored freely. Tests at the pkg level prove end-to-end correctness.

---

## ~~2. Tax logic is trapped in the engine's simulation loop~~ ✅ Done

Resolved: extracted `calculateTax(ctx, cf, amount, monthIdx)` method on Engine. Simple mode and plugin mode dispatch lives in one named function with an explicit FX-before-tax contract. Simulation loop's income case reduced from 35 lines to 8.

---

## 2. Tax logic is trapped in the engine's simulation loop

**Files**: `internal/engine/simulate.go` (lines ~140–178); `internal/domain/model.go`, `internal/domain/compile.go`

**Problem**: Tax cashflows are generated *during* `Engine.Run()`, interleaved with cashflow evaluation. Domain tax rules (`TaxMode`, `TaxConfig`) are imported and interpreted inside the simulation loop — domain knowledge leaking into engine concerns. Tax cannot be tested without running the full engine. Locality is zero: tax rules, simulation state, and balance tracking share the same loop body.

**Solution**: Move tax cashflow *generation* into the domain compiler (`domain.Compile()`). Tax cashflows become first-class `Cashflow` objects in the Model, indistinguishable from expense cashflows by the time the engine sees them. Engine stops knowing about `TaxMode`/`TaxConfig`.

**Benefits**: Tax rules tested through `domain.Compile()` in isolation. Engine shrinks. Domain layer owns all domain rules — the seam between domain and engine becomes real.

---

## ~~3. `FXProvider` is a hypothetical seam (only one adapter)~~ ✅ Done

Resolved: deleted `StaticFXProvider` stub from CLI; wired `plugins.NewFXProvider` everywhere, routing to the first registered `fx_rates` plugin client or falling back to static rates from config. The seam is now real — two paths exist. See ADR-0004. Known gap: the CLI's `compare`/`variance`/`safe-to-spend` commands don't spin up the plugin registry, so they're static-only for now.

---

## 3. `FXProvider` is a hypothetical seam (only one adapter)

**Files**: `internal/engine/simulate.go` (lines ~381–409); `cmd/uyuni-cli/main.go`; `plugins/fx-awesomeapi/`, `plugins/fx-static/`

**Problem**: Two FX plugins exist (`fx-awesomeapi`, `fx-static`) but neither is wired into the engine as a real `FXProvider` adapter. The engine falls back to static config rates internally. One real adapter = hypothetical seam. Substitution never actually happens, so the interface earns nothing.

**Solution**: Wire `fx-awesomeapi` as a real second adapter through the plugin registry, or acknowledge FX is always static and delete the interface. A seam earns its keep when 2+ real adapters exist and the interface can be tested via substitution.

**Benefits**: Either the seam becomes real and testable, or complexity is honestly acknowledged and the interface removed.

---

## ~~4. Purchase scheduler (dead code + two-pass structure)~~ ✅ Done

Resolved: deleted `PurchasePlanner` stub, extracted `schedulePurchases` as a pure free function, named the three phases in `Run()` explicitly, fixed `finalBalances` parameter role.
