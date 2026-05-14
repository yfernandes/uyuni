package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed data/simples_2026.json
var tablesJSON []byte

// TaxTables holds all versioned tax constants for a given year.
type TaxTables struct {
	ValidFrom       string          `json:"validFrom"`
	Source          string          `json:"source"`
	Ceiling         float64         `json:"ceiling"`
	FatorRThreshold float64         `json:"fatorR_threshold"`
	AnexoIII        []SimpleBracket `json:"-"`
	AnexoV          []SimpleBracket `json:"-"`
	INSS            INSSTable       `json:"inss"`
	IRPF            IRPFTable       `json:"irpf"`
}

type SimpleBracket struct {
	From      float64 `json:"from"`
	To        float64 `json:"to"`
	Rate      float64 `json:"rate"`
	Deduction float64 `json:"deduction"`
}

type INSSTable struct {
	Rate    float64 `json:"rate"`
	Ceiling float64 `json:"ceiling"`
}

type IRPFTable struct {
	SimplifiedDeductionRate       float64       `json:"simplified_deduction_rate"`
	SimplifiedDeductionCapMonthly float64       `json:"simplified_deduction_cap_monthly"`
	DependentDeductionMonthly     float64       `json:"dependent_deduction_monthly"`
	Brackets                      []IRPFBracket `json:"brackets"`
}

type IRPFBracket struct {
	From      float64 `json:"from"`
	To        float64 `json:"to"`
	Rate      float64 `json:"rate"`
	Deduction float64 `json:"deduction"`
}

// raw shapes for JSON unmarshaling
type rawTables struct {
	ValidFrom       string          `json:"validFrom"`
	Source          string          `json:"source"`
	Ceiling         float64         `json:"ceiling"`
	FatorRThreshold float64         `json:"fatorR_threshold"`
	AnexoIII        rawAnnex        `json:"anexo_III"`
	AnexoV          rawAnnex        `json:"anexo_V"`
	INSS            INSSTable       `json:"inss"`
	IRPF            IRPFTable       `json:"irpf"`
}

type rawAnnex struct {
	Brackets []SimpleBracket `json:"brackets"`
}

// LoadTables parses the embedded tax data file.
func LoadTables() (*TaxTables, error) {
	var raw rawTables
	if err := json.Unmarshal(tablesJSON, &raw); err != nil {
		return nil, fmt.Errorf("parse tax tables: %w", err)
	}
	return &TaxTables{
		ValidFrom:       raw.ValidFrom,
		Source:          raw.Source,
		Ceiling:         raw.Ceiling,
		FatorRThreshold: raw.FatorRThreshold,
		AnexoIII:        raw.AnexoIII.Brackets,
		AnexoV:          raw.AnexoV.Brackets,
		INSS:            raw.INSS,
		IRPF:            raw.IRPF,
	}, nil
}
