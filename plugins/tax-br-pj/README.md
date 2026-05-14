# tax-br-pj

YAMLANG plugin implementing the `tax_calculation` capability for Brazilian PJ (Pessoa Jurídica) companies on **Simples Nacional** regime.

## What it computes

Given a monthly gross revenue and the trailing 12-month accumulated revenue, returns three line items:

| Label | Description |
|-------|-------------|
| `DAS` | Simples Nacional monthly payment (Documento de Arrecadação do Simples) |
| `INSS` | Contribuição previdenciária on pró-labore (11%, capped at the INSS ceiling) |
| `IRPF` | Income tax on pró-labore, progressive table, simplified or itemized deduction |

## Algorithm

1. Compute **fatorR** = (pró-labore × 12) / annual revenue
2. Select **Simples annex**: III if fatorR ≥ 28% (or `params.annex = "III"`), V otherwise
3. Compute **DAS** from the applicable bracket: `(annualRevenue × rate − deduction) / annualRevenue × monthlyRevenue`
4. Compute **INSS** on pró-labore, capped at the INSS contribution ceiling
5. Compute **IRPF** on pró-labore minus deductions, using the progressive monthly table

## Plugin params

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `pro_labore_ratio` | float | 0.28 | Fraction of gross revenue paid as pró-labore |
| `dependents` | int | 0 | IRPF dependents count |
| `deduction_mode` | string | `"simplified"` | `"simplified"` or `"itemized"` |
| `annex` | string | auto | Override annex selection: `"III"` or `"V"` |

## Wire format

Follows the YAMLANG plugin protocol (JSON-RPC over stdin/stdout).

Request:
```json
{
  "version": "0.1",
  "id": "req-1",
  "capability": "tax_calculation",
  "method": "CalculateTax",
  "params": {
    "gross_amount_base": 56000,
    "annual_revenue": 672000,
    "params": {
      "pro_labore_ratio": 0.28,
      "dependents": 0,
      "deduction_mode": "simplified"
    }
  }
}
```

Response:
```json
{
  "version": "0.1",
  "id": "req-1",
  "ok": true,
  "result": {
    "line_items": [
      { "label": "DAS",  "amount": 6090.00 },
      { "label": "INSS", "amount": 897.32  },
      { "label": "IRPF", "amount": 2779.40 }
    ]
  }
}
```

## Data files

All tax constants are in `data/simples_2026.json`. Every constant carries:
- `validFrom` — effective date
- `source` — legal reference (Resolução CGSN, Lei, Portaria)
- `notes` — caveats and approximations

## Build & run

```bash
go build -o tax-br-pj .
echo '{"version":"0.1","id":"1","capability":"tax_calculation","method":"CalculateTax","params":{"gross_amount_base":10000,"annual_revenue":120000}}' | ./tax-br-pj
```

## ⚠️ What is NOT modelled (known limitations)

This plugin is a simplified tool for financial projection purposes. The following are explicitly **out of scope**:

- **ISS (Imposto sobre Serviços)** — municipal tax, rates vary by city and service type
- **Empresas com menos de 12 meses** — fatorR calculation requires 12-month history; not supported
- **Distribuição de lucros** — profits distributed to partners are not taxed here; IRPF on lucros is out of scope
- **Pró-labore zero** — if pró-labore is R$0 there is no INSS/IRPF; this is a legal grey area and not validated
- **Regime switching** — if a company switches from Simples to Lucro Presumido mid-year, this plugin does not handle the transition
- **Parcelamentos e débitos anteriores** — past debts, REFIS, or installment plans are not considered
- **INSS deductibility from IRPF** — some scenarios allow INSS to reduce the IRPF base; not implemented
- **Interest on late DAS** — assumes payments are on time
- **Anexo IV companies** — construction, cleaning, and related services use a different model
- **Simples Nacional exclusion rules** — the plugin does not validate CNAE codes or other eligibility rules

**This tool is for financial projection only. Consult a contador (accountant) for official tax filings.**
