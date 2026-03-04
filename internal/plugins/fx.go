package plugins

import (
	"context"
	"encoding/json"
	"fmt"
)

// FXProvider implements the engine.FXProvider interface
type FXProvider struct {
	staticRates map[string]float64
	client      *Client
}

// NewFXProvider creates an FX rate provider
func NewFXProvider(staticRates map[string]float64, client *Client) *FXProvider {
	return &FXProvider{
		staticRates: staticRates,
		client:      client,
	}
}

// GetRates implements engine.FXProvider
func (f *FXProvider) GetRates(ctx context.Context, base string, symbols []string, atMonth string) (map[string]float64, error) {
	if f.client != nil && f.client.HasCapability("fx_rates") {
		return f.getPluginRates(ctx, base, symbols, atMonth)
	}
	return f.getStaticRates(base, symbols)
}

// getStaticRates returns rates from the static configuration
func (f *FXProvider) getStaticRates(_ string, symbols []string) (map[string]float64, error) {
	rates := make(map[string]float64, len(symbols))
	for _, sym := range symbols {
		rate, ok := f.staticRates[sym]
		if !ok {
			return nil, fmt.Errorf("no static rate for %s", sym)
		}
		rates[sym] = rate
	}
	return rates, nil
}

// getPluginRates calls the plugin to get FX rates
func (f *FXProvider) getPluginRates(ctx context.Context, base string, symbols []string, atMonth string) (map[string]float64, error) {
	params := FXRatesRequest{
		Base:    base,
		Symbols: symbols,
		AtMonth: atMonth,
	}
	result, err := f.client.Call(ctx, "fx_rates", "GetRates", params)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("re-marshal result: %w", err)
	}
	var resp FXRatesResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal FXRatesResponse: %w", err)
	}
	return resp.Rates, nil
}
