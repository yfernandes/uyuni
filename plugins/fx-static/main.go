package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

type Request struct {
	Version    string          `json:"version"`
	ID         string          `json:"id"`
	Capability string          `json:"capability"`
	Method     string          `json:"method"`
	Params     json.RawMessage `json:"params"`
}

type Response struct {
	Version string      `json:"version"`
	ID      string      `json:"id"`
	OK      bool        `json:"ok"`
	Result  interface{} `json:"result,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type FXParams struct {
	Base    string   `json:"base"`
	Symbols []string `json:"symbols"`
	AtMonth string   `json:"at_month"`
}

var staticRates = map[string]map[string]float64{
	"BRL": {"USD": 0.18, "EUR": 0.16},
	"USD": {"BRL": 5.60, "EUR": 0.92},
	"EUR": {"BRL": 6.10, "USD": 1.09},
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var req Request
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			writeError("", "parse_error", err.Error())
			continue
		}
		if req.Capability != "fx_rates" || req.Method != "GetRates" {
			writeError(req.ID, "unsupported", fmt.Sprintf("unsupported %s.%s", req.Capability, req.Method))
			continue
		}
		var params FXParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			writeError(req.ID, "invalid_params", err.Error())
			continue
		}
		baseRates, ok := staticRates[params.Base]
		if !ok {
			writeError(req.ID, "unknown_base", fmt.Sprintf("unknown base currency: %s", params.Base))
			continue
		}
		rates := make(map[string]float64)
		for _, sym := range params.Symbols {
			rate, ok := baseRates[sym]
			if !ok {
				writeError(req.ID, "unknown_symbol", fmt.Sprintf("no rate for %s/%s", params.Base, sym))
				continue
			}
			rates[sym] = rate
		}
		resp := Response{
			Version: req.Version,
			ID:      req.ID,
			OK:      true,
			Result: map[string]interface{}{
				"base":  params.Base,
				"rates": rates,
				"as_of": params.AtMonth,
			},
		}
		data, _ := json.Marshal(resp)
		fmt.Fprintln(os.Stdout, string(data))
	}
}

func writeError(id, code, msg string) {
	resp := Response{
		Version: "0.1",
		ID:      id,
		OK:      false,
		Error:   &ErrorInfo{Code: code, Message: msg},
	}
	data, _ := json.Marshal(resp)
	fmt.Fprintln(os.Stdout, string(data))
}
