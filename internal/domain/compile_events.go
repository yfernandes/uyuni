package domain

import (
	"fmt"
	"time"

	"github.com/yfernandes/uyuni/internal/config"
)

// compileEvents converts config events to domain events
func (c *Compiler) compileEvents(cfg *config.Config) (map[string]*Event, error) {
	if len(cfg.Events) == 0 {
		return make(map[string]*Event), nil // Empty map is valid
	}

	events := make(map[string]*Event, len(cfg.Events))
	for id, evt := range cfg.Events {
		var month time.Time
		if evt.Month != "" {
			var err error
			month, err = parseMonth(evt.Month)
			if err != nil {
				return nil, fmt.Errorf("event '%s' has invalid month: %w", id, err)
			}
		}

		events[id] = &Event{
			ID:    id,
			Label: firstNonEmpty(evt.Label, id),
			Month: month,
			Tags:  evt.Tags,
		}
	}

	return events, nil
}

// resolveEventMonth resolves an event reference to its month
func (c *Compiler) resolveEventMonth(cfg *config.Config, eventID string) (time.Time, error) {
	event, ok := cfg.Events[eventID]
	if !ok {
		return time.Time{}, fmt.Errorf("event not found: %s", eventID)
	}
	if event.Month == "" {
		return time.Time{}, fmt.Errorf("event '%s' is planned but unscheduled", eventID)
	}
	return parseMonth(event.Month)
}
