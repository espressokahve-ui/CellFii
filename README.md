# CellFi — Cellular Finance

**A closed-supply, cellular capital protocol backed by real-world assets.**
Patent-pending (PCT + TÜRKPATENT).

CellFi rethinks the two things most crypto systems get wrong:

- **Pooled risk.** In typical DeFi everyone shares one liquidity pool, so one exploit or bad position cascades to all users. In CellFi, capital lives in **isolated cells** — independent risk and processing domains. A failure in one cell cannot cascade to the rest.
- **Inflating supply.** Most token models mint and burn, eroding value over time. CellFi runs a **closed supply**: a fixed total, enforced as a **machine-verified conservation invariant on every transaction**. Nothing is ever minted or burned — supply is only re-allocated between predefined pools.

Participants enter through multi-layer, behavior-scored admission (not open pools) and hold NAV-linked participation rights, tradable on a secondary marketplace. Because cells are backed by real investment-fund returns, total participant claims can never exceed total real assets (a solvency invariant). A per-cell **Shield reserve** absorbs sell-pressure shocks so no token is ever burned.

---

## See it live (no install)

- **Full ecosystem simulator** (click-driven): four RWA-fund cells, primary raise, "closed for new inquiry", new entrants buying shares from main holders, NAV appreciation, Solo⁺ marketplace, and the Shield anti-burn intervention.
  → https://espressokahve-ui.github.io/CellFi/demo/cellfi_ecosystem.html
- **Guided reel** (auto-play, ~2 min): investor admission via L-Score, the primary order queue that waits for cell capacity, then secondary trading and value realization.
  → https://espressokahve-ui.github.io/CellFi/demo/cellfi_demo.html

Or open either file in `demo/` directly in a browser.

## Run the reference engine (≈30 seconds)

Requires Go 1.22+ — nothing else.

```bash
cd app
go run .          # -> http://localhost:8080
```

Run the tests, including a 200,000-operation fuzz that proves conservation can never break:

```bash
go test ./engine/... -v
```

## What's in this repo

```
app/     Runnable reference implementation of the closed-supply engine
         (Go, standard library only): JSON API + a live web console.
chain/   The same engine as a Cosmos SDK v0.50 module (x/closedsupply),
         with the conservation invariant wired to the crisis module.
demo/    Two self-contained, in-browser demos (see links above).
```

## What is actually guaranteed here

- **Conservation of supply.** `Σ pools + Σ reserved + Σ allocated = TOTAL`, checked after every operation; a rejected operation changes nothing. Proven under 200k fuzzed operations.
- **Local rights are derived, not supply.** A Solo⁺ participation right is a separate per-cell record derived from a cell allocation; its count never affects total supply.
- **Tamper-evident history.** Every transition is recorded in an append-only, SHA-256 hash-chained event log. Altering any past event breaks every later hash.
- **On a real chain, these become protocol-level guarantees.** In `chain/`, the same invariant is registered with the Cosmos SDK **crisis module** — if conservation is ever violated, the chain halts.

## Status

Patent-pending — **PCT + TÜRKPATENT** (130+ claims) covering the cellular architecture, closed-supply allocation, behavioral admission scoring, the Shield/stability mechanism, and cryptographic event chaining. This repository is a **working engine and reference implementation**, not a live mainnet. Next: public testnet, secondary-market + stability-reserve layer, and a third-party security audit.

## Contact

Cem Birtürk Avşar · [email] · [X / LinkedIn]

---

© CellFi. All rights reserved. Patent pending. See `LICENSE`.
