# Requirements: monerium-sdk (Go)

**Defined:** 2026-12-11
**Core Value:** A Go backend can authenticate (as partner or on behalf of a user) and move money end to end through Monerium — link an address, get an IBAN, place and track orders — with correct types, against sandbox and production.

## v1 Requirements

### Client Core

- [x] **CORE-01**: Developer can create a client with `NewClient(env, opts...)`. The environment (Sandbox, Production, or a custom base URL) is required, and the token URL is derived from it.
- [x] **CORE-02**: Developer can supply a custom `*http.Client` and user agent through options. The SDK never mutates the caller's client.
- [x] **CORE-03**: Every request sends `Accept: application/vnd.monerium.api-v2+json` and respects `context.Context` cancellation and deadlines.
- [x] **CORE-04**: Developer can inspect failures as `*APIError` (status code, code, status, message, field errors, Retry-After) via `errors.As`. HTML, empty and non-JSON error bodies are also handled.
- [x] **CORE-05**: Amounts are a string-backed `Amount` type (never `float64`). Enums (chain, currency, profile/order/IBAN states) are open string types that decode unknown values without error.
- [x] **CORE-06**: The SDK never automatically retries requests. Tokens and secrets never appear in logs, `%+v` output or error strings.

### Authentication

- [x] **AUTH-01**: Developer can authenticate as a partner via OAuth2 `client_credentials`, with automatic token caching and refresh (`AuthStyleInParams`, background-context token source).
- [x] **AUTH-02**: Developer can build an authorization URL with PKCE (S256) and state, including optional wallet-linking parameters (address, signature, chain).
- [x] **AUTH-03**: Developer can exchange an authorization code plus PKCE verifier for user tokens (access and refresh token).
- [x] **AUTH-04**: Developer can get a per-user client from a stored token. It refreshes automatically and reports each refreshed token through a callback so the caller can persist it.
- [x] **AUTH-05**: Developer can plug in any `oauth2.TokenSource` instead of the built-in flows.
- [x] **AUTH-06**: Developer can read the auth context (`GET /auth/context`) to see the authenticated user or partner and the profiles it can access.

### Profiles & Onboarding

- [x] **PROF-01**: Developer can list profiles and get a profile by id, typed as personal or corporate.
- [x] **PROF-02**: Developer can create a profile (whitelabel), optionally with a client-supplied id.
- [x] **PROF-03**: Developer can close a profile.
- [x] **PROF-04**: Developer can share a Sumsub KYC token, submit the onboarding form and list verifications for a profile. `details` is passed through as raw JSON.
- [x] **PROF-05**: Developer can upload an onboarding file (multipart `POST /files`) from an `io.Reader`.
- [x] **PROF-06**: Developer can list supported countries.

### Addresses, IBANs & Balances

- [x] **ADDR-01**: Developer can link a wallet address using the SDK-provided `LinkAddressMessage` and a signature the caller provides. The result distinguishes linked (201) from pending (202).
- [x] **ADDR-02**: Developer can list linked addresses and get a single address.
- [x] **ADDR-03**: Developer can get balances for an address on a chain, optionally filtered by one or more currencies.
- [x] **ADDR-04**: Developer can list supported tokens (currency, chain, contract address, decimals).
- [x] **ADDR-05**: Developer can list pending signatures (multisig), including the total count.
- [x] **IBAN-01**: Developer can request an IBAN for an address and chain. The result distinguishes created, pending (202) and not modified (304).
- [x] **IBAN-02**: Developer can list IBANs and get a single IBAN.
- [x] **IBAN-03**: Developer can move an IBAN to another address or chain.

### Orders

- [x] **ORDR-01**: Developer can build a redeem order from one value object that produces both the exact signature message (`Send <CUR> <amount> to <IBAN> at <RFC3339 UTC>`) and the request body. The time is injected, the currency is uppercase in the message, and the IBAN is normalized.
- [x] **ORDR-02**: Developer can build a cross-chain order the same way (`Send <CUR> <amount> to <address> on <chain> at <time>`).
- [x] **ORDR-03**: Developer can place an order. The result distinguishes a placed order (200) from accepted-but-pending (202, no order body) and always carries the client-generated UUID `id`.
- [x] **ORDR-04**: Developer can list orders with typed filters and get an order by id.
- [x] **ORDR-05**: Developer can list payments for an order.
- [x] **ORDR-06**: Developer can place issue orders (beta, scope-gated) and add payments to them (`POST /orders/{id}/payments`).

### Webhooks

- [x] **HOOK-01**: Developer can create, list and update webhook subscriptions (state, event types) and generate a webhook secret.
- [x] **HOOK-02**: Developer can verify an inbound webhook against the Standard Webhooks scheme. The HMAC-SHA256 covers `id.timestamp.rawBody`, every `v1,` signature is checked, and the comparison is constant-time.
- [x] **HOOK-03**: Developer can parse a verified webhook into a typed event with accessors (order, profile, IBAN). Unknown event types are kept, not rejected.
- [x] **HOOK-04**: Developer can mount an `http.Handler` that limits body size, returns 401/400/200/500 correctly, calls the handler synchronously, and acknowledges `subscription.created` with 200.
- [x] **HOOK-05**: Developer can plug in an optional dedup store keyed by `webhook-id`, and enable an optional timestamp tolerance (off by default).
- [x] **HOOK-06**: Developer can sign test webhook payloads with `webhook.Sign` for their own tests.

### Helpers

- [x] **HELP-01**: Developer can map chain IDs to chain names and sandbox chains to production chains through explicit helper calls. The SDK never rewrites chains silently.
- [x] **HELP-02**: Developer can normalize IBANs and produce the shortened form (e.g. `EE12...2602`).
- [x] **HELP-03**: Developer can use a public `moneriumtest` fake server package to test their own code against Monerium-shaped responses.

### Quality & Release

- [x] **QUAL-01**: Every endpoint has `httptest` unit tests asserting method, path, headers and body. CI runs them with no network access.
- [x] **QUAL-02**: Opt-in sandbox integration tests live in a nested Go module (with a go-ethereum signer, kept out of the root go.mod). They cover auth, address linking, IBAN request, a signed redeem order and webhook delivery.
- [x] **QUAL-03**: Runnable programs in `examples/` and godoc `Example` functions show the main flows.
- [x] **QUAL-04**: The module ships with a README, godoc, CI (Go 1.26/1.27 matrix, golangci-lint, govulncheck) and a `v0.1.0` tag.

## v2 Requirements

### Deferred

- **KYC-01**: Typed KYC-reliance `details` payloads (personal and corporate). Users do KYC in Monerium's own flow, so raw JSON is enough for now.
- **RTRY-01**: An opt-in retry transport for 429 responses and GET 5xx errors, honoring Retry-After. Add it if rate limiting shows up in practice.
- **PAGE-01**: Pagination iterators (`iter.Seq2`), once Monerium adds pagination to list endpoints.

## Out of Scope

| Feature | Reason |
|---------|--------|
| Swap endpoints | Sandbox-only preview, already replaced once; mark as "not yet supported" in the README |
| Polling helpers (`WaitForOrder`) | Monerium recommends webhooks; polling invites rate-limit problems |
| Signing inside the SDK (private keys, go-ethereum in the root module) | Keeps the root module stdlib + oauth2 only and keys out of the library; the caller signs the messages we build |
| Automatic retries of POST requests | No idempotency key, so a retry risks double payouts |
| Pagination helpers | The v2 API has no pagination; list endpoints return complete lists (see PAGE-01) |
| Frontend/browser concerns | The official JS SDK covers them |
| WebSocket order streams | Webhooks are the v2 push mechanism |

## Traceability

Which phases cover which requirements. Updated during roadmap creation.

| Requirement | Phase | Status |
|-------------|-------|--------|
| CORE-01 | Phase 1 | Complete |
| CORE-02 | Phase 1 | Complete |
| CORE-03 | Phase 1 | Complete |
| CORE-04 | Phase 1 | Complete |
| CORE-05 | Phase 1 | Complete |
| CORE-06 | Phase 1 | Complete |
| AUTH-01 | Phase 1 | Complete |
| AUTH-02 | Phase 1 | Complete |
| AUTH-03 | Phase 1 | Complete |
| AUTH-04 | Phase 1 | Complete |
| AUTH-05 | Phase 1 | Complete |
| AUTH-06 | Phase 1 | Complete |
| PROF-01 | Phase 2 | Complete |
| PROF-02 | Phase 2 | Complete |
| PROF-03 | Phase 2 | Complete |
| PROF-04 | Phase 2 | Complete |
| PROF-05 | Phase 2 | Complete |
| PROF-06 | Phase 2 | Complete |
| ADDR-01 | Phase 2 | Complete |
| ADDR-02 | Phase 2 | Complete |
| ADDR-03 | Phase 2 | Complete |
| ADDR-04 | Phase 2 | Complete |
| ADDR-05 | Phase 2 | Complete |
| IBAN-01 | Phase 2 | Complete |
| IBAN-02 | Phase 2 | Complete |
| IBAN-03 | Phase 2 | Complete |
| ORDR-01 | Phase 3 | Complete |
| ORDR-02 | Phase 3 | Complete |
| ORDR-03 | Phase 3 | Complete |
| ORDR-04 | Phase 3 | Complete |
| ORDR-05 | Phase 3 | Complete |
| ORDR-06 | Phase 3 | Complete |
| HOOK-01 | Phase 4 | Complete |
| HOOK-02 | Phase 4 | Complete |
| HOOK-03 | Phase 4 | Complete |
| HOOK-04 | Phase 4 | Complete |
| HOOK-05 | Phase 4 | Complete |
| HOOK-06 | Phase 4 | Complete |
| HELP-01 | Phase 1 | Complete |
| HELP-02 | Phase 1 | Complete |
| HELP-03 | Phase 5 | Complete |
| QUAL-01 | Phase 1 | Complete |
| QUAL-02 | Phase 5 | Complete |
| QUAL-03 | Phase 5 | Complete |
| QUAL-04 | Phase 5 | Complete |

**Coverage:**
- v1 requirements: 45 total
- Mapped to phases: 45
- Unmapped: 0 ✓

---
*Requirements defined: 2026-12-11*
*Last updated: 2026-12-11 after roadmap creation (traceability filled)*
