# Getting Started with YAMLANG

This guide will help you get started with YAMLANG development.

## Prerequisites

- Go 1.21 or later
- Basic understanding of YAML
- (Optional) `make` for convenience commands

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/yagofernandes/yamlang.git
cd yamlang

# Install dependencies
go mod download

# Build the CLI
make build
# or
go build -o bin/yamlang-cli ./cmd/yamlang-cli

# Run the CLI
./bin/yamlang-cli
```

## Project Status

🚧 **Currently in scaffolding phase** - The project structure is complete, but core functionality is not yet implemented.

### What's Complete

✅ Project structure
✅ Go module setup
✅ Package organization
✅ Test file scaffolding
✅ Documentation
✅ Example configurations
✅ i18n infrastructure

### What's Next

The following components need implementation (in priority order):

1. **Config Loader** (`internal/config/loader.go`)
   - YAML parsing
   - Validation logic
   - Error reporting

2. **Domain Compiler** (`internal/domain/compile.go`)
   - Date parsing (YYYY-MM → time.Time)
   - Tree flattening (expenses, purchases)
   - Priority resolution
   - Reference resolution

3. **Engine Core** (`internal/engine/simulate.go`)
   - Month-by-month simulation
   - Cashflow evaluation
   - Balance tracking

4. **Purchase Planner** (`internal/engine/purchases.go`)
   - Priority sorting
   - Free cash calculation
   - Purchase scheduling

5. **CLI Commands** (`cmd/yamlang-cli/main.go`)
   - `run` command
   - `validate` command
   - Output formatting

## Quick Tour

### Directory Structure

```
yamlang/
├── cmd/                    # Application entry points
│   ├── yamlang-cli/       # CLI tool (main.go)
│   └── yamlang-tui/       # TUI (future)
├── internal/              # Private implementation
│   ├── config/           # YAML loading (loader.go, schema.go)
│   ├── domain/           # Domain model (model.go, compile.go)
│   ├── engine/           # Simulation (simulate.go, purchases.go)
│   ├── plugins/          # Plugin system
│   └── i18n/             # Internationalization
├── pkg/yamlang/          # Public API
├── examples/configs/     # Example YAML files
├── locales/              # Translation files
└── docs/                 # Documentation
```

### Key Files

- `src/spec.yaml` - Full YAML specification
- `src/example.yaml` - Real-world example configuration
- `examples/configs/minimal.yaml` - Minimal working example
- `docs/ARCHITECTURE.md` - Architecture overview
- `docs/PLUGIN_GUIDE.md` - Plugin development guide

## Development Workflow

### 1. Make Changes

Edit the relevant Go files. Remember:
- `internal/` - Private, can change freely
- `pkg/` - Public API, maintain backward compatibility

### 2. Run Tests

```bash
make test
# or
go test ./...

# With coverage
make coverage
```

### 3. Format Code

```bash
make fmt
# or
go fmt ./...
```

### 4. Build

```bash
make build
# or
go build ./cmd/yamlang-cli
```

### 5. Run

```bash
./bin/yamlang-cli run examples/configs/minimal.yaml
```

## Understanding the Spec

YAMLANG uses a declarative YAML configuration. Here's a minimal example:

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
```

See `src/spec.yaml` for the complete specification.

## Implementation Guide

### Starting with Config Loader

1. Open `internal/config/loader.go`
2. Implement `Load()` method:
   - Use `os.ReadFile()` to read YAML
   - Use `yaml.Unmarshal()` to parse
   - Return `*Config` struct

3. Implement `Validate()` method:
   - Check required fields
   - Validate date formats
   - Validate references

Example:
```go
func (l *Loader) Load(ctx context.Context, path string) (*Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("failed to read config: %w", err)
    }

    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, fmt.Errorf("failed to parse YAML: %w", err)
    }

    if err := l.Validate(&cfg); err != nil {
        return nil, err
    }

    return &cfg, nil
}
```

### Then Domain Compiler

1. Open `internal/domain/compile.go`
2. Implement `Compile()` method
3. Implement helper functions:
   - `parseMonth()` - "2025-01" → time.Time
   - `flattenExpenses()` - tree → list
   - `flattenPurchases()` - tree → list with priorities

### Then Engine

1. Open `internal/engine/simulate.go`
2. Implement `Run()` method
3. For each month:
   - Evaluate cashflows
   - Update balances
   - Track results

## Testing Your Changes

### Unit Tests

```go
func TestLoaderLoad(t *testing.T) {
    loader := NewLoader()
    cfg, err := loader.Load(context.Background(), "testdata/valid.yaml")

    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if cfg.General.BaseCurrency != "BRL" {
        t.Errorf("expected BRL, got %s", cfg.General.BaseCurrency)
    }
}
```

### Integration Tests

```go
func TestEndToEnd(t *testing.T) {
    engine := yamlang.NewEngine(yamlang.EngineOptions{})
    result, err := engine.LoadAndRun(context.Background(), "testdata/minimal.yaml")

    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if len(result.Months) == 0 {
        t.Error("expected at least one month result")
    }
}
```

## Tips for Go Beginners

### Error Handling

Always check errors:
```go
result, err := someFunction()
if err != nil {
    return fmt.Errorf("context about what failed: %w", err)
}
```

### Pointer vs Value

- Use pointers for:
  - Large structs
  - Optional fields
  - Mutating methods
- Use values for:
  - Small structs
  - Immutable types
  - When copy semantics are desired

### Interface Design

Keep interfaces small:
```go
// Good - single responsibility
type FXProvider interface {
    GetRates(ctx context.Context, ...) (map[string]float64, error)
}

// Bad - too many methods
type Provider interface {
    GetRates(...)
    GetHistoricalRates(...)
    Subscribe(...)
    Unsubscribe(...)
}
```

## Next Steps

1. Read [ARCHITECTURE.md](ARCHITECTURE.md) to understand the design
2. Pick an area to work on (see "What's Next" above)
3. Write tests first (TDD approach)
4. Implement the functionality
5. Run tests and verify
6. Submit a PR!

## Getting Help

- Check the [CONTRIBUTING.md](CONTRIBUTING.md) guide
- Read the [spec.yaml](../src/spec.yaml) for YAML structure
- Look at [example.yaml](../src/example.yaml) for real-world usage
- Open an issue for questions

## Resources

- [Effective Go](https://golang.org/doc/effective_go.html)
- [Go by Example](https://gobyexample.com/)
- [YAML v3 docs](https://pkg.go.dev/gopkg.in/yaml.v3)
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) (for TUI later)

Happy coding! 🎉
