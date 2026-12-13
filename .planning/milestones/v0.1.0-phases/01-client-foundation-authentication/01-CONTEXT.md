# Phase 1: Client Foundation & Authentication - Context

**Gathered:** 2026-12-11
**Status:** Ready for planning

<domain>
## Phase Boundary

This phase defines the public foundation of `github.com/massigerardi/monerium-sdk` (package `monerium`). It covers:

- How a developer constructs a client for sandbox or production.
- Authenticating as a partner (`client_credentials`) or on behalf of a user (authorization code + PKCE, per-user clients with refresh persistence).
- Making a typed call, with `GET /auth/context` as the tracer endpoint.
- Inspecting failures.
- The shared conventions every later phase reuses: `Amount`, open enums, `Chain`, `IBAN`, errors, and the `httptest` harness.

Requirements: CORE-01..06, AUTH-01..06, HELP-01, HELP-02, QUAL-01.

Not in this phase: resource endpoints (profiles, addresses, IBANs, orders, webhooks), the sandbox suite, and release polish.

</domain>

<decisions>
## Implementation Decisions

### Carried forward (project level, already locked)
- **D-00a:** `NewClient(env Environment, opts ...Option)`. The environment is a required positional argument: `Sandbox`, `Production`, or any base URL such as an `httptest` server. The token URL is derived from it. There is no `WithBaseURL`. — **Reversibility:** one-way — the constructor signature is a published contract once v0.1.0 ships.
- **D-00b:** The root module depends only on stdlib and `golang.org/x/oauth2` (v0.38.0), with a `go 1.26.0` floor. Do not use Go 1.27-only APIs.
- **D-00c:** No automatic retries, ever, in the core client.
- **D-00d:** Enums are open string types (`type X string` plus constants) and decode unknown values without error.

### Auth setup API
- **D-01:** All OAuth app config goes in one struct: `monerium.WithCredentials(monerium.Credentials{ClientID, ClientSecret, RedirectURL, Scopes})`. The partner `client_credentials` token source and the auth-code helpers (`AuthCodeURL`, `Exchange`) both derive from it, so there are no separate per-flow options. `WithTokenSource(oauth2.TokenSource)` stays as the bring-your-own alternative (AUTH-05). — **Reversibility:** costly — option names are public API.
- **D-02:** The SDK generates PKCE and state, and the caller stores them. `AuthCodeURL(opts AuthCodeOptions)` returns a struct `{URL, State, Verifier}`. Verifier and challenge use S256 via oauth2's helpers, and state is random. The caller keeps state and verifier in its session, checks state itself, then calls `Exchange(ctx, code, verifier)` to get an `*oauth2.Token` (access and refresh).
- **D-03:** Optional authorize parameters go in a typed struct, `AuthCodeOptions{Email, Address, Signature, Chain, ...}`, and zero-value fields are omitted from the URL. This covers wallet linking during consent. The exact Monerium parameter names are taken from the research and spec (FEATURES.md).

### Per-user clients
- **D-04:** `partner.ForUser(token *oauth2.Token, onRefresh RefreshFunc) *Client` returns a `*Client` of the same type, with the same services. It shares the base config and HTTP transport and has its own user token source. There is no separate `UserClient` type and no per-call token in the context. — **Reversibility:** costly — the method shape is public API.
- **D-05:** `type RefreshFunc func(ctx context.Context, tok *oauth2.Token) error`. It is called synchronously after each refresh, before the triggering request continues. If it returns an error, the call fails with that error wrapped, so a token that couldn't be persisted is never silently lost.
- **D-06:** A revoked or expired refresh token (`invalid_grant`) surfaces as an error matching `errors.Is(err, monerium.ErrReauthorizationRequired)`, so the backend can prompt the user to reconnect blinx.
- **D-07:** The SDK coordinates refreshes within one `ForUser` client (a mutex-guarded / `oauth2.ReuseTokenSource`-style source, so concurrent calls trigger one refresh). Godoc tells callers to reuse one user client per user, because a client created per request cannot coordinate refreshes if Monerium rotates refresh tokens. The SDK does not coordinate across processes.

### Error model
- **D-08:** `*APIError` carries the details. Its `Is()` method matches sentinels so callers can use `errors.Is`: `ErrNotFound`, `ErrUnauthorized`, `ErrRateLimited`, `ErrValidation`, `ErrReauthorizationRequired`. `errors.As` gives access to the fields. There are no `IsX()` predicate functions. — **Reversibility:** costly — sentinel names are public API.
- **D-09:** Validation errors expose `Errors map[string]string`, passed through from Monerium's `errors` object (field → message).
- **D-10:** Transport-level failures (DNS, timeout, cancelled context) are wrapped unchanged with an operation prefix, e.g. `fmt.Errorf("monerium: GET /orders: %w", err)`, so `errors.Is(err, context.DeadlineExceeded)` still works. `*APIError` is only for HTTP responses.
- **D-11:** `*APIError` holds `StatusCode`, `Code`, `Status`, `Message`, `Errors`, `RetryAfter`, `Method`, and `Path` (never the query string). It also holds a request ID if Monerium sends one, and a truncated raw body when the body isn't JSON (HTML, empty, or plain text). Tokens and secrets never appear in it.
- **D-12:** Token-endpoint failures (`*oauth2.RetrieveError`) are mapped into `*APIError` with the original error kept in the chain. Monerium returns `{code,status,message}`, not the OAuth error shape.

### Types & helpers
- **D-13:** `type Amount string` (never `float64`), with exact-arithmetic helpers from `math/big`: `ParseAmount(s) (Amount, error)` validates the decimal string, `Amount.Rat() *big.Rat`, and `AmountFromRat(r *big.Rat, decimals int) Amount`. Amounts pass through unmodified in JSON. — **Reversibility:** one-way — it's the money type in every model.
- **D-14:** Chains are identified by the name strings the API uses: `type Chain string` with constants (`Ethereum`, `Gnosis`, `Polygon`, `Arbitrum`, `Linea`, `Scroll`, `Noble`, …, from the research). The helpers are `ChainFromID(id int64) (Chain, bool)`, `Chain.ProductionEquivalent()` and `Chain.SandboxEquivalent()`. They are only ever called explicitly; the SDK never rewrites a chain on its own.
- **D-15:** `type IBAN string` with `NormalizeIBAN(s string) IBAN` (strips spaces, uppercases), `IBAN.Short() string` (`EE12...2602`, the form used in order messages), and `IBAN.Valid() bool` (ISO 13616 mod-97 check).
- **D-16:** There is no logging or observability hook in the SDK. Callers instrument their own `*http.Client` transport (otelhttp, logging middleware) through `WithHTTPClient`. Nothing is configurable in the SDK, so nothing can leak secrets.

### Claude's Discretion
- Default `*http.Client` timeout when none is supplied, and the User-Agent format (e.g. `monerium-go/<version>`, with `WithUserAgent` appending).
- File layout within the root package. The research suggests `client.go`, `options.go`, `auth.go`, `request.go`, `errors.go`, `types.go`, `chain.go`, `iban.go`, `amount.go` and `setup_test.go`, each under 300 lines.
- The `ErrRateLimited` / `RetryAfter` parsing details, and how much non-JSON body to keep (truncation size).
- The internal structure of the token-source wiring, provided the three oauth2 traps from STACK.md and PITFALLS.md are avoided: long-lived background context carrying `oauth2.HTTPClient`, `AuthStyleInParams`, and never mutating the caller's client.

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Project scope and requirements
- `.planning/PROJECT.md`: vision, constraints, key decisions (auth flows, no retries, required environment)
- `.planning/REQUIREMENTS.md`: CORE-01..06, AUTH-01..06, HELP-01, HELP-02, QUAL-01 (exact acceptance wording)
- `.planning/ROADMAP.md` § Phase 1: goal and the 5 success criteria

### Research (2026-12-11)
- `.planning/research/SUMMARY.md`: consolidated recommendations and cross-cutting decisions
- `.planning/research/STACK.md`: Go version floor, validated `.golangci.yml`, CI shape, oauth2 v0.38.0 wiring traps
- `.planning/research/ARCHITECTURE.md`: package layout, request core, options pattern, data flow, build order
- `.planning/research/PITFALLS.md`: oauth2 miswiring, closed enums, money types, Accept header, secret redaction
- `.planning/research/FEATURES.md` Part A: `/auth/token`, `/auth/authorize` parameters, `/auth/context` shape, error schema, chain list

### External (primary sources cited by research)
- Monerium OpenAPI 3.1 spec: `https://docs.monerium.com/redocusaurus/api.yaml`
- Monerium JS SDK (parity reference): `https://github.com/monerium/js-monorepo/tree/main/packages/sdk`
- `golang.org/x/oauth2` v0.38.0 (`clientcredentials`, PKCE helpers `GenerateVerifier` / `S256ChallengeOption`)

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- None. The repo is greenfield (LICENSE plus `.planning/`). `factory/` and `.claude/agents|skills` hold the `/factory` build pipeline scaffolding, not SDK code.

### Established Patterns
- None yet. This phase establishes them: the options pattern, the request core, the `*APIError` + sentinels model, open-enum types and the `httptest` harness with header-asserting middleware. Every later phase reuses them.
- User's global conventions: files under 300 lines, single-purpose functions, explicit error handling, no commented-out code, imports grouped stdlib / external / internal.

### Integration Points
- Phase 1 is built through `/factory from-gsd 1`, one job per requirement. CORE-01 (client and options) comes first; the auth jobs follow CORE-03 and CORE-04, and AUTH-04 follows AUTH-03.

</code_context>

<specifics>
## Specific Ideas

- The consumer is the blinx/Ambulando backend. Users approve blinx in Monerium's consent screen and do their KYC there, and the backend then acts with per-user tokens. Partner-level calls (webhooks later) use client credentials.
- `ErrReauthorizationRequired` exists so the backend can show "reconnect blinx to Monerium" to the user.
- The sandbox spot-check is still open: does `/auth/token` require the v2 `Accept` header, and is `AuthStyleInParams` accepted? Settle it with a quick manual call during the build if credentials are available; otherwise defer it to Phase 5.

</specifics>

<deferred>
## Deferred Ideas

- Optional `*slog.Logger` / debug hook: rejected for v1 (D-16). Revisit only if users ask.
- Opt-in retry transport for 429 and GET 5xx: already tracked as v2 (RTRY-01).
- Cross-process refresh coordination (distributed lock): out of SDK scope; callers handle it if they run several instances that share a user's token.

</deferred>

---

*Phase: 01-client-foundation-authentication*
*Context gathered: 2026-12-11*
