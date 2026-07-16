package config

import (
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

func (n *ExpenseNode) UnmarshalYAML(value *yaml.Node) error {
	if isNumericScalar(value) {
		cost, err := scalarFloat(value)
		if err != nil {
			return err
		}
		n.Cost = cost
		n.CostSet = true
		return nil
	}
	if value.Kind == yaml.ScalarNode && value.Tag == "!!null" {
		return nil
	}
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("expense node must be a number or mapping")
	}

	n.Children = make(map[string]ExpenseNode)
	for i := 0; i < len(value.Content); i += 2 {
		key := value.Content[i].Value
		val := value.Content[i+1]

		switch key {
		case "_type":
			if err := val.Decode(&n.Type); err != nil {
				return err
			}
		case "label":
			if err := val.Decode(&n.Label); err != nil {
				return err
			}
		case "desc":
			if err := val.Decode(&n.Desc); err != nil {
				return err
			}
		case "notes":
			if err := val.Decode(&n.Notes); err != nil {
				return err
			}
		case "tags":
			if err := val.Decode(&n.Tags); err != nil {
				return err
			}
		case "meta":
			if err := val.Decode(&n.Meta); err != nil {
				return err
			}
		case "cost":
			if err := val.Decode(&n.Cost); err != nil {
				return err
			}
			n.CostSet = true
		case "quantity":
			if err := val.Decode(&n.Quantity); err != nil {
				return err
			}
			n.QuantitySet = true
		case "currency":
			if err := val.Decode(&n.Currency); err != nil {
				return err
			}
		case "base_currency":
			if err := val.Decode(&n.Currency); err != nil {
				return err
			}
		case "account":
			if err := val.Decode(&n.Account); err != nil {
				return err
			}
		case "schedule":
			var schedule Schedule
			if err := val.Decode(&schedule); err != nil {
				return err
			}
			n.Schedule = &schedule
		case "frequency":
			var schedule Schedule
			if err := val.Decode(&schedule); err != nil {
				return err
			}
			n.Frequency = &schedule
		case "starts":
			if err := val.Decode(&n.Starts); err != nil {
				return err
			}
		case "starts_on":
			if err := val.Decode(&n.StartsOn); err != nil {
				return err
			}
		case "starts_after":
			if err := val.Decode(&n.StartsAfter); err != nil {
				return err
			}
		case "$triggeredBy":
			if err := val.Decode(&n.TriggeredBy); err != nil {
				return err
			}
		default:
			var child ExpenseNode
			if err := val.Decode(&child); err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			n.Children[key] = child
		}
	}
	if len(n.Children) == 0 {
		n.Children = nil
	}
	return nil
}

func (g *General) UnmarshalYAML(value *yaml.Node) error {
	type generalAlias General
	var raw struct {
		generalAlias  `yaml:",inline"`
		Horizon       interface{}        `yaml:"horizon"`
		ExchangeRates map[string]float64 `yaml:"exchange_rates"`
	}
	if err := value.Decode(&raw); err != nil {
		return err
	}
	*g = General(raw.generalAlias)
	if g.HorizonMonths == 0 && raw.Horizon != nil {
		if months, ok := parseMonthCount(raw.Horizon); ok {
			g.HorizonMonths = months
		}
	}
	if len(g.FX) == 0 && len(raw.ExchangeRates) > 0 {
		g.FX = raw.ExchangeRates
	}
	return nil
}

func (a *Account) UnmarshalYAML(value *yaml.Node) error {
	type accountAlias Account
	var raw struct {
		accountAlias    `yaml:",inline"`
		StartingBalance float64 `yaml:"starting_balance"`
	}
	if err := value.Decode(&raw); err != nil {
		return err
	}
	*a = Account(raw.accountAlias)
	if a.StartBalance == 0 && raw.StartingBalance != 0 {
		a.StartBalance = raw.StartingBalance
	}
	return nil
}

func (y *AccountYield) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode && value.Tag == "!!null" {
		return nil
	}
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("yield must be a mapping")
	}
	for idx := 0; idx < len(value.Content); idx += 2 {
		key := value.Content[idx].Value
		val := value.Content[idx+1]
		switch key {
		case "rate":
			rate, err := scalarPercentOrFloat(val)
			if err != nil {
				return err
			}
			y.Rate = rate
		case "per":
			if err := val.Decode(&y.Per); err != nil {
				return err
			}
		case "paid":
			if err := val.Decode(&y.Paid); err != nil {
				return err
			}
		}
	}
	return nil
}

func (i *Income) UnmarshalYAML(value *yaml.Node) error {
	type incomeAlias Income
	var raw struct {
		incomeAlias `yaml:",inline"`
		TaxRate     interface{} `yaml:"tax_rate"`
	}
	if err := value.Decode(&raw); err != nil {
		return err
	}
	*i = Income(raw.incomeAlias)
	if raw.TaxRate != nil {
		rate, err := scalarPercentOrFloatFromInterface(raw.TaxRate)
		if err != nil {
			return err
		}
		i.TaxRate = rate
	}
	if i.Tax == nil && i.TaxMode != "" {
		i.Tax = &TaxConfig{
			Mode:    i.TaxMode,
			Percent: i.TaxRate,
		}
	}
	return nil
}

func (e *Event) UnmarshalYAML(value *yaml.Node) error {
	type eventAlias Event
	var raw eventAlias
	if err := value.Decode(&raw); err != nil {
		return err
	}
	*e = Event(raw)
	if e.Month == "" {
		e.Month = raw.OccurredAt
	}
	return nil
}

func (d *Debt) UnmarshalYAML(value *yaml.Node) error {
	type debtAlias Debt
	var raw debtAlias
	if err := value.Decode(&raw); err != nil {
		return err
	}
	*d = Debt(raw)

	if d.Principal == 0 && d.AmountDue != 0 {
		d.Principal = d.AmountDue
	}
	if d.Account == "" && d.PayFrom != "" {
		d.Account = d.PayFrom
	}
	if d.Interest == nil && d.IfLate != nil && d.IfLate.Interest != nil {
		d.Interest = d.IfLate.Interest
	}
	if d.Interest != nil && d.Interest.Period == "" {
		d.Interest.Period = "month"
	}
	if d.Payment != nil && d.Payment.Kind == "pay_in_full" {
		d.Repayment.Amount = RepaymentAmount{
			Mode:  "fixed",
			Value: d.Principal,
		}
		d.Repayment.Schedule = Schedule{
			Kind:       "once",
			StartMonth: d.Payment.PlannedFor,
		}
	}
	return nil
}

func (i *Interest) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode && value.Tag == "!!null" {
		return nil
	}
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("interest must be a mapping")
	}

	for idx := 0; idx < len(value.Content); idx += 2 {
		key := value.Content[idx].Value
		val := value.Content[idx+1]
		switch key {
		case "rate":
			rate, err := scalarPercentOrFloat(val)
			if err != nil {
				return err
			}
			i.Rate = rate
		case "period", "per":
			if err := val.Decode(&i.Period); err != nil {
				return err
			}
		case "compounds":
			if err := val.Decode(&i.Compounds); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *PurchasesSection) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode && value.Tag == "!!null" {
		return nil
	}
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("purchases must be a mapping")
	}

	s.Items = make(map[string]PurchaseNode)
	for i := 0; i < len(value.Content); i += 2 {
		key := value.Content[i].Value
		val := value.Content[i+1]
		switch key {
		case "defaults":
			if err := val.Decode(&s.Defaults); err != nil {
				return err
			}
		case "base_month":
			if err := val.Decode(&s.BaseMonth); err != nil {
				return err
			}
		default:
			var child PurchaseNode
			if err := val.Decode(&child); err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			s.Items[key] = child
		}
	}
	if len(s.Items) == 0 {
		s.Items = nil
	}
	return nil
}

func (n *PurchaseNode) UnmarshalYAML(value *yaml.Node) error {
	if isNumericScalar(value) {
		cost, err := scalarFloat(value)
		if err != nil {
			return err
		}
		n.Cost = cost
		n.CostSet = true
		return nil
	}
	if value.Kind == yaml.ScalarNode && value.Tag == "!!null" {
		return nil
	}
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("purchase node must be a number or mapping")
	}

	n.Children = make(map[string]PurchaseNode)
	for i := 0; i < len(value.Content); i += 2 {
		key := value.Content[i].Value
		val := value.Content[i+1]

		switch key {
		case "label":
			if err := val.Decode(&n.Label); err != nil {
				return err
			}
		case "desc":
			if err := val.Decode(&n.Desc); err != nil {
				return err
			}
		case "notes":
			if err := val.Decode(&n.Notes); err != nil {
				return err
			}
		case "tags":
			if err := val.Decode(&n.Tags); err != nil {
				return err
			}
		case "priority":
			var priority Priority
			if err := val.Decode(&priority); err != nil {
				return err
			}
			n.Priority = &priority
		case "priority_mode":
			if err := val.Decode(&n.PriorityMode); err != nil {
				return err
			}
		case "$P":
			if err := val.Decode(&n.P); err != nil {
				return err
			}
		case "bundle":
			if err := val.Decode(&n.Bundle); err != nil {
				return err
			}
		case "cost":
			if err := val.Decode(&n.Cost); err != nil {
				return err
			}
			n.CostSet = true
		case "payment":
			var payment Payment
			if err := val.Decode(&payment); err != nil {
				return err
			}
			n.Payment = &payment
		case "quantity":
			if err := val.Decode(&n.Quantity); err != nil {
				return err
			}
			n.QuantitySet = true
		case "currency":
			if err := val.Decode(&n.Currency); err != nil {
				return err
			}
		case "base_currency":
			if err := val.Decode(&n.Currency); err != nil {
				return err
			}
		case "account":
			if err := val.Decode(&n.Account); err != nil {
				return err
			}
		case "planned_month":
			if err := val.Decode(&n.PlannedMonth); err != nil {
				return err
			}
		case "schedule":
			var schedule Schedule
			if err := val.Decode(&schedule); err != nil {
				return err
			}
			n.Schedule = &schedule
		case "frequency":
			var schedule Schedule
			if err := val.Decode(&schedule); err != nil {
				return err
			}
			n.Frequency = &schedule
		case "starts":
			if err := val.Decode(&n.Starts); err != nil {
				return err
			}
		case "starts_on":
			if err := val.Decode(&n.StartsOn); err != nil {
				return err
			}
		case "starts_after":
			if err := val.Decode(&n.StartsAfter); err != nil {
				return err
			}
		case "$triggeredBy":
			if err := val.Decode(&n.TriggeredBy); err != nil {
				return err
			}
		case "meta":
			if err := val.Decode(&n.Meta); err != nil {
				return err
			}
		default:
			var child PurchaseNode
			if err := val.Decode(&child); err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			n.Children[key] = child
		}
	}
	if len(n.Children) == 0 {
		n.Children = nil
	}
	return nil
}

func (s *Schedule) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode && value.Tag == "!!null" {
		return nil
	}
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("schedule must be a mapping")
	}

	for i := 0; i < len(value.Content); i += 2 {
		key := value.Content[i].Value
		val := value.Content[i+1]
		switch key {
		case "kind":
			if err := val.Decode(&s.Kind); err != nil {
				return err
			}
		case "pattern":
			if err := val.Decode(&s.Pattern); err != nil {
				return err
			}
		case "frequency":
			var frequency Frequency
			if err := val.Decode(&frequency); err != nil {
				return err
			}
			s.Frequency = &frequency
		case "unit":
			if err := val.Decode(&s.Unit); err != nil {
				return err
			}
		case "every":
			if isNumericScalar(val) {
				every, err := strconv.Atoi(strings.ReplaceAll(val.Value, "_", ""))
				if err != nil {
					return fmt.Errorf("schedule.every must be an integer or duration string")
				}
				s.Every = every
			} else if val.Kind == yaml.ScalarNode && val.Tag == "!!str" {
				s.EveryText = val.Value
			} else {
				return fmt.Errorf("schedule.every must be a number or duration string")
			}
		case "start":
			if err := val.Decode(&s.Start); err != nil {
				return err
			}
		case "start_month":
			if err := val.Decode(&s.StartMonth); err != nil {
				return err
			}
		case "end_month":
			if err := val.Decode(&s.EndMonth); err != nil {
				return err
			}
		case "count":
			if err := val.Decode(&s.Count); err != nil {
				return err
			}
		case "triggered_by":
			var trigger Trigger
			if err := val.Decode(&trigger); err != nil {
				return err
			}
			s.TriggeredBy = &trigger
		}
	}
	return nil
}

func isNumericScalar(value *yaml.Node) bool {
	if value.Kind != yaml.ScalarNode {
		return false
	}
	return value.Tag == "!!int" || value.Tag == "!!float"
}

func scalarFloat(value *yaml.Node) (float64, error) {
	f, err := strconv.ParseFloat(strings.ReplaceAll(value.Value, "_", ""), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid numeric scalar %q", value.Value)
	}
	return f, nil
}

func scalarPercentOrFloat(value *yaml.Node) (float64, error) {
	if value.Kind != yaml.ScalarNode {
		return 0, fmt.Errorf("expected number or percent string")
	}
	raw := strings.TrimSpace(value.Value)
	raw = strings.TrimSuffix(raw, "%")
	return strconv.ParseFloat(strings.ReplaceAll(raw, "_", ""), 64)
}

func scalarPercentOrFloatFromInterface(value interface{}) (float64, error) {
	switch v := value.(type) {
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case float64:
		return v, nil
	case string:
		raw := strings.TrimSpace(v)
		raw = strings.TrimSuffix(raw, "%")
		return strconv.ParseFloat(strings.ReplaceAll(raw, "_", ""), 64)
	default:
		return 0, fmt.Errorf("expected number or percent string")
	}
}

func parseMonthCount(raw interface{}) (int, bool) {
	switch value := raw.(type) {
	case int:
		return value, value > 0
	case int64:
		return int(value), value > 0
	case float64:
		return int(value), value > 0
	case string:
		unit, every, ok := parseDurationString(value)
		if !ok {
			return 0, false
		}
		switch unit {
		case "month":
			return every, true
		case "year":
			return every * 12, true
		case "week":
			return max(1, (every+3)/4), true
		default:
			return 0, false
		}
	default:
		return 0, false
	}
}
