# GEMINI.md

This file provides context and guidelines for Gemini when working on the YAMLANG project.

## Project Overview

**YAMLANG** (Yago's Auxiliary Money Language) is a deterministic, plugin-based financial projection engine written in Go. It processes YAML configurations to project financial futures.

## Current State Analysis (2026-01-06)

There is a discrepancy between the documentation (`CLAUDE.md`) and the codebase state.

-   **Config Layer (`internal/config/`)**: ✅ **COMPLETE**. Validates and loads YAML.
-   **Domain Layer (`internal/domain/`)**: ⚠️ **IMPLEMENTED BUT UNVERIFIED**.
    -   `compile.go` and `model.go` appear to contain full implementations of compilation logic, including `Compile()`, `compileAccounts()`, etc., which `CLAUDE.md` lists as missing.
    -   **Action Item**: Verify if these implementations are complete and tested.
-   **Engine Layer (`internal/engine/`)**: ⚠️ **IMPLEMENTED BUT UNCONNECTED**.
    -   `simulate.go` contains a full `Run()` method with simulation logic (cashflow evaluation, purchase scheduling).
    -   `CLAUDE.md` lists this as "NOT STARTED", but the code exists.
-   **CLI (`cmd/yamlang-cli/`)**: 🚧 **PARTIAL**.
    -   The `run` command currently uses a **dummy implementation** (`generateProjectionCSV`) that performs simple summation.
    -   It does **NOT** yet use the real `internal/engine` or `internal/domain` logic.

## Immediate Goals

1.  **Wire up the Real Engine**: Replace the dummy logic in `cmd/yamlang-cli/main.go` with the actual `domain.Compiler` and `engine.Engine`.
2.  **Verify Domain/Engine Logic**: Since the code exists but might be untested/unfinished, adding tests and verifying behavior is crucial.

## Architecture & Conventions

### 1. Layers (Strict Separation)
-   **Config**: DTOs only. No business logic.
-   **Domain**: Flattens trees, resolves priorities. Pure data transformation.
-   **Engine**: Pure simulation. Input: `domain.Model`, Output: `ProjectionResult`. **NO I/O**.
-   **Plugins**: External data (FX, etc.) via JSON-RPC.
-   **Cmd**: Wires everything together.

### 2. Coding Standards
-   **Language**: Go 1.25+
-   **Style**: Standard Go formatting (`gofmt`).
-   **Error Handling**: Wrap errors with context (`fmt.Errorf("doing x: %w", err)`).
-   **Testing**: Table-driven tests preferred. High coverage for `config` and `domain`.

### 3. Key Concepts
-   **Determinism**: The output must be purely a function of the input YAML and plugin responses.
-   **Tree Flattening**: Nested expenses/purchases in YAML become flat lists in Domain.
-   **Priorities**: Purchases have `absolute` (ignore parent) or `relative` (add to parent) priorities.

## Workflow

1.  **Understand**: Read `CLAUDE.md` for intent, but trust the code for actual state.
2.  **Test**: Run `go test ./...` frequently.
3.  **Implement**: detailed in `TODO.md` (check if outdated).
4.  **Verify**: Ensure `make build` and `make lint` pass.

## Useful Commands

```bash
# Run tests
go test ./...

# Build
make build

# Run CLI (currently uses dummy logic)
./bin/yamlang-cli run examples/configs/minimal.yaml

# Lint
make lint
```

## "Don'ts"

-   **Do not** add I/O to the `engine` package.
-   **Do not** assume the CLI is using the engine yet.
-   **Do not** modify the YAML spec without updating validation logic.
