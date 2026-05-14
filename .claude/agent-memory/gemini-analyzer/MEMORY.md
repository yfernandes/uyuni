# Gemini Analyzer Memory - Uyuni Project

## Gemini CLI Flags (Verified)
- `--all-files` is NOT a valid flag for this version of Gemini CLI
- Use `-y` or `--yolo` for auto-approval (not `--yolo`)
- Correct invocation: `gemini --yolo -p "prompt"`

## Project State (as of 2026-03-03)

### What's Actually Complete
- internal/config/ - fully functional, 53 tests
- internal/domain/ - fully functional (Compile, flattenExpenses, flattenPurchases)
- internal/engine/ - fully functional simulation
- cmd/uyuni-cli/ - end-to-end wired and working (YAML -> Config -> Domain -> Engine -> CSV)

### What's Stubs Only (contradicts CLAUDE.md)
- internal/plugins/ - entirely TODO stubs, not functional
- internal/i18n/ - entirely TODO stubs, not functional

### Current Build Issue
- cmd/uyuni-tui/ FAILS TO BUILD due to uncommitted refactor
- getCurrencySymbol deleted from screens/currency.go but still referenced in:
  - cmd/uyuni-tui/screens/config_expenses.go:126
  - cmd/uyuni-tui/screens/config_purchases.go
- Fix: update calls to use formatting.GetSymbol() from the new formatting package

### Stale Documentation
- GEMINI.md incorrectly states CLI uses dummy implementation (it's fully wired)
- CLAUDE.md overstates plugins and i18n as "tested" when they are empty stubs
