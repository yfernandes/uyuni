package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

// Request represents an incoming request from the YAMLANG engine
type Request struct {
	Version    string          `json:"version"`
	ID         string          `json:"id"`
	Capability string          `json:"capability"`
	Method     string          `json:"method"`
	Locale     string          `json:"locale"`
	Params     json.RawMessage `json:"params"`
}

// Response represents an outgoing response to the YAMLANG engine
type Response struct {
	Version string      `json:"version"`
	ID      string      `json:"id"`
	OK      bool        `json:"ok"`
	Result  interface{} `json:"result,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

// ErrorInfo contains error details
type ErrorInfo struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// FXRatesParams represents parameters for GetRates
type FXRatesParams struct {
	Base    string   `json:"base"`
	Symbols []string `json:"symbols"`
	AtMonth string   `json:"at_month"`
}

// FXRatesResult represents the result for GetRates
type FXRatesResult struct {
	Base  string             `json:"base"`
	Rates map[string]float64 `json:"rates"`
	AsOf  string             `json:"as_of"`
}

func main() {
	// Initialize provider (API key from environment or empty string)
	apiKey := os.Getenv("AWESOMEAPI_KEY")
	provider := NewProvider(apiKey)

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var req Request
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			writeError("", "parse_error", "failed to parse request: "+err.Error())
			continue
		}

		// Log to stderr for debugging
		fmt.Fprintf(os.Stderr, "[%s] received %s.%s\n", req.ID, req.Capability, req.Method)

		// Dispatch on capability and method
		if req.Capability == "fx_rates" && req.Method == "GetRates" {
			handleGetRates(req, provider)
		} else {
			writeError(req.ID, "unsupported", fmt.Sprintf("unsupported %s.%s", req.Capability, req.Method))
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Scanner error: %v\n", err)
	}
}

// handleGetRates processes a GetRates request
func handleGetRates(req Request, provider *Provider) {
	var params FXRatesParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		writeError(req.ID, "invalid_params", "failed to parse params: "+err.Error())
		return
	}

	// Validate required fields
	if params.Base == "" {
		writeError(req.ID, "invalid_params", "base currency is required")
		return
	}
	if len(params.Symbols) == 0 {
		writeError(req.ID, "invalid_params", "at least one symbol is required")
		return
	}
	if params.AtMonth == "" {
		writeError(req.ID, "invalid_params", "at_month is required")
		return
	}

	// Fetch rates
	rates, err := provider.GetRates(params.Base, params.Symbols, params.AtMonth)
	if err != nil {
		writeError(req.ID, "fetch_error", "failed to fetch rates: "+err.Error())
		return
	}

	// Return success
	result := FXRatesResult{
		Base:  params.Base,
		Rates: rates,
		AsOf:  params.AtMonth,
	}

	resp := Response{
		Version: req.Version,
		ID:      req.ID,
		OK:      true,
		Result:  result,
	}

	data, _ := json.Marshal(resp)
	fmt.Fprintln(os.Stdout, string(data))
}

// writeError sends an error response
func writeError(id, code, message string) {
	resp := Response{
		Version: "0.1",
		ID:      id,
		OK:      false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	}

	data, _ := json.Marshal(resp)
	fmt.Fprintln(os.Stdout, string(data))
}
