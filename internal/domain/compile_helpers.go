package domain

import (
	"fmt"
	"sort"
	"time"

	"github.com/yfernandes/uyuni/internal/config"
)

// parseMonth converts "YYYY-MM" string to time.Time (first day of month)
func parseMonth(s string) (time.Time, error) {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid month format '%s': %w", s, err)
	}

	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

// resolveAccount resolves an explicit account or picks the first one
func resolveAccount(cfg *config.Config, explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}

	if cfg == nil || len(cfg.Accounts) == 0 {
		return "", fmt.Errorf("no accounts configured")
	}

	accountIDs := make([]string, 0, len(cfg.Accounts))
	for id := range cfg.Accounts {
		accountIDs = append(accountIDs, id)
	}
	sort.Strings(accountIDs)

	// Pick deterministic first account
	return accountIDs[0], nil
}

// firstNonEmpty returns the first non-empty string from a list
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
