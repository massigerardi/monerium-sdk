# monerium-sdk (Go)

## What This Is

A public, idiomatic Go SDK for the Monerium v2 API, published as `github.com/massigerardi/monerium-sdk`. It lets a Go backend, acting as a Monerium partner (OAuth2 `client_credentials`) or on behalf of users who approved it through Monerium's authorization-code flow, do everything the API offers: profiles, linked addresses, IBANs, orders (issue and redeem), balances, tokens and webhooks. It also gives callers helpers to build signature messages and to receive webhooks safely. The first consumer is the blinx/Ambulando backend: users approve blinx to access their Monerium account and do their KYC inside that flow. The module is open-source for anyone else who needs Monerium in Go. Milestone v0.1.0 delivered the full API surface and proved it against Monerium's sandbox; the tagged `v0.1.0`/`v0.1.1` versions are retracted until the SDK is production-tested by Ambulando, so there is no installable release yet.

## Core Value

A Go backend can authenticate (as partner or on behalf of a user) and move money end to end through Monerium: link an address, get an IBAN, place and track orders. Every request and response is correctly typed, and it works against both sandbox and production.

## Requirements

### Validated

- ✓ Client construction `NewClient(env, opts...)`: the environment (sandbox `api.monerium.dev`, production `api.monerium.app`, or a custom base URL) is a required argument; options set the custom `*http.Client` and user agent — Phase 1
- ✓ OAuth2 `client_credentials` auth with automatic token caching and refresh (via `golang.org/x/oauth2`) — Phase 1
- ✓ OAuth2 authorization code + PKCE: authorize URL, code exchange, per-user clients that auto-refresh and report refreshed tokens for the caller to persist — Phase 1
- ✓ Pluggable token source so callers can supply tokens obtained elsewhere — Phase 1
- ✓ Typed API errors (status, code, message, validation details) that callers can inspect with `errors.As` — Phase 1
- ✓ Profiles: list, get, create, close, onboarding (KYC share, details, form, verifications), file upload and country list — Phase 2
- ✓ Addresses: link with Monerium's fixed ownership message, list and get; balances, tokens and pending signatures — Phase 2
- ✓ IBANs: request (created / pending / not modified), list, get and move — Phase 2
- ✓ Orders: redeem and cross-chain message builders (one value object for the signed text and the body), `PlaceOrder` with a client-generated id returned on every path and no POST retries, list/get orders, order payments, issue orders and adding payments — Phase 3
- ✓ Webhooks: subscription list/create/update with `NewWebhookSecret`; Standard Webhooks HMAC verification in constant time (`webhook.NewVerifier`) and `webhook.Sign` for tests; typed events (`webhook.Parse` with order, profile and IBAN accessors; unknown types tolerated); drop-in `webhook.Handler` (1 MiB limit, verify before parse, synchronous ack); opt-in dedup store and timestamp tolerance — Phase 4
- ✓ Full Monerium v2 coverage with typed models, v2 `Accept` headers, typed list filters (no pagination), `context.Context` on every call, `httptest` unit tests with no network in CI — v0.1.0
- ✓ Sandbox verification and release: opt-in live sandbox suite in a nested module (auth, address link, IBAN, signed redeem order, webhook delivery) passing against Monerium's sandbox; `moneriumtest` fake server; runnable examples and godoc Examples; README, godoc and CI (Go 1.26/1.27, golangci-lint, govulncheck). `v0.1.0` was tagged after the sandbox pass, then retracted with `v0.1.1` until production-tested — Phase 5

### Active

Next milestone (not yet defined; start with `/gsd-new-milestone`):

- [ ] Production adoption by the blinx/Ambulando backend, then the first real release (`v0.1.2` or later, keeping `retract [v0.1.0, v0.1.1]` in go.mod)
- [ ] Sandbox checks still unconfirmed: `/auth/token` header and auth-style needs, whether the `authorization_code`/`refresh_token` grants need `client_secret`, whether `/auth` still honours `address`/`signature`/`chain`, the request-ID header name, redeem timestamp details, `AddOrderPayment` once per order, and whether webhook retries refresh `webhook-timestamp`
- [ ] Open low-severity review and security findings from phases 1–5 (see the REVIEW-DISPOSITION.md and SECURITY.md files under `.planning/milestones/v0.1.0-phases/`)

### Out of Scope

- Swap endpoints — a sandbox-only preview whose contract has already changed once
- Automatic retries of POST requests — no idempotency key, so a retry risks double payouts
- Polling helpers — Monerium recommends webhooks
- Typed KYC-reliance `details` payloads — users do KYC inside Monerium's own flow; raw JSON passthrough for now (v2)
- Signing inside the SDK (private keys, go-ethereum dependency) — keeps the core dependency-free and keys out of the library; callers sign the message we build
- Frontend/browser SDK concerns — the official JS SDK covers that
- WebSocket order streams — webhooks are the v2 push mechanism

## Context

- Monerium is a licensed EMI that issues e-money tokens (EURe, GBPe, USDe, ISKe) on several chains and links them to IBANs. There is an official JS/TS SDK (`@monerium/sdk`) but no official Go SDK; it is the reference for API parity.
- Environments: sandbox (`api.monerium.dev`) for development and integration tests, and production (`api.monerium.app`).
- First consumer: the blinx/Ambulando backend. Users approve blinx through Monerium's authorization-code flow and do their KYC there; partner-level calls such as webhooks use client credentials.
- Research (2026-12-11, `.planning/research/`): no maintained Go v2 SDK exists, since `monerium/go-sdk` is v1 and abandoned. Key risks: the exact signature message, `POST /orders` returning 202 without an id, enum renames, and webhook verification.
- Current state (2026-12-13, milestone v0.1.0 complete): about 6,200 lines of Go library code and 12,100 lines of tests in 139 Go files; stdlib plus `golang.org/x/oauth2` in the root module, go-ethereum only in the nested `integration/` module. Built in 51 factory jobs over 5 phases (2026-12-11 → 2026-12-13). The live sandbox suite passes 6/6; CI passes on Go 1.26 and 1.27 with lint and govulncheck.
- Sandbox behaviour learned in Phase 5: Monerium honours the client order id; a repeat IBAN request answers 400 "IBAN already requested or provisioned" rather than 304; the `ListOrders` address filter returns nothing (filter by profile); a second order with the same signed message is refused as "Duplicate order" even with a new id.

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
| Build phases with the `/factory` skill | The user wants the spec → build → review → approve loop with its review lenses | ✓ Good (51 jobs, v0.1.0) |
| Auth code + PKCE and `client_credentials` both in v1 | Users approve blinx via the auth-code flow (where they do KYC); partner calls use client credentials. Changed from "client creds only" during requirements | ✓ Good (v0.1.0; client credentials proven in the sandbox) |
| Caller persists tokens, SDK refreshes | Keeps storage out of the library; a refresh callback lets the caller save the new token | ✓ Good (v0.1.0) |
| Environment is a required `NewClient` argument | A money-moving library must not silently default to production or sandbox | ✓ Good (v0.1.0) |
| No pagination helpers; no POST retries | The v2 API has no pagination; POST has no idempotency key | ✓ Good (v0.1.0; the sandbox refuses a same-id re-POST, so re-placing with `result.ID` is safe) |
| Sandbox tests in a nested module with go-ethereum | Real signing for integration tests without polluting the root go.mod | ✓ Good (Phase 5) |
| Caller signs; the SDK only builds messages | No go-ethereum dependency, and keys stay out of the library | ✓ Good (v0.1.0; sandbox accepted SDK-built messages signed by the caller) |
| Allow `golang.org/x/oauth2` | Proven token caching and refresh instead of a hand-rolled version | ✓ Good (v0.1.0) |
| Webhooks: CRUD, verification and typed events | Receiving webhooks safely is where integrations most often go wrong | ✓ Good (Phase 4) |
| Public OSS module | Fills the gap left by the lack of an official Go SDK | — Pending (repo public; v0.1.0/v0.1.1 retracted until production-tested) |
| Endpoint methods directly on `*Client`, no per-resource services | One pattern from AUTH-06 through all of Phase 2; simple surface for callers | ✓ Good (Phase 2) |
| One `Profile` type with a typed `Kind`, not separate personal/corporate types | The spec's two variants have identical fields; separate Go types would be copies | ✓ Good (accepted in Phase 2 UAT) |
| No list-verifications call; callers read `GetProfile(...).Verifications` | Monerium exposes only a PATCH that submits verifications | ✓ Good (accepted in Phase 2 UAT) |
| Order builders validate nothing; the caller validates amount, IBAN and address before signing | Keeps builders pure and the signed text equal to the body; Monerium compares the two | ✓ Good (Phase 3, job 031) |
| Short IBAN in redeem messages only for a valid IBAN, else the full normalized IBAN | A malformed IBAN must not look clean in the signed text (Phase 1 R-05 condition) | ✓ Good (Phase 3, job 042) |
| `PlaceOrder` flags a 2xx body that doesn't echo the sent id as `DecodeError`, never as an error | Early warning if Monerium ignores client ids, without inviting a re-post | ✓ Good (Phase 5 sandbox: Monerium echoes and honours the client id; a second POST with the same id is refused) |
| Webhook tolerance and dedup are opt-in, off by default; handlers must be idempotent | Unconfirmed whether Monerium's retries refresh `webhook-timestamp`; `Seen`/`Mark` are not atomic and a failed `Mark` answers 500 | — Pending (Phase 5 sandbox check) |
| With a dedup store set, a `webhook-timestamp` that isn't all digits gets 401 | Stops a dot-shifted `webhook-id` from producing a fresh dedup key | ✓ Good (Phase 4, job 043) |
| `RequestIBAN` maps the sandbox's 400 "IBAN already requested or provisioned" to `IBANRequestNotModified`, like a 304 | The sandbox never answers 304 for a profile that already has an IBAN; the match is on Monerium's message text, any other 400 stays an error | ✓ Good (Phase 5, job 051, sandbox re-run passed) |
| Retract `v0.1.0` and `v0.1.1`; repo stays public; first real release is `v0.1.2` or later | Not yet tested in production; the proxy and checksum DB are permanent, so retraction is the only withdrawal. Every later go.mod must keep `retract [v0.1.0, v0.1.1]` | — Pending (until production use by Ambulando) |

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
*Last updated: 2026-12-13 after v0.1.0 milestone*
