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
