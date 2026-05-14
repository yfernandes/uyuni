package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

// Request is the incoming JSON-RPC envelope from the YAMLANG engine.
type Request struct {
	Version    string          `json:"version"`
	ID         string          `json:"id"`
	Capability string          `json:"capability"`
	Method     string          `json:"method"`
	Locale     string          `json:"locale"`
	Params     json.RawMessage `json:"params"`
}

// Response is the outgoing envelope.
type Response struct {
	Version string      `json:"version"`
	ID      string      `json:"id"`
	OK      bool        `json:"ok"`
	Result  interface{} `json:"result,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

// ErrorInfo holds structured error details.
type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// CalculateTaxParams mirrors the engine's TaxCalculationRequest wire format.
type CalculateTaxParams struct {
	GrossAmountBase float64                `json:"gross_amount_base"`
	AnnualRevenue   float64                `json:"annual_revenue"`
	Params          map[string]interface{} `json:"params,omitempty"`
}

func main() {
	tables, err := LoadTables()
	if err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: failed to load tax tables: %v\n", err)
		os.Exit(1)
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var req Request
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			writeError("", "parse_error", "failed to parse request: "+err.Error())
			continue
		}
		fmt.Fprintf(os.Stderr, "[%s] %s.%s\n", req.ID, req.Capability, req.Method)

		if req.Capability == "tax_calculation" && req.Method == "CalculateTax" {
			handleCalculateTax(req, tables)
		} else {
			writeError(req.ID, "unsupported", fmt.Sprintf("unsupported %s.%s", req.Capability, req.Method))
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "scanner error: %v\n", err)
	}
}

func handleCalculateTax(req Request, tables *TaxTables) {
	var p CalculateTaxParams
	if err := json.Unmarshal(req.Params, &p); err != nil {
		writeError(req.ID, "invalid_params", "failed to parse params: "+err.Error())
		return
	}
	if p.GrossAmountBase <= 0 {
		writeError(req.ID, "invalid_params", "gross_amount_base must be positive")
		return
	}
	if p.AnnualRevenue <= 0 {
		writeError(req.ID, "invalid_params", "annual_revenue must be positive")
		return
	}

	in := TaxInput{
		GrossMonthlyRevenue: p.GrossAmountBase,
		AnnualRevenue:       p.AnnualRevenue,
		Tables:              tables,
	}
	if extra := p.Params; extra != nil {
		if v, ok := extra["pro_labore_ratio"].(float64); ok {
			in.ProLaboreRatio = v
		}
		if v, ok := extra["dependents"].(float64); ok {
			in.Dependents = int(v)
		}
		if v, ok := extra["deduction_mode"].(string); ok {
			in.DeductionMode = v
		}
		if v, ok := extra["annex"].(string); ok {
			in.Annex = v
		}
	}

	result, err := Calculate(in)
	if err != nil {
		writeError(req.ID, "calculation_error", err.Error())
		return
	}

	writeOK(req, map[string]interface{}{
		"line_items": result.LineItems,
	})
}

func writeOK(req Request, result interface{}) {
	resp := Response{Version: req.Version, ID: req.ID, OK: true, Result: result}
	data, _ := json.Marshal(resp)
	fmt.Fprintln(os.Stdout, string(data))
}

func writeError(id, code, message string) {
	resp := Response{
		Version: "0.1",
		ID:      id,
		OK:      false,
		Error:   &ErrorInfo{Code: code, Message: message},
	}
	data, _ := json.Marshal(resp)
	fmt.Fprintln(os.Stdout, string(data))
}
