package domain

import (
	"fmt"

	"github.com/yfernandes/uyuni/internal/config"
)

// compileAccounts converts config accounts to domain accounts
func (c *Compiler) compileAccounts(cfg *config.Config) (map[string]*Account, error) {
	if len(cfg.Accounts) == 0 {
		return nil, fmt.Errorf("at least one account is required")
	}

	accounts := make(map[string]*Account, len(cfg.Accounts))
	for id, acc := range cfg.Accounts {
		// Determine account type
		var accType AccountType
		switch acc.Type {
		case "checking":
			accType = AccountTypeChecking
		case "savings":
			accType = AccountTypeSavings
		case "investment":
			accType = AccountTypeInvestment
		case "cash":
			accType = AccountTypeCash
		case "credit":
			accType = AccountTypeCredit
		default:
			return nil, fmt.Errorf("account '%s' has invalid type '%s'", id, acc.Type)
		}

		// Determine currency (default to base currency)
		currency := acc.Currency
		if currency == "" {
			currency = cfg.General.BaseCurrency
		}

		var yield *AccountYield
		if acc.Yield != nil {
			yield = &AccountYield{
				Rate: acc.Yield.Rate,
				Per:  acc.Yield.Per,
				Paid: acc.Yield.Paid,
			}
		}

		accounts[id] = &Account{
			ID:           id,
			Label:        firstNonEmpty(acc.Label, id),
			Type:         accType,
			Currency:     currency,
			StartBalance: acc.StartBalance,
			Yield:        yield,
			Metadata:     acc.Meta,
		}
	}

	return accounts, nil
}
