# Uyuni Spec Refinements

This document addresses conceptual issues and edge cases in the v0.1 spec.

## 1. Purchases vs Cashflows - Conceptual Model

### The Problem

Initially, we treated purchases as simple one-time expenses. But this breaks down when you consider:
- Installment payments (parcelado)
- Down payments + financing
- Different payment methods for the same purchase

**Key insight**: A purchase is a **contract/acquisition**, not a cashflow. It **generates** cashflow(s).

### The Solution

Separate the concepts:

```yaml
purchases:
  laptop:
    cost: 3000              # Total cost of the acquisition
    priority: 0

    payment:                # How you're paying for it
      method: "installments"
      installments: 12
      down_payment: 500     # Optional
      interest_rate: 0.0    # Optional (0 = no interest)
      starts: "2025-10"     # When first payment occurs
```

This generates cashflows:
- Month 0: -500 (down payment)
- Months 1-12: -208.33 each (installments)

### Terminology

| Term | Meaning |
|------|---------|
| **Purchase** | The thing you're acquiring (laptop, car, etc.) |
| **Payment** | How you're paying for it (cash, installments, financing) |
| **Cashflow** | Individual money movement (each installment payment) |

### Payment Methods (MVP)

For v0.1, support these payment methods:

1. **`cash`** - Pay full amount at once
   ```yaml
   payment:
     method: "cash"
     month: "2025-10"  # When you pay
   ```

2. **`installments`** - Equal payments over time
   ```yaml
   payment:
     method: "installments"
     installments: 12
     down_payment: 0      # Optional
     interest_rate: 0.0   # Simple interest (optional)
     starts: "2025-10"
   ```

### Payment Methods (Future - Phase 2+)

Advanced financing methods (post-MVP):

3. **`financing_price`** - PRICE table (constant payment, decreasing principal)
4. **`financing_sac`** - SAC table (decreasing payment, constant principal)
5. **`custom`** - Explicit payment schedule

```yaml
# Future example
payment:
  method: "financing_price"
  principal: 30000
  down_payment: 5000
  interest_rate: 0.08  # 8% annual
  term_months: 24
```

---

## 2. Non-Integer and Irregular Schedules

### The Problem

Current spec only supports:
- Monthly (every 1 month)
- Yearly (every 12 months)
- Every N months (every 3 months)

But real life has:
- **Days-based**: Cat food every 45 days
- **Irregular**: Quarterly bill that shifts (Jan, Apr, Jul, Oct)
- **One-off dates**: Specific payment dates

### The Solution

Extend frequency types:

```yaml
schedule:
  kind: "recurring"

  # Option 1: Month-based (existing)
  frequency:
    unit: "month"
    every: 3

  # Option 2: Day-based (NEW)
  frequency:
    unit: "day"
    every: 45

  # Option 3: Explicit months (NEW - for irregular)
  months: [1, 4, 7, 10]  # Jan, Apr, Jul, Oct

  # Option 4: Explicit dates (NEW - for one-offs)
  dates:
    - "2025-03-15"
    - "2025-06-15"
    - "2025-09-15"
```

### For MVP

Support:
- ✅ Month-based (`unit: "month"`, `every: N`)
- ✅ Day-based (`unit: "day"`, `every: N`)
- ❌ Explicit months (Phase 2)
- ❌ Explicit dates (Phase 2)

### Implementation Note

For day-based frequencies:
- Convert to "occurs every X days from start_month"
- More complex to simulate (need day-level tracking)
- Consider if the complexity is worth it for MVP

**Alternative for MVP**: Just use month approximations
- 45 days ≈ 1.5 months → every 2 months is close enough
- Keep it simple, refine later

---

## 3. Variable/Unknown Amounts

### The Problem

Some expenses have **known frequency** but **unknown amount**:
- Electricity bills (monthly, but varies by usage)
- Water bills
- Credit card bills
- Variable income (freelance)

Current spec requires fixed `cost` or `amount`.

### The Solution

Support **estimated amounts** with actual tracking:

```yaml
expenses:
  electricity:
    amount:
      estimated: 200      # Best guess for planning
      actual: null        # Filled in after the fact (future feature)
      mode: "variable"    # Indicates this varies

    schedule:
      kind: "recurring"
      frequency:
        unit: "month"
        every: 1
```

### For MVP

Support:
- ✅ Fixed amounts (current behavior)
- ✅ Estimated amounts (treat as fixed for projection)
- ❌ Actual tracking (Phase 2 - requires transaction import)
- ❌ Historical averaging (Phase 2)

### Shorthand for MVP

```yaml
expenses:
  electricity:
    cost: 200             # Assume fixed/estimated
    # optional flag:
    variable: true        # Metadata only, doesn't affect calculation
```

Later, this becomes:
```yaml
amount:
  estimated: 200
  variance: 50           # ±50 for sensitivity analysis
  historical_avg: 185    # From past data
```

---

## 4. Frequency Specification - Complete Grammar

### Proposed Unified Grammar

```yaml
schedule:
  kind: "recurring" | "once" | "installments"

  # For kind="recurring" or "installments"
  frequency:
    # Simple: every N units
    unit: "day" | "week" | "month" | "year"
    every: <int>  # default: 1

    # OR: Specific pattern (future)
    pattern: "monthly" | "quarterly" | "semiannually" | "annually"

    # OR: Explicit schedule (future)
    on_months: [1, 4, 7, 10]     # Specific months (1-12)
    on_days: [1, 15]             # Specific days of month
    on_dates: ["2025-03-15", ...]  # Explicit dates

  start_month: "YYYY-MM"
  end_month: "YYYY-MM"          # Optional
  count: <int>                  # For installments

  triggered_by:
    event: "<event_id>"
    offset_months: <int>
```

### MVP Support Matrix

| Feature | MVP (v0.1) | Future |
|---------|------------|--------|
| `unit: "month"` | ✅ | ✅ |
| `unit: "year"` | ✅ | ✅ |
| `unit: "day"` | ⚠️ Maybe | ✅ |
| `unit: "week"` | ❌ | ✅ |
| `pattern` | ❌ | ✅ |
| `on_months` | ❌ | ✅ |
| `on_dates` | ❌ | ✅ |
| Event triggers | ✅ | ✅ |

---

## 5. Updated Schema Snippets

### Purchase with Payment

```yaml
purchases:
  laptop:
    label: "Work Laptop"
    total_cost: 3000         # Total acquisition cost
    priority: 0

    # Payment specification
    payment:
      method: "installments"   # "cash" | "installments"
      down_payment: 500        # Optional
      installments: 12         # For method="installments"
      interest_rate: 0.05      # Optional, annual rate
      starts: "2025-10"        # When payments start

    meta:
      category: ["tech", "work"]
      link: "https://example.com/laptop"
```

### Expense with Variable Amount

```yaml
expenses:
  electricity:
    label: "Electricity Bill"
    cost: 200                 # Estimated/average amount
    variable: true            # Metadata: this amount varies

    schedule:
      kind: "recurring"
      frequency:
        unit: "month"
        every: 1
```

### Day-Based Frequency

```yaml
expenses:
  pet:
    cat_food:
      label: "Dry Cat Food"
      cost: 120

      schedule:
        kind: "recurring"
        frequency:
          unit: "day"        # Day-based frequency
          every: 45          # Every 45 days
        start_month: "2025-09"
```

---

## 6. Domain Model Impact

### Purchase Domain Model

```go
// Purchase represents an acquisition/contract
type Purchase struct {
    ID            string
    Label         string
    TotalCost     float64
    Priority      int

    // Payment specification
    Payment       PaymentSpec

    // Metadata
    CategoryPath  []string
    Metadata      map[string]interface{}
}

// PaymentSpec describes how a purchase is paid for
type PaymentSpec struct {
    Method        PaymentMethod  // Cash, Installments, etc.
    DownPayment   float64
    Installments  int            // For installment payments
    InterestRate  float64        // Annual rate
    StartMonth    time.Time
}

type PaymentMethod string

const (
    PaymentMethodCash         PaymentMethod = "cash"
    PaymentMethodInstallments PaymentMethod = "installments"
    // Future:
    // PaymentMethodPRICE        PaymentMethod = "financing_price"
    // PaymentMethodSAC          PaymentMethod = "financing_sac"
)
```

### Cashflow Generation

When compiling a purchase, generate cashflows:

```go
func (c *Compiler) compilePurchase(p *config.Purchase) ([]*Cashflow, error) {
    switch p.Payment.Method {
    case "cash":
        // Generate single cashflow
        return []*Cashflow{{
            Amount: -p.TotalCost,
            Month:  p.Payment.StartMonth,
            Kind:   CashflowKindPurchase,
        }}, nil

    case "installments":
        // Generate cashflow series
        cashflows := []*Cashflow{}

        // Down payment
        if p.Payment.DownPayment > 0 {
            cashflows = append(cashflows, &Cashflow{
                Amount: -p.Payment.DownPayment,
                Month:  p.Payment.StartMonth,
                Kind:   CashflowKindPurchase,
            })
        }

        // Monthly installments
        remaining := p.TotalCost - p.Payment.DownPayment
        monthly := calculateInstallment(remaining, p.Payment.Installments, p.Payment.InterestRate)

        for i := 0; i < p.Payment.Installments; i++ {
            cashflows = append(cashflows, &Cashflow{
                Amount: -monthly,
                Month:  p.Payment.StartMonth.AddMonths(i + 1),
                Kind:   CashflowKindPurchase,
            })
        }

        return cashflows, nil
    }
}
```

---

## 7. Recommendations for MVP

### ✅ Include in v0.1

1. **Purchases with payment methods**
   - Cash payment (immediate full payment)
   - Simple installments (no interest)

2. **Variable amount metadata**
   - `variable: true` flag for documentation
   - Treat as fixed amount for projection

3. **Day-based frequency**
   - Only if implementation is straightforward
   - Otherwise, defer to Phase 2

### ⚠️ Defer to Phase 2

1. **Interest calculations**
   - Simple interest
   - Compound interest
   - PRICE/SAC amortization

2. **Down payments**
   - Can be simulated with interest_rate: 0

3. **Complex schedules**
   - Explicit months/dates
   - Pattern-based (quarterly, etc.)

4. **Actual amount tracking**
   - Historical data
   - Variance analysis

### ❌ Definitely Phase 3+

1. **Custom amortization tables**
2. **Transaction import/reconciliation**
3. **Multi-currency purchases** (different from account currency)
4. **Conditional purchases** (buy X if condition Y)

---

## 8. Spec Version Tracking

| Feature | v0.1 (MVP) | v0.2 | v1.0 |
|---------|------------|------|------|
| Cash purchases | ✅ | ✅ | ✅ |
| Installments (no interest) | ✅ | ✅ | ✅ |
| Installments (with interest) | ❌ | ✅ | ✅ |
| Down payments | ⚠️ | ✅ | ✅ |
| PRICE/SAC financing | ❌ | ❌ | ✅ |
| Variable amounts (metadata) | ✅ | ✅ | ✅ |
| Variable amounts (tracking) | ❌ | ✅ | ✅ |
| Day-based frequency | ⚠️ | ✅ | ✅ |
| Week-based frequency | ❌ | ✅ | ✅ |
| Explicit schedules | ❌ | ❌ | ✅ |

---

## Historical Next Steps

This section is retained as design history. Several items have since moved into `internal/config/schema.go`, `internal/domain/model.go`, and the example configs.

1. Keep the example configs aligned with the supported YAML surface.
2. Keep `internal/config/schema.go` and `internal/domain/model.go` aligned as payment features evolve.
3. Document durable architecture decisions in ADRs or `docs/ARCHITECTURE.md`.

---

**Questions for consideration:**

1. Should we support day-based frequency in MVP? Or is "close enough with months" acceptable?
2. Do we need down payments in MVP, or can we simulate with 0% interest installments?
3. Should `variable: true` be in MVP just as documentation, or wait until we can properly handle it?

Let me know your thoughts on these tradeoffs!
