package i18n

import (
	"fmt"
)

// Translator handles message translation and formatting
type Translator struct {
	locale       string
	catalog      Catalog
	fallback     Catalog // fallback to English if message not found
}

// NewTranslator creates a new translator for a locale
func NewTranslator(locale string, catalog Catalog, fallback Catalog) *Translator {
	return &Translator{
		locale:   locale,
		catalog:  catalog,
		fallback: fallback,
	}
}

// T translates a message ID with optional arguments
func (t *Translator) T(id MessageID, args ...interface{}) string {
	// TODO: Implement translation
	// 1. Look up message in catalog
	// 2. If not found, try fallback
	// 3. If still not found, return the ID itself
	// 4. If args provided, format using fmt.Sprintf
	// 5. Return translated string

	return string(id) // placeholder
}

// FormatCurrency formats a number as currency according to locale
func (t *Translator) FormatCurrency(amount float64, currency string) string {
	// TODO: Implement currency formatting
	// For pt-BR: "R$ 1.234,56"
	// For en-US: "$1,234.56"
	// Consider using golang.org/x/text/currency and golang.org/x/text/language

	return fmt.Sprintf("%.2f %s", amount, currency)
}

// FormatMonth formats a month according to locale
func (t *Translator) FormatMonth(month string) string {
	// TODO: Implement month formatting
	// For pt-BR: "09/2025"
	// For en-US: "09/2025" or "Sep 2025"

	return month // placeholder
}

// FormatNumber formats a number according to locale
func (t *Translator) FormatNumber(n float64) string {
	// TODO: Implement number formatting
	// For pt-BR: "1.234,56"
	// For en-US: "1,234.56"

	return fmt.Sprintf("%.2f", n)
}
