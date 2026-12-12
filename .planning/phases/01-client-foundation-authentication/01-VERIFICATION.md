---
phase: 01-client-foundation-authentication
verified: 2026-12-12T11:30:00Z
status: gaps_found
score: 4/5 must-haves verified
covered_files: [".github/workflows/ci.yml", "AGENTS.md", "amount.go", "amount_test.go", "auth.go", "auth_errors_test.go", "auth_test.go", "authcode.go", "authcode_test.go", "authcontext.go", "authcontext_test.go", "chain.go", "chain_test.go", "client.go", "client_test.go", "doc.go", "environment.go", "errors.go", "errors_test.go", "example_test.go", "exchange.go", "exchange_test.go", "go.mod", "go.sum", "iban.go", "iban_test.go", "options.go", "options_test.go", "redact.go", "redact_test.go", "request.go", "request_body_test.go", "request_test.go", "retry_test.go", "setup_test.go", "tokensource_test.go", "types.go", "types_test.go", "user.go", "user_errors_test.go", "user_test.go"]
covered_digest: "v4:sha256:8677b9ad57ca75bcb7e30e3d8f6b2c2998742a5b9c1271eb0a0c24faf3962b92"
behavior_unverified: 0
overrides_applied: 0
gaps:
  - truth: "A failing call returns an *APIError reachable with errors.As (status, code, message, field errors, Retry-After) for JSON, HTML, empty and non-JSON bodies; nothing is retried, and tokens and secrets never appear in errors, logs or %+v output."
    status: partial
    reason: "Holds for the default transport (net/http.Transport sets resp.Request), but a non-2xx response without Response.Request panics instead of returning *APIError. Reachable through two supported configuration paths: WithHTTPClient with a custom RoundTripper (fakes, replay/VCR, caching transports; SC3 makes this a supported path) and WithTokenSource returning *oauth2.RetrieveError whose Response has no Request. Reproduced by the verifier in a scratch copy: both paths give 'runtime error: invalid memory address or nil pointer dereference' (review finding CR-01)."
    artifacts:
      - path: "errors.go"
        issue: "newAPIErrorFromBody (lines ~161-171) dereferences resp.Request.Method and resp.Request.URL.Path with no nil check"
      - path: "request.go"
        issue: "do() calls newAPIError(resp) without passing the request it sent (line ~37), so the builder has no fallback"
      - path: "redact.go"
        issue: "withoutRequestBody keeps a nil Request as nil, so the WithTokenSource RetrieveError path reaches newTokenAPIError with no Request"
    missing:
      - "Pass the sent *http.Request into the APIError builder from do(), and treat resp.Request (and req.URL) as optional in newAPIErrorFromBody"
      - "Regression test: WithHTTPClient(&http.Client{Transport: rt}) where rt returns &http.Response{StatusCode: 500} without Request -> errors.As(err, *APIError) succeeds, no panic"
      - "Regression test: WithTokenSource returning &oauth2.RetrieveError{Response: &http.Response{StatusCode: 401}} -> *APIError matching ErrUnauthorized, no panic"
human_verification:
  - test: "Push main (or open a PR) and watch .github/workflows/ci.yml run on GitHub Actions"
    expected: "Both matrix jobs (oldstable = Go 1.26.x, stable = Go 1.27.x) pass, and the log of the 'Vet and test without network' step prints 'outbound network is blocked'"
    why_human: "The workflow has never executed on a hosted runner (STATE.md, job 015 decision). It relies on sudo sysctl for AppArmor userns and unshare --net, which were only simulated locally. The verifier reproduced the offline run in a golang:1.26 container with --network none, but cannot observe GitHub's runner."
---

# Phase 1: Client Foundation & Authentication Verification Report

**Phase Goal:** A Go backend can create a client for sandbox or production, authenticate as a partner or on behalf of a user, and make a typed call whose failures it can inspect.
**Verified:** 2026-12-12T11:30:00Z
**Status:** gaps_found
**Re-verification:** No — initial verification

**Method note.** This phase was built through the factory workflow (jobs 001-015), not GSD plans, so there are no PLAN.md or SUMMARY.md files. Must-haves are the 5 roadmap success criteria (the contract) cross-checked against the 15 requirement texts. Factory `spec.md`/`decision.md` files were treated as claims only. Every claim used below was checked against code on `main` (HEAD `9e0a5e0`) or by running tests.

**MVP-mode discrepancy (informational).** ROADMAP marks Phase 1 `Mode: mvp`, but the goal is not a user story (`user-story.validate` returned `valid: false`). The orchestrator asked for verification against the 5 success criteria, so this report uses standard goal-backward verification. If MVP framing matters for later phases, run `/gsd-mvp-phase` to rewrite the goals; otherwise drop the `mvp` mode from the roadmap.

## Goal Achievement

### Observable Truths

| # | Truth (roadmap success criterion) | Status | Evidence |
|---|---|---|---|
| 1 | `NewClient` with a required environment (Sandbox, Production or httptest URL) and partner credentials reads `GET /auth/context`; the token comes from the environment's token URL and is reused until it expires | ✓ VERIFIED | `client.go` `NewClient` requires env (`normalizeEnvironment` rejects ""), derives `tokenURL = baseURL + "/auth/token"`. `auth.go` `newPartnerHTTPClient` uses `clientcredentials.Config{AuthStyle: AuthStyleInParams}` with a `context.Background()` token context. `authcontext.go` `AuthContext` calls `c.do(GET /auth/context)` into a typed struct. Passing tests: `TestNewClientDerivesURLs` (Sandbox, Production, httptest, path prefix), `TestAuthContextReusesPartnerToken` (two calls, one token request, both `Bearer tok-1`), `TestPartnerAuthReusesToken`, `TestPartnerAuthRefreshesExpiredToken` (tok-1 then tok-2), `TestPartnerAuthTokenSourceOutlivesCallContext`, `TestAuthContextDecodesFixture` |
| 2 | User flow against a test server: authorize URL with PKCE S256, state and optional wallet-linking params; exchange code for tokens; per-user client that refreshes on its own and hands each new token to a persistence callback | ✓ VERIFIED | `authcode.go` `AuthCodeURL` (fresh `rand.Text()` state, `oauth2.GenerateVerifier`, `S256ChallengeOption`, address/signature/chain/email params). `exchange.go` `Exchange` (VerifierOption, AuthStyleInParams, sanitized errors). `user.go` `ForUser` + `userTokenSource` (refresh, `onRefresh` before request, mutex-serialized). Passing tests: `TestAuthCodeURLWithWalletLinking` (asserts full query incl. `code_challenge_method=S256`, address, signature, chain), `TestExchangeVerifierMatchesAuthCodeURLChallenge`, `TestExchangeReturnsUserTokens`, `TestForUserRefreshesExpiredToken` (one refresh, callback receives at-new/rt-new), `TestForUserCallbackRunsBeforeRequest` (0 API requests seen in callback, background ctx), `TestForUserCallbackFailureKeepsToken`, `TestForUserConcurrentCallsRefreshOnce` |
| 3 | Caller can supply own `*http.Client`, user agent or `oauth2.TokenSource`; caller's client never mutated; every request carries the v2 `Accept` header; a cancelled context aborts the call | ✓ VERIFIED | `options.go` `WithHTTPClient` shallow-copies; `auth.go` only modifies copies (`withSameOriginRedirects`). `request.go` `send` sets `Accept: application/vnd.monerium.api-v2+json` and User-Agent on every request; `newRequest` uses `NewRequestWithContext`. `WithTokenSource` wraps in `ReuseTokenSource`. Passing tests: `TestWithHTTPClientDoesNotMutateCaller`, `TestPartnerAuthUsesCallerHTTPClient`, `TestTokenSourceUsesCallerHTTPClient`, `TestWithUserAgentAppends`, `TestTokenSourceSendsToken`, `TestDoSendsAcceptAndUserAgent`, `TestTokenSourceSendsAcceptAndUserAgent`, `TestDoPreCancelledContext`, `TestDoCancelWhileWaitingForHeaders`, `TestDoDeadlineWhileReadingBody`, `TestAuthContextPreCancelledContext` |
| 4 | A failing call returns an `*APIError` reachable with `errors.As` (status, code, message, field errors, Retry-After) for JSON, HTML, empty and non-JSON bodies; nothing is retried; tokens and secrets never appear in errors, logs or `%+v` | ✗ FAILED (partial) | Holds on the default transport: `TestAPIErrorJSONValidation`, `TestAPIErrorNonJSONBodies` (HTML, empty, plain text, malformed JSON), `TestAPIErrorRetryAfter`, `TestAPIErrorSentinels`, `TestNoRetry*` (5 tests), `TestSecret*` (4 tests), `TestExchangeScrubsCodeAndVerifier`, `TestForUserScrubsRefreshToken` all pass. **But** `errors.go` `newAPIErrorFromBody` dereferences `resp.Request` unconditionally. The verifier reproduced a nil-pointer **panic** (not an `*APIError`) for (a) `WithHTTPClient` with a RoundTripper returning `&http.Response{StatusCode: 500}` and (b) `WithTokenSource` returning `&oauth2.RetrieveError{Response: &http.Response{StatusCode: 401}}`. Both configurations are supported by SC3. A library call that crashes the caller's goroutine on a non-2xx response defeats "a failing call returns an `*APIError`". (CR-01) |
| 5 | Amounts are strings, unknown enum values decode without error; explicit helpers map chain IDs to names, sandbox to production chains, IBANs to normalized and shortened forms; the httptest suite (method, path, headers, body) runs in CI with no network | ✓ VERIFIED (CI run on GitHub needs a human) | `amount.go` `type Amount string`; no `float32/float64/ParseFloat/json.Number` in non-test code. `types.go`/`chain.go`/`authcontext.go` enums are open `type X string` with no `UnmarshalJSON`/`iota`/`DisallowUnknownFields`. `chain.go` `ChainFromID`, `ProductionEquivalent`, `SandboxEquivalent`; no SDK code calls them (grep). `iban.go` `NormalizeIBAN`, `Short`, `Valid` (mod-97). `setup_test.go` harness `assertRequest` checks method, path, query, Accept, User-Agent, Authorization, Content-Type and canonical-JSON body. Passing: `TestParseAmount`, `TestAmountJSONRoundTrip`, `TestEnumsDecodeUnknownValues`, `TestChain*`, `TestIBAN*`, `TestNormalizeIBAN`, `TestAuthContextRequestShape`, `TestPartnerAuthTokenRequestShape`, `TestExchangeRequestShape`, `TestForUserRefreshRequestShape`. Verifier ran the suite in `golang:1.26` with `--network none` (curl to api.monerium.dev blocked): `ok`. `.github/workflows/ci.yml` exists but has never run on GitHub; see Human Verification |

**Score:** 4/5 truths verified (0 present, behavior-unverified)

### Required Artifacts

| Artifact | Expected | Status | Details |
|---|---|---|---|
| `client.go`, `environment.go`, `options.go` | NewClient, Environment, options | ✓ VERIFIED | Substantive; used by every test and example |
| `request.go` | Request core (`do`, `newRequest`, `send`) | ✓ VERIFIED (with CR-01 defect downstream) | Only path for API requests; `AuthContext` uses it |
| `errors.go` | `*APIError`, sentinels, builders | ⚠️ DEFECT | Substantive and wired, but `newAPIErrorFromBody` panics on a nil `resp.Request` (gap above) |
| `auth.go`, `redact.go` | Partner auth, token-source auth, redaction | ✓ VERIFIED | Wired through `authenticateHTTPClient` in `NewClient` |
| `authcode.go`, `exchange.go`, `user.go` | Authorization-code + PKCE, exchange, per-user client | ✓ VERIFIED | Exported methods on `*Client`; covered by tests and `ExampleClient_ForUser`, `ExampleClient_AuthCodeURL` |
| `authcontext.go` | `GET /auth/context` typed call | ✓ VERIFIED | Decodes into `AuthContext` from a real HTTP response |
| `amount.go`, `types.go`, `chain.go`, `iban.go` | Money, open enums, chain and IBAN helpers | ✓ VERIFIED | Pure helpers with tests and runnable examples |
| `setup_test.go` | Request-shape harness | ✓ VERIFIED | Used by `TestAuthContextRequestShape`, `TestDoSendsJSONBody` |
| `.github/workflows/ci.yml` | Offline CI on Go oldstable/stable | ✓ EXISTS, never executed on GitHub | Human item |
| `go.mod` | `go 1.26.0`, only `golang.org/x/oauth2 v0.38.0`, no toolchain line | ✓ VERIFIED | `go mod tidy -diff` exit 0 |

### Key Link Verification

| From | To | Via | Status | Details |
|---|---|---|---|---|
| `NewClient` | partner token source | `authenticateHTTPClient` -> `newPartnerHTTPClient` -> `oauth2.Transport` | WIRED | Token URL from env; `TestPartnerAuthTokenURLKeepsPathPrefix` |
| `NewClient` | caller `TokenSource` | `newTokenSourceHTTPClient` -> `ReuseTokenSource` -> `oauth2.Transport` | WIRED | `TestTokenSourceReusesValidToken` |
| `ForUser` | refresh callback | `userTokenSource.Token` -> `onRefresh(context.Background(), token)` | WIRED | `TestForUserCallbackRunsBeforeRequest` |
| `AuthContext` | `/auth/context` | `c.do(GET)` -> `send` -> `httpClient.Do` | WIRED | `TestAuthContextRequestShape` |
| `do` (non-2xx) | `*APIError` | `newAPIError(resp)` -> `newAPIErrorFromBody` | PARTIAL | Works when `resp.Request` is set; panics when it is nil (CR-01) |
| `send` (token error) | `*APIError` | `newTokenAPIError` -> `newAPIErrorFromBody(retrieveErr.Response, ...)` | PARTIAL | Same nil-Request panic on the `WithTokenSource` path |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|---|---|---|---|---|
| `AuthContext` | `out AuthContext` | JSON decode of the HTTP response body from `/auth/context` | Yes (fixture via httptest; no static return) | ✓ FLOWING |
| `APIError` fields | `StatusCode`, `Code`, `Message`, `Errors`, `RetryAfter`, `Body` | Response status, headers and body | Yes | ✓ FLOWING (except nil-Request path) |
| `RefreshFunc` token | `token` | `oauth2` refresh response | Yes | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---|---|---|---|
| Build, vet, full suite (Go 1.27.4 local) | `go build ./... && go vet ./... && go test -race -shuffle=on -count=1 -v ./...` (run once, output saved and grepped) | exit 0, 160 top-level PASS, 0 FAIL, 0 SKIP | ✓ PASS |
| Formatting, tidy, lint | `gofmt -l .`; `go mod tidy -diff`; `golangci-lint run ./...` | no output; exit 0; `0 issues.` | ✓ PASS |
| Offline suite on the Go 1.26 floor | AGENTS.md docker command (`golang:1.26`, `--network none`, `GOPROXY=off`) | `go1.26.12`, curl blocked, `ok` | ✓ PASS |
| CR-01, custom transport without `Request` | scratch-copy probe: `WithHTTPClient(&http.Client{Transport: bareRT{500, ...}})` then `AuthContext` | `PANIC: runtime error: invalid memory address or nil pointer dereference` | ✗ FAIL |
| CR-01, token source `RetrieveError` without `Request` | scratch-copy probe: `WithTokenSource` returning `&oauth2.RetrieveError{Response: &http.Response{StatusCode: 401}}` | same panic | ✗ FAIL |
| WR-05, empty 2xx body | scratch-copy probe: transport returns 204 with empty body, `AuthContext` | `monerium: GET /auth/context: decode response: EOF` | ⚠️ (no Phase 1 SC affected) |

Probes ran in `/private/tmp/claude-501/s/832056624245/scratchpad/probe` (a copy of the tracked Go files). The repository was not modified.

### Probe Execution

Step 7c: SKIPPED. No `scripts/*/tests/probe-*.sh` exist, and no probe scripts are declared for this phase.

### Requirements Coverage

| Requirement | Source | Description | Status | Evidence |
|---|---|---|---|---|
| CORE-01 | job 001 | `NewClient(env, opts...)`, env required, token URL derived | ✓ SATISFIED | `client.go`, `environment.go`; `TestNewClientDerivesURLs`, `TestNewClientRejectsInvalidEnvironment` |
| CORE-02 | job 002 | Custom `*http.Client` and user agent; caller's client never mutated | ✓ SATISFIED | `options.go`; `TestWithHTTPClientDoesNotMutateCaller`, `TestWithUserAgentAppends` |
| CORE-03 | job 003 | v2 `Accept` on every request; ctx cancellation and deadlines | ✓ SATISFIED | `request.go` `send`; `TestDoSendsAcceptAndUserAgent`, `TestDoCancelWhileWaitingForHeaders`, `TestDoDeadline*` |
| CORE-04 | job 004 | `*APIError` via `errors.As`; HTML, empty, non-JSON bodies handled | ✗ BLOCKED (partial) | Works on the default transport; panics when `resp.Request` is nil (CR-01). WR-01 (non-Monerium JSON body dropped) and WR-03 (2xx OAuth error becomes `StatusCode: 200`) are related warnings |
| CORE-05 | job 005 | `Amount` string type; open enums decode unknown values | ✓ SATISFIED | `amount.go`, `types.go`; `TestEnumsDecodeUnknownValues`, `TestAmountJSONRoundTrip`. WR-07 (`AmountFromRat` negative/nil) is a warning |
| CORE-06 | job 007 | No automatic retries; no secrets in logs, `%+v`, errors | ✓ SATISFIED | `TestNoRetry*`, `TestSecret*`; no logging calls in SDK code. Accepted exception: `Exchange` returns `*oauth2.Token` (prints with `%v`), godoc warns (STATE.md D-02, user-approved) |
| AUTH-01 | job 006 | Partner `client_credentials`, caching, refresh, `AuthStyleInParams`, background ctx | ✓ SATISFIED | `auth.go`; `TestPartnerAuth*` |
| AUTH-02 | job 008 | Authorize URL with PKCE S256, state, wallet-linking params | ✓ SATISFIED | `authcode.go`; `TestAuthCodeURLWithWalletLinking`, `TestAuthCodeURLFreshPerCall` |
| AUTH-03 | job 009 | Exchange code + verifier for user tokens | ✓ SATISFIED | `exchange.go`; `TestExchangeReturnsUserTokens`, `TestExchangeRequestShape` |
| AUTH-04 | job 010 | Per-user client, auto refresh, persistence callback | ✓ SATISFIED | `user.go`; `TestForUser*`. WR-02, WR-04 and the STATE.md lock-across-callback concern are warnings |
| AUTH-05 | job 011 | Any `oauth2.TokenSource` | ✓ SATISFIED | `auth.go` `WithTokenSource`; `TestTokenSource*` (but see CR-01 path b) |
| AUTH-06 | job 012 | `GET /auth/context` | ✓ SATISFIED | `authcontext.go`; `TestAuthContext*` |
| HELP-01 | job 013 | Explicit chain ID and sandbox/production helpers; no silent rewrite | ✓ SATISFIED | `chain.go`; no SDK caller of the helpers (grep); `TestChain*` |
| HELP-02 | job 014 | Normalize IBANs, short form | ✓ SATISFIED | `iban.go`; `TestNormalizeIBAN`, `TestIBANShort`, `ExampleIBAN_Short` |
| QUAL-01 | job 015 | httptest tests assert method, path, headers, body; CI runs offline | ✓ SATISFIED (CI on GitHub: human) | `setup_test.go` harness, 4 `*RequestShape` tests; offline docker run passed; workflow never run on GitHub |

All 15 requirement IDs assigned to Phase 1 are accounted for. REQUIREMENTS.md maps no other IDs to Phase 1, so there are no orphaned requirements.

### Anti-Patterns Found

No `TBD`/`FIXME`/`XXX`/`TODO`/`HACK`/`PLACEHOLDER` markers in any tracked Go file or the CI workflow. No stubs or empty implementations. All files are under 300 lines (largest: `exchange_test.go`, 298).

Open findings from `01-REVIEW.md`, re-checked against the code:

| File | Line | Pattern | Severity | Impact |
|---|---|---|---|---|
| `errors.go` | ~165-166 | Unchecked `resp.Request` dereference (CR-01) | 🛑 Blocker | Panic instead of `*APIError`; defeats SC4 (reproduced) |
| `errors.go` | ~192-202 | Any JSON object counts as a Monerium error; `{"error":"..."}` loses all diagnostics (WR-01) | ⚠️ Warning | `*APIError` still returned with correct status; details lost |
| `user.go` | ~151-152 | Any 400/401 on refresh -> `ErrReauthorizationRequired`, including `invalid_client` (WR-02) | ⚠️ Warning | Misleading sentinel; tied to the open Phase 5 sandbox question on `client_secret` |
| `errors.go` | ~177-188 | 2xx OAuth error becomes `*APIError` with `StatusCode: 200` (WR-03) | ⚠️ Warning | Contradicts the `APIError` doc contract |
| `user.go` | ~110-117 | `RefreshFunc` gets the cached token pointer (WR-04) | ⚠️ Warning | A caller that mutates `tok` corrupts the client |
| `request.go` | ~39-44 | Empty 2xx body with non-nil `out` -> `decode response: EOF` (WR-05) | ⚠️ Warning | Not hit by `/auth/context`; will matter for Phase 2-4 endpoints (204/202 responses) and the money-moving POSTs in Phase 3 |
| `.github/workflows/ci.yml` | 12-13 | No `timeout-minutes` (WR-06) | ⚠️ Warning | A hung test holds CI for 6 h |
| `amount.go` | 40-45 | `AmountFromRat` returns negative amounts `ParseAmount` rejects; nil panics (WR-07) | ⚠️ Warning | Money-formatting footgun for Phase 3 |
| various | — | IN-01..IN-06 (unreachable branches, zero-value `Client`, shared `DefaultTransport` vs doc claim, capture-channel hang, untrimmed credentials, JSON-escaped secret redaction) | ℹ️ Info | No success criterion affected |

STATE.md also lists known open concerns, all confirmed still present and none defeating a Phase 1 success criterion: the `unwrapURLError` over-unwrapping, the `userTokenSource` lock held across refresh and callback, CI action pinning and `persist-credentials`, and `Exchange` returning a printable `*oauth2.Token`.

### Human Verification Required

### 1. CI workflow on GitHub Actions

**Test:** Push `main` (or open a PR) and watch `.github/workflows/ci.yml`.
**Expected:** Both matrix jobs (oldstable = Go 1.26.x, stable = Go 1.27.x) pass, and the "Vet and test without network" step logs `outbound network is blocked`.
**Why human:** The workflow has never run on a hosted runner. It depends on `sudo sysctl` (AppArmor userns) and `unshare --net`, which were only simulated locally. The verifier confirmed the equivalent offline run in a `golang:1.26 --network none` container.

### Gaps Summary

One blocker, rooted in a single defect: the `*APIError` builder assumes `http.Response.Request` is always set. Only `net/http.Transport` guarantees that, and `http.Client` does not fill it for other RoundTrippers. The SDK explicitly supports caller-supplied HTTP clients (SC3, `WithHTTPClient` is documented as "the hook for proxies, custom timeouts and instrumentation") and caller token sources (AUTH-05). On those paths, a non-2xx response or a token `RetrieveError` without a request crashes the caller's goroutine instead of returning an inspectable error. SC4 is therefore not true as stated. The fix is small (pass the sent request into the builder, nil-guard `resp.Request`) and needs two regression tests. No later phase covers it, so it is not deferred.

Everything else that the goal needs is present, substantive, wired and backed by passing tests: environment-derived URLs, partner auth with token reuse and refresh, the full PKCE user flow with a refreshing per-user client and persistence callback, caller-supplied client/UA/token source without mutation, v2 `Accept`, context cancellation, no retries, secret redaction, string amounts, open enums, chain and IBAN helpers, and an offline httptest suite. The seven review warnings weaken diagnostics or later-phase robustness but do not falsify a Phase 1 criterion. WR-05 (empty 2xx body) should be fixed before Phase 2/3 endpoints build on `do`.

After the CR-01 fix, the expected status is `human_needed` (pending the first GitHub CI run).

---

_Verified: 2026-12-12T11:30:00Z_
_Verifier: Claude (gsd-verifier)_
