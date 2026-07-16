package domain

import (
	"fmt"
	"strings"

	"github.com/yfernandes/uyuni/internal/config"
)

// compileSchedule compiles a config schedule into a domain RecurrenceSchedule
func compileSchedule(cfg *config.Config, schedule *config.Schedule) (RecurrenceSchedule, error) {
	if cfg == nil {
		return RecurrenceSchedule{}, fmt.Errorf("config is required to compile schedule")
	}

	// Default monthly recurring schedule when none provided
	if schedule == nil {
		return defaultRecurringSchedule(cfg)
	}

	compiled := RecurrenceSchedule{Count: schedule.Count}

	switch schedule.Kind {
	case "recurring":
		compiled.Kind = ScheduleKindRecurring
	case "once":
		compiled.Kind = ScheduleKindOnce
	case "parcelado":
		compiled.Kind = ScheduleKindParcelado
	default:
		return RecurrenceSchedule{}, fmt.Errorf("unsupported schedule kind '%s'", schedule.Kind)
	}

	// Resolve pattern to frequency
	if schedule.Pattern != "" {
		compiled.Frequency = resolvePattern(schedule.Pattern)
	} else if schedule.Frequency != nil {
		if schedule.Frequency.Every <= 0 {
			return RecurrenceSchedule{}, fmt.Errorf("schedule frequency.every must be positive")
		}

		freq := Frequency{Every: schedule.Frequency.Every}
		switch strings.ToLower(schedule.Frequency.Unit) {
		case "month":
			freq.Unit = FrequencyUnitMonth
		case "year":
			freq.Unit = FrequencyUnitYear
		case "week":
			freq.Unit = FrequencyUnitWeek
		default:
			return RecurrenceSchedule{}, fmt.Errorf("unsupported frequency unit '%s'", schedule.Frequency.Unit)
		}
		compiled.Frequency = &freq
	}

	if schedule.StartMonth != "" {
		start, err := parseMonth(schedule.StartMonth)
		if err != nil {
			return RecurrenceSchedule{}, err
		}
		compiled.StartMonth = start
	}

	if schedule.EndMonth != "" {
		end, err := parseMonth(schedule.EndMonth)
		if err != nil {
			return RecurrenceSchedule{}, err
		}
		compiled.EndMonth = &end
	}

	if schedule.TriggeredBy != nil {
		compiled.OffsetMonths = schedule.TriggeredBy.OffsetMonths
		trigger := schedule.TriggeredBy.Event
		compiled.TriggeredBy = &trigger
	}

	if compiled.Kind == ScheduleKindRecurring && compiled.Frequency == nil {
		compiled.Frequency = &Frequency{
			Unit:  FrequencyUnitMonth,
			Every: 1,
		}
	}

	if compiled.StartMonth.IsZero() {
		start, err := parseMonth(cfg.General.StartMonth)
		if err != nil {
			return RecurrenceSchedule{}, err
		}
		compiled.StartMonth = start
	}

	return compiled, nil
}

// compileExpenseSchedule compiles a schedule with triggeredBy support
func compileExpenseSchedule(cfg *config.Config, schedule *config.Schedule, triggeredBy string) (RecurrenceSchedule, error) {
	compiled, err := compileSchedule(cfg, schedule)
	if err != nil {
		return RecurrenceSchedule{}, err
	}

	if triggeredBy != "" {
		compiled.TriggeredBy = &triggeredBy
	}

	return compiled, nil
}

// resolvePattern converts a pattern string to a Frequency
func resolvePattern(pattern string) *Frequency {
	switch pattern {
	case "bimonthly":
		return &Frequency{Unit: FrequencyUnitMonth, Every: 2}
	case "quarterly":
		return &Frequency{Unit: FrequencyUnitMonth, Every: 3}
	case "semiannually":
		return &Frequency{Unit: FrequencyUnitMonth, Every: 6}
	default:
		return nil
	}
}

// defaultRecurringSchedule returns the default monthly recurring schedule
func defaultRecurringSchedule(cfg *config.Config) (RecurrenceSchedule, error) {
	start, err := parseMonth(cfg.General.StartMonth)
	if err != nil {
		return RecurrenceSchedule{}, err
	}

	return RecurrenceSchedule{
		Kind: ScheduleKindRecurring,
		Frequency: &Frequency{
			Unit:  FrequencyUnitMonth,
			Every: 1,
		},
		StartMonth: start,
	}, nil
}
