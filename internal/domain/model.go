package domain

import "time"

// Model represents the compiled domain model
// This is what the engine actually works with, after flattening and compiling the config
type Model struct {
	Config      ModelConfig
	Accounts    map[string]*Account
	Events      map[string]*Event
	Cashflows   []*Cashflow       // flattened income + expenses + debts
	Purchases   []*Purchase       // flattened purchase items with effective priorities
	Investments *InvestmentPolicy // optional forced investment rules
}

// ModelConfig holds the global configuration
type ModelConfig struct {
	BaseCurrency  string
	StartMonth    time.Time // normalized to first day of month
	HorizonMonths int
	Locale        string
	FXRates       map[string]float64
	PriorityOrder string // "asc" or "desc"
}

// Account represents a financial account or bucket
type Account struct {
	ID           string
	Label        string
	Type         AccountType
	Currency     string
	StartBalance float64
	Yield        *AccountYield
	Metadata     map[string]interface{}
}

type AccountYield struct {
	Rate float64
	Per  string
	Paid string
}

// AccountType represents the type of account
type AccountType string

const (
	AccountTypeChecking   AccountType = "checking"
	AccountTypeSavings    AccountType = "savings"
	AccountTypeInvestment AccountType = "investment"
	AccountTypeCash       AccountType = "cash"
	AccountTypeCredit     AccountType = "credit"
)

// Event represents a named trigger point in time
type Event struct {
	ID    string
	Label string
	Month time.Time // normalized to first day of month
	Tags  []string
}

// Cashflow represents a single flattened cashflow item (income, expense, or debt payment)
type Cashflow struct {
	ID           string
	Label        string
	Kind         CashflowKind
	Amount       float64 // in base currency, positive for income, negative for expenses
	Account      string  // account ID
	CategoryPath []string
	Schedule     RecurrenceSchedule
	Metadata     map[string]interface{}
	// Multi-currency fields
	Currency       string  // original currency code; empty means base currency
	OriginalAmount float64 // amount in original currency before FX conversion
	// Debt specific fields
	Principal         float64
	InterestRate      float64
	InterestPeriod    string // "year" or "month"
	InterestCompounds string
	// Tax config (income only)
	Tax *CompiledTaxConfig
}

// CashflowKind represents the type of cashflow
type CashflowKind string

const (
	CashflowKindIncome  CashflowKind = "income"
	CashflowKindExpense CashflowKind = "expense"
	CashflowKindDebt    CashflowKind = "debt"
	CashflowKindTax     CashflowKind = "tax"
)

// TaxMode represents which tax calculation strategy is used
type TaxMode string

const (
	TaxModeSimple TaxMode = "simple"
	TaxModePlugin TaxMode = "plugin"
)

// CompiledTaxConfig is the domain representation of a tax block on an income cashflow
type CompiledTaxConfig struct {
	Mode       TaxMode
	Deductions []CompiledTaxDeduction // always populated (simple percent shorthand normalised here)
	PluginID   string
	Params     map[string]interface{}
}

// CompiledTaxDeduction is a single named deduction in simple mode
type CompiledTaxDeduction struct {
	Label   string
	Percent float64
}

// Purchase represents a flattened purchase item with resolved priority
type Purchase struct {
	ID                string
	Label             string
	Cost              float64 // in base currency
	Account           string  // account ID
	CategoryPath      []string
	EffectivePriority int // computed from tree
	BundleID          string
	PlannedMonth      *time.Time
	Schedule          RecurrenceSchedule
	Metadata          map[string]interface{}
}

// RecurrenceSchedule describes when cashflows occur
type RecurrenceSchedule struct {
	Kind         ScheduleKind
	Frequency    *Frequency // for recurring/parcelado
	StartMonth   time.Time  // normalized
	EndMonth     *time.Time // optional, normalized
	Count        int        // for parcelado
	TriggeredBy  *string    // event ID
	OffsetMonths int        // months after trigger
}

// ScheduleKind represents the type of schedule
type ScheduleKind string

const (
	ScheduleKindRecurring ScheduleKind = "recurring"
	ScheduleKindOnce      ScheduleKind = "once"
	ScheduleKindParcelado ScheduleKind = "parcelado"
)

// Frequency describes recurring frequency
type Frequency struct {
	Unit  FrequencyUnit
	Every int // 1 = every unit, 3 = every 3 units, etc.
}

// FrequencyUnit represents the unit of frequency
type FrequencyUnit string

const (
	FrequencyUnitMonth FrequencyUnit = "month"
	FrequencyUnitYear  FrequencyUnit = "year"
	FrequencyUnitWeek  FrequencyUnit = "week"
)

// InvestmentPolicy describes forced investment rules
type InvestmentPolicy struct {
	Enabled        bool
	Frequency      Frequency
	AmountMode     InvestmentAmountMode
	AmountValue    float64
	AmountRef      string // reference to income for percent_of
	TriggerAccount string
	TriggerOp      ComparisonOp
	TriggerValue   float64
	TargetAccount  string
}

// InvestmentAmountMode describes how investment amount is calculated
type InvestmentAmountMode string

const (
	InvestmentAmountModeFixed     InvestmentAmountMode = "fixed"
	InvestmentAmountModePercentOf InvestmentAmountMode = "percent_of"
)

// ComparisonOp represents comparison operators for triggers
type ComparisonOp string

const (
	ComparisonOpGTE ComparisonOp = ">="
	ComparisonOpLTE ComparisonOp = "<="
	ComparisonOpGT  ComparisonOp = ">"
	ComparisonOpLT  ComparisonOp = "<"
	ComparisonOpEQ  ComparisonOp = "=="
)
