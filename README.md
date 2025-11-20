# YAMLANG - Yago's Auxiliary Money Language

> "When can I buy cool shit?" - The Financial Planner

A personal finance projection engine that helps you plan your financial future through a declarative YAML configuration.

## What is YAMLANG?

YAMLANG is a **deterministic, plugin-based financial projection engine** written in Go. It takes a human-readable YAML configuration describing your income, expenses, debts, and purchases, and tells you:

- When you can afford to buy things
- How your accounts will look month by month
- What happens when life events occur (moving out, new job, etc.)
- How to prioritize your "cool shit" purchases

## Project Status

🚧 **Under Construction** - Currently scaffolding the project structure

## Features (Planned)

- 📊 **Month-by-month projections** - See your financial future unfold
- 🎯 **Priority-based purchase planning** - Know when you can buy what you want
- 🔌 **Plugin system** - Extend with FX rates, AI categorization, etc.
- 🌍 **i18n from day 1** - Built with internationalization in mind
- 📱 **TUI interface** - Beautiful terminal UI with Bubble Tea
- 🧮 **Pure engine** - Core logic has zero I/O dependencies

## Project Structure

```
yamlang/
├── cmd/                    # Application entry points
│   ├── yamlang-cli/       # Basic CLI tool
│   └── yamlang-tui/       # Bubble Tea TUI (future)
├── internal/              # Private application code
│   ├── config/           # YAML loading and validation
│   ├── domain/           # Core business types
│   ├── engine/           # Simulation and projection logic
│   ├── plugins/          # Plugin protocol and registry
│   └── i18n/             # Internationalization
├── pkg/                   # Public API
│   └── yamlang/          # Importable library
├── examples/              # Example configurations
│   └── configs/
├── locales/              # Translation files
└── docs/                 # Documentation
```

## Quick Start (Future)

```bash
# Install
go install github.com/yagofernandes/yamlang/cmd/yamlang-cli@latest

# Run a projection
yamlang-cli run my-finances.yaml

# Interactive TUI
yamlang-tui my-finances.yaml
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
- [src/spec.yaml](src/spec.yaml) - Full annotated specification
- [examples/configs/minimal.yaml](examples/configs/minimal.yaml) - Minimal example
- [examples/configs/comprehensive.yaml](examples/configs/comprehensive.yaml) - Comprehensive example

## Contributing

This is primarily a learning project for Go, but ideas and feedback are welcome!

## License

MIT (to be added)

## Acknowledgments

Special thanks to ChatGPT for the accidental spec design session that started this whole thing. 🎉
