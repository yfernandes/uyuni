package yamlang

// This file re-exports key types that external users might need
// It provides a stable public API surface

// Version is the YAMLANG engine version
const Version = "0.1.0-dev"

// ConfigVersion is the supported configuration spec version
const ConfigVersion = "0.1"

// AccountType represents the type of financial account
type AccountType string

const (
	AccountTypeChecking   AccountType = "checking"
	AccountTypeSavings    AccountType = "savings"
	AccountTypeInvestment AccountType = "investment"
	AccountTypeCash       AccountType = "cash"
	AccountTypeCredit     AccountType = "credit"
)

// CashflowKind represents the type of cashflow
type CashflowKind string

const (
	CashflowKindIncome  CashflowKind = "income"
	CashflowKindExpense CashflowKind = "expense"
	CashflowKindDebt    CashflowKind = "debt"
)

// TODO: Add more public types as needed
// These should be stable and well-documented
// Internal types can change without breaking the public API
