package domain

import (
	"math"
)

// installmentAmount calculates simple installment amount by dividing principal by count
func installmentAmount(principal float64, count int) float64 {
	if count <= 0 {
		return principal
	}
	return math.Round(principal/float64(count)*100) / 100
}

// pricePayment calculates the fixed payment amount for French amortization (Price table)
// PMT = P * r * (1 + r)^n / ((1 + r)^n - 1)
func pricePayment(principal float64, annualRate float64, count int) float64 {
	if count <= 0 {
		return principal
	}
	if annualRate == 0 {
		return installmentAmount(principal, count)
	}

	monthlyRate := annualRate / 12
	pow := math.Pow(1+monthlyRate, float64(count))
	pmt := principal * (monthlyRate * pow) / (pow - 1)

	return math.Round(pmt*100) / 100
}

// sacPayments calculates the decreasing payment amounts for SAC (Sistema de Amortização Constante)
// Amortization is constant: A = P / n
// Interest for period t: I_t = (P - (t-1)*A) * r
// Payment for period t: PMT_t = A + I_t
func sacPayments(principal float64, annualRate float64, count int) []float64 {
	if count <= 0 {
		return []float64{principal}
	}

	monthlyRate := annualRate / 12
	amortization := principal / float64(count)
	payments := make([]float64, count)

	for i := 0; i < count; i++ {
		interest := (principal - float64(i)*amortization) * monthlyRate
		pmt := amortization + interest
		payments[i] = math.Round(pmt*100) / 100
	}

	return payments
}
