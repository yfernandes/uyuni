# Contributing to YAMLANG

Thanks for your interest in contributing to YAMLANG!

## Project Goals

YAMLANG is primarily a **learning project** for Go, but we welcome:

- Bug reports
- Feature suggestions
- Documentation improvements
- Code contributions

## Development Setup

### Prerequisites

- Go 1.23 or later
- Make (optional, for convenience)

### Getting Started

1. Clone the repository
2. Install dependencies:

   ```bash
   go mod download
   ```

3. Run tests:

   ```bash
   make test
   # or
   go test ./...
   ```

4. Build:

   ```bash
   make build
   # or
   go build ./cmd/yamlang-cli
   ```

## Project Structure

See [ARCHITECTURE.md](ARCHITECTURE.md) for detailed architecture documentation.

## Coding Guidelines

### Go Style

- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Use `gofmt` for formatting
- Run `golangci-lint` if available

### Package Organization

- `internal/` - Private implementation, can change freely
- `pkg/` - Public API, must maintain backward compatibility
- `cmd/` - Application entry points

### Testing

- Write tests for new features
- Maintain test coverage
- Use table-driven tests where appropriate
- Mock external dependencies

Example:

```go
func TestCompilePurchases(t *testing.T) {
    tests := []struct {
        name     string
        input    *config.PurchasesSection
        expected []*domain.Purchase
        wantErr  bool
    }{
        // test cases...
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // test implementation
        })
    }
}
```

### Commits

- Write clear, descriptive commit messages
- One logical change per commit
- Reference issues when applicable

## Development Workflow

1. Create an issue describing the change
2. Fork the repository
3. Create a feature branch
4. Make your changes
5. Add tests
6. Run tests and linters
7. Submit a pull request

## Areas for Contribution

### High Priority

- [ ] Implement core engine simulation
- [ ] Implement config loader and validation
- [ ] Implement domain model compiler
- [ ] Add comprehensive tests

### Medium Priority

- [ ] Plugin system implementation
- [ ] i18n improvements
- [ ] CLI command structure
- [ ] Documentation examples

### Future

- [ ] Bubble Tea TUI
- [ ] Web UI
- [ ] Additional plugins
- [ ] Performance optimization

## Questions?

Feel free to:

- Open an issue for discussion
- Check existing issues and discussions
- Reach out to maintainers

## License

By contributing, you agree that your contributions will be licensed under the project's MIT license (to be added).
