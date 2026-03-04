package i18n

import (
	"fmt"
	"time"

	"golang.org/x/text/currency"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"golang.org/x/text/number"
)

// Translator handles message translation and formatting
type Translator struct {
	locale   string
	catalog  Catalog
	fallback Catalog // fallback to English if message not found
	printer  *message.Printer
	tag      language.Tag
}

// NewTranslator creates a new translator for a locale
func NewTranslator(locale string, catalog Catalog, fallback Catalog) *Translator {
	tag := language.Make(locale)
	return &Translator{
		locale:   locale,
		catalog:  catalog,
		fallback: fallback,
		printer:  message.NewPrinter(tag),
		tag:      tag,
	}
}

// T translates a message ID with optional arguments
func (t *Translator) T(id MessageID, args ...interface{}) string {
	msg, ok := t.catalog[id]
	if !ok {
		msg, ok = t.fallback[id]
		if !ok {
			return string(id)
		}
	}

	if len(args) > 0 {
		return t.printer.Sprintf(msg, args...)
	}
	return msg
}

// FormatCurrency formats a number as currency according to locale
func (t *Translator) FormatCurrency(amount float64, currencyCode string) string {
	cur, err := currency.ParseISO(currencyCode)
	if err != nil {
		// Fallback to simple formatting if currency code is invalid
		return t.printer.Sprintf("%.2f %s", amount, currencyCode)
	}

	return t.printer.Sprint(currency.Symbol(cur.Amount(amount)))
}

// FormatMonth formats a month according to locale
func (t *Translator) FormatMonth(monthStr string) string {
	// Expected input: "MM/YYYY" or "YYYY-MM"
	// If it doesn't match, return as is
	t1, err := time.Parse("01/2006", monthStr)
	if err != nil {
		t1, err = time.Parse("2006-01", monthStr)
		if err != nil {
			return monthStr
		}
	}

	// Go's time package doesn't support locale-aware month names directly
	// without external data or manual mapping.
	// For this implementation, we'll use a simple approach for the common locales.
	
	month := t1.Month()
	year := t1.Year()

	switch t.locale {
	case "pt-BR":
		months := []string{"", "Jan", "Fev", "Mar", "Abr", "Mai", "Jun", "Jul", "Ago", "Set", "Out", "Nov", "Dez"}
		return fmt.Sprintf("%s %d", months[month], year)
	case "en-US":
		return t1.Format("Jan 2006")
	case "es-ES":
		months := []string{"", "Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Sep", "Oct", "Nov", "Dic"}
		return fmt.Sprintf("%s %d", months[month], year)
	default:
		return t1.Format("01/2006")
	}
}

// FormatNumber formats a number according to locale
func (t *Translator) FormatNumber(n float64) string {
	return t.printer.Sprint(number.Decimal(n, number.MaxFractionDigits(2), number.MinFractionDigits(2)))
}
