# ADR-0004: FXProvider as an Open Plugin Seam

**Status**: Accepted  
**Date**: 2026-05-14

## Context

Currency conversion is required when income or expenses are denominated in a foreign currency. The correct exchange rate depends on the month being projected and the user's situation — a Brazilian freelancer billing in USD needs live or historical BRL/USD rates; a user projecting in a single currency needs no FX at all.

Baking any specific exchange rate source into the core engine would make Uyuni less useful for international users and couple the engine to an external API.

## Decision

`engine.FXProvider` is a first-class interface seam. Any caller can inject any implementation. Two modes are supported out of the box via `plugins.NewFXProvider`:

1. **Static rates**: declared in `general.fx` in config (`fx: {USD: 5.73}`). No external call. Used when no FX plugin is registered.
2. **Plugin rates**: delegated to a subprocess plugin that advertises the `fx_rates` capability via JSON-RPC (e.g. `fx-awesomeapi`). Used when such a plugin is registered in config.

The dispatch lives in `plugins.FXProvider.GetRates` — plugin takes priority, static rates are the fallback. The engine never knows which mode is active.

Anyone can create an FX plugin by:
1. Writing a subprocess that speaks the Uyuni JSON-RPC protocol
2. Implementing the `fx_rates` capability with a `GetRates` method
3. Declaring it in the `plugins:` section of their config YAML

## Current Adapters

- `plugins/fx-awesomeapi` — fetches live and historical rates from economia.awesomeapi.com.br. Intended for BRL-based users. Requires no API key for public endpoints.
- `plugins/fx-static` — a minimal reference implementation for testing.

## Consequences

- Adding a new exchange rate source (ECB, Yahoo Finance, a corporate treasury API) requires writing a new plugin binary — no core changes.
- The engine's FX interface is deliberately minimal: `GetRates(ctx, base, symbols, atMonth)`. If a provider needs richer context in the future (e.g. intraday rates, bid/ask spread), the interface will need versioning.
- The CLI's `compare`, `variance`, and `safe-to-spend` commands currently bypass `pkg/uyuni` and assemble the engine inline. They pass `plugins.NewFXProvider(cfg.General.FX, nil)` — static rates only, no plugin support. This is a known gap; those commands should eventually route through `pkg/uyuni`.
