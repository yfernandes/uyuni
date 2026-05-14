package formatting

import "fmt"

// currencySymbols maps ISO 4217 currency codes to their symbols
var currencySymbols = map[string]string{
	"BRL": "R$",
	"USD": "$",
	"EUR": "€",
	"GBP": "£",
	"JPY": "¥",
	"CNY": "¥",
	"INR": "₹",
	"AUD": "$",
	"CAD": "$",
	"CHF": "CHF",
	"SEK": "kr",
	"NOK": "kr",
	"DKK": "kr",
	"MXN": "$",
	"SGD": "$",
	"HKD": "$",
	"NZD": "$",
}

// GetSymbol returns the symbol for a given currency code
func GetSymbol(code string) string {
	if symbol, ok := currencySymbols[code]; ok {
		return symbol
	}
	// Fallback: If code is empty, default to generic currency sign, else use code
	if code == "" {
		return "¤" 
	}
	return code
}

// FormatCurrency formats a float64 value as currency with 2 decimal places and a symbol
func FormatCurrency(value float64, currencyCode string) string {
	symbol := GetSymbol(currencyCode)
	return fmt.Sprintf("%s%.2f", symbol, value)
}

// FormatCurrencyWithSign formats a float64 value with a +/- sign and symbol
func FormatCurrencyWithSign(value float64, currencyCode string) string {
	symbol := GetSymbol(currencyCode)
	if value >= 0 {
		return fmt.Sprintf("+%s%.2f", symbol, value)
	}
	// For negative, puts sign before symbol: -R$10.00
	return fmt.Sprintf("-%s%.2f", symbol, -value) 
}