# Milestones

## v0.1.0 Monerium v2 SDK (Shipped: 2026-12-13)

**Phases completed:** 5 phases, built as 51 factory jobs (no GSD plans); 45/45 requirements; every phase re-verified at 48a75e1 (all passed)
**Closeout:** verified_closeout. Known verification overrides: 1 (Phase 5 Truth 4, "published as v0.1.0": tagged after the sandbox pass, then retracted; accepted by the owner)
**Timeline:** 2026-12-11 → 2026-12-13, 315 commits; about 6,200 lines of Go library code and 12,100 lines of tests
**Release:** tag `v0.1.0` (667f9d4) was created at the earlier release, and `v0.1.0`/`v0.1.1` are retracted (not production-tested). No new tag was made at milestone close. The first real release will be `v0.1.2` or later.

**Delivered:** A typed, stdlib-plus-oauth2 Go SDK covering the Monerium v2 API, proven end to end against the live sandbox.

**Key accomplishments:**
- Client foundation: required environment, partner `client_credentials` and per-user auth-code + PKCE with caller-persisted refresh, typed `*APIError`, `Amount`/open enums, no POST retries
- Profiles, addresses (fixed link message), IBANs, balances, tokens and pending signatures with typed outcomes
- Orders: redeem and cross-chain message builders whose signed text equals the body, and `PlaceOrder` with a client id returned on every path; the sandbox confirmed Monerium honours that id
- Webhooks: constant-time Standard Webhooks verification, typed events, drop-in `http.Handler`, opt-in dedup and tolerance; verified against a real sandbox delivery
- Live sandbox suite (6/6), `moneriumtest` fake server, runnable examples, godoc Examples, and CI on Go 1.26/1.27 with lint and govulncheck
- Sandbox findings fixed in job 051: repeat IBAN request answers 400 (now "not modified"), the address order filter returns nothing (docs say filter by profile), and a same-message order is refused as a duplicate

**Open at close (low severity):** unconfirmed sandbox checks on auth details, redeem timestamps, `AddOrderPayment` and webhook retries; low review/security findings in each phase's ledgers under `milestones/v0.1.0-phases/`; `moneriumtest` docs still describe "not modified" only as 304; `TestRedeemOrder` could fail on a capped profile order list.

---
