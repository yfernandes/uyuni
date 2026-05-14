package plugins

import (
	"context"
	"testing"

	"github.com/yfernandes/yamlang/internal/engine"
)

// Behaviour: TaxPluginProvider calls subprocess and returns line items

func TestTaxPluginProvider(t *testing.T) {
	client := NewClient(PluginConfig{
		ID:      "tax-test",
		Command: "bash",
		Args: []string{"-c", `while IFS= read -r line; do echo '{"version":"0.1","id":"1","ok":true,"result":{"line_items":[{"label":"DAS","amount":1500},{"label":"INSS","amount":450}]}}'; done`},
		Capabilities: []string{"tax_calculation"},
	})

	ctx := context.Background()
	if err := client.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer client.Stop(ctx)

	provider := NewTaxPluginProvider(client)
	result, err := provider.CalculateTax(ctx, engine.TaxRequest{
		GrossAmountBase: 15000,
		AnnualRevenue:   180000,
	})
	if err != nil {
		t.Fatalf("CalculateTax: %v", err)
	}
	if len(result.LineItems) != 2 {
		t.Fatalf("expected 2 line items, got %d", len(result.LineItems))
	}
	if result.LineItems[0].Label != "DAS" || result.LineItems[0].Amount != 1500 {
		t.Errorf("unexpected DAS item: %+v", result.LineItems[0])
	}
	if result.LineItems[1].Label != "INSS" || result.LineItems[1].Amount != 450 {
		t.Errorf("unexpected INSS item: %+v", result.LineItems[1])
	}
}
