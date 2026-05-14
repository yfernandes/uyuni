# ADR-0003: pkg/uyuni as the Canonical Pipeline Seam

**Status**: Accepted  
**Date**: 2026-05-14

## Context

The projection pipeline — load config → validate → compile domain model → run simulation → transform result — must have one canonical implementation. Both the CLI and TUI need to run projections, and duplicating the pipeline creates divergence risk (e.g. `transformResult` was duplicated between `pkg/uyuni` and the TUI's `simulation.go`).

The TUI is a config editor: it holds a live `*config.Config` in memory, edits it, and re-projects after each change. It cannot simply pass a file path to `LoadAndRun` because the config has already been loaded and mutated in memory.

## Decision

`pkg/uyuni.Engine` is the canonical pipeline entry point. All callers (CLI, TUI, future tools) must use it rather than assembling the pipeline themselves from `internal/` packages.

Two entry points are provided:
- `LoadAndRun(ctx, path)` — for callers that start from a file on disk (CLI).
- `RunFromConfig(ctx, *config.Config)` — for callers that already hold a loaded config in memory (TUI, tests).

`RunFromConfig` accepts `*config.Config`, which is an `internal/config` type. This is an accepted trade-off: the TUI is a legitimate editor of config state and already depends on `internal/config`. Hiding that type behind a `pkg/uyuni` wrapper would add complexity with no benefit for internal consumers. If `pkg/uyuni` is ever published as an external Go library, `RunFromConfig` should be revisited.

## Consequences

- `transformResult` has one definition in `pkg/uyuni`. Callers never implement their own.
- Adding a field to `engine.MonthResult` requires updating `transformResult` in one place.
- The TUI legitimately imports `internal/config` (as a config editor) but no longer imports `internal/domain` or `internal/engine`.
- Future entry points (e.g. `RunFromBytes`, `RunFromURL`) should be added to `pkg/uyuni`, not to individual commands.
