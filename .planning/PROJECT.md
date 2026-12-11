# monerium-sdk (Go)

## What This Is

A public, idiomatic Go SDK for the Monerium v2 API, published as `github.com/massigerardi/monerium-sdk`. It lets a Go backend acting as a Monerium partner (OAuth2 `client_credentials`, whitelabel) do everything the API offers: profiles, linked addresses, IBANs, orders (issue and redeem), balances, tokens and webhooks. It also gives callers helpers to build signature messages and to receive webhooks safely. Ambulando's backend is the first consumer, and the module is open-source for anyone else who needs Monerium in Go.

## Core Value

A Go backend can authenticate with client credentials and move money end to end through Monerium: link an address, get an IBAN, place and track orders. Every request and response is correctly typed, and it works against both sandbox and production.

## Requirements

### Validated

(None yet — ship to validate)

### Active

- [ ] Client construction with functional options: environment (sandbox `api.monerium.dev` / production `api.monerium.app`), custom `*http.Client`, base URL override, user agent
- [ ] OAuth2 `client_credentials` auth with automatic token caching and refresh (via `golang.org/x/oauth2`)
- [ ] Pluggable token source so callers can supply tokens obtained elsewhere
- [ ] Full Monerium v2 API coverage: profiles, addresses, IBANs, orders, balances, tokens, signatures, webhook subscriptions, plus any other v2 resources found during research
- [ ] Typed request/response models with correct JSON mapping and v2 versioned `Accept` headers
- [ ] Typed API errors (status, code, message, validation details) that callers can inspect with `errors.As`
- [ ] Pagination helpers for list endpoints
- [ ] `context.Context` on every call
- [ ] Signature message builders for linking addresses and placing redeem orders (the library builds the exact message; the caller signs)
- [ ] Webhook receiving: signature verification, typed event parsing, and an `http.Handler` helper
- [ ] Unit tests for every endpoint using `httptest`, with no network in CI
- [ ] Opt-in sandbox integration tests (env var / build tag gated)
- [ ] Runnable examples (`examples/`) and godoc `Example` functions
- [ ] Public-module polish: README, godoc, CI (test, vet, lint), semver tags

### Out of Scope

- Authorization-code + PKCE flow (users connect their own Monerium accounts) — not needed by our backend in v1; the pluggable token source covers it for now, and a built-in flow is deferred to v2
- Signing inside the SDK (private keys, go-ethereum dependency) — keeps the core dependency-free and keys out of the library; callers sign the message we build
- Frontend/browser SDK concerns — the official JS SDK covers that
- WebSocket order streams — webhooks are the v2 push mechanism

## Context

- Monerium is a licensed EMI that issues e-money tokens (EURe, GBPe, USDe, ISKe) on several chains and links them to IBANs. There is an official JS/TS SDK (`@monerium/sdk`) but no official Go SDK; it is the reference for API parity.
- Environments: sandbox (`api.monerium.dev`) for development and integration tests, and production (`api.monerium.app`).
- First consumer: Ambulando's backend, acting as a partner with client credentials.
- Repo is greenfield: only a LICENSE and an initial commit.

## Constraints

- **Language**: Go, targeting the two latest Go releases — standard for public modules
- **Dependencies**: stdlib plus `golang.org/x/oauth2` only — a small dependency footprint for a public library
- **Module path**: `github.com/massigerardi/monerium-sdk`
- **Build process**: each roadmap phase is built through the `/factory` skill (`/factory from-gsd <phase>`: spec → build → review → approve), not `/gsd-execute-phase`
- **Code style**: files under 300 lines, small single-purpose functions, explicit error handling (user's global conventions)
- **Security**: never log tokens or client secrets; verify webhook signatures in constant time

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Build phases with the `/factory` skill | The user wants the spec → build → review → approve loop with its review lenses | — Pending |
| Only `client_credentials` built in for v1 | It's the only flow our backend uses; a pluggable token source keeps other flows possible | — Pending |
| Caller signs; the SDK only builds messages | No go-ethereum dependency, and keys stay out of the library | — Pending |
| Allow `golang.org/x/oauth2` | Proven token caching and refresh instead of a hand-rolled version | — Pending |
| Webhooks: CRUD, verification and typed events | Receiving webhooks safely is where integrations most often go wrong | — Pending |
| Public OSS module | Fills the gap left by the lack of an official Go SDK | — Pending |

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd-transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd-complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---
*Last updated: 2026-12-11 after initialization*
