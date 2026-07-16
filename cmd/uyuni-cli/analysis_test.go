package main

import (
	"context"
	"testing"
)

func TestLoadTransactionAnalysis(t *testing.T) {
	analysis, err := loadTransactionAnalysis(
		context.Background(),
		"../../examples/configs/minimal.yaml",
		"../../examples/transactions.yaml",
	)
	if err != nil {
		t.Fatalf("load transaction analysis: %v", err)
	}
	defer analysis.Close(context.Background())

	if len(analysis.Projection.Result.Months) == 0 {
		t.Fatal("expected projection months")
	}
	if len(analysis.Transactions) == 0 {
		t.Fatal("expected transactions")
	}
}
