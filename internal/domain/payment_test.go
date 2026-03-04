package domain

import (
	"testing"
)

func TestInstallmentAmount(t *testing.T) {
	tests := []struct {
		name      string
		principal float64
		count     int
		want      float64
	}{
		{"Single installment", 1000, 1, 1000},
		{"Two installments", 1000, 2, 500},
		{"Three installments with rounding", 1000, 3, 333.33},
		{"Zero installments", 1000, 0, 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := installmentAmount(tt.principal, tt.count); got != tt.want {
				t.Errorf("installmentAmount() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPricePayment(t *testing.T) {
	tests := []struct {
		name      string
		principal float64
		rate      float64
		count     int
		want      float64
	}{
		{"No interest", 1000, 0, 2, 500},
		{"With interest (typical mortgage)", 100000, 0.12, 120, 1434.71},
		{"One installment", 1000, 0.12, 1, 1010.00},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pricePayment(tt.principal, tt.rate, tt.count); got != tt.want {
				t.Errorf("pricePayment() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSacPayments(t *testing.T) {
	tests := []struct {
		name      string
		principal float64
		rate      float64
		count     int
		wantFirst float64
		wantLast  float64
	}{
		{"Decreasing payments", 1200, 0.12, 12, 112.00, 101.00},
		{"Zero interest", 1200, 0, 12, 100.00, 100.00},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sacPayments(tt.principal, tt.rate, tt.count)
			if len(got) != tt.count {
				t.Errorf("sacPayments() returned %d payments, want %d", len(got), tt.count)
				return
			}
			if got[0] != tt.wantFirst {
				t.Errorf("sacPayments()[0] = %v, want %v", got[0], tt.wantFirst)
			}
			if got[len(got)-1] != tt.wantLast {
				t.Errorf("sacPayments()[last] = %v, want %v", got[len(got)-1], tt.wantLast)
			}
		})
	}
}
