---
gsd_state_version: "1.0"
milestone: v0.1.0
current_phase: 5
current_phase_name: Sandbox Verification & Release
status: completed
stopped_at: Phase 5 complete — all phases complete
last_updated: "2026-12-13T11:03:29.787Z"
last_activity: 2026-12-13
last_activity_desc: Phase 5 complete
state_head: 8fc15c3fa7080203816de58594a2c4d650b511fd
progress:
  total_phases: 5
  completed_phases: 5
  total_plans: 0
  completed_plans: 0
  percent: 100
---

# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-12-13)

**Core value:** A Go backend can authenticate (as partner or on behalf of a user) and move money end to end through Monerium (link an address, get an IBAN, place and track orders), with correct types, against sandbox and production.
**Current focus:** All 5 phases complete and verified (Phase 5 passed 4/4, one owner override for the retracted `v0.1.0`). Next: `/gsd-complete-milestone`. No installable release exists: `v0.1.0`/`v0.1.1` are retracted until the SDK is production-tested by Ambulando; the first real release is `v0.1.2` or later.

## Current Position

Phase: 5 of 5 (Sandbox Verification & Release)
Plan: —
Status: All phases complete
Last activity: 2026-12-13 — Phase 5 complete

Progress: [██████████] 100% (5 of 5 phases)

## Performance Metrics

**Velocity:**
- Total plans completed: 0
- Average duration: -
- Total execution time: 0.0 hours

**By Phase:**

| Phase | Plans | Total | Avg/Plan |
|-------|-------|-------|----------|
| 1 | 0 | - | - |
| 2 | 0 | - | - |
| 3 | 0 | - | - |
| 4 | 0 | - | - |
| 5 | 0 | - | - |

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
- [Phase 1 / HELP-02]: `IBAN.Valid()` accepts only normalized values; callers use `NormalizeIBAN(s).Valid()`. The name `IBAN` is the string type (D-15); the Phase 2 resource model is `IBANDetails`. (job 014)
- [Phase 2]: Endpoint methods stay directly on `*Client` (confirms AUTH-06). One `Profile` type with a typed `Kind`; no list-verifications call (read `GetProfile(...).Verifications`). Both accepted in UAT.
- [Phase 3]: Order builders validate nothing (caller validates before signing); the short IBAN form needs `Valid()`; `PlaceOrder` returns the sent id on every path, never retries, and sets `DecodeError` when the body doesn't echo that id. Re-placement must reuse `result.ID`. (jobs 031, 042, approved by user)
- [Phase 4]: Webhook tolerance and dedup are opt-in (off by default) and handlers must be idempotent; with a dedup store set, a non-digit `webhook-timestamp` gets 401 and a failed `Mark` answers 500 so the delivery is retried. `webhook.Sign` shares `decodeSecret`/`sign` with the verifier. (jobs 043, 044, approved by user)
- [Phase 2 / IBAN-01, ADDR-01]: `RequestIBAN` and `LinkAddress` report 201/202/304 as typed outcomes, one request each; the link message is the constant `LinkAddressMessage`, never caller-supplied.
- [Phase 5 / release]: `v0.1.0` tagged after the sandbox pass, then retracted with `v0.1.1` (`retract [v0.1.0, v0.1.1]`); repo stays public; GitHub release deleted. Every later go.mod must keep the retract line. Recorded as an owner override in 05-VERIFICATION.md. (job 050 hardened README/RELEASING.md)
- [Phase 5 / sandbox, job 051]: Monerium honours the client order id (echo, `GetOrder(id)`, same-id re-POST refused). The sandbox answers a repeat IBAN request with 400 "IBAN already requested or provisioned" (now `IBANRequestNotModified`); the `ListOrders` address filter returns nothing (filter by `Profile`); a second order with the same signed message is refused as "Duplicate order" even with a new id. Live suite 6/6 at c3830a5.

### Pending Todos

None yet.

### Blockers/Concerns

- [Phase 3+ / all endpoint jobs]: Every id put into a path must go through `pathSegment` (request.go), which rejects blank, `.` and `..` and escapes the rest.
- [v0.1.0 release note / job 033]: `Credentials.ClientSecret`, `AuthCodeRequest.Verifier` and `ShareProfileKYCRequest.Token` are tagged `json:"-"`: they never appear in JSON output and are also not decoded from JSON. Callers who load credentials from a JSON config or persist `AuthCodeRequest` as JSON must set these fields from their own storage; the SDK returns an error before any request when they are empty. (approved by user)
- [Phase 3 follow-up]: Still open and low: WR-04 (dead `crypto/rand` error path), IN-01/T-03-05 (zero `At` renders year 0001), IN-02 (timing-sensitive test), IN-03/T-03-15 (strict `ProcessedAt`), IN-04 (`CounterpartStandardAccount` fields). (03-REVIEW-DISPOSITION.md, 03-SECURITY.md)
- [Phase 2 follow-up]: Still open and low: T-02-07 (server-echoed Sumsub token in `*APIError` text), T-02-17 (empty 2xx body decodes to a zero value), T-02-19 (link-signature replay guidance), IN-01 (doc contradiction), IN-05 query-helper duplication.
- [Phase 1 follow-up / AUTH-04]: `userTokenSource` holds its lock across the refresh and the caller's `RefreshFunc`, with no deadline; a hung callback blocks every call on that user client. Document in the `ForUser`/`RefreshFunc` godoc that callers must bound the callback with their own deadline, and must not put tokens in the callback's error text (passed through verbatim). (factory security review, job 010)
- [Phase 1 follow-up / CORE-04 bug]: `unwrapURLError` (`request.go`) strips the outer layers of any error wrapping a `*url.Error`. A `RefreshFunc` or custom `TokenSource` error that wraps a `*url.Error` loses its wrapper and the caller's own error, so `errors.Is` on it fails. Only unwrap `*url.Error` values produced by the SDK's own transport. (factory security review, job 010)
- [Phase 5 / QUAL-04]: CI hardening: add `persist-credentials: false` to `actions/checkout` and pin actions by commit SHA. First GitHub run (run 48964385069, 2026-12-12) passed on Go 1.26.12 and 1.27.5 with `outbound network is blocked` logged. Also from the Phase 1 code review/security audit: add `timeout-minutes` (WR-06) and govulncheck (01-SECURITY.md R-03, accepted by user: deferred to Phase 5). (factory security review and approver, job 015)
- [v0.1.0 / AUTH-03, D-02]: `Exchange` returns `*oauth2.Token`, which prints access and refresh tokens with `%v`; the SDK cannot redact that type. Accepted for now (godoc warns callers); revisit before tagging v0.1.0 whether to return a redacting wrapper. (job 009, approved by user)
- [v2 / RTRY-01]: `RetryAfter` has no upper cap; any future retry transport must cap it before sleeping. (factory review, job 004)
- [Phase 5 / sandbox, from Phase 3]: RESOLVED for the client order id (job 051 run: honoured, same-id re-POST refused). Still unconfirmed: the redeem timestamp format details and that `AddOrderPayment` is accepted once per order. Original note: Confirm that Monerium stores and honours the client order `id`: place an order with a known id, `GetOrder(id)` finds it, and a second POST with the same id does not create a second order. The SDK's "re-place with `result.ID`, never a fresh id" recovery and `PlaceOrder`'s id-echo check (job 042) depend on it; if Monerium answers with its own id, every successful `PlaceOrder` sets `DecodeError`. Also confirm the redeem timestamp format (RFC3339 UTC, caller's seconds kept, sub-seconds dropped) and that `AddOrderPayment` is accepted once per order. (03-VERIFICATION human item 1, 03-SECURITY T-03-10)
- [Phase 5 / sandbox, from Phase 4]: Confirm a real Monerium delivery matches what Phase 4 tests against the Standard Webhooks vector: the `webhook-id`/`webhook-timestamp`/`webhook-signature` headers, signing input `id.timestamp.body` over the raw body, space-separated `v1,` signatures. Also check whether retries refresh `webhook-timestamp`, which decides whether to recommend `WithTolerance`. (04-VERIFICATION deferred item, 04-SECURITY AR-04-01)
- [Phase 4 follow-up]: WR-01 and WR-02/T-04-29 fixed by factory job 049 (b40ac51). Still open and low: T-04-30 (secret echoed in `*APIError`), T-04-31 (nil options panic), IN-01..06, and a docs note that `DedupStore.Mark` now runs without cancellation so stores should set their own deadline. (04-REVIEW-DISPOSITION.md, 04-SECURITY.md)
- [Phase 5 / sandbox checks]: (a) does `/auth/token` need the v2 `Accept` header, and is `AuthStyleInParams` accepted (token requests send neither the v2 `Accept` nor the SDK `User-Agent`)? (b) do the `authorization_code` and `refresh_token` grants require `client_secret`? If so, add it in `exchange.go`/`user.go` and to the scrubbed secrets. (c) does `/auth` still honour `address`, `signature`, `chain`? (d) is the request-ID header `X-Request-Id`? (jobs 004, 006, 008, 009, 010)
- [Phase 5 follow-up]: Still open and low: T-05-05, T-05-12, T-05-14, T-05-20, T-05-21, T-05-25, T-05-30 (05-SECURITY.md) and IN-01..07 (05-REVIEW-DISPOSITION.md). Verifier advisory: `TestRedeemOrder` assumes the profile's order list includes the newest order; each run adds ~3 sandbox orders, so a capped list could eventually fail it without an SDK bug.

## Deferred Items

Items acknowledged and deferred at milestone close, most recent first:

| Category | Item | Status | Deferred At | Milestone |
|----------|------|--------|-------------|-----------|
| *(none)* | | | | |

## Session Continuity

Last session: 2026-12-13T08:03:27Z
Stopped at: Phase 5 complete — all phases complete
Resume file: None
