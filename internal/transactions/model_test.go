package transactions

import "testing"

func TestIsIncome(t *testing.T) {
	tests := []struct {
		name     string
		tx       Transaction
		expected bool
	}{
		{
			name: "linked income",
			tx: Transaction{
				LinkedTo: &TransactionLink{Type: LinkTypeIncome},
			},
			expected: true,
		},
		{
			name: "tagged income",
			tx: Transaction{
				Tags: []string{"foo", "income", "bar"},
			},
			expected: true,
		},
		{
			name: "linked expense",
			tx: Transaction{
				LinkedTo: &TransactionLink{Type: LinkTypeExpense},
			},
			expected: false,
		},
		{
			name: "tagged other",
			tx: Transaction{
				Tags: []string{"foo", "bar"},
			},
			expected: false,
		},
		{
			name: "no link no tags",
			tx: Transaction{
				Amount: 100,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.tx.IsIncome(); got != tt.expected {
				t.Errorf("IsIncome() = %v, want %v", got, tt.expected)
			}
		})
	}
}
