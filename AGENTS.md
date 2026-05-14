# AGENTS.md

Repository guidance for coding agents working on Uyuni.

## Project Summary

Uyuni is a deterministic, plugin-based personal finance projection engine written in Go. It takes declarative YAML configs for income, expenses, debts, purchases, accounts, plugins, and transactions, then projects financial state month by month.

Current status: functional MVP. The core projection engine, CLI, Bubble Tea TUI, transaction commands, and first-party FX/tax plugins exist.

## Documentation Policy

Use the refreshed docs as the current orientation set:

- `README.md` - project overview and quick start
- `CONTEXT.md` - domain glossary and shared language
- `docs/GETTING_STARTED.md` - build/run/development guide
- `docs/ARCHITECTURE.md` - layered architecture and data flow
- `docs/TRANSACTIONS.md` - transaction history format and commands
- `docs/PLUGIN_GUIDE.md` - plugin protocol and first-party plugin examples
- `docs/adr/` - durable architecture decisions

Some older docs are historical design notes. If a doc conflicts with current code, trust the code and update the doc as part of the change.

## Agent Skills Context

This repo is set up to work well with Matt Pocock-style engineering skills such as triage, diagnose, TDD, PRD/issue generation, architecture improvement, and zoom-out workflows.

Before using those skills, read `CONTEXT.md` first. It is the canonical domain glossary and should shape issue wording, PRDs, ADRs, diagnoses, and architecture recommendations.

Skill-specific context lives in:

- `docs/agents/domain.md` - domain doc pointers
- `docs/agents/issue-tracker.md` - issue tracker workflow
- `docs/agents/triage-labels.md` - triage label vocabulary

## Context7

Use `ctx7` for current documentation whenever the task asks about a library, framework, SDK, API, CLI tool, or cloud service. This includes API syntax, configuration, version migrations, library-specific debugging, setup instructions, and CLI usage.

Do not use `ctx7` for refactoring, writing project-local scripts from scratch, debugging business logic, code review, or general programming concepts.

Workflow:

1. Resolve the library first:

   ```bash
   npx ctx7@latest library <name> "<user's full question>"
   ```

2. Pick the best `/org/project` match by exact name, relevance, snippet count, source reputation, and benchmark score.
3. Fetch docs:

   ```bash
   npx ctx7@latest docs <libraryId> "<user's full question>"
   ```

4. Answer or implement using the fetched docs.

Run Context7 CLI requests outside Codex's default sandbox. If a Context7 command fails with DNS/network errors such as `ENOTFOUND`, host resolution failures, or `fetch failed`, rerun it outside the sandbox.

Do not run more than three Context7 commands per question. If quota fails, tell the user and suggest `npx ctx7@latest login` or setting `CONTEXT7_API_KEY`.

## Commands

Build:

```bash
make build
```

Test:

```bash
go test ./...
make test
```

Run targeted package tests:

```bash
go test ./internal/config
go test ./internal/domain
go test ./internal/engine
go test ./cmd/uyuni-tui/...
```

Format:

```bash
make fmt
go fmt ./...
```

Lint, if available:

```bash
make lint
```

Run the CLI:

```bash
./bin/uyuni-cli help
./bin/uyuni-cli validate examples/configs/minimal.yaml
./bin/uyuni-cli run examples/configs/minimal.yaml --output output.csv
./bin/uyuni-cli compare examples/configs/minimal.yaml examples/transactions.yaml
./bin/uyuni-cli tx summary examples/transactions.yaml
```

Run the TUI:

```bash
./bin/uyuni-tui examples/configs/minimal.yaml
./bin/uyuni-tui -debug=debug.log examples/configs/minimal.yaml
```

## Architecture

Keep the layers separated:

- `internal/config` parses, validates, and writes YAML DTOs.
- `internal/domain` compiles config DTOs into a flattened, resolved domain model.
- `internal/engine` runs pure deterministic simulation over the domain model.
- `internal/plugins` owns subprocess plugin protocol, registry, and adapters.
- `internal/transactions` loads/imports actual transaction history.
- `pkg/uyuni` is the canonical projection pipeline seam for callers.
- `cmd/uyuni-cli` wires CLI commands, reports, plugin startup, and files.
- `cmd/uyuni-tui` contains Bubble Tea screens, modals, update handlers, and config persistence.
- `plugins/` contains first-party reference plugin binaries.

Data flow:

```text
YAML config -> config.Loader -> domain.Compiler -> engine.Engine -> CLI/TUI/public result
```

Transaction history is separate from projection config. Config is "the plan"; transactions are "the reality."

## Design Rules

- Keep `internal/engine` pure: no file I/O, network I/O, subprocesses, clocks, randomness, or global mutable state.
- Put I/O at the edges: CLI, TUI, config loader/writer, transaction loader, and plugins.
- The engine depends on interfaces such as `FXProvider` and `TaxProvider`; concrete implementations live outside the engine.
- Preserve determinism: the same config and same plugin responses should produce the same projection.
- Keep YAML human-editable. Favor clear schema changes over clever encoding.
- Preserve domain language from `CONTEXT.md`.
- Prefer small, explicit functions over premature abstraction.
- When changing config schema, update validation, examples, docs, and affected TUI editors together.
- When changing transaction behavior, update `docs/TRANSACTIONS.md` and `examples/transactions.yaml`.
- When changing plugin protocol or capabilities, update `docs/PLUGIN_GUIDE.md` and first-party plugin READMEs.

## Current Domain Notes

- Purchases are planned acquisitions, not fixed cashflows. The engine schedules them into the earliest affordable month according to effective priority.
- Purchase priority supports absolute and relative modes. Shorthand `priority: 5` is absolute; `$P: 5` is relative.
- Expense and purchase YAML trees compile into flat lists with category paths.
- Taxes can be simple percent/deduction configs or delegated to a registered `tax_calculation` plugin.
- FX rates can come from static `general.fx` config or an `fx_rates` plugin.
- Forced investments, debts, transactions, comparison, variance, and safe-to-spend workflows exist.

## Testing Guidance

- Use table-driven tests for Go changes.
- Add regression tests for bugs before or alongside fixes when feasible.
- For engine changes, prefer direct model-level unit tests where possible.
- For config schema changes, test both loading and validation.
- For TUI changes, test screen/modal/update helpers when behavior is non-trivial.
- For plugin changes, test protocol envelopes and adapter behavior without relying on real network calls.

## Working Tree Safety

The repo may have existing user changes. Do not revert or overwrite unrelated changes. Before editing, inspect the relevant files and work with the current state. If unexpected changes directly conflict with the task, stop and ask how to proceed.

Use `apply_patch` for manual file edits.

## Known Caveats

- `CLAUDE.md`, `GEMINI.md`, `PROGRESS.md`, `TODO.md`, and some implementation-plan docs may lag behind the code. Treat them as historical unless verified.
- A root `LICENSE` file is still missing even though docs refer to MIT licensing.
- Some CLI paths assemble dependencies directly instead of routing everything through `pkg/uyuni`; ADR-0004 calls out static-only FX gaps in comparison/report commands.
