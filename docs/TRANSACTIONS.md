# YAMLANG Transaction History

This document defines the transaction log format for tracking actual financial movements.

## Purpose

The projection engine works with **planned/projected** cashflows. But to truly understand your finances, you need to track **actual** transactions:

- What you actually spent vs what you planned
- Reconciliation with bank statements
- Historical patterns to improve future estimates
- Budget vs actual analysis

## Separation of Concerns

```
┌─────────────────┐         ┌──────────────────┐
│  config.yaml    │         │ transactions.log │
│  (THE PLAN)     │         │  (THE REALITY)   │
├─────────────────┤         ├──────────────────┤
│ - Projected     │         │ - Actual money   │
│   income        │         │   movements      │
│ - Planned       │    vs   │ - Real expenses  │
│   expenses      │         │ - Receipts       │
│ - Purchase      │         │ - Bank imports   │
│   priorities    │         │                  │
└─────────────────┘         └──────────────────┘
         │                           │
         └───────────┬───────────────┘
                     ▼
          ┌──────────────────┐
          │  Comparison/     │
          │  Reconciliation  │
          └──────────────────┘
```

## Transaction Log Format

### Option 1: YAML (Human-Readable)

```yaml
# transactions.yaml
version: "0.1"

transactions:
  - id: "txn-001"
    date: "2025-09-05"
    from: "checking"              # Account money left
    to: "expenses.groceries"      # Where it went (category path)
    amount: 127.32
    currency: "BRL"

    # Optional: Link to config
    linked_to:
      type: "expense"             # expense | income | purchase
      path: "expenses.groceries.basic_food"

    # Optional: Metadata
    description: "Supermarket - Weekly shopping"
    receipt_url: "https://storage/receipts/2025-09-05.pdf"
    tags: ["food", "essential"]

  - id: "txn-002"
    date: "2025-09-01"
    from: "external"              # Special: money from outside
    to: "checking"
    amount: 5000.00
    currency: "BRL"
    linked_to:
      type: "income"
      path: "income.salary"
    description: "Monthly salary"

  - id: "txn-003"
    date: "2025-09-10"
    from: "checking"
    to: "purchases.laptop"        # Link to purchase
    amount: 500.00                # Down payment
    currency: "BRL"
    linked_to:
      type: "purchase"
      path: "purchases.tech.work_essentials.laptop"
      installment: 0              # 0 = down payment, 1-12 = installment number
    description: "Laptop down payment"
```

### Option 2: CSV (Machine-Readable)

```csv
id,date,from,to,amount,currency,type,config_path,installment,description
txn-001,2025-09-05,checking,expenses.groceries,127.32,BRL,expense,expenses.groceries.basic_food,,Supermarket
txn-002,2025-09-01,external,checking,5000.00,BRL,income,income.salary,,Monthly salary
txn-003,2025-09-10,checking,purchases.laptop,500.00,BRL,purchase,purchases.tech.laptop,0,Laptop down payment
```

### Option 3: Plain Text Log (Minimal)

```
# transactions.log
2025-09-05 checking -> expenses.groceries 127.32 BRL # Supermarket
2025-09-01 external -> checking 5000.00 BRL # Salary
2025-09-10 checking -> purchases.laptop 500.00 BRL # Laptop down payment (0/12)
```

## Recommended: YAML for MVP

**Why YAML:**

- ✅ Human-readable and editable
- ✅ Supports rich metadata
- ✅ Consistent with config format
- ✅ Easy to extend later
- ✅ Comments and structure
- ⚠️ Slightly larger file size (but who cares)

**CSV is better for:**

- Import/export to spreadsheets
- Large volume (1000s of transactions)
- Machine processing

**Recommendation**: Use YAML for MVP, provide CSV export later.

## Schema Definition

```yaml
# Full transaction schema
transaction:
  id: <string>                    # Unique identifier (auto-generated or manual)
  date: "YYYY-MM-DD"              # Transaction date

  # Money flow
  from: <account_id | "external"> # Source (account or "external" for income)
  to: <account_id | category_path> # Destination (account or expense/purchase path)
  amount: <number>                # Positive number (direction implied by from/to)
  currency: <string>              # ISO 4217 code

  # Optional: Link to config
  linked_to:
    type: "income" | "expense" | "purchase" | "transfer" | "unplanned"
    path: <dotted.path>           # Path in config.yaml
    installment: <int>            # For purchases: 0=down, 1-N=installment

  # Optional: Metadata
  description: <string>
  receipt_url: <url>
  tags: [<string>, ...]
  notes: <string>

  # Optional: Reconciliation
  reconciled: <bool>              # Has this been checked against projection?
  bank_statement_id: <string>     # ID from bank import
```

## Special Account Names

| Name | Meaning |
|------|---------|
| `external` | Money from outside the system (income source) |
| `void` | Money disappearing (fees, losses) |
| Account IDs | Must match `accounts.<id>` in config |

## Category Paths

Transaction destinations can be:

- Account ID: `checking`, `savings`, `emergency`
- Expense path: `expenses.groceries.basic_food`
- Purchase path: `purchases.tech.laptop`
- Special: `untracked` (for uncategorized)

## Transaction ID Format

**Format**: `YY-MM-DD-SEQ-LABEL`

Examples:

- `25-09-01-001-salary` - Sept 1, 2025, first transaction, salary
- `25-09-05-002-groceries` - Sept 5, 2025, second transaction, groceries
- `25-12-31-150-emergency` - Dec 31, 2025, 150th transaction, emergency

Benefits:

- ✅ Chronologically sortable
- ✅ Globally unique (across all files)
- ✅ Works in single file or split files
- ✅ Self-documenting
- ✅ Sequential number prevents collisions on same day

**Label**: Short hint (no spaces, lowercase), e.g.:

- `salary`, `groceries`, `rent`, `laptop`, `emergency`
- Just for human readability, not parsed

## Example: Full Month

```yaml
# september-2025.yaml (or in all-transactions.yaml)
version: "0.1"

transactions:
  # Income
  - id: "25-09-01-001-salary"
    date: "2025-09-01"
    from: "external"
    to: "checking"
    amount: 5000.00
    linked_to:
      type: "income"
      path: "income.salary"
    description: "September salary"

  # Recurring expenses
  - id: "25-09-05-002-groceries"
    date: "2025-09-05"
    from: "checking"
    to: "expenses.groceries"
    amount: 412.50
    linked_to:
      type: "expense"
      path: "expenses.groceries.basic_food"
    description: "Weekly groceries"
    tags: ["essential", "food"]

  - id: "25-09-10-003-medicine"
    date: "2025-09-10"
    from: "checking"
    to: "expenses.health.medicine"
    amount: 303.50
    linked_to:
      type: "expense"
      path: "expenses.health.medicine.medication_a"
    description: "Pharmacy - monthly meds"

  # Purchase down payment
  - id: "25-09-15-004-laptop-down"
    date: "2025-09-15"
    from: "checking"
    to: "purchases.laptop"
    amount: 500.00
    linked_to:
      type: "purchase"
      path: "purchases.tech.work_essentials.laptop"
      installment: 0
    description: "Laptop down payment"
    receipt_url: "https://store.example.com/receipt/12345"

  # Unplanned expense
  - id: "25-09-20-005-tire"
    date: "2025-09-20"
    from: "checking"
    to: "expenses.vehicle"
    amount: 450.00
    linked_to:
      type: "unplanned"
    description: "Emergency tire replacement"
    notes: "Not in budget - unexpected expense"
    tags: ["emergency", "vehicle"]
```

## Integration with Engine

### Phase 1: Manual Entry (MVP)

1. User manually records transactions in YAML
2. Engine can optionally load transaction log
3. Compare actual vs projected
4. Show variance report

```bash
yamlang-cli compare config.yaml transactions.yaml
```

### Phase 2: Import

- Import from CSV (bank exports)
- Auto-categorize based on patterns
- Suggest config links

### Phase 3: Live Sync

- Connect to bank APIs
- Auto-import transactions
- Real-time budget tracking

## File Organization

### Option A: Split by Month (Organized)

```
my-finances/
├── config.yaml              # The plan
├── transactions/            # The reality
│   └── 2025/
│       ├── 01-january.yaml
│       ├── 02-february.yaml
│       └── 09-september.yaml
└── receipts/               # Supporting documents
    └── 2025-09-05-grocery.pdf
```

### Option B: Single File (Simpler for Testing)

```
my-finances/
├── config.yaml              # The plan
├── transactions.yaml        # All transactions in one file
└── receipts/
    └── 2025-09-05-grocery.pdf
```

**Recommendation**: Start with single file for MVP/testing, split later when it gets unwieldy.

**Future**: Add `yamlang-cli tx split` command to auto-split by month.

## MVP Implementation Plan

### v0.1 - Basic Support

- [ ] Define transaction schema (YAML)
- [ ] Create transaction loader (`internal/transactions/`)
- [ ] Simple comparison: projected vs actual per month
- [ ] Show variance report (CLI output)

### v0.2 - Better Integration

- [ ] Auto-suggest category from description
- [ ] CSV import/export
- [ ] Reconciliation marking
- [ ] Summary statistics

### v1.0 - Full Features

- [ ] Bank statement import
- [ ] Pattern learning
- [ ] Budget alerts
- [ ] Historical analysis

## Transaction Types

| Type | From | To | Example |
|------|------|-----|---------|
| **Income** | `external` | Account | Salary arriving |
| **Expense** | Account | Category path | Buying groceries |
| **Purchase** | Account | Purchase path | Down payment on laptop |
| **Transfer** | Account | Account | Moving money between accounts |
| **Unplanned** | Account | Category/void | Emergency expense |

## Validation Rules

1. **Amount**: Must be positive (direction from from→to)
2. **Date**: Must be valid YYYY-MM-DD
3. **Accounts**: Must exist in config or be "external"/"void"
4. **Paths**: If linked_to, path must exist in config
5. **Currency**: Must match account currency (or config.base_currency)

## Example CLI Commands

```bash
# Add transaction manually
yamlang-cli tx add \
  --date 2025-09-15 \
  --from checking \
  --to expenses.groceries \
  --amount 127.32 \
  --description "Supermarket"

# Import from CSV
yamlang-cli tx import bank-export.csv

# Compare with projection
yamlang-cli compare config.yaml transactions/2025/09-september.yaml

# Show month summary
yamlang-cli tx summary --month 2025-09
```

## Domain Model (Preview)

```go
package transactions

import "time"

// Transaction represents an actual money movement
type Transaction struct {
    ID          string
    Date        time.Time
    From        string  // Account ID or "external"
    To          string  // Account ID or category path
    Amount      float64
    Currency    string

    // Optional linking
    LinkedTo    *TransactionLink

    // Metadata
    Description string
    ReceiptURL  string
    Tags        []string
    Notes       string

    // Reconciliation
    Reconciled       bool
    BankStatementID  string
}

// TransactionLink connects transaction to config
type TransactionLink struct {
    Type        TransactionType
    ConfigPath  string
    Installment int  // For purchases
}

type TransactionType string

const (
    TransactionTypeIncome     TransactionType = "income"
    TransactionTypeExpense    TransactionType = "expense"
    TransactionTypePurchase   TransactionType = "purchase"
    TransactionTypeTransfer   TransactionType = "transfer"
    TransactionTypeUnplanned  TransactionType = "unplanned"
)
```

## Next Steps

1. **For now**: Just document the format (✅ done)
2. **MVP**: Add transaction loader and basic comparison
3. **Later**: CSV import, bank sync, auto-categorization

---

## Schema Evolution & Migration

### The Problem

When you refactor your config structure, old transactions may reference paths that no longer exist:

```yaml
# Old config (Jan 2025)
expenses:
  pet:
    cat_food:
      cost: 120

# Old transaction
- id: "25-01-15-001-cat-food"
  linked_to:
    path: "expenses.pet.cat_food"  # This path existed then

# New config (Mar 2025) - refactored!
expenses:
  pet:
    dry_food:
      cost: 120
    wet_food:
      cost: 85
```

### Solution: Migration File

Define path changes in a migration file:

```yaml
# migrations.yaml
version: "0.1"

migrations:
  - id: "migration-001"
    date: "2025-03-01"
    type: "rename"
    from: "expenses.pet.cat_food"
    to: "expenses.pet.dry_food"
    note: "Split cat food into dry/wet categories"

  - id: "migration-002"
    date: "2025-06-01"
    type: "split"
    from: "expenses.groceries"
    to:
      - path: "expenses.groceries.basic_food"
        ratio: 0.7  # 70% of old amount
      - path: "expenses.groceries.snacks"
        ratio: 0.3  # 30% of old amount
    note: "Separate basic food from snacks for better tracking"
```

### MVP Approach

**For v0.1**: Ignore migration entirely

- Old paths are just strings - no validation
- Comparison shows "unmatched" for legacy paths
- User can manually update transaction files if desired

**For v0.2+**: Add migration support

- Engine applies migrations when loading transactions
- Normalizes historical data to current schema
- Enables accurate long-term analysis

**Key principle**: Transactions are **immutable historical facts**. Paths are just metadata/tags.
