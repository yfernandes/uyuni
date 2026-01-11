package screens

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

func getCurrencySymbol(code string) string {
	if symbol, ok := currencySymbols[code]; ok {
		return symbol
	}
	return code // fallback to code if symbol not found
}
