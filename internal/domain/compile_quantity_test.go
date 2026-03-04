package domain

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
)

func TestFlattenExpensesWithQuantity(t *testing.T) {
	cfg := baseTestConfig()
	c := NewCompiler()

	tests := []struct {
		name          string
		expenses      map[string]config.ExpenseNode
		expectedCost  float64
		expectedCount int
	}{
		{
			name: "single item quantity 1 (default)",
			expenses: map[string]config.ExpenseNode{
				"item": {Cost: 100},
			},
			expectedCost:  100,
			expectedCount: 1,
		},
		{
			name: "single item quantity 3",
			expenses: map[string]config.ExpenseNode{
				"item": {Cost: 100, Quantity: 3},
			},
			expectedCost:  300,
			expectedCount: 1,
		},
		{
			name: "nested quantity propagation",
			expenses: map[string]config.ExpenseNode{
				"category": {
					Quantity: 2,
					Children: map[string]config.ExpenseNode{
						"item": {
							Cost:     50,
							Quantity: 4, // 2 * 4 = 8 * 50 = 400
						},
					},
				},
			},
			expectedCost:  400,
			expectedCount: 1,
		},
		{
			name: "parent quantity applies to multiple children",
			expenses: map[string]config.ExpenseNode{
				"servers": {
					Quantity: 3,
					Children: map[string]config.ExpenseNode{
						"app": {Cost: 10}, // 3 * 10 = 30
						"db":  {Cost: 20}, // 3 * 20 = 60
					},
				},
			},
			expectedCost:  90, // 30 + 60
			expectedCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cashflows, err := c.flattenExpenses(cfg, tt.expenses, []string{"root"}, 1)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(cashflows) != tt.expectedCount {
				t.Errorf("expected %d cashflows, got %d", tt.expectedCount, len(cashflows))
			}

			totalCost := 0.0
			for _, cf := range cashflows {
				totalCost += cf.Amount
			}

			if totalCost != tt.expectedCost {
				t.Errorf("expected total cost %.2f, got %.2f", tt.expectedCost, totalCost)
			}
		})
	}
}

func TestFlattenPurchasesWithQuantity(t *testing.T) {
	c := NewCompiler()
	defaults := config.PurchaseDefaults{}

	tests := []struct {
		name          string
		purchases     map[string]config.PurchaseNode
		expectedCost  float64
		expectedCount int
	}{
		{
			name: "single purchase quantity 5",
			purchases: map[string]config.PurchaseNode{
				"chairs": {
					Cost:     100,
					Quantity: 5,
				},
			},
			expectedCost:  500,
			expectedCount: 1,
		},
		{
			name: "nested purchase quantity propagation",
			purchases: map[string]config.PurchaseNode{
				"office": {
					Quantity: 2,
					Children: map[string]config.PurchaseNode{
						"desks": {
							Cost:     200,
							Quantity: 3, // 2 * 3 = 6 * 200 = 1200
						},
					},
				},
			},
			expectedCost:  1200,
			expectedCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			purchases, _, err := c.flattenPurchases(baseTestConfig(), tt.purchases, defaults, []string{"root"}, 0, 1)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(purchases) != tt.expectedCount {
				t.Errorf("expected %d purchases, got %d", tt.expectedCount, len(purchases))
			}

			totalCost := 0.0
			for _, p := range purchases {
				totalCost += p.Cost
			}

			if totalCost != tt.expectedCost {
				t.Errorf("expected total cost %.2f, got %.2f", tt.expectedCost, totalCost)
			}
		})
	}
}
