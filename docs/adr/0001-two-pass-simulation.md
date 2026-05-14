# ADR-0001: Two-Pass Simulation Design

**Status**: Accepted  
**Date**: 2026-05-14

## Context

The engine must project both periodic cashflows (income, expenses, debts — fixed or recurring) and purchases (planned acquisitions that compete for free cash). These two concerns have fundamentally different scheduling semantics:

- Periodic cashflows have deterministic schedules: they fire on known months regardless of balance.
- Purchases have no fixed schedule: the engine must find the earliest month where sufficient free cash exists, given the user's priority ordering.

An iterative solver that interleaves purchase scheduling with cashflow evaluation would require multiple passes anyway. Separating the passes makes the dependency explicit.

## Decision

The engine runs in two distinct passes:

1. **Cashflow pass**: simulate all income, expenses, debts, and taxes month-by-month. Produces `months[i].Balances` — the baseline free-cash profile across the horizon.
2. **Purchase overlay pass**: given the baseline balances, greedily slot each purchase (in priority order) into the earliest affordable month. A purchase scheduled at month M forward-deducts from all months M..N, so subsequent purchases see reduced availability (the "shadow" effect).

`schedulePurchases` is a **pure function** — it reads baseline balances and returns a `[]*ScheduledPurchase` without mutating anything. The back-application of purchase costs onto `months[].Balances` is a separate named step (`applyPurchaseSchedule`), making the effect explicit.

## Consequences

- Purchase scheduling is independently testable without running the full engine.
- The "shadow" constraint (a purchase today reduces future months' availability) falls out naturally from the forward-deduction loop — no separate end-of-horizon check is needed.
- Adding installment support (purchase generates N cashflows over time) will require extending `applyPurchaseSchedule`, not the scheduler itself.
- The cashflow pass must complete before the purchase pass can begin — this ordering is structural, not incidental.
