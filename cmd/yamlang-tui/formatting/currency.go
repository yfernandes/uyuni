package formatting

import "fmt"

// FormatCurrency formats a float64 value as currency with 2 decimal places
func FormatCurrency(value float64) string {
	return fmt.Sprintf("%.2f", value)
}

// FormatCurrencyWithSign formats a float64 value with a +/- sign
func FormatCurrencyWithSign(value float64) string {
	if value >= 0 {
		return fmt.Sprintf("+%.2f", value)
	}
	return fmt.Sprintf("%.2f", value)
}
