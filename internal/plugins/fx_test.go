package plugins

import (
	"context"
	"testing"
)

func TestFXProviderStaticRates(t *testing.T) {
	provider := NewFXProvider(map[string]float64{
		"USD": 5.60,
		"EUR": 6.10,
	}, nil)

	rates, err := provider.GetRates(context.Background(), "BRL", []string{"USD", "EUR"}, "2025-09")
	if err != nil {
		t.Fatalf("GetRates: %v", err)
	}
	if rates["USD"] != 5.60 {
		t.Errorf("USD rate = %v, want 5.60", rates["USD"])
	}
	if rates["EUR"] != 6.10 {
		t.Errorf("EUR rate = %v, want 6.10", rates["EUR"])
	}
}

func TestFXProviderStaticRatesMissing(t *testing.T) {
	provider := NewFXProvider(map[string]float64{
		"USD": 5.60,
	}, nil)

	_, err := provider.GetRates(context.Background(), "BRL", []string{"USD", "GBP"}, "2025-09")
	if err == nil {
		t.Fatal("expected error for missing GBP rate")
	}
}

func TestFXProviderWithPlugin(t *testing.T) {
	client := NewClient(PluginConfig{
		ID:      "fx-test",
		Command: "bash",
		Args: []string{"-c", `while IFS= read -r line; do echo '{"version":"0.1","id":"1","ok":true,"result":{"base":"BRL","rates":{"USD":5.5},"as_of":"2025-09"}}'; done`},
		Capabilities: []string{"fx_rates"},
	})

	ctx := context.Background()
	if err := client.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer client.Stop(ctx)

	provider := NewFXProvider(nil, client)
	rates, err := provider.GetRates(ctx, "BRL", []string{"USD"}, "2025-09")
	if err != nil {
		t.Fatalf("GetRates: %v", err)
	}
	if rates["USD"] != 5.5 {
		t.Errorf("USD rate = %v, want 5.5", rates["USD"])
	}
}
