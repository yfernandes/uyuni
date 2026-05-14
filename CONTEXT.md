# CONTEXT.md — Uyuni Domain Glossary

Single source of truth for domain terminology. All code, ADRs, and skill conversations use these terms exactly.

---

## Core Concepts

### Projection
The forward-looking simulation. Takes a `Config` (the plan) and produces a `ProjectionResult` (month-by-month financial future). Deterministic: same config always produces same result.

### Transaction History
The backward-looking record of what actually happened. Each transaction is an independent fact — no recurrence pattern is assumed or inferred. A pay raise produces two separate salary transactions at different amounts; the engine never merges or interprets them as "the same salary updated." See `internal/transactions/`.

### Config
"The plan." A human-readable YAML file describing income, expenses, debts, purchases, and plugins. Config is forward-looking only.

### Model
The compiled, flattened representation of a Config. Produced by the domain compiler. Contains resolved priorities, flattened expense/purchase trees, and compiled schedules. The engine operates on a Model, not a Config.

---

## Time

### Billing Period
The natural recurrence interval of a cashflow — defined by the cashflow's own schedule rule. Examples:
- "paid on the 10th of every month" → billing period anchored to day-of-month
- "paid every two weeks" → billing period is 14 days (week-anchored)
- "paid every month" → billing period is calendar-month

Billing period and calendar month are **not equivalent**. A biweekly salary produces 26 payments/year; 12 calendar months produce only 24 biweekly slots. The delta (2 extra payments) is the structural origin of Brazil's **13th salary** — the "extra month" that accumulates because week-anchored payroll doesn't fit neatly into 12 calendar months.

### Calendar Month
The simulation's reporting unit. `MonthResult` always represents one calendar month. The engine aggregates all cashflow occurrences that fall within the calendar month's date range into a single `MonthResult`.

### Accumulate Model
The engine's approach to sub-monthly recurrence: count how many times a cashflow fires within a calendar month's date range, multiply by the per-occurrence amount. Some months will have more occurrences than others (e.g. a biweekly salary yields 3 paychecks in some months, 2 in others).

### Schedule Anchoring
Three distinct anchoring models for recurrence:
- **Calendar-month anchored**: fires on a specific day of each calendar month (e.g. "the 10th"). Interval between occurrences varies (28–31 days).
- **Week-anchored**: fires every N weeks. Interval is fixed (N × 7 days). Drifts against calendar months over time.
- **Day-anchored**: fires every N days. Interval is fixed. Also drifts against calendar months.

Business-day adjustments (bump to next business day if holiday/weekend) are **out of scope for MVP**.

---

## Cashflow Concepts

### Cashflow
A single income, expense, debt payment, or tax deduction that occurs in a specific month. The engine's atomic unit of money movement. Cashflows are flat (no tree structure) — they come from compiling the expense/purchase trees in Config.

### Income
A cashflow with `Kind = income`. Positive money flow into an account. May carry a `TaxConfig` that generates synthetic tax cashflows immediately after.

### Expense
A cashflow with `Kind = expense`. Negative money flow out of an account. Includes fixed expenses (known amount) and variable expenses (amount unknown in advance; flagged as `variable: true` in config).

### Debt
A cashflow with `Kind = debt`. Represents a recurring debt payment with optional interest. Principal is tracked across months; the debt stops generating cashflows when principal reaches zero.

### Tax Cashflow
A synthetic cashflow generated immediately after an income cashflow. Not defined directly in Config — produced by the engine when processing income with a `TaxConfig`. Two modes: `simple` (percent-based deductions from config) and `plugin` (delegated to a registered TaxProvider).

### Purchase
A planned acquisition. Unlike a cashflow, a purchase is not scheduled to a fixed month — the engine places it in the earliest month where sufficient free cash exists, given its priority. A purchase becomes one or more cashflows (down payment + installments) after scheduling.

---

## Priority

### Effective Priority
The resolved integer priority of a purchase after inheritance. Computed during compilation. Higher or lower values win depending on `priority_order` in config (`asc` = lower wins, `desc` = higher wins).

### Absolute Priority
A purchase priority that ignores the parent node's priority. The effective priority equals the declared level exactly.

### Relative Priority
A purchase priority that adds to the parent's effective priority. Supports nested priority inheritance in the purchase tree.

---

## Plugin Concepts

### Plugin
An external subprocess that satisfies a capability interface via JSON-RPC over stdin/stdout. Language-agnostic. Current capabilities: `fx_rates`, `tax_calculation`.

### FXProvider
An interface the engine uses to get exchange rates. Can be satisfied by a plugin adapter or a static in-config rate table.

### TaxProvider
An interface the engine uses to delegate tax calculation. Identified by a plugin ID string. Registered at startup by the CLI.

### Capability
A named contract a plugin can advertise (e.g. `fx_rates`). The plugin registry routes engine requests to the plugin that advertises the matching capability.

---

## Two-Pass Simulation

The engine runs in two passes:
1. **Cashflow pass**: simulates all income, expenses, debts, and taxes month by month, accumulating balances.
2. **Purchase overlay pass**: given the end-of-month balances from pass 1, schedules purchases in priority order into the earliest affordable month. Purchase costs are then back-applied to all affected months' balances.

This two-pass design means `MonthResult.Balances` reflects purchases only after the purchase overlay pass completes.
