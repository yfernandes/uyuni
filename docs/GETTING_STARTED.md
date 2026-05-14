# Getting Started with Uyuni

This guide helps you build, run, and navigate the current Uyuni codebase.

## Prerequisites

- Go 1.25 or later
- Basic YAML familiarity
- Optional: `make` for convenience targets

## Build

```bash
go mod download
make build
```

This builds:

- `bin/uyuni-cli` - command-line projection and transaction tool
- `bin/uyuni-tui` - Bubble Tea terminal UI for exploring and editing configs

Without `make`:

```bash
go build -o bin/uyuni-cli ./cmd/uyuni-cli
go build -o bin/uyuni-tui ./cmd/uyuni-tui
```

## Run The CLI

Validate a config:

```bash
./bin/uyuni-cli validate examples/configs/minimal.yaml
```

Run a projection:

```bash
./bin/uyuni-cli run examples/configs/minimal.yaml --output output.csv
```

Print CSV to stdout:

```bash
./bin/uyuni-cli run examples/configs/minimal.yaml --output -
```

Work with actual transactions:

```bash
./bin/uyuni-cli tx summary examples/transactions.yaml
./bin/uyuni-cli compare examples/configs/minimal.yaml examples/transactions.yaml
./bin/uyuni-cli variance examples/configs/minimal.yaml examples/transactions.yaml
./bin/uyuni-cli safe-to-spend examples/configs/minimal.yaml examples/transactions.yaml
```

See the full command list:

```bash
./bin/uyuni-cli help
```

## Run The TUI

```bash
./bin/uyuni-tui examples/configs/minimal.yaml
```

Enable debug logging when needed:

```bash
./bin/uyuni-tui -debug=debug.log examples/configs/minimal.yaml
```

## Project Status

Uyuni is a functional MVP, not a scaffold. The current implementation includes:

- YAML config loading and validation
- Domain compilation from config into flattened cashflows and purchases
- Month-by-month deterministic simulation
- Priority-based purchase scheduling
- Debt repayment and forced investments
- Simple and plugin-backed tax calculation
- Static and plugin-backed FX rates
- CLI projection, validation, formatting, transaction, comparison, variance, and safe-to-spend commands
- Bubble Tea TUI with config screens and editing modals
- First-party FX and tax plugins

Some docs in this repository are design notes or implementation-history notes. Treat `README.md`, `CONTEXT.md`, this guide, ADRs, examples, and tests as the best current orientation set.

## Directory Tour

```text
uyuni/
├── cmd/
│   ├── uyuni-cli/         # CLI entry point and reports
│   └── uyuni-tui/         # Bubble Tea TUI
├── internal/
│   ├── config/            # YAML schema, loader, validation, writer
│   ├── domain/            # Config-to-model compiler
│   ├── engine/            # Pure simulation and purchase scheduling
│   ├── i18n/              # Translation catalog and formatting helpers
│   ├── plugins/           # Subprocess plugin protocol and adapters
│   └── transactions/      # Actual transaction loading/import
├── pkg/uyuni/             # Public-ish pipeline API and analysis helpers
├── plugins/               # First-party plugin binaries
├── examples/              # Example configs and transactions
└── docs/                  # Architecture, workflow, and design docs
```

## Important Files

- `CONTEXT.md` - domain glossary and shared project language
- `README.md` - project overview and quick start
- `docs/ARCHITECTURE.md` - layered architecture and data flow
- `docs/PLUGIN_GUIDE.md` - plugin protocol and examples
- `docs/TRANSACTIONS.md` - actual transaction format
- `examples/configs/minimal.yaml` - smallest working config
- `examples/configs/comprehensive.yaml` - broader config example
- `examples/transactions.yaml` - sample transaction history

## Configuration Shape

Uyuni uses a declarative YAML config. A minimal shape looks like:

```yaml
version: "0.1"

general:
  user: "Your Name"
  base_currency: "BRL"
  start_month: "2025-01"
  horizon_months: 12

accounts:
  checking:
    label: "Main Account"
    type: "checking"
    start_balance: 1000.0

income:
  salary:
    label: "Monthly Salary"
    kind: "base"
    account: "checking"
    amount: 5000.0
    schedule:
      kind: "recurring"
      frequency:
        unit: "month"
        every: 1

expenses:
  rent:
    cost: 1500.0
    account: "checking"

purchases:
  defaults:
    frequency:
      kind: "once"
    priority:
      level: 1
      mode: "absolute"
    priority_order: "asc"
```

Use the example configs as the living reference for the supported YAML surface.

## Development Workflow

1. Make the code or doc change.
2. Run `gofmt` for Go changes: `make fmt`.
3. Run tests: `make test` or `go test ./...`.
4. Build both binaries: `make build`.
5. For CLI behavior, run against `examples/configs/minimal.yaml`.
6. For TUI behavior, run `./bin/uyuni-tui examples/configs/minimal.yaml`.

## Architecture In One Breath

Uyuni keeps I/O at the edges. The config layer loads YAML DTOs, the domain layer compiles those DTOs into a flattened model, and the engine simulates that model using injected interfaces for outside-world dependencies like FX and tax providers. CLI, TUI, and plugins handle files, terminal UI, subprocesses, and network-backed behavior.

## Resources

- [Effective Go](https://golang.org/doc/effective_go.html)
- [Go by Example](https://gobyexample.com/)
- [YAML v3 docs](https://pkg.go.dev/gopkg.in/yaml.v3)
- [Bubble Tea](https://github.com/charmbracelet/bubbletea)
