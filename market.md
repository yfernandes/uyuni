Marketability: Low as a standalone product

  The personal finance projection space is crowded — YNAB, Monarch, Lunch Money,
  ProjectionLab, etc. They have UIs, bank integrations, and network effects. A YAML-based
  CLI tool appeals to a very narrow niche: developers who want deterministic,
  config-as-code financial planning. That's real but small.

  Where there might be money:

- Open-source with a paid SaaS layer (web UI, bank sync, collaboration) — but then
  you're competing with funded startups
- Embedding the engine as a library (pkg/yamlang/) in other fintech tools — more
  realistic but requires distribution
- Content/consulting around the "finances as code" concept — blog posts, YouTube, a book

  Realistically, this is a great portfolio piece and personal tool, not a business.

  Novelty: Low-to-moderate

  The "YAML config → deterministic projection" angle is a known pattern
  (infrastructure-as-code applied to finance). Tools like hledger, beancount, and
  ledger-cli occupy the plaintext-finance space already, though they focus on accounting
  rather than forward projection. The projection + purchase scheduling + priority system
  is a somewhat fresh combo, but not something that would make someone say "I couldn't
  have thought of this."

  The plugin system (JSON-RPC over stdin/stdout) is a well-known pattern from
  LSP/Terraform/etc.

  Architecture: Genuinely good

  This is the strongest part of the project. Honestly:

- Clean layer separation — config → domain → engine → presentation is textbook and
  correctly executed
- Pure engine with zero I/O — this is the right call and most hobby projects don't get
  this right
- Dependency inversion via interfaces for plugins/FX
- Tree flattening + priority resolution — well thought out domain modeling
- Deterministic by design — not bolted on, it's structural

  Criticisms: the TUI is large relative to the core (~80 files vs ~20 for
  engine+domain+config), and the worktree/parallel-agent workflow left some mess. But the
  core is solid — it reads like someone who understands software design, not just someone
  hacking features together.

  Bottom line: The architecture would impress in an interview or code review. The product
  idea is a good personal tool but unlikely to make money without a significant pivot
  toward a broader audience.
