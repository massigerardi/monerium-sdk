---
phase: 01-client-foundation-authentication
verified: 2026-12-13T11:11:13Z
status: passed
score: 5/5 must-haves verified
covered_files: [".github/workflows/ci.yml", "AGENTS.md", "amount.go", "amount_test.go", "auth.go", "auth_errors_test.go", "auth_test.go", "authcode.go", "authcode_test.go", "authcontext.go", "authcontext_test.go", "chain.go", "chain_test.go", "client.go", "client_test.go", "doc.go", "environment.go", "errors.go", "errors_test.go", "example_test.go", "exchange.go", "exchange_test.go", "go.mod", "go.sum", "iban.go", "iban_test.go", "options.go", "options_test.go", "profile_types.go", "redact.go", "redact_format_test.go", "redact_test.go", "request.go", "request_body_test.go", "request_test.go", "retry_test.go", "setup_test.go", "tokensource_test.go", "types.go", "types_test.go", "user.go", "user_errors_test.go", "user_test.go"]
covered_digest: "v4:sha256:cc1dd900778360aa11022e709413380e203ee8bfa44ce953c1924f2f314c2b34"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 5/5
  gaps_closed: []
  gaps_remaining: []
  regressions: []
human_verification: []
---

# Phase 1: Client Foundation & Authentication Verification Report

**Phase Goal:** A Go backend can create a client for sandbox or production, authenticate as a partner or on behalf of a user, and make a typed call whose failures it can inspect.
**Verified:** 2026-12-13T11:11:13Z
**Status:** passed
**Re-verification:** Yes. This is a staleness refresh at HEAD `eac1504`, after factory jobs 017-051 edited files the previous report covered.

**Method note.** Phase 1 was built by factory jobs, not GSD plans, so there are no PLAN.md or SUMMARY.md files. The must-haves are the 5 ROADMAP success criteria, unchanged from the previous report, cross-checked against the 15 requirement IDs, 01-UAT.md, 01-SECURITY.md and 01-REVIEW-DISPOSITION.md. The base for "what changed" is `d91244a`, the commit that wrote the previous report's body (`verified: 2026-12-12T10:34:06Z`). A later commit (`4c4f3cc`) flipped its frontmatter to `passed` after the first GitHub CI run. The previous report had no `gaps:` and no `overrides:`, so there were no overrides to carry forward.

**What changed in covered files (`d91244a..HEAD`).** 14 of the 41 covered files changed. Every change was read:

| File | Change | Effect on Phase 1 truths |
|---|---|---|
| `redact.go` | Job 049 (`366bfe2`) added `Format` methods to `Credentials` and `AuthCodeRequest` (and to two later secret-holding types) through `formatRedacted`. `%#v` routes to `GoString`; every other verb routes to `String`. | Strengthens SC4. Before, verbs such as `%x` and `%d` fell through to fmt's struct printing and could print the secret. |
| `auth.go`, `authcode.go` | `json:"-"` on `Credentials.ClientSecret` and `AuthCodeRequest.Verifier` (`8c66539`). Doc comment updates. | Strengthens SC4: secrets are left out of `encoding/json` output too. |
| `request.go` | `do` now delegates to `doStatus`, then `receive`. `newRequest` was split into `newRequest` and `newBodyRequest`. Added `doEncoded` (multipart) and `pathSegment`. | Behaviour preserved. `send` is byte-identical: Accept v2, User-Agent, one `Do`, token-error mapping. Non-2xx still returns `newAPIError(req, resp)`. Empty 2xx is still tolerated. The leading-`/` host guard moved into `newBodyRequest` and still covers every path. |
| `authcontext.go` | `ProfileSummary` gained `Meta ProfileMeta` (`profile_types.go`). | Additive field; `TestAuthContextDecodesFixture` passes. |
| `client.go` | `version` bumped from `0.1.0` to `0.1.1`. | None; User-Agent tests use the constant. |
| `types.go` | New open enums: `OrderKind`, `CounterpartStandard`, `WebhookSubscriptionState`, `WebhookEventType`. | Same named-string pattern, so SC5's "unknown enums decode" still holds. |
| `go.mod` | `retract [v0.1.0, v0.1.1]` (owner decision, Phase 5). | None on behaviour. Still `go 1.26.0` and a single `require golang.org/x/oauth2 v0.38.0`. |
| `.github/workflows/ci.yml` | Jobs 048 and 050 added `timeout-minutes: 15` to every job (closes WR-06), offline vet and test of the `integration` module inside the same `unshare --net` block, and `lint` and `vuln` jobs. | SC5's offline test step is unchanged and now also covers the integration module. |
| `redact_test.go` | `TestSecretCredentialsFormatting` moved to the new `redact_format_test.go` and was widened from 9 to 17 verbs, by value and through a pointer. Added JSON-omission and logging tests. | The test was moved, not deleted. Coverage of SC4 is stronger. |
| `request_test.go` | Added `TestDoStatus*`. | Additive. |
| `doc.go`, `example_test.go`, `AGENTS.md` | Documentation and examples for Phases 2-5. | None. Examples compile and pass. |

The core Phase 1 files `errors.go`, `options.go`, `user.go`, `exchange.go`, `environment.go`, `amount.go`, `chain.go`, `iban.go` and `setup_test.go` are **unchanged** since `d91244a`.

Job 051's `RequestIBAN` change (`833f200`, `iban_request.go`) maps one specific 400 to `IBANRequestNotModified`. That mapping sits on top of the core error path and does not change it, so SC4 is unaffected.

**MVP-mode discrepancy (informational, carried forward).** ROADMAP marks Phase 1 `Mode: mvp`, but the goal is not a user story. As in earlier passes, this report uses standard goal-backward verification against the 5 success criteria.

## Goal Achievement

### Observable Truths

| # | Truth (roadmap success criterion) | Status | Evidence |
|---|---|---|---|
| 1 | `NewClient` with a required environment (Sandbox, Production or httptest URL) and partner credentials reads `GET /auth/context`; the token comes from the environment's token URL and is reused until it expires | ✓ VERIFIED | `environment.go` and the partner token path in `auth.go` are unchanged; the only `auth.go` edit is a struct tag. `AuthContext` still calls `c.do(GET, "/auth/context")`. Passing in this run: `TestNewClientDerivesURLs`, `TestAuthContextRequestShape`, `TestAuthContextDecodesFixture` (with the new `Meta` field), `TestAuthContextReusesPartnerToken`, `TestPartnerAuthReusesToken`, `TestPartnerAuthRefreshesExpiredToken` |
| 2 | User flow against a test server: authorize URL with PKCE S256, state and optional wallet-linking params; exchange code for tokens; per-user client that refreshes on its own and hands each new token to a persistence callback | ✓ VERIFIED | `exchange.go` and `user.go` are unchanged. `authcode.go` changed only its doc comments and the `json:"-"` tag on `Verifier`. Passing: all `TestAuthCodeURL*`, all 13 `TestExchange*` including `TestExchangeVerifierMatchesAuthCodeURLChallenge`, and all 19 `TestForUser*` including `TestForUserRefreshesExpiredToken`, `TestForUserCallbackRunsBeforeRequest` and `TestForUserConcurrentCallsRefreshOnce`; also `TestExchangeThenForUser` |
| 3 | Caller can supply own `*http.Client`, user agent or `oauth2.TokenSource`; caller's client never mutated; every request carries the v2 `Accept` header; a cancelled context aborts the call | ✓ VERIFIED | `options.go` is unchanged. `send` in `request.go:129-141` is unchanged and still sets `Accept: application/vnd.monerium.api-v2+json` on every request. All request builders (`newRequest`, `doEncoded`) go through `newBodyRequest`, which uses `http.NewRequestWithContext(ctx, …)`. Passing: `TestWithHTTPClientDoesNotMutateCaller`, `TestWithUserAgentAppends`, `TestTokenSourceSendsToken`, `TestDoSendsAcceptAndUserAgent`, `TestDoPreCancelledContext`, `TestDoCancelWhileWaitingForHeaders` |
| 4 | A failing call returns an `*APIError` reachable with `errors.As` (status, code, message, field errors, Retry-After) for JSON, HTML, empty and non-JSON bodies; nothing is retried; tokens and secrets never appear in errors, logs or `%+v` | ✓ VERIFIED (strengthened) | `errors.go` is unchanged. `receive` (`request.go:60-77`) still returns `newAPIError(req, resp)` for every non-2xx response, and `send` still maps token errors through `newTokenAPIError`. Job 049's `Format` methods make `Credentials` and `AuthCodeRequest` redact under every fmt verb, and `json:"-"` keeps the secrets out of JSON. Passing: `TestAPIErrorJSONValidation`, `TestAPIErrorNonJSONBodies`, `TestAPIErrorRetryAfter`, `TestAPIErrorResponseWithoutRequest`, `TestTokenAPIErrorResponseWithoutRequest`, 5 `TestNoRetry*`, 12 `TestSecret*` (including `TestSecretCredentialsFormatting` over 17 verbs × value/pointer, `TestSecretAuthCodeRequestFormatting` and `TestSecretFieldsLeftOutOfJSON`), `TestAuthCodeRequestRedactsVerifier`, `TestExchangeScrubsCodeAndVerifier`, `TestForUserScrubsRefreshToken`. An independent probe (Spot-Checks) confirmed redaction when the types are nested in structs, slices and maps, used with width/precision flags, wrapped with `fmt.Errorf`, or formatted as a nil pointer |
| 5 | Amounts are strings, unknown enum values decode without error; explicit helpers map chain IDs to names, sandbox to production chains, IBANs to normalized and shortened forms; the httptest suite (method, path, headers, body) runs in CI with no network | ✓ VERIFIED | `amount.go`, `chain.go`, `iban.go` and `setup_test.go` are unchanged. The `types.go` additions follow the same open named-string pattern. Passing: `TestParseAmount`, `TestEnumsDecodeUnknownValues`, `TestChainFromID`, `TestChainProductionEquivalent`, `TestChainSandboxEquivalent`, `TestChainEquivalentRoundTrip`, `TestNormalizeIBAN`, `TestIBANShort`, `TestIBANValid`. **CI evidence:** GitHub Actions run `49101168428` on `39c583c` (origin/main) passed `test (oldstable)` on go1.26.12 and `test (stable)` on go1.27.5, and both logs print `outbound network is blocked`; `lint` and `vuln` passed too. `39c583c..HEAD` touches only `.planning/` files, so the run covers HEAD's code |

**Score:** 5/5 truths verified (0 present, behavior-unverified)

### Advisory (New Scope, Unevidenced)

None. The changed files raised no new blocker-class finding (see Anti-Patterns).

### Required Artifacts

| Artifact | Expected | Status | Details |
|---|---|---|---|
| `client.go`, `environment.go`, `options.go` | Client construction, environments, options | ✓ VERIFIED | Only the version constant changed |
| `auth.go`, `authcode.go`, `exchange.go`, `user.go`, `authcontext.go` | Partner auth, auth-code URL, exchange, per-user client, `/auth/context` | ✓ VERIFIED | Tag, doc and additive field changes only |
| `request.go` | Request core | ✓ VERIFIED | Refactored into `do`/`doStatus`/`receive`/`newBodyRequest`; behaviour of the Phase 1 path preserved (see the table above). 173 lines |
| `errors.go` | `*APIError`, sentinels, builders | ✓ VERIFIED | Unchanged. 229 lines |
| `redact.go` | Redaction for fmt, slog and token errors | ✓ VERIFIED | `Format` added. 200 lines |
| `amount.go`, `types.go`, `chain.go`, `iban.go` | Money, enums, helpers | ✓ VERIFIED | Only additive enums in `types.go` |
| `setup_test.go` + `*_test.go` | httptest suite | ✓ VERIFIED | 412 top-level tests pass, none fail, none skipped |
| `.github/workflows/ci.yml` | Offline CI on oldstable/stable | ✓ VERIFIED | Executed on GitHub and passing (run `49101168428`) |

### Key Link Verification

| From | To | Via | Status | Details |
|---|---|---|---|---|
| `NewClient` | partner token source | `authenticateHTTPClient` -> `newPartnerHTTPClient` -> `oauth2.Transport` | WIRED | Unchanged |
| `NewClient` | caller `TokenSource` | `newTokenSourceHTTPClient` -> `ReuseTokenSource` -> `oauth2.Transport` | WIRED | Unchanged |
| `ForUser` | refresh callback | `userTokenSource.Token` -> `onRefresh(context.Background(), token)` | WIRED | `user.go` unchanged |
| `AuthContext` | `/auth/context` | `c.do(GET)` -> `doStatus` -> `newRequest` -> `receive` -> `send` -> `httpClient.Do` | WIRED | Extra indirection, same chain |
| `receive` (non-2xx) | `*APIError` | `newAPIError(req, resp)` | WIRED | `request.go:67` |
| `send` (token error) | `*APIError` | `newTokenAPIError(unwrapURLError(err))` | WIRED | Unchanged |
| `fmt` verbs on `Credentials`/`AuthCodeRequest` | redacted text | `Format` -> `formatRedacted` -> `String`/`GoString` | WIRED | New; covers every verb, by value and through a pointer |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|---|---|---|---|---|
| `AuthContext` | `out AuthContext` (now including `Meta`) | JSON decode of the `/auth/context` body in `receive` | Yes | ✓ FLOWING |
| `APIError` fields | status, code, message, errors, Retry-After, method, path | Response and sent request (`errors.go`, unchanged) | Yes | ✓ FLOWING |
| `RefreshFunc` token | `token` | oauth2 refresh response | Yes | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---|---|---|---|
| Build and vet | `go build ./... && go vet ./...` (go1.27.4 local) | exit 0 | ✓ PASS |
| Full suite, run once | `go test -race -count=1 -v ./...` (output saved, then grepped per named test) | exit 0; 412 top-level PASS, 0 FAIL, 0 SKIP; `ok` for the root, `moneriumtest`, `webhook` and 3 example packages | ✓ PASS |
| Formatting, tidy, lint, file sizes | `gofmt -l .`; `go mod tidy -diff`; `golangci-lint run ./...`; `wc -l` on all `.go` files | empty; exit 0; `0 issues.`; no file over 300 lines | ✓ PASS |
| Offline CI on the Go 1.26 floor and on 1.27 | `gh run view 49101168428` (read-only) | 4/4 jobs success; go1.26.12 and go1.27.5; `outbound network is blocked` in both test jobs | ✓ PASS |
| Redaction edge cases (nested struct `%+v`/`%#v`, slice, map, `%10.3s`/`%-q`/`%x`, nil pointer, `fmt.Errorf` wrap) | scratch `TestProbeNestedRedaction` in a `git archive HEAD` copy at `/private/tmp/claude-501/s/225014904248/scratchpad/probe` | no secret and no hex-encoded secret in any output; the nil pointer prints `<nil>` | ✓ PASS |

The repository was not modified by the probes.

### Probe Execution

Step 7c: SKIPPED. No `scripts/*/tests/probe-*.sh` exist, and no probe scripts are declared for this phase.

### Requirements Coverage

| Requirement | Source | Description | Status | Evidence |
|---|---|---|---|---|
| CORE-01 | job 001 | `NewClient(env, opts...)`, env required, token URL derived | ✓ SATISFIED | `TestNewClientDerivesURLs` |
| CORE-02 | job 002 | Custom `*http.Client` and user agent; caller's client never mutated | ✓ SATISFIED | `TestWithHTTPClientDoesNotMutateCaller`, `TestWithUserAgentAppends` |
| CORE-03 | job 003 | v2 `Accept` on every request; ctx cancellation and deadlines | ✓ SATISFIED | `send` unchanged; `TestDoSendsAcceptAndUserAgent`, `TestDoCancelWhileWaitingForHeaders` |
| CORE-04 | jobs 004, 016 | `*APIError` via `errors.As`; HTML, empty and non-JSON bodies | ✓ SATISFIED | `TestAPIError*` |
| CORE-05 | job 005 | `Amount` string type; open enums | ✓ SATISFIED | `TestParseAmount`, `TestEnumsDecodeUnknownValues` |
| CORE-06 | jobs 007, 049 | No retries; no secrets in logs, `%+v`, errors | ✓ SATISFIED | `TestNoRetry*`, `TestSecret*`; strengthened by job 049 |
| AUTH-01 | job 006 | Partner `client_credentials`, caching, refresh | ✓ SATISFIED | `TestPartnerAuth*` |
| AUTH-02 | job 008 | Authorize URL with PKCE S256, state, wallet-linking params | ✓ SATISFIED | `TestAuthCodeURL*` |
| AUTH-03 | job 009 | Exchange code + verifier | ✓ SATISFIED | `TestExchange*` |
| AUTH-04 | job 010 | Per-user client, auto refresh, persistence callback | ✓ SATISFIED | `TestForUser*` |
| AUTH-05 | jobs 011, 016 | Any `oauth2.TokenSource` | ✓ SATISFIED | `TestTokenSourceSendsToken`, `TestTokenAPIErrorResponseWithoutRequest` |
| AUTH-06 | job 012 | `GET /auth/context` | ✓ SATISFIED | `TestAuthContext*` |
| HELP-01 | job 013 | Explicit chain helpers; no silent rewrite | ✓ SATISFIED | `TestChain*` |
| HELP-02 | job 014 | Normalize IBANs, short form | ✓ SATISFIED | `TestIBAN*`, `TestNormalizeIBAN` |
| QUAL-01 | jobs 015, 048, 050 | httptest tests; CI runs offline | ✓ SATISFIED | Suite passes; GitHub run `49101168428` offline on both Go versions |

All 15 requirement IDs mapped to Phase 1 in REQUIREMENTS.md are accounted for and marked Complete there. No other IDs map to Phase 1, so no requirement is orphaned.

### Decision Coverage

Not evaluated. `check.decision-coverage-verify` reports "the phase directory holds no PLAN or SUMMARY files, so nothing was scanned". This is expected for a factory-built phase, and the gate is non-blocking.

### Anti-Patterns Found

No `TBD`/`FIXME`/`XXX`/`TODO`/`HACK`/`PLACEHOLDER` markers appear in any changed covered file. No Go file exceeds 300 lines.

| File | Line | Pattern | Severity | Impact |
|---|---|---|---|---|
| `.github/workflows/ci.yml` | 14 | WR-06: no `timeout-minutes` | ✅ Resolved | Job 050 (`49c78dd`) added `timeout-minutes: 15` to every job. 01-REVIEW-DISPOSITION.md and 01-SECURITY.md (T-01-38) still list it as open; they are stale on this one item |
| `redact.go` | 134-142 | `formatRedacted` ignores width, precision and flags | ℹ️ Info | Intended and documented; it only changes padding, never what is printed |
| `errors.go` | — | WR-01, WR-03 | ⚠️ Warning (open) | File unchanged; same assessment as before; SC4 still holds |
| `user.go` | — | WR-02 (accepted R-06), WR-04 | ⚠️ Warning (open) | File unchanged |
| `amount.go` | 40-45 | WR-07 | ⚠️ Warning (open) | File unchanged |
| various | — | IN-01..IN-06 | ℹ️ Info (open) | IN-06 (JSON-escaped redaction) is unchanged; the code paths it concerns were not touched |

None of the open warnings falsifies a Phase 1 success criterion. All of them sit in files that did not change since the previous pass, and none is a carried-forward gap, so they stay non-blocking.

### Human Verification Required

None. The single item from the previous pass, the first GitHub Actions run of `ci.yml`, has since been observed. UAT test 6 recorded run `48964385069`, and this pass independently confirmed run `49101168428` on the current code. Phase 1 is a foundation and library phase with no user-facing UI.

### Gaps Summary

No gaps. The later factory jobs did not break or weaken any Phase 1 truth:

- **Job 049 strengthened SC4.** `Credentials` and `AuthCodeRequest` now redact under every fmt verb (17 verbs, by value and through a pointer), and their secret fields are left out of JSON.
- **Job 050 strengthened SC5 and closed WR-06.** CI now has timeouts and lint and vuln jobs, and the offline step also vets and tests the integration module.
- **Job 051's `RequestIBAN` change is endpoint-local.** It leaves the shared error path alone.
- **The `request.go` refactor from Phases 2-3 kept the Phase 1 contract.** `send` is identical, non-2xx still builds an `*APIError` from the sent request, and the leading-`/` host guard still applies to every request.

Behaviour was confirmed with one full race run (412 tests, 0 failures), vet, gofmt, tidy and lint, a GitHub CI run with the network blocked on Go 1.26.12 and 1.27.5, and an independent redaction probe.

---

_Verified: 2026-12-13T11:11:13Z_
_Verifier: Claude (gsd-verifier)_
