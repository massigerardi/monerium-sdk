---
phase: 01-client-foundation-authentication
verified: 2026-12-12T10:34:06Z
status: human_needed
score: 5/5 must-haves verified
covered_files: [".github/workflows/ci.yml", "AGENTS.md", "amount.go", "amount_test.go", "auth.go", "auth_errors_test.go", "auth_test.go", "authcode.go", "authcode_test.go", "authcontext.go", "authcontext_test.go", "chain.go", "chain_test.go", "client.go", "client_test.go", "doc.go", "environment.go", "errors.go", "errors_test.go", "example_test.go", "exchange.go", "exchange_test.go", "go.mod", "go.sum", "iban.go", "iban_test.go", "options.go", "options_test.go", "redact.go", "redact_test.go", "request.go", "request_body_test.go", "request_test.go", "retry_test.go", "setup_test.go", "tokensource_test.go", "types.go", "types_test.go", "user.go", "user_errors_test.go", "user_test.go"]
covered_digest: "v4:sha256:301e391cd92525fa30add7686770b60a2579e78a067413f20022c655fe0f567a"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: gaps_found
  previous_score: 4/5
  gaps_closed:
    - "A failing call returns an *APIError reachable with errors.As (status, code, message, field errors, Retry-After) for JSON, HTML, empty and non-JSON bodies; nothing is retried, and tokens and secrets never appear in errors, logs or %+v output. (CR-01 nil resp.Request panic, closed by factory job 016, merge e2eff1f)"
  gaps_remaining: []
  regressions: []
human_verification:
  - test: "Push main (or open a PR) and watch .github/workflows/ci.yml run on GitHub Actions"
    expected: "Both matrix jobs (oldstable = Go 1.26.x, stable = Go 1.27.x) pass, and the log of the 'Vet and test without network' step prints 'outbound network is blocked'"
    why_human: "The workflow has never run on a hosted runner. origin/main holds only the initial LICENSE commit, and local main is 91 commits ahead. The workflow relies on sudo sysctl (AppArmor userns) and unshare --net, which were only simulated locally. The verifier reproduced the offline run in a golang:1.26 container with --network none but cannot observe GitHub's runner."
---

# Phase 1: Client Foundation & Authentication Verification Report

**Phase Goal:** A Go backend can create a client for sandbox or production, authenticate as a partner or on behalf of a user, and make a typed call whose failures it can inspect.
**Verified:** 2026-12-12T10:34:06Z
**Status:** human_needed
**Re-verification:** Yes, after gap closure (factory job 016, merge `e2eff1f`, commits `5e051df` and `f05eeb7`; HEAD `f780036`)

**Method note.** This phase was built through the factory workflow (jobs 001-016), not GSD plans, so there are no PLAN.md or SUMMARY.md files. The must-haves are the 5 roadmap success criteria from the previous report, cross-checked against the 15 requirement texts. Job 016's `spec.md` and `decision.md` were treated as claims only. The closed gap was re-verified at full depth, with independent probes in a scratch copy. The other 4 criteria got a regression check: diff scope, the full test suite run once, and the named tests.

**Timestamp note.** The previous report's `verified: 2026-12-12T11:30:00Z` is later than its own commit (`8c1238c`, 2026-12-12T10:10:14Z). This pass therefore uses the commit range `8c1238c..HEAD`, not that timestamp, to decide what changed. In that range only `errors.go`, `request.go`, `errors_test.go`, `request_test.go`, `request_body_test.go` and `01-REVIEW-DISPOSITION.md` changed.

**MVP-mode discrepancy (informational, carried forward).** ROADMAP marks Phase 1 `Mode: mvp`, but the goal is not a user story. As in the previous pass, this report uses standard goal-backward verification against the 5 success criteria.

## Goal Achievement

### Observable Truths

| # | Truth (roadmap success criterion) | Status | Evidence |
|---|---|---|---|
| 1 | `NewClient` with a required environment (Sandbox, Production or httptest URL) and partner credentials reads `GET /auth/context`; the token comes from the environment's token URL and is reused until it expires | ✓ VERIFIED (regression check) | `client.go`, `auth.go` and `authcontext.go` are unchanged since the previous pass. Named tests pass in this run: `TestAuthContextReusesPartnerToken`, `TestAuthContextRequestShape`, plus the full suite (163 PASS, 0 FAIL) |
| 2 | User flow against a test server: authorize URL with PKCE S256, state and optional wallet-linking params; exchange code for tokens; per-user client that refreshes on its own and hands each new token to a persistence callback | ✓ VERIFIED (regression check) | `authcode.go`, `exchange.go` and `user.go` are unchanged. `TestForUserRefreshesExpiredToken` and every `TestAuthCodeURL*`/`TestExchange*`/`TestForUser*` test pass. The shared error builder changed only for token errors with no `Request`, which these tests do not hit, so their behaviour is the same |
| 3 | Caller can supply own `*http.Client`, user agent or `oauth2.TokenSource`; caller's client never mutated; every request carries the v2 `Accept` header; a cancelled context aborts the call | ✓ VERIFIED (regression check) | `options.go` and `auth.go` are unchanged. In `request.go`, `send` and `newRequest` are unchanged; only `do`'s error and decode tail changed. `TestWithHTTPClientDoesNotMutateCaller` and `TestDoCancelWhileWaitingForHeaders` pass. The supported custom-transport and token-source configurations now also survive non-2xx responses (truth 4) |
| 4 | A failing call returns an `*APIError` reachable with `errors.As` (status, code, message, field errors, Retry-After) for JSON, HTML, empty and non-JSON bodies; nothing is retried; tokens and secrets never appear in errors, logs or `%+v` | ✓ VERIFIED (gap closed) | **Code:** `do` now calls `newAPIError(req, resp)` (`request.go:38`). `newAPIErrorFromBody(req, resp, data)` falls back to `resp.Request` when `req` is nil and fills Method/Path through a nil-safe `setRequest` (`errors.go:164-188`). `newTokenAPIError` passes `nil` (`errors.go:202`). No other `resp.Request` dereference remains in non-test code; `redact.go:109` already nil-checks. **Repo tests:** `TestAPIErrorResponseWithoutRequest` (custom RoundTripper, 500, no `Request` -> status 500, `GET`, `/orders`) and `TestTokenAPIErrorResponseWithoutRequest` (`WithTokenSource` -> `RetrieveError{Response: {401}}` -> `ErrUnauthorized`, `errors.As` reaches the `*oauth2.RetrieveError`, empty Method/Path) both pass. `TestAPIErrorJSONValidation`, `TestAPIErrorNonJSONBodies`, `TestAPIErrorRetryAfter`, `TestTokenSourceRetrieveErrorIsAPIError`, `TestPartnerAuthTokenErrorIsAPIError`, `TestNoRetry*` and `TestSecret*` pass unchanged. **Independent probe:** 6 nil-`Request` paths through the public API all return an `*APIError` and do not panic; on the pre-fix commit all 6 panicked (see Behavioral Spot-Checks) |
| 5 | Amounts are strings, unknown enum values decode without error; explicit helpers map chain IDs to names, sandbox to production chains, IBANs to normalized and shortened forms; the httptest suite (method, path, headers, body) runs in CI with no network | ✓ VERIFIED (GitHub CI run needs a human) | `amount.go`, `types.go`, `chain.go`, `iban.go`, `setup_test.go` and `.github/workflows/ci.yml` are unchanged. `TestEnumsDecodeUnknownValues` and the full suite pass. The offline run on the Go 1.26 floor was repeated this pass: `golang:1.26` (`go1.26.12`), `--network none`, curl to api.monerium.dev blocked, `go vet` + `go test -race -shuffle=on` gave `ok`. The workflow itself has never run on GitHub (human item) |

**Score:** 5/5 truths verified (0 present, behavior-unverified)

### Advisory (New Scope, Unevidenced)

None. The changed files raised no new blocker-class finding (see Anti-Patterns).

### Required Artifacts

| Artifact | Expected | Status | Details |
|---|---|---|---|
| `errors.go` | `*APIError`, sentinels, builders | ✓ VERIFIED | Previously ⚠️ DEFECT. `newAPIError(req, resp)`, `newAPIErrorFromBody(req, resp, data)` with fallback, and `setRequest` nil-guards `req` and `req.URL`. Doc comments on `APIError.Method`/`Path` describe the empty case. 229 lines |
| `request.go` | Request core (`do`, `newRequest`, `send`) | ✓ VERIFIED | `do` passes the sent request to the builder and treats `io.EOF` from the decoder as an empty 2xx body. Doc comment updated |
| `errors_test.go`, `request_test.go`, `request_body_test.go` | Regression tests for CR-01 and WR-05 | ✓ VERIFIED | 3 new tests plus a `truncated` case replacing the old `empty` case in `TestDoRejectsInvalidJSON`; all pass |
| `client.go`, `environment.go`, `options.go`, `auth.go`, `redact.go`, `authcode.go`, `exchange.go`, `user.go`, `authcontext.go`, `amount.go`, `types.go`, `chain.go`, `iban.go`, `setup_test.go`, `go.mod` | As in the previous report | ✓ VERIFIED (unchanged) | No diff in `8c1238c..HEAD` |
| `.github/workflows/ci.yml` | Offline CI on Go oldstable/stable | ✓ EXISTS, never executed on GitHub | Human item |

### Key Link Verification

| From | To | Via | Status | Details |
|---|---|---|---|---|
| `NewClient` | partner token source | `authenticateHTTPClient` -> `newPartnerHTTPClient` -> `oauth2.Transport` | WIRED | Unchanged |
| `NewClient` | caller `TokenSource` | `newTokenSourceHTTPClient` -> `ReuseTokenSource` -> `oauth2.Transport` | WIRED | Unchanged |
| `ForUser` | refresh callback | `userTokenSource.Token` -> `onRefresh(context.Background(), token)` | WIRED | Unchanged |
| `AuthContext` | `/auth/context` | `c.do(GET)` -> `send` -> `httpClient.Do` | WIRED | Unchanged |
| `do` (non-2xx) | `*APIError` | `newAPIError(req, resp)` -> `newAPIErrorFromBody` -> `setRequest(req)` | WIRED | Was PARTIAL. Now Method/Path come from the sent request whether or not `resp.Request` is set (probe a: `GET /auth/context`) |
| `send`/`Exchange`/`ForUser` (token error) | `*APIError` | `newTokenAPIError` -> `newAPIErrorFromBody(nil, retrieveErr.Response, ...)` | WIRED | Was PARTIAL. Uses `RetrieveError.Response.Request` when set (existing tests unchanged), and leaves Method/Path empty instead of panicking when it is nil (probes b-e) |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|---|---|---|---|---|
| `AuthContext` | `out AuthContext` | JSON decode of the `/auth/context` response body | Yes | ✓ FLOWING |
| `APIError` fields | `StatusCode`, `Code`, `Message`, `Errors`, `RetryAfter`, `Method`, `Path`, `Body` | Response status, headers and body, plus the sent request (or `resp.Request`) | Yes, including the nil-`Request` path (probe: `RetryAfter=7s` from header, status from response) | ✓ FLOWING |
| `RefreshFunc` token | `token` | `oauth2` refresh response | Yes | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---|---|---|---|
| Build, vet, full suite (Go 1.27.4 local), run once | `go build ./... && go vet ./... && go test -race -shuffle=on -count=1 -v ./...` (output saved and grepped) | exit 0; 163 top-level PASS (160 before + 3 new), 0 FAIL, 0 SKIP | ✓ PASS |
| Formatting, tidy, lint, file sizes | `gofmt -l .`; `go mod tidy -diff`; `golangci-lint run ./...`; `wc -l *.go` | no output; exit 0; `0 issues.`; largest `exchange_test.go` 298 | ✓ PASS |
| Offline suite on the Go 1.26 floor | AGENTS.md docker command (`golang:1.26`, `--network none`, `GOPROXY=off`) | `go1.26.12`, network blocked, `ok` | ✓ PASS |
| (a) Custom RoundTripper, 500 HTML body, no `Request` (`WithHTTPClient` + `WithTokenSource`), `AuthContext` | scratch probe `TestProbeNilRequest` | `*APIError` status 500, `GET`, `/auth/context`, `RetryAfter=7s` | ✓ PASS |
| (a2) Custom RoundTripper, 422 with nil `Body`, no `Request` | same | `*APIError` status 422, `GET`, `/auth/context` | ✓ PASS |
| (b) `WithTokenSource` returning `RetrieveError{Response: {401}}` with no `Request` | same | `*APIError` 401, `errors.Is ErrUnauthorized`, `errors.As *oauth2.RetrieveError`, Method/Path empty | ✓ PASS |
| (c) Partner credentials + custom RoundTripper, token endpoint 401 with no `Request` | same | `*APIError` 401, `ErrUnauthorized`, client secret absent from `%v`/`%+v` | ✓ PASS |
| (d) `Exchange` through a custom RoundTripper, 400 with no `Request` | same | `*APIError` 400, `RetrieveError` reachable | ✓ PASS |
| (e) `ForUser` refresh through a custom RoundTripper, 401 with no `Request` | same | `*APIError` 401, refresh token absent from `%v`/`%+v` | ✓ PASS |
| WR-05: empty 200 and 204 through `AuthContext`; truncated `{"id":` 200 | scratch probe `TestProbeEmpty2xx` | empty bodies return `nil` error; truncated body returns `monerium: GET /auth/context: decode response: unexpected EOF` | ✓ PASS |
| Control: same probe file against pre-fix commit `8c1238c` | `go test -run TestProbe` in a second scratch copy | all 6 nil-`Request` paths: `PANIC: runtime error: invalid memory address or nil pointer dereference`; empty 200/204: `decode response: EOF` | ✓ probe discriminates |

The probes ran in `/private/tmp/claude-501/s/832056624245/scratchpad/reverify` (HEAD) and `/private/tmp/claude-501/s/832056624245/scratchpad/reverify-control` (`8c1238c`), both `git archive` extracts. The repository was not modified, and `git status` stayed clean.

### Probe Execution

Step 7c: SKIPPED. No `scripts/*/tests/probe-*.sh` exist, and no probe scripts are declared for this phase.

### Requirements Coverage

| Requirement | Source | Description | Status | Evidence |
|---|---|---|---|---|
| CORE-01 | job 001 | `NewClient(env, opts...)`, env required, token URL derived | ✓ SATISFIED | Unchanged; suite passes |
| CORE-02 | job 002 | Custom `*http.Client` and user agent; caller's client never mutated | ✓ SATISFIED | Unchanged; `TestWithHTTPClientDoesNotMutateCaller` |
| CORE-03 | job 003 | v2 `Accept` on every request; ctx cancellation and deadlines | ✓ SATISFIED | `send` unchanged; `TestDoCancelWhileWaitingForHeaders`, `TestDoDeadlineWhileReadingBody` |
| CORE-04 | jobs 004, 016 | `*APIError` via `errors.As`; HTML, empty and non-JSON bodies handled | ✓ SATISFIED | Was BLOCKED (partial). CR-01 fixed and reproduced as fixed (probes a-e, two new repo tests). WR-01 and WR-03 remain open warnings |
| CORE-05 | job 005 | `Amount` string type; open enums decode unknown values | ✓ SATISFIED | Unchanged. WR-07 remains an open warning |
| CORE-06 | job 007 | No automatic retries; no secrets in logs, `%+v`, errors | ✓ SATISFIED | `TestNoRetry*`, `TestSecret*`; probes c and e confirm no secret in the new nil-`Request` error path |
| AUTH-01 | job 006 | Partner `client_credentials`, caching, refresh | ✓ SATISFIED | Unchanged; `TestPartnerAuth*` |
| AUTH-02 | job 008 | Authorize URL with PKCE S256, state, wallet-linking params | ✓ SATISFIED | Unchanged; `TestAuthCodeURL*` |
| AUTH-03 | job 009 | Exchange code + verifier for user tokens | ✓ SATISFIED | Unchanged; `TestExchange*`; probe d |
| AUTH-04 | job 010 | Per-user client, auto refresh, persistence callback | ✓ SATISFIED | Unchanged; `TestForUser*`; probe e. WR-02 and WR-04 remain open warnings |
| AUTH-05 | jobs 011, 016 | Any `oauth2.TokenSource` | ✓ SATISFIED | The CR-01 path b is now fixed (`TestTokenAPIErrorResponseWithoutRequest`, probe b) |
| AUTH-06 | job 012 | `GET /auth/context` | ✓ SATISFIED | `TestAuthContext*` |
| HELP-01 | job 013 | Explicit chain helpers; no silent rewrite | ✓ SATISFIED | Unchanged; `TestChain*` |
| HELP-02 | job 014 | Normalize IBANs, short form | ✓ SATISFIED | Unchanged; `TestIBAN*`, `TestNormalizeIBAN` |
| QUAL-01 | job 015 | httptest tests assert method, path, headers, body; CI runs offline | ✓ SATISFIED (GitHub CI: human) | Harness unchanged; offline docker run repeated and passed; workflow never run on GitHub |

All 15 requirement IDs assigned to Phase 1 are accounted for. REQUIREMENTS.md maps no other IDs to Phase 1, so no requirement is orphaned.

### Anti-Patterns Found

Changed files (`errors.go`, `request.go`, `errors_test.go`, `request_test.go`, `request_body_test.go`) contain no `TBD`/`FIXME`/`XXX`/`TODO`/`HACK`/`PLACEHOLDER` markers, and every Go file is under 300 lines.

| File | Line | Pattern | Severity | Impact |
|---|---|---|---|---|
| `errors.go` | 164-188 | CR-01 nil `resp.Request` dereference | ✅ Resolved | Fixed and reproduced as fixed |
| `request.go` | 43-46 | WR-05 empty 2xx body -> `decode response: EOF` | ✅ Resolved | Fixed; truncated bodies still fail |
| `errors.go` | `Error()` | A token error with no request reads `monerium:  : 401 Unauthorized` (empty method and path, double space; seen in probes b-e) | ℹ️ Info | Cosmetic only; status, sentinel and cause are intact. Job 016 accepted this explicitly (spec Assumptions; error-text changes are out of scope) |
| `request.go` | 43-46 | An empty 2xx body on `AuthContext` returns a zero-valued `*AuthContext` and a nil error | ℹ️ Info | Intended by WR-05's fix. Callers cannot tell an empty 200 from an empty profile list. Job 016's security reviewer noted the same for future endpoints; worth recalling when Phase 2-4 add methods whose zero value is misleading |
| `errors.go` | ~192-202 (`setBody`) | WR-01: non-Monerium JSON error body discarded | ⚠️ Warning (open) | Unchanged from the previous pass; no Phase 1 criterion defeated |
| `user.go` | ~151-152 | WR-02: any 400/401 on refresh -> `ErrReauthorizationRequired` | ⚠️ Warning (open) | Unchanged |
| `errors.go` | `newTokenAPIError` | WR-03: 2xx OAuth error -> `StatusCode: 200` | ⚠️ Warning (open) | Unchanged |
| `user.go` | ~110-117 | WR-04: `RefreshFunc` gets the cached token pointer | ⚠️ Warning (open) | Unchanged |
| `.github/workflows/ci.yml` | 12-13 | WR-06: no `timeout-minutes` | ⚠️ Warning (open) | Unchanged |
| `amount.go` | 40-45 | WR-07: `AmountFromRat` negative/nil | ⚠️ Warning (open) | Unchanged |
| various | — | IN-01..IN-06 | ℹ️ Info (open) | Unchanged |

None of the open warnings is a carried-forward gap, and none of them falsifies a Phase 1 success criterion. The previous pass assessed them the same way; their files (`user.go`, `amount.go`, `ci.yml`) were not modified in this round. The `errors.go` warnings (WR-01, WR-03) sit in a modified file, but job 016 did not touch their code paths, and neither defeats SC4: an `*APIError` with the correct status is still returned. They stay warnings and do not block.

### Human Verification Required

### 1. CI workflow on GitHub Actions

**Test:** Push `main` (or open a PR) and watch `.github/workflows/ci.yml`.
**Expected:** Both matrix jobs (oldstable = Go 1.26.x, stable = Go 1.27.x) pass, and the "Vet and test without network" step logs `outbound network is blocked`.
**Why human:** The workflow has never run on a hosted runner. `origin/main` holds only the initial LICENSE commit (`5284a87`), and local `main` is 91 commits ahead. The workflow depends on `sudo sysctl` (AppArmor userns) and `unshare --net`, which were only simulated locally. The verifier repeated the equivalent offline run in a `golang:1.26 --network none` container and it passed.

### Gaps Summary

The single blocker from the previous pass is closed. The CR-01 root cause, the `*APIError` builder assuming `http.Response.Request` is always set, is fixed in code on `main`. `do` passes the request it sent, the builder falls back to `resp.Request`, and `setRequest` tolerates a nil request or URL. The verifier reproduced the fix independently through the public API on six configurations that previously panicked: a custom RoundTripper with and without a body, a token source returning a request-less `RetrieveError`, and partner-token, `Exchange` and `ForUser`-refresh errors through a custom transport. All now return an inspectable `*APIError` with the right status, sentinel and cause, and no secrets in the output. The same probe panics on all six against the pre-fix commit, so it is a valid discriminator. WR-05 (empty 2xx body) is fixed too, and truncated bodies still fail.

The other four criteria show no regression. Their implementation files are unchanged, and the full suite (163 tests, race, shuffle), lint, format, tidy and the offline Go 1.26 container run all pass. All 15 requirement IDs are satisfied.

Status is `human_needed`, not `passed`, for one reason only: the first GitHub Actions run of `.github/workflows/ci.yml` has not happened, because nothing has been pushed.

---

_Verified: 2026-12-12T10:34:06Z_
_Verifier: Claude (gsd-verifier)_
