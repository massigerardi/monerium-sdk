---
gsd_state_version: "1.0"
milestone: v0.1.0
current_phase: 1
current_phase_name: Client Foundation & Authentication
status: executing
stopped_at: Session resumed, proceeding to /factory next (CORE-06)
last_updated: "2026-12-12T09:00:00.000Z"
last_activity: 2026-12-12
last_activity_desc: Phase 1 at 6/15 requirements (factory jobs 001-006 merged)
state_head: 94dcd7ea04ef0f96092c55ea62b18e4e086841f7
progress:
  total_phases: 5
  completed_phases: 0
  total_plans: 0
  completed_plans: 0
---

# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-12-11)

**Core value:** A Go backend can authenticate (as partner or on behalf of a user) and move money end to end through Monerium (link an address, get an IBAN, place and track orders), with correct types, against sandbox and production.
**Current focus:** Phase 1: Client Foundation & Authentication

## Current Position

Phase: 1 of 5 (Client Foundation & Authentication)
Plan: built via /factory (no PLAN.md); 6 of 15 requirements merged
Status: In progress
Last activity: 2026-12-12 — CORE-01..05 and AUTH-01 merged; next: CORE-06

Progress: [░░░░░░░░░░] 0%

## Performance Metrics

**Velocity:**
- Total plans completed: 0
- Average duration: -
- Total execution time: 0.0 hours

**By Phase:**

| Phase | Plans | Total | Avg/Plan |
|-------|-------|-------|----------|
| - | - | - | - |

**Recent Trend:**
- Last 5 plans: -
- Trend: -

*Updated after each plan completion*

## Accumulated Context

### Decisions

Decisions are logged in PROJECT.md Key Decisions table.
Recent decisions affecting current work:

- [Roadmap]: 5 phases (coarse). The research's Profiles and Wallets/IBANs phases are merged, and so are its Sandbox and Release phases. Orders and Webhooks stay separate for focused review.
- [Roadmap]: HELP-01 (chain helpers) and HELP-02 (IBAN helpers) sit in Phase 1, so Orders (Phase 3) depends only on Phase 1 and runs in parallel with Phase 2.
- [Roadmap]: QUAL-01 (httptest harness and offline CI) sits in Phase 1, so every later endpoint job reuses one test convention.
- [Roadmap]: Phases are built with `/factory from-gsd <phase>`, one requirement per job. A phase's jobs wait for all unticked requirements of the phases named in its `Depends on` line.

### Pending Todos

None yet.

### Blockers/Concerns

- [Phase 1]: Sandbox spot-check still needed: does `/auth/token` need the v2 `Accept` header, and is `AuthStyleInParams` accepted?
- [Phase 1 / AUTH-01, AUTH-05]: Errors from `WithCredentials` (and any credential option) must never contain the client secret; option errors are passed through unchanged by `NewClient`. (factory review, job 001)
- [Phase 1 / AUTH-01, AUTH-05]: Once the OAuth transport adds the bearer token, the SDK's internal copy of the HTTP client must refuse redirects to a different host, without changing the caller's client. Go's header stripping does not protect a token injected by the transport. (factory review, job 002)
- [Phase 1+ / all endpoint jobs]: `newRequest` joins `baseURL + path` and trusts `path` to start with `/`; a missing slash could send the request (and token) to another host. Add a leading-`/` check in `newRequest`, and escape every id in a path with `url.PathEscape`. (factory review, job 003)
- [Phase 1 / AUTH-01]: Map token-endpoint failures (`*oauth2.RetrieveError`) into `*APIError`, keeping the original in the chain (D-12). `newAPIError` assumes `resp.Request` is set; set it on any response the SDK builds itself. (job 004)
- [Phase 1 / CORE-06]: `APIError.Error()` includes Monerium's `status` and `message` verbatim, and `Body`/`Errors` hold server-supplied text. Decide how these are cleaned (control characters, echoed request data) in error strings, `%+v` and logs. (factory review, job 004)
- [Phase 1 / CORE-06]: The `*oauth2.RetrieveError` reachable through `APIError.Unwrap` keeps `Response.Request`, and its `GetBody` can rebuild the token request form, including `client_secret`. Error-chain inspection must not expose the client secret: cut that path, e.g. by not keeping the original request on the wrapped error. (factory security review, job 006)
- [Phase 1 / AUTH-04 follow-up]: `userTokenSource` holds its lock across the refresh and the caller's `RefreshFunc`, with no deadline; a hung callback blocks every call on that user client. Document in the `ForUser`/`RefreshFunc` godoc that callers must bound the callback with their own deadline. Also: callback error text is passed through verbatim, so the godoc should warn not to put tokens in it. (factory security review, job 010)
- [Phase 1 / CORE-04 bug]: `unwrapURLError` (`request.go`) strips the outer layers of any error wrapping a `*url.Error`. A `RefreshFunc` error that wraps a `*url.Error` (storage reached over HTTP) loses the "refresh callback" wrapper and the caller's own error, so `errors.Is` on it fails. Only unwrap `*url.Error` values produced by the SDK's own transport. (factory security review, job 010)
- [v0.1.0 / AUTH-03, D-02]: `Exchange` returns `*oauth2.Token`, which prints access and refresh tokens with `%v`; the SDK cannot redact that type. Accepted for now (godoc warns callers); revisit before tagging v0.1.0 whether to return a redacting wrapper. (job 009, approved by user)
- [v2 / RTRY-01]: `RetryAfter` has no upper cap; any future retry transport must cap it before sleeping. (factory review, job 004)
- [Phase 3]: Research recommended. The redeem timestamp format (RFC3339 UTC, seconds zeroed) and order `id` dedupe behaviour are unconfirmed. Don't advertise retry safety in godoc until Phase 5 tests them.
- [Phase 4]: Research recommended. Open questions: whether the signing input is "minified JSON" or the raw body, the multi-signature separator, and whether retries refresh `webhook-timestamp`. The last one decides the tolerance default (off for v0.1.0).
- [Phase 5 / AUTH-03, AUTH-04]: Sandbox check: do Monerium's `authorization_code` and `refresh_token` grants require `client_secret`? (`ForUser` refreshes also send none.) `Exchange` sends only `client_id`, `code`, `code_verifier`, `redirect_uri`; if the secret is required, add it in `exchange.go` and to the scrubbed secrets. (job 009)
- [Phase 5]: Research recommended. The sandbox profile approval flow is needed for the IBAN and order tests. Sandbox findings may require fixes in earlier phases (insert decimal phases if needed).

## Deferred Items

Items acknowledged and deferred at milestone close, most recent first:

| Category | Item | Status | Deferred At | Milestone |
|----------|------|--------|-------------|-----------|
| *(none)* | | | | |

## Session Continuity

Last session: 2026-12-12T09:00:00.000Z
Stopped at: Session resumed, proceeding to /factory next (CORE-06)
Resume file: None
