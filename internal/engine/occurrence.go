package engine

import (
	"fmt"

	"github.com/yfernandes/uyuni/internal/domain"
)

type EvaluationContextKind string

const (
	MainProjection     EvaluationContextKind = "main_projection"
	ScenarioProjection EvaluationContextKind = "scenario_projection"
)

type EvaluationContext struct {
	Kind                EvaluationContextKind
	AssumedActiveEvents map[string]bool
}

// scheduleOccurrence owns Calendar Month occurrence semantics for compiled schedules.
type scheduleOccurrence struct {
	model   *domain.Model
	context EvaluationContext
}

func newScheduleOccurrence(model *domain.Model) scheduleOccurrence {
	return newScheduleOccurrenceWithContext(model, EvaluationContext{Kind: MainProjection})
}

func newScheduleOccurrenceWithContext(model *domain.Model, context EvaluationContext) scheduleOccurrence {
	if context.Kind == "" {
		context.Kind = MainProjection
	}
	return scheduleOccurrence{model: model, context: context}
}

func (o scheduleOccurrence) cashflowOccurs(cf *domain.Cashflow, monthIndex int) (bool, error) {
	schedule := cf.Schedule
	currentMonth := addMonths(o.model.Config.StartMonth, monthIndex)

	if currentMonth.Before(schedule.StartMonth) {
		return false, nil
	}

	if schedule.EndMonth != nil && currentMonth.After(*schedule.EndMonth) {
		return false, nil
	}

	if schedule.TriggeredBy != nil {
		event, ok := o.model.Events[*schedule.TriggeredBy]
		if !ok {
			return false, fmt.Errorf("event not found: %s", *schedule.TriggeredBy)
		}
		triggerMonth := event.Month
		if triggerMonth.IsZero() {
			if !o.assumesEventActive(*schedule.TriggeredBy) {
				return false, nil
			}
			triggerMonth = schedule.StartMonth
		}
		triggerMonth = addMonths(triggerMonth, schedule.OffsetMonths)

		if currentMonth.Before(triggerMonth) {
			return false, nil
		}
		if schedule.Kind == domain.ScheduleKindRecurring {
			monthsSinceTrigger := monthDiff(triggerMonth, currentMonth)
			return frequencyMatches(monthsSinceTrigger, schedule.Frequency), nil
		}
		return currentMonth.Equal(triggerMonth), nil
	}

	switch schedule.Kind {
	case domain.ScheduleKindOnce:
		return currentMonth.Equal(schedule.StartMonth), nil

	case domain.ScheduleKindRecurring:
		monthsSinceStart := monthDiff(schedule.StartMonth, currentMonth)
		return frequencyMatches(monthsSinceStart, schedule.Frequency), nil

	case domain.ScheduleKindParcelado:
		monthsSinceStart := monthDiff(schedule.StartMonth, currentMonth)
		if monthsSinceStart < 0 {
			return false, nil
		}
		if schedule.Count > 0 && monthsSinceStart >= schedule.Count {
			return false, nil
		}
		return frequencyMatches(monthsSinceStart, schedule.Frequency), nil

	default:
		return false, fmt.Errorf("unknown schedule kind: %s", schedule.Kind)
	}
}

func (o scheduleOccurrence) assumesEventActive(eventID string) bool {
	return o.context.Kind == ScenarioProjection && o.context.AssumedActiveEvents[eventID]
}

// ProjectedMonthlyExpenses evaluates expense cashflows in a read-only context.
// Event-gated cashflows are always preserved in the domain model. A planned but
// unscheduled event makes dependent cashflows inactive only in the main
// projection branch. Scenario/pro-forma evaluators may assume the event active
// without mutating the main timeline.
func ProjectedMonthlyExpenses(model *domain.Model, monthIndex int, context EvaluationContext) (float64, error) {
	occurrence := newScheduleOccurrenceWithContext(model, context)
	total := 0.0
	for _, cf := range model.Cashflows {
		if cf.Kind != domain.CashflowKindExpense {
			continue
		}
		occurs, err := occurrence.cashflowOccurs(cf, monthIndex)
		if err != nil {
			return 0, err
		}
		if occurs {
			total += cf.Amount
		}
	}
	return total, nil
}

func frequencyMatches(monthsFromStart int, freq *domain.Frequency) bool {
	if freq == nil {
		return true
	}

	switch freq.Unit {
	case domain.FrequencyUnitMonth:
		return monthsFromStart%freq.Every == 0

	case domain.FrequencyUnitYear:
		monthInterval := freq.Every * 12
		return monthsFromStart%monthInterval == 0

	case domain.FrequencyUnitWeek:
		// The engine projects at month granularity. Preserve week-based syntax in
		// the compiled model, then approximate occurrence alignment by calendar months.
		monthInterval := max(1, (freq.Every+3)/4)
		return monthsFromStart%monthInterval == 0

	default:
		return false
	}
}

func (e *Engine) evaluateCashflowForMonth(cf *domain.Cashflow, monthIndex int, model *domain.Model) (bool, error) {
	return newScheduleOccurrence(model).cashflowOccurs(cf, monthIndex)
}
