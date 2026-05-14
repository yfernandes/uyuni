# Uyuni

> "When can I buy cool shit?" - The Financial Planner

Named after the Salar de Uyuni — the world's largest salt flat, and a fitting metaphor for something vast, flat, and worth its weight.

A personal finance projection engine that helps you plan your financial future through a declarative YAML configuration.

## What is Uyuni?

Uyuni is a **deterministic, plugin-based financial projection engine** written in Go. It takes a human-readable YAML configuration describing your income, expenses, debts, and purchases, and tells you:

- When you can afford to buy things
- How your accounts will look month by month
- What happens when life events occur (moving out, new job, etc.)
- How to prioritize your "cool shit" purchases

## Project Status

✅ **Functional MVP** - The core projection engine, CLI, Bubble Tea TUI, transaction commands, and first-party plugins are implemented.

## Features

- 📊 **Month-by-month projections** - See your financial future unfold
- 🎯 **Priority-based purchase planning** - Know when you can buy what you want
- 🧾 **Transaction tracking** - Compare projected plans against actual spending
- 🧮 **Taxes and debts** - Model debt repayment and simple or plugin-backed tax deductions
- 🔌 **Plugin system** - Extend with FX rates and jurisdiction-specific tax logic
- 🌍 **i18n from day 1** - Built with internationalization in mind
- 📱 **TUI interface** - Beautiful terminal UI with Bubble Tea
- 🧮 **Pure engine** - Core logic has zero I/O dependencies

## Project Structure

```
uyuni/
├── cmd/                    # Application entry points
│   ├── uyuni-cli/       # Basic CLI tool
│   └── uyuni-tui/       # Bubble Tea TUI
├── internal/              # Private application code
│   ├── config/           # YAML loading and validation
│   ├── domain/           # Core business types
│   ├── engine/           # Simulation and projection logic
│   ├── plugins/          # Plugin protocol and registry
│   ├── transactions/     # Actual transaction loading/import
│   └── i18n/             # Internationalization
├── pkg/                   # Public API
│   └── uyuni/             # Importable library
├── plugins/               # First-party reference plugins
│   ├── fx-awesomeapi/     # Live FX rates via AwesomeAPI
│   ├── fx-static/         # Static FX rates (no network)
│   └── tax-br-pj/         # Brazilian PJ/Simples Nacional tax
├── examples/              # Example configurations
│   └── configs/
├── locales/               # Translation files
└── docs/                  # Documentation
```

## Quick Start

```bash
# Build the project
make build

# Run a projection with the example config
./bin/uyuni-cli run examples/configs/minimal.yaml --output output.csv

# Explore/edit the config in the TUI
./bin/uyuni-tui examples/configs/minimal.yaml

# Compare a projection to actual transactions
./bin/uyuni-cli compare examples/configs/minimal.yaml examples/transactions.yaml

# See all commands
./bin/uyuni-cli help
```

## Design Philosophy

1. **Human-first** - The YAML spec should be readable and writable by humans
2. **Deterministic** - Same config always produces same results
3. **Pure core** - The engine has no side effects, only pure functions
4. **Extensible** - Plugins for everything that touches the outside world
5. **Localized** - i18n built in from day 1, not bolted on later

## Architecture

The engine follows a clean layered architecture:

- **Config layer** - Parses YAML into DTOs
- **Domain layer** - Compiles DTOs into domain model (flattens trees, resolves priorities)
- **Engine layer** - Pure simulation logic, depends only on interfaces
- **Plugin layer** - Satisfies engine interfaces via external processes
- **Presentation layer** - CLI/TUI, formats output per locale

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for details.

## Spec

The YAML configuration spec is documented in:
- [examples/configs/minimal.yaml](examples/configs/minimal.yaml) - Minimal example
- [examples/configs/comprehensive.yaml](examples/configs/comprehensive.yaml) - Comprehensive example
- [docs/TRANSACTIONS.md](docs/TRANSACTIONS.md) - Transaction log format for actuals

## Contributing

This is primarily a learning project for Go, but ideas and feedback are welcome!

## License

MIT. A license file still needs to be added to the repository.

## Acknowledgments

Special thanks to ChatGPT for the accidental spec design session that started this whole thing. 🎉
