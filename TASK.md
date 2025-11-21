# Task 1: Date/Time Utilities 📅

**Assigned to:** Copilot
**Branch:** `task/date-utils`
**Difficulty:** Easy-Medium

## Objective

Implement date parsing and event resolution utilities for the domain layer.

## Files to Modify

- `internal/domain/compile.go` - Add date utility functions
- `internal/domain/compile_test.go` - Add unit tests

## What to Implement

### 1. `parseMonth(monthStr string) (time.Time, error)`

Parse a YYYY-MM string into a time.Time representing the first day of that month.

**Examples:**
```go
parseMonth("2025-01") → time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
parseMonth("2025-12") → time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)
parseMonth("invalid") → error
```

**Requirements:**
- Use format "2006-01" for parsing
- Return UTC timezone
- Return error for invalid formats

### 2. `resolveEventMonth(cfg *config.Config, eventID string) (time.Time, error)`

Look up an event by ID in the config and return its month as time.Time.

**Examples:**
```go
// Given config with: events: { birthday: { month: "2025-06" } }
resolveEventMonth(cfg, "birthday") → time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
resolveEventMonth(cfg, "unknown") → error
```

**Requirements:**
- Look up event in `cfg.Events` map
- Call `parseMonth()` on the event's month field
- Return error if event not found
- Return error if month is invalid

## Unit Tests Required

Write tests for:
- ✅ Valid month parsing (multiple examples)
- ✅ Invalid month formats (edge cases)
- ✅ Event resolution with valid event ID
- ✅ Event resolution with unknown event ID
- ✅ Event resolution with invalid month in event

## Dependencies

You'll need to import:
```go
import (
    "fmt"
    "time"
    "github.com/yfernandes/yamlang/internal/config"
)
```

## How to Test

```bash
cd /home/yago/Projetos/simplePersonalFinance-task1-date-utils
go test ./internal/domain/... -v -run TestParseMonth
go test ./internal/domain/... -v -run TestResolveEventMonth
```

## When Done

1. Ensure all tests pass
2. Run `go test ./internal/domain/... -cover` (aim for >80% coverage)
3. Commit your changes:
   ```bash
   git add internal/domain/
   git commit -m "feat(domain): implement date parsing and event resolution utilities"
   ```
4. Push the branch:
   ```bash
   git push -u origin task/date-utils
   ```

## Notes

- Keep functions pure (no side effects)
- Use time.UTC for all timestamps
- Provide clear error messages
- Follow existing code style in the project

Good luck! 🚀
