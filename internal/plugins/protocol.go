package plugins

// Protocol defines the JSON-RPC-ish envelope format for plugin communication
// Plugins communicate via stdin/stdout using line-delimited JSON

const ProtocolVersion = "0.1"

// Request envelope sent to plugin
type Request struct {
	Version    string      `json:"version"`    // protocol version
	ID         string      `json:"id"`         // request correlation ID
	Capability string      `json:"capability"` // e.g. "fx_rates", "i18n"
	Method     string      `json:"method"`     // operation name
	Locale     string      `json:"locale"`     // BCP47 locale code
	Params     interface{} `json:"params"`     // capability-specific payload
}

// Response envelope received from plugin
type Response struct {
	Version string      `json:"version"` // protocol version
	ID      string      `json:"id"`      // matches request ID
	OK      bool        `json:"ok"`      // true for success, false for error
	Result  interface{} `json:"result,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

// ErrorInfo contains error details
type ErrorInfo struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// FXRatesRequest is the params for GetRates method on fx_rates capability
type FXRatesRequest struct {
	Base    string   `json:"base"`     // base currency code
	Symbols []string `json:"symbols"`  // currencies to get rates for
	AtMonth string   `json:"at_month"` // YYYY-MM
}

// FXRatesResponse is the result for GetRates
type FXRatesResponse struct {
	Base  string             `json:"base"`
	Rates map[string]float64 `json:"rates"` // symbol -> rate
	AsOf  string             `json:"as_of"` // YYYY-MM
}

// TaxCalculationRequest is the params for CalculateTax on tax_calculation capability
type TaxCalculationRequest struct {
	GrossAmountBase float64                `json:"gross_amount_base"`
	AnnualRevenue   float64                `json:"annual_revenue"`
	Params          map[string]interface{} `json:"params,omitempty"`
}

// TaxCalculationResponse is the result for CalculateTax
type TaxCalculationResponse struct {
	LineItems []TaxLineItemResponse `json:"line_items"`
}

// TaxLineItemResponse is a single tax component returned by the plugin
type TaxLineItemResponse struct {
	Label  string  `json:"label"`
	Amount float64 `json:"amount"`
}
