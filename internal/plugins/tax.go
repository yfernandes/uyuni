package plugins

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/yfernandes/yamlang/internal/engine"
)

// TaxPluginProvider bridges the plugin Client to the engine.TaxProvider interface
type TaxPluginProvider struct {
	client *Client
}

// NewTaxPluginProvider creates a TaxProvider backed by a plugin subprocess
func NewTaxPluginProvider(client *Client) *TaxPluginProvider {
	return &TaxPluginProvider{client: client}
}

// CalculateTax implements engine.TaxProvider
func (t *TaxPluginProvider) CalculateTax(ctx context.Context, req engine.TaxRequest) (*engine.TaxResult, error) {
	params := TaxCalculationRequest{
		GrossAmountBase: req.GrossAmountBase,
		AnnualRevenue:   req.AnnualRevenue,
		Params:          req.Params,
	}
	raw, err := t.client.Call(ctx, "tax_calculation", "CalculateTax", params)
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("re-marshal tax result: %w", err)
	}
	var resp TaxCalculationResponse
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal TaxCalculationResponse: %w", err)
	}
	result := &engine.TaxResult{}
	for _, item := range resp.LineItems {
		result.LineItems = append(result.LineItems, engine.TaxLineItem{
			Label:  item.Label,
			Amount: item.Amount,
		})
	}
	return result, nil
}
