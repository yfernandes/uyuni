package main

import (
	"context"
	"fmt"

	"github.com/yfernandes/uyuni/internal/transactions"
)

type cliTransactionAnalysis struct {
	Projection   *cliProjection
	Transactions []*transactions.Transaction
}

func loadTransactionAnalysis(ctx context.Context, configPath string, txPath string) (*cliTransactionAnalysis, error) {
	projection, err := runProjectionFile(ctx, configPath)
	if err != nil {
		return nil, fmt.Errorf("run projection: %w", err)
	}

	txs, err := transactions.NewLoader().Load(txPath)
	if err != nil {
		_ = projection.Close(ctx)
		return nil, fmt.Errorf("load transactions: %w", err)
	}

	return &cliTransactionAnalysis{
		Projection:   projection,
		Transactions: txs,
	}, nil
}

func (a *cliTransactionAnalysis) Close(ctx context.Context) error {
	if a == nil || a.Projection == nil {
		return nil
	}
	return a.Projection.Close(ctx)
}
