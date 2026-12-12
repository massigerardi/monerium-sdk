---
gsd_state_version: "1.0"
milestone: v0.1.0
current_phase: 2
current_phase_name: Profiles, Addresses & IBANs
status: planning
stopped_at: Phase 1 complete, ready to plan Phase 2
last_updated: "2026-12-12T10:44:13.806Z"
last_activity: 2026-12-12
last_activity_desc: Phase 1 complete, transitioned to Phase 2
state_head: c6617b3191341561ce60f3570b3969da6c1b2e70
progress:
  total_phases: 5
  completed_phases: 1
  total_plans: 0
  completed_plans: 0
  percent: 20
---

# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-12-11)

**Core value:** A Go backend can authenticate (as partner or on behalf of a user) and move money end to end through Monerium (link an address, get an IBAN, place and track orders), with correct types, against sandbox and production.
**Current focus:** Phase 1 complete and verified (UAT 6/6, VERIFICATION passed, SECURITY threats_open 0); next are Phases 2 and 3 (parallel) via `/factory from-gsd 2` and `/factory from-gsd 3`. Open Phase 1 review findings (WR-01..04, WR-06, WR-07, IN-01..06) and non-blocking threats T-01-31..38 are tracked in the phase's 01-REVIEW-DISPOSITION.md and 01-SECURITY.md

## Current Position

Phase: 2 of 5 (Profiles, Addresses & IBANs)
Plan: Not started
Status: Ready to plan
Last activity: 2026-12-12 — Phase 1 complete, transitioned to Phase 2

Progress: [██░░░░░░░░] 20% (1 of 5 phases)

## Performance Metrics

**Velocity:**
- Total plans completed: 0
- Average duration: -
- Total execution time: 0.0 hours

**By Phase:**

| Phase | Plans | Total | Avg/Plan |
|-------|-------|-------|----------|
| 1 | 0 | - | - |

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
- [Phase 1 / AUTH-02]: `Credentials` has no `Scopes` field (deviates from D-01; `/auth` takes no scope today). Wallet-linking params `address`, `signature`, `chain` are sent on `/auth` though Monerium's current docs no longer list them. (job 008, approved by user)
- [Phase 1 / AUTH-03, AUTH-04]: `Exchange` and `ForUser` refreshes send no `client_secret`. (jobs 009, 010, approved by user)
- [Phase 1 / AUTH-04]: The refresh callback runs with a background context, before the triggering request; on callback failure the new token is held and re-offered on the next call. 400/401 from refresh, a missing refresh token or a nil token match `ErrReauthorizationRequired`. (job 010, approved by user)
- [Phase 1 / AUTH-05]: `WithTokenSource` and `WithCredentials` are mutually exclusive; allowing both later is non-breaking. (job 011, approved by user)
- [Phase 1 / AUTH-06]: Endpoint methods live directly on `*Client` (`AuthContext`), not on per-resource services. Phase 2 should confirm or change this pattern before adding endpoints.
- [Phase 1 / HELP-01]: Chain pairing returns `(Chain, bool)`; a chain already on the requested side returns itself. `ChainFromID` takes `int64`. (job 013)
- [Phase 1 / HELP-02]: `IBAN.Valid()` accepts only normalized values; callers use `NormalizeIBAN(s).Valid()`. The name `IBAN` is the string type (D-15), so the Phase 2 IBAN resource model needs another name (e.g. `IBANObject`). (job 014)

### Pending Todos

None yet.

### Blockers/Concerns

- [Phase 2+ / all endpoint jobs]: `newRequest` rejects paths without a leading `/` (job 006). Every id put into a path must still be escaped with `url.PathEscape`. (factory review, job 003)
- [Phase 1 follow-up / AUTH-04]: `userTokenSource` holds its lock across the refresh and the caller's `RefreshFunc`, with no deadline; a hung callback blocks every call on that user client. Document in the `ForUser`/`RefreshFunc` godoc that callers must bound the callback with their own deadline, and must not put tokens in the callback's error text (passed through verbatim). (factory security review, job 010)
- [Phase 1 follow-up / CORE-04 bug]: `unwrapURLError` (`request.go`) strips the outer layers of any error wrapping a `*url.Error`. A `RefreshFunc` or custom `TokenSource` error that wraps a `*url.Error` loses its wrapper and the caller's own error, so `errors.Is` on it fails. Only unwrap `*url.Error` values produced by the SDK's own transport. (factory security review, job 010)
- [Phase 3 / signature messages]: `NormalizeIBAN` does not strip zero-width characters, so `Short()` can return a clean-looking value from bad input. Message builders must require `Valid()` on the full IBAN before using `Short()`. Callers should show users the normalized IBAN, since uppercasing can map some non-ASCII letters to ASCII. (factory security review, job 014)
- [Phase 5 / QUAL-04]: CI hardening: add `persist-credentials: false` to `actions/checkout` and pin actions by commit SHA. First GitHub run (run 48964385069, 2026-12-12) passed on Go 1.26.12 and 1.27.5 with `outbound network is blocked` logged. Also from the Phase 1 code review/security audit: add `timeout-minutes` (WR-06) and govulncheck (01-SECURITY.md R-03, pending user confirmation). (factory security review and approver, job 015)
- [v0.1.0 / AUTH-03, D-02]: `Exchange` returns `*oauth2.Token`, which prints access and refresh tokens with `%v`; the SDK cannot redact that type. Accepted for now (godoc warns callers); revisit before tagging v0.1.0 whether to return a redacting wrapper. (job 009, approved by user)
- [v2 / RTRY-01]: `RetryAfter` has no upper cap; any future retry transport must cap it before sleeping. (factory review, job 004)
- [Phase 3]: Research recommended. The redeem timestamp format (RFC3339 UTC, seconds zeroed) and order `id` dedupe behaviour are unconfirmed. Don't advertise retry safety in godoc until Phase 5 tests them.
- [Phase 4]: Research recommended. Open questions: whether the signing input is "minified JSON" or the raw body, the multi-signature separator, and whether retries refresh `webhook-timestamp`. The last one decides the tolerance default (off for v0.1.0).
- [Phase 5 / sandbox checks]: (a) does `/auth/token` need the v2 `Accept` header, and is `AuthStyleInParams` accepted (token requests send neither the v2 `Accept` nor the SDK `User-Agent`)? (b) do the `authorization_code` and `refresh_token` grants require `client_secret`? If so, add it in `exchange.go`/`user.go` and to the scrubbed secrets. (c) does `/auth` still honour `address`, `signature`, `chain`? (d) is the request-ID header `X-Request-Id`? (jobs 004, 006, 008, 009, 010)
- [Phase 5]: Research recommended. The sandbox profile approval flow is needed for the IBAN and order tests. Sandbox findings may require fixes in earlier phases (insert decimal phases if needed).

## Deferred Items

Items acknowledged and deferred at milestone close, most recent first:

| Category | Item | Status | Deferred At | Milestone |
|----------|------|--------|-------------|-----------|
| *(none)* | | | | |

## Session Continuity

Last session: 2026-12-12T18:00:00.000Z
Stopped at: Phase 1 complete, ready to plan Phase 2
Resume file: None
