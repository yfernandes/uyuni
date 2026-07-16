package config

// Config represents the top-level YAML configuration
// This is the DTO (Data Transfer Object) layer that mirrors the YAML structure
type Config struct {
	Version           string                 `yaml:"version"`
	General           General                `yaml:"general"`
	Accounts          map[string]Account     `yaml:"accounts"`
	Events            map[string]Event       `yaml:"events"`
	Income            map[string]Income      `yaml:"income"`
	Debts             map[string]Debt        `yaml:"debts,omitempty"`
	Plans             map[string]interface{} `yaml:"plans,omitempty"`
	Expenses          map[string]ExpenseNode `yaml:"expenses"`
	Purchases         PurchasesSection       `yaml:"purchases"`
	ForcedInvestments *ForcedInvestments     `yaml:"forced_investments,omitempty"`
	Plugins           []PluginConfig         `yaml:"plugins,omitempty"`
	Meta              map[string]interface{} `yaml:"meta,omitempty"`
}

// General contains global configuration
type General struct {
	User          string             `yaml:"user"`
	BaseCurrency  string             `yaml:"base_currency"`
	StartMonth    string             `yaml:"start_month"` // YYYY-MM format
	HorizonMonths int                `yaml:"horizon_months,omitempty"`
	Locale        string             `yaml:"locale,omitempty"` // BCP47 locale code (e.g. "pt-BR")
	FX            map[string]float64 `yaml:"fx,omitempty"`     // Currency code -> rate
}

// Account represents a bank account or financial bucket
type Account struct {
	Label        string                 `yaml:"label"`
	Type         string                 `yaml:"type"` // checking, savings, investment, cash, credit
	Currency     string                 `yaml:"currency,omitempty"`
	StartBalance float64                `yaml:"start_balance"`
	Yield        *AccountYield          `yaml:"yield,omitempty"`
	Meta         map[string]interface{} `yaml:"meta,omitempty"`
}

// AccountYield describes interest/yield credited to an account balance.
type AccountYield struct {
	Rate float64 `yaml:"rate"`
	Per  string  `yaml:"per"`  // "year" or "month"
	Paid string  `yaml:"paid"` // currently "monthly"
}

// Event represents a named point in time (trigger)
type Event struct {
	Label      string                 `yaml:"label"`
	Status     string                 `yaml:"status,omitempty"`
	Month      string                 `yaml:"month"`       // YYYY-MM format
	OccurredAt string                 `yaml:"occurred_at"` // YYYY-MM format
	Tags       []string               `yaml:"tags,omitempty"`
	Meta       map[string]interface{} `yaml:"meta,omitempty"`
}

// Income represents a source of money
type Income struct {
	Label    string                 `yaml:"label"`
	Kind     string                 `yaml:"kind"` // "base" or "derived"
	Account  string                 `yaml:"account,omitempty"`
	Amount   float64                `yaml:"amount,omitempty"`
	Currency string                 `yaml:"currency,omitempty"`
	Schedule *Schedule              `yaml:"schedule,omitempty"`
	Formula  *Formula               `yaml:"formula,omitempty"` // for derived income
	Tax      *TaxConfig             `yaml:"tax,omitempty"`
	TaxMode  string                 `yaml:"tax_mode,omitempty"`
	TaxRate  float64                `yaml:"-"`
	Meta     map[string]interface{} `yaml:"meta,omitempty"`
}

// TaxConfig describes how tax is calculated for an income source
type TaxConfig struct {
	Mode       string                 `yaml:"mode"`                 // "simple" or "plugin"
	Percent    float64                `yaml:"percent,omitempty"`    // simple mode: flat effective rate
	Deductions []TaxDeduction         `yaml:"deductions,omitempty"` // simple mode: itemized deductions
	Plugin     string                 `yaml:"plugin,omitempty"`     // plugin mode: plugin ID
	Params     map[string]interface{} `yaml:"params,omitempty"`     // plugin mode: forwarded verbatim
}

// TaxDeduction is a named deduction percentage for simple-mode tax
type TaxDeduction struct {
	Label   string  `yaml:"label"`
	Percent float64 `yaml:"percent"`
}

// Debt represents a long-standing obligation
type Debt struct {
	Label     string                 `yaml:"label"`
	Principal float64                `yaml:"principal"`
	AmountDue float64                `yaml:"amount_due,omitempty"`
	Currency  string                 `yaml:"currency,omitempty"`
	Account   string                 `yaml:"account"`
	PayFrom   string                 `yaml:"pay_from,omitempty"`
	Interest  *Interest              `yaml:"interest,omitempty"`
	Repayment Repayment              `yaml:"repayment"`
	Payment   *DebtPayment           `yaml:"payment,omitempty"`
	IfLate    *DebtLatePolicy        `yaml:"if_late,omitempty"`
	Meta      map[string]interface{} `yaml:"meta,omitempty"`
}

// Interest represents debt interest configuration
type Interest struct {
	Rate      float64 `yaml:"rate"`
	Period    string  `yaml:"period"`              // "year" or "month"
	Compounds string  `yaml:"compounds,omitempty"` // e.g. "monthly"
}

// DebtPayment is the friendlier debt payment YAML surface.
type DebtPayment struct {
	Kind       string `yaml:"kind"`
	PlannedFor string `yaml:"planned_for,omitempty"`
}

// DebtLatePolicy preserves late-payment assumptions from the friendly debt grammar.
type DebtLatePolicy struct {
	Interest *Interest `yaml:"interest,omitempty"`
}

// Repayment describes how a debt is repaid
type Repayment struct {
	Schedule Schedule        `yaml:"schedule"`
	Amount   RepaymentAmount `yaml:"amount"`
}

// RepaymentAmount describes payment amount calculation
type RepaymentAmount struct {
	Mode      string  `yaml:"mode"` // "fixed" or "percent_of"
	Value     float64 `yaml:"value,omitempty"`
	PercentOf string  `yaml:"percent_of,omitempty"` // reference to income
}

// ExpenseNode can be either a category or an expense item
// Categories have children, items have cost
type ExpenseNode struct {
	// Category/Item metadata
	Type     string                 `yaml:"_type,omitempty"` // metadata
	Label    string                 `yaml:"label,omitempty"`
	Desc     string                 `yaml:"desc,omitempty"` // description
	Notes    string                 `yaml:"notes,omitempty"`
	Tags     []string               `yaml:"tags,omitempty"`
	Meta     map[string]interface{} `yaml:"meta,omitempty"`
	Children map[string]ExpenseNode `yaml:",inline"` // nested categories/items

	// Item fields
	Cost        float64   `yaml:"cost,omitempty"`
	CostSet     bool      `yaml:"-"`
	Quantity    int       `yaml:"quantity,omitempty"` // multiplier (default 1)
	QuantitySet bool      `yaml:"-"`
	Currency    string    `yaml:"currency,omitempty"`
	Account     string    `yaml:"account,omitempty"`
	Schedule    *Schedule `yaml:"schedule,omitempty"`
	Frequency   *Schedule `yaml:"frequency,omitempty"` // synonym for schedule (for now)
	Starts      string    `yaml:"starts,omitempty"`    // TODO: support complex conditions like "1 month after X" or "when Y ends"
	StartsOn    string    `yaml:"starts_on,omitempty"`
	StartsAfter string    `yaml:"starts_after,omitempty"`
	TriggeredBy string    `yaml:"$triggeredBy,omitempty"` // syntactic sugar
}

// PurchasesSection represents the special purchases hierarchy
type PurchasesSection struct {
	Defaults  PurchaseDefaults        `yaml:"defaults"`
	BaseMonth string                  `yaml:"base_month,omitempty"`
	Items     map[string]PurchaseNode `yaml:",inline"` // all other keys are purchase nodes
}

// PurchaseDefaults contains default settings for all purchases
type PurchaseDefaults struct {
	Frequency     Schedule `yaml:"frequency"`
	Priority      Priority `yaml:"priority"`
	PriorityMode  string   `yaml:"priority_mode,omitempty"`
	PriorityOrder string   `yaml:"priority_order"` // "asc" or "desc"
}

// PurchaseNode can be a category or purchase item
type PurchaseNode struct {
	// Category/Item metadata
	Label        string    `yaml:"label,omitempty"`
	Desc         string    `yaml:"desc,omitempty"` // description
	Notes        string    `yaml:"notes,omitempty"`
	Tags         []string  `yaml:"tags,omitempty"`
	Priority     *Priority `yaml:"priority,omitempty"`
	PriorityMode string    `yaml:"priority_mode,omitempty"`
	P            *int      `yaml:"$P,omitempty"` // syntactic sugar for priority
	Bundle       string    `yaml:"bundle,omitempty"`

	// Item fields
	Cost         float64                `yaml:"cost,omitempty"`
	CostSet      bool                   `yaml:"-"`
	Payment      *Payment               `yaml:"payment,omitempty"`
	Quantity     int                    `yaml:"quantity,omitempty"` // multiplier (default 1)
	QuantitySet  bool                   `yaml:"-"`
	Currency     string                 `yaml:"currency,omitempty"`
	Account      string                 `yaml:"account,omitempty"`
	PlannedMonth string                 `yaml:"planned_month,omitempty"`
	Schedule     *Schedule              `yaml:"schedule,omitempty"`
	Frequency    *Schedule              `yaml:"frequency,omitempty"` // synonym for schedule (for now)
	Starts       string                 `yaml:"starts,omitempty"`    // TODO: support complex conditions
	StartsOn     string                 `yaml:"starts_on,omitempty"`
	StartsAfter  string                 `yaml:"starts_after,omitempty"`
	TriggeredBy  string                 `yaml:"$triggeredBy,omitempty"`
	Meta         map[string]interface{} `yaml:"meta,omitempty"`

	Children map[string]PurchaseNode `yaml:",inline"`
}

// Payment describes how a purchase is paid for
type Payment struct {
	Method      string  `yaml:"method"`                 // cash, installments, financing_price, financing_sac
	Count       int     `yaml:"count,omitempty"`        // number of installments
	DownPayment float64 `yaml:"down_payment,omitempty"` // optional upfront amount
	Rate        float64 `yaml:"rate,omitempty"`         // annual interest rate as decimal (e.g. 0.12 for 12%)
	StartMonth  string  `yaml:"start_month,omitempty"`  // YYYY-MM
}

// Priority describes purchase priority
type Priority struct {
	Level int    `yaml:"level"`
	Mode  string `yaml:"mode"` // "absolute" or "relative"
}

// UnmarshalYAML implements custom unmarshaling for Priority to support shorthand syntax
// Supports both:
//   - Shorthand: priority: 5 (interpreted as absolute priority level 5)
//   - Full form: priority: { mode: "absolute", level: 5 }
func (p *Priority) UnmarshalYAML(unmarshal func(interface{}) error) error {
	// Try unmarshaling as integer (shorthand)
	var level int
	if err := unmarshal(&level); err == nil {
		p.Level = level
		p.Mode = "absolute"
		return nil
	}

	// Try unmarshaling as full struct
	type priorityAlias Priority // Avoid infinite recursion
	var full priorityAlias
	if err := unmarshal(&full); err != nil {
		return err
	}
	p.Level = full.Level
	p.Mode = full.Mode
	return nil
}

// Schedule describes when and how often something happens
type Schedule struct {
	Kind        string     `yaml:"kind"`              // "recurring", "once", "parcelado"
	Pattern     string     `yaml:"pattern,omitempty"` // bimonthly, quarterly, semiannually
	Frequency   *Frequency `yaml:"frequency,omitempty"`
	Unit        string     `yaml:"unit,omitempty"`  // shorthand: frequency.unit (flattened format)
	Every       int        `yaml:"every,omitempty"` // shorthand: frequency.every (flattened format)
	EveryText   string     `yaml:"-"`
	Start       string     `yaml:"start,omitempty"`
	StartMonth  string     `yaml:"start_month,omitempty"` // YYYY-MM
	EndMonth    string     `yaml:"end_month,omitempty"`   // YYYY-MM
	Count       int        `yaml:"count,omitempty"`       // for parcelado
	TriggeredBy *Trigger   `yaml:"triggered_by,omitempty"`
}

// Frequency describes how often recurring events happen
type Frequency struct {
	Unit  string `yaml:"unit"`  // "month" or "year"
	Every int    `yaml:"every"` // 1 = every unit, 3 = every 3 units
}

// Trigger describes event-based activation
type Trigger struct {
	Event        string `yaml:"event"`
	OffsetMonths int    `yaml:"offset_months,omitempty"`
}

// Formula describes derived income calculation
type Formula struct {
	Type   string   `yaml:"type"`   // "sum" or "percent_of"
	Inputs []string `yaml:"inputs"` // references to other incomes
	Rate   float64  `yaml:"rate,omitempty"`
}

// ForcedInvestments describes automatic investment rules
type ForcedInvestments struct {
	Enabled   bool                   `yaml:"enabled"`
	Frequency Frequency              `yaml:"frequency"`
	Goal      *InvestmentGoal        `yaml:"goal,omitempty"`
	Amount    InvestmentAmount       `yaml:"amount"`
	Trigger   *InvestmentTrigger     `yaml:"trigger,omitempty"`
	Meta      map[string]interface{} `yaml:"meta,omitempty"`
}

// InvestmentGoal describes the investment target
type InvestmentGoal struct {
	TargetFrom TargetCalculation `yaml:"target_from"`
}

// TargetCalculation describes how to calculate investment target
type TargetCalculation struct {
	Base         string  `yaml:"base"`          // reference to income
	WindowMonths int     `yaml:"window_months"` // running average window
	Multiplier   float64 `yaml:"multiplier"`
	Annualize    bool    `yaml:"annualize"`
}

// InvestmentAmount describes how much to invest
type InvestmentAmount struct {
	Mode      string  `yaml:"mode"` // "percent_of" or "fixed"
	Value     float64 `yaml:"value"`
	PercentOf string  `yaml:"percent_of,omitempty"`
}

// InvestmentTrigger describes when to start/stop investing
type InvestmentTrigger struct {
	Condition     TriggerCondition `yaml:"condition"`
	TargetAccount string           `yaml:"target_account"`
}

// TriggerCondition describes a conditional check
type TriggerCondition struct {
	Account string  `yaml:"account"` // reference to account
	Op      string  `yaml:"op"`      // >=, <=, >, <, ==
	Value   float64 `yaml:"value"`
}

// PluginConfig describes a plugin binary and its capabilities
type PluginConfig struct {
	ID           string   `yaml:"id"`
	Command      string   `yaml:"command"`
	Args         []string `yaml:"args,omitempty"`
	Capabilities []string `yaml:"capabilities"`
}
