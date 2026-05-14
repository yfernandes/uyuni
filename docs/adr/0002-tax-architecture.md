# ADR-0002: Tax Architecture — Naive Core + Plugin Boundary

**Status**: Accepted  
**Date**: 2026-05-14

## Context

Tax rules are jurisdiction-specific. Brazil's Simples Nacional, INSS, and IRPF are complex enough that a correct implementation requires domain expertise the project does not want to bake into the core engine. At the same time, the engine needs some tax handling for users who just want simple percentage deductions.

The goal is a universal financial projection tool — users from the US, India, Japan, or anywhere else should be able to use it with their own tax rules via plugins, without the core engine encoding any country's specifics.

## Decision

Tax calculation is split at a clean boundary inside `Engine.calculateTax`:

- **`TaxModeSimple`** (naive core): flat percentage deductions declared in YAML config. No external call, no jurisdiction knowledge. Sufficient for quick estimates.
- **`TaxModePlugin`** (plugin boundary): delegates to a registered `TaxProvider` via a generic interface. The plugin receives `GrossAmountBase`, `AnnualRevenue`, and an opaque `Params map[string]interface{}` for jurisdiction-specific parameters.

**FX conversion precedes tax in all cases.** The engine converts income to base currency before calling `calculateTax`. Plugins always receive amounts in base currency — they are not responsible for currency conversion.

The `TaxProvider` interface is intentionally generic. Country-specific parameters (filing status, fiscal year start, revenue brackets, etc.) are passed through `Params`. This avoids anticipating every jurisdiction's needs while keeping the interface stable.

## Consequences

- Tax logic is isolated in `Engine.calculateTax`, independently testable without running the full simulation loop.
- Adding a new tax mode requires extending `calculateTax` only — the simulation loop is unaffected.
- The `TaxProvider` interface may need richer context in future (e.g. multiple income sources for annual aggregation). This is deferred — iterate when a real plugin requires it.
- Tax cashflow amounts depend on FX-converted income, so they cannot be pre-computed at domain compile time. Tax evaluation remains in the engine, not the domain compiler.
