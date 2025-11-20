package plugins

import (
	"context"
	"fmt"
)

// FXProvider implements the engine.FXProvider interface
// It can use either static rates or delegate to a plugin
type FXProvider struct {
	staticRates map[string]float64 // fallback static rates
	client      *Client            // optional plugin client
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
	// TODO: Implement FX rate retrieval
	// 1. If client is set and has fx_rates capability -> use plugin
	// 2. Else -> use static rates from config
	// 3. Validate that all requested symbols are available
	// 4. Return rates

	return nil, fmt.Errorf("not implemented")
}

// getStaticRates returns rates from the static configuration
func (f *FXProvider) getStaticRates(base string, symbols []string) (map[string]float64, error) {
	// TODO: Implement static rate lookup
	return nil, fmt.Errorf("not implemented")
}

// getPluginRates calls the plugin to get FX rates
func (f *FXProvider) getPluginRates(ctx context.Context, base string, symbols []string, atMonth string) (map[string]float64, error) {
	// TODO: Implement plugin RPC call
	// 1. Create FXRatesRequest
	// 2. Call plugin via client.Call()
	// 3. Unmarshal FXRatesResponse
	// 4. Return rates
	return nil, fmt.Errorf("not implemented")
}
