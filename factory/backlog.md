# Backlog

`/factory next` builds the first unchecked item whose `(after ...)` requirements
are ticked in `.planning/REQUIREMENTS.md`, and checks it off with its job id.
`/factory from-gsd <phase>` adds a phase's requirements here.
- [x] CORE-01: Developer can create a client with `NewClient(env, opts...)`. The environment (Sandbox, Production, or a custom base URL) is required, and the token URL is derived from it. [phase 1] → 001-client-constructor
- [x] CORE-02: Developer can supply a custom `*http.Client` and user agent through options. The SDK never mutates the caller's client. [phase 1] (after CORE-01) → 002-custom-http-client
- [x] CORE-03: Every request sends `Accept: application/vnd.monerium.api-v2+json` and respects `context.Context` cancellation and deadlines. [phase 1] (after CORE-01) → 003-request-core
- [x] CORE-04: Developer can inspect failures as `*APIError` (status code, code, status, message, field errors, Retry-After) via `errors.As`. HTML, empty and non-JSON error bodies are also handled. [phase 1] (after CORE-03) → 004-typed-api-errors
- [x] CORE-05: Amounts are a string-backed `Amount` type (never `float64`). Enums (chain, currency, profile/order/IBAN states) are open string types that decode unknown values without error. [phase 1] (after CORE-01) → 005-amount-open-enums
- [x] CORE-06: The SDK never automatically retries requests. Tokens and secrets never appear in logs, `%+v` output or error strings. [phase 1] (after AUTH-01) → 007-no-retries-no-secrets
- [x] AUTH-01: Developer can authenticate as a partner via OAuth2 `client_credentials`, with automatic token caching and refresh (`AuthStyleInParams`, background-context token source). [phase 1] (after CORE-03, CORE-04) → 006-partner-client-credentials
- [x] AUTH-02: Developer can build an authorization URL with PKCE (S256) and state, including optional wallet-linking parameters (address, signature, chain). [phase 1] (after CORE-01) → 008-authorization-url-pkce
- [x] AUTH-03: Developer can exchange an authorization code plus PKCE verifier for user tokens (access and refresh token). [phase 1] (after AUTH-02, CORE-04) → 009-auth-code-exchange
- [x] AUTH-04: Developer can get a per-user client from a stored token. It refreshes automatically and reports each refreshed token through a callback so the caller can persist it. [phase 1] (after AUTH-03) → 010-per-user-client
- [x] AUTH-05: Developer can plug in any `oauth2.TokenSource` instead of the built-in flows. [phase 1] (after CORE-03) → 011-custom-token-source
- [x] AUTH-06: Developer can read the auth context (`GET /auth/context`) to see the authenticated user or partner and the profiles it can access. [phase 1] (after AUTH-01) → 012-auth-context
- [x] HELP-01: Developer can map chain IDs to chain names and sandbox chains to production chains through explicit helper calls. The SDK never rewrites chains silently. [phase 1] (after CORE-05) → 013-chain-helpers
- [x] HELP-02: Developer can normalize IBANs and produce the shortened form (e.g. `EE12...2602`). [phase 1] (after CORE-01) → 014-iban-helpers
- [x] QUAL-01: Every endpoint has `httptest` unit tests asserting method, path, headers and body. CI runs them with no network access. [phase 1] (after CORE-03) → 015-httptest-offline-ci
- [x] PROF-01: Developer can list profiles and get a profile by id, typed as personal or corporate. [phase 2] → 017-list-get-profiles
- [x] PROF-02: Developer can create a profile (whitelabel), optionally with a client-supplied id. [phase 2] (after PROF-01) → 018-create-profile
- [x] PROF-03: Developer can close a profile. [phase 2] → 019-close-profile
- [x] PROF-04: Developer can share a Sumsub KYC token, submit the onboarding form and list verifications for a profile. `details` is passed through as raw JSON. [phase 2] → 020-kyc-onboarding-verifications
- [x] PROF-05: Developer can upload an onboarding file (multipart `POST /files`) from an `io.Reader`. [phase 2] → 021-upload-onboarding-file
- [x] PROF-06: Developer can list supported countries. [phase 2] → 022-list-countries
- [x] ADDR-01: Developer can link a wallet address using the SDK-provided `LinkAddressMessage` and a signature the caller provides. The result distinguishes linked (201) from pending (202). [phase 2] → 023-link-wallet-address
- [x] ADDR-02: Developer can list linked addresses and get a single address. [phase 2] → 024-list-get-addresses
- [x] ADDR-03: Developer can get balances for an address on a chain, optionally filtered by one or more currencies. [phase 2] → 025-address-balances
- [x] ADDR-04: Developer can list supported tokens (currency, chain, contract address, decimals). [phase 2] → 026-list-tokens
- [x] ADDR-05: Developer can list pending signatures (multisig), including the total count. [phase 2] → 027-pending-signatures
- [x] IBAN-01: Developer can request an IBAN for an address and chain. The result distinguishes created, pending (202) and not modified (304). [phase 2] → 028-request-iban
- [x] IBAN-02: Developer can list IBANs and get a single IBAN. [phase 2] → 029-list-get-ibans
- [x] IBAN-03: Developer can move an IBAN to another address or chain. [phase 2] → 030-move-iban
- [x] ORDR-01: Developer can build a redeem order from one value object that produces both the exact signature message (`Send <CUR> <amount> to <IBAN> at <RFC3339 UTC>`) and the request body. The time is injected, the currency is uppercase in the message, and the IBAN is normalized. [phase 3] → 031-redeem-order-message
- [x] ORDR-02: Developer can build a cross-chain order the same way (`Send <CUR> <amount> to <address> on <chain> at <time>`). [phase 3] (after ORDR-01) → 032-cross-chain-order
- [x] ORDR-03: Developer can place an order. The result distinguishes a placed order (200) from accepted-but-pending (202, no order body) and always carries the client-generated UUID `id`. [phase 3] (after ORDR-01) → 034-place-order
- [ ] ORDR-04: Developer can list orders with typed filters and get an order by id. [phase 3] (after ORDR-03)
- [ ] ORDR-05: Developer can list payments for an order. [phase 3] (after ORDR-04)
- [ ] ORDR-06: Developer can place issue orders (beta, scope-gated) and add payments to them (`POST /orders/{id}/payments`). [phase 3] (after ORDR-03, ORDR-05)
- [x] Fix phase 2 review finding WR-01: reject the dot segments `.` and `..` (and blank values) in every ID that goes into a request path, through one shared path-segment helper, so a request can never resolve to another endpoint. Details and fix in `.planning/phases/02-profiles-addresses-ibans/02-REVIEW.md`. → 033-harden-phase2-endpoints
- [x] Fix phase 2 review finding WR-02: decode `FileMeta` timestamps leniently (RFC 3339 or date-only), so a successful `UploadFile` is never reported as failed. Details and fix in `.planning/phases/02-profiles-addresses-ibans/02-REVIEW.md`. → 033-harden-phase2-endpoints
- [x] Fix phase 2 review finding WR-03: keep secrets (Sumsub token, client secret, PKCE verifier) out of `encoding/json` output, and name `encoding/json` in the AGENTS.md redaction rule. Details and fix in `.planning/phases/02-profiles-addresses-ibans/02-REVIEW.md`. → 033-harden-phase2-endpoints
