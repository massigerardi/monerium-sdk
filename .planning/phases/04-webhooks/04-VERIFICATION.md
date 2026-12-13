---
phase: 04-webhooks
verified: 2026-12-13T11:07:35Z
status: passed
score: 5/5 must-haves verified
covered_files: ["AGENTS.md", "doc.go", "example_webhooks_test.go", "redact.go", "redact_format_test.go", "redact_test.go", "types.go", "webhook/dedup.go", "webhook/dedup_cancel_test.go", "webhook/dedup_test.go", "webhook/dedup_timestamp_test.go", "webhook/doc.go", "webhook/event.go", "webhook/event_accessor_test.go", "webhook/event_test.go", "webhook/example_test.go", "webhook/handler.go", "webhook/handler_flow_test.go", "webhook/handler_test.go", "webhook/redact_test.go", "webhook/sign.go", "webhook/sign_test.go", "webhook/tolerance.go", "webhook/tolerance_test.go", "webhook/verifier.go", "webhook/verifier_test.go", "webhooks.go", "webhooks_test.go"]
covered_digest: "v4:sha256:0e4206b4d4551fb002a66d580ca4525bebf67992008c75712d6a4cd5671b2fba"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 5/5
  gaps_closed: []
  gaps_remaining: []
  regressions: []
---

# Phase 4: Webhooks Verification Report

**Phase Goal:** A developer can manage webhook subscriptions and receive Monerium webhooks as verified, typed events through a drop-in `http.Handler`.
**Verified:** 2026-12-13T11:07:35Z
**Status:** passed
**Re-verification:** Yes. The previous report (`passed`, 5/5, written at HEAD `63fa0d0`) went stale when later jobs edited two of its covered files, `AGENTS.md` and `doc.go`. This report checks HEAD `eac1504`.

There are no PLAN or SUMMARY files, because the phase was built by factory jobs 037, 039, 040, 041, 043 and 044, then hardened by job 049. The must-haves are the 5 ROADMAP success criteria and the 6 HOOK requirements. The previous report had no gaps and no overrides, so none are carried forward.

**What changed since the previous report.** Among the 28 covered files, `git diff --stat 63fa0d0 HEAD` touches only `AGENTS.md` (3 lines) and `doc.go` (+4/-2). None of the changed lines concern webhooks:

- `AGENTS.md` (commits `941855c`, `49c78dd`, `833f200`): the README bullet now says "status" instead of "install"; the `*APIError` convention now names `RequestIBAN`'s 400 "IBAN already requested or provisioned" as a normal outcome; and the CI bullet adds the 15-minute `timeout-minutes`. The webhook conventions (`Format` redaction, `WithoutCancel` `Mark`, `pathSegment`) are unchanged.
- `doc.go` (commit `833f200`, job 051): only the `RequestIBAN` paragraph changed, to say the sandbox's 400 "IBAN already requested or provisioned" is a not-modified result. The webhook sections of the package doc are unchanged.

Outside the covered files, the only changes in root code that `webhooks.go` shares are a version bump in `client.go` (`version = "0.1.1"`, used only in `User-Agent`) and a `retract [v0.1.0, v0.1.1]` directive in `go.mod`. `request.go` (the `do`/`doStatus` core behind `ListWebhookSubscriptions`, `CreateWebhookSubscription` and `UpdateWebhookSubscription`) is unchanged. The other changes since `63fa0d0` (`iban_request.go`, `order_list.go`, `order_place.go`, `order_redeem.go`, examples, the integration module, CI, README, RELEASING) belong to Phases 2, 3 and 5. The working tree has no uncommitted `.go` changes; only `factory/backlog.md` is modified.

No Phase 4 truth depends on the edited lines, so each truth got a regression check, one full test run and named-test re-runs for the behaviour-dependent truths.

**MVP-mode discrepancy (informational, carried forward).** ROADMAP marks Phase 4 `Mode: mvp`, but the goal is not a user story. `04-UAT.md` records that MVP user-flow framing was skipped. As in Phases 1-3 and the earlier Phase 4 reports, this report uses standard goal-backward verification against the 5 success criteria.

## Goal Achievement

### Observable Truths

| # | Truth (ROADMAP success criterion) | Status | Evidence |
|---|-------|--------|----------|
| 1 | A developer can create, list and update subscriptions (state, event types) and generate a webhook secret. | VERIFIED (regression check) | `webhooks.go`, `types.go` and `redact.go` are unchanged since `63fa0d0`, and so is `request.go`, which they rely on. The calls are `c.do(..., "/webhooks", ...)` at `webhooks.go:83`, `:100` and `:122`. `TestListWebhookSubscriptionsRequestShape`, `TestCreateWebhookSubscriptionRequestShape`, `TestCreateWebhookSubscriptionDefaultTypes`, `TestUpdateWebhookSubscriptionRequestShape`, `TestUpdateWebhookSubscriptionPartialBody`, `TestUpdateWebhookSubscriptionEscapesID`, `TestUpdateWebhookSubscriptionEmptyID`, `TestUpdateWebhookSubscriptionNotFound`, `TestNewWebhookSecret` and `ExampleNewWebhookSecret` PASS at HEAD. The request-shape tests still pass after the `User-Agent` version bump, because they assert against the constant. |
| 2 | A payload signed with `webhook.Sign` verifies; a changed body, timestamp, id or secret is rejected; a header carrying several `v1,` signatures passes if any one matches; the comparison is constant-time. | VERIFIED (regression check) | `webhook/verifier.go` and `webhook/sign.go` are unchanged, so `hmac.Equal` in `matchesSignature` is still the only signature comparison. `TestVerifyKnownAnswer` (the Standard Webhooks vector), `TestVerifyRejectsTampering` and `TestVerifyMultipleSignatures` PASS by name; the sign round-trip tests PASS in the full run. The Phase 5 live sandbox run at `c3830a5` (05-UAT test 2) accepted a real Monerium delivery through this verifier, so the scheme matches real deliveries, not only the reference vector. |
| 3 | A verified payload parses into a typed event whose accessors return the order, profile or IBAN; an unknown event type comes back as a generic event, not an error. | VERIFIED (regression check) | `webhook/event.go` is unchanged. `TestParseUnknownType` PASSes by name; `TestEventOrder`, `TestEventProfile`, `TestEventIBAN`, `TestEventAccessorTypeMismatch`, `TestEventAccessorBadData` and `ExampleParse` PASS in the full run. In the live run (05-UAT test 2), `TestWebhookDelivery`'s handler called `event.Order()` on real deliveries and got the placed order's ID. |
| 4 | The mounted handler answers 401 for a bad signature, 400 for a malformed or oversized body, 500 when the caller's handler fails, and 200 on success and on `subscription.created`, always after the caller's handler has returned. | VERIFIED (behaviour exercised by named tests) | `webhook/handler.go` is unchanged. `TestHandlerSynchronous` (the ordering invariant), `TestHandlerBodyLimit` and `TestHandlerSubscriptionCreated` PASS by name. `TestHandlerBadSignature`, `TestHandlerVerifyBeforeParse`, `TestHandlerMalformedEnvelope`, `TestHandlerHandleError`, `TestHandlerSuccess`, `TestHandlerErrorBodies` and `TestHandlerRequestContext` PASS in the full run. |
| 5 | With a dedup store configured, a redelivered `webhook-id` is acknowledged without a second handler call; timestamp tolerance is off by default and, when enabled, rejects stale deliveries. | VERIFIED (behaviour exercised by named tests) | `webhook/dedup.go` (including `Mark(context.WithoutCancel(ctx), ...)`) and `webhook/tolerance.go` are unchanged. `TestDedupRedelivery`, `TestDedupMarkAfterClientGone` and `TestToleranceWindow` PASS by name; the other dedup and tolerance tests (`TestDedupHandleError`, `TestDedupMarkError`, `TestDedupUnverified`, `TestDedupOffByDefault`, `TestDedupTimestamp*`, `TestToleranceOffByDefault`, `TestToleranceStrictInteger`, `TestToleranceHandler`) PASS in the full run. The fail-first checks for WR-01 and WR-02 in the previous report still hold, since neither the fixes nor their tests have changed. |

**Score:** 5/5 truths verified (0 present but behaviour-unverified, 0 coincidental-reliance).

### Previously Deferred Item: Now Confirmed by Phase 5

The previous report deferred one item to Phase 5: that real Monerium deliveries use the Standard Webhooks header set (`webhook-id`, `webhook-timestamp`, `webhook-signature` with `v1,` entries) and the `id.timestamp.body` signing input. `05-UAT.md` test 2 records that the live sandbox suite passed at `c3830a5`, with all six tests passing and none skipped, and that a webhook was delivered. In that suite, `TestWebhookDelivery` (`integration/webhook_test.go:24-81`) serves `webhook.Handler(verifier, handle)` built from `webhook.NewVerifier(secret)`, and it only counts an order ID that came through `handle`. Since the handler rejects unverified requests with 401 before `handle` runs, a passing run shows a real delivery verified. Since then, `integration/webhook_test.go` has changed only in the redeem amount (`"2"`), and none of the webhook code it exercises has changed.

This evidence is a recorded human UAT result. This verifier did not re-run it, because it needs sandbox credentials and a public tunnel. The item is no longer deferred and is not a Phase 4 gap.

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `webhooks.go` | Subscription list, create and update; `NewWebhookSecret` | VERIFIED | Unchanged since `63fa0d0` |
| `types.go` | `WebhookEventType` and `WebhookSubscriptionState` open enums | VERIFIED | Unchanged |
| `redact.go` | Redaction (including `Format`) for `CreateWebhookSubscriptionRequest` and the other secret types | VERIFIED | Unchanged |
| `webhook/verifier.go` | `NewVerifier`, `Verify`, constant-time multi-signature match, redaction | VERIFIED | Unchanged |
| `webhook/sign.go` | `Sign` test helper | VERIFIED | Unchanged |
| `webhook/tolerance.go` | `WithTolerance`, off by default | VERIFIED | Unchanged |
| `webhook/event.go` | `Parse`, `Event`, typed accessors | VERIFIED | Unchanged |
| `webhook/handler.go` | `Handler`, `MaxBodyBytes`, status mapping | VERIFIED | Unchanged |
| `webhook/dedup.go` | `DedupStore`, `WithDedupStore`, `handleOnce` | VERIFIED | Unchanged |
| `webhook/doc.go`, `example_webhooks_test.go`, `webhook/example_test.go` | Package docs and examples | VERIFIED | Unchanged; the examples with `// Output:` pass |
| `doc.go` | Root package overview, webhook-subscription section | VERIFIED | Only the `RequestIBAN` paragraph changed (Phase 2 scope); the webhook text is unchanged |
| `AGENTS.md` | Webhook and redaction conventions | VERIFIED | Only README, `*APIError`-outcome and CI bullets changed; the webhook and `Format` conventions are unchanged |

### Key Link Verification

Every link below runs through unchanged code; the named tests re-ran at HEAD.

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `Handler` | `Verifier.Verify` | `deliver`, before `Parse`, on the same body bytes | WIRED | `TestHandlerVerifyBeforeParse`; also the live `TestWebhookDelivery` (05-UAT test 2) |
| `Handler` | `Parse` → caller's `handle` | `handle(r.Context(), event)` | WIRED | `TestHandlerSuccess`, `TestHandlerRequestContext` |
| `Handler` | `DedupStore` | `WithDedupStore` → `handleOnce` | WIRED | `TestDedupRedelivery`, `TestDedupOffByDefault` |
| `handleOnce` | `DedupStore.Mark` | `context.WithoutCancel(ctx)` after `handle` returns nil | WIRED | `TestDedupMarkAfterClientGone` |
| `Verifier.Verify` | `checkTimestamp` | Last step, after a signature matches | WIRED | `TestToleranceHandler` |
| `Event.Order` / `Profile` / `IBAN` | Root models | `decodeData[...]` | WIRED | Accessor tests; the live run decoded a real order |
| `NewWebhookSecret` output | `NewVerifier` input | `whsec_` prefix and standard base64 | WIRED | `TestNewVerifierAcceptsGeneratedSecrets`; the live run used this path end to end |
| `CreateWebhookSubscription` | POST `/webhooks` | `c.do` in the unchanged `request.go` | WIRED | `TestCreateWebhookSubscriptionRequestShape` |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `Event` passed to `handle` | `event` | `Parse` of the verified request body | Yes (signed fixtures; a real sandbox delivery per 05-UAT test 2) | FLOWING |
| `ListWebhookSubscriptions` / `Create` / `Update` | Decoded `WebhookSubscription` | GET, POST and PATCH response bodies | Yes (capture-server fixtures) | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Whole module, one full run (go1.27.4) | `go vet ./... && gofmt -l . && go test -race -count=1 ./...` | vet clean; gofmt prints nothing; `ok` for the root package, `webhook`, `moneriumtest`, `examples/link-address`, `examples/redeem-order` and `examples/webhook-receiver` | PASS |
| `webhook` package test count | `go test -count=1 -v ./webhook/` | 61 top-level `--- PASS`, 0 FAIL (same count as the previous report) | PASS |
| Named behaviour tests (Truths 2-5) | `go test -count=1 -v -run 'TestDedupMarkAfterClientGone\|TestHandlerSynchronous\|TestVerifyKnownAnswer\|...' ./webhook/` | 11 of 11 PASS | PASS |
| Subscription and redaction tests (Truth 1) | `go test -count=1 -v -run 'WebhookSubscription\|NewWebhookSecret\|Secret.*Formatting' .` | 15 of 15 PASS | PASS |
| Offline integration module | `cd integration && go vet ./... && go test -count=1 ./...` | vet clean; `ok` (sandbox tests skip without `MONERIUM_*`) | PASS |
| Live webhook delivery | Not re-run (needs sandbox credentials and a tunnel) | Recorded PASS in 05-UAT test 2 at `c3830a5` | PASS (recorded) |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exist and none are declared for this phase, so this step was SKIPPED.

### Requirements Coverage

| Requirement | Source | Description | Status | Evidence |
|-------------|--------|-------------|--------|----------|
| HOOK-01 | job 037 | Create, list and update subscriptions; generate a webhook secret | SATISFIED | Truth 1 |
| HOOK-02 | job 039 | Standard Webhooks verification, every `v1,` signature checked, constant-time | SATISFIED | Truth 2 |
| HOOK-03 | job 040 | Typed event with order, profile and IBAN accessors; unknown types kept | SATISFIED | Truth 3 |
| HOOK-04 | job 041 | `http.Handler`: body limit, 401/400/200/500, synchronous handle, 200 for `subscription.created` | SATISFIED | Truth 4 |
| HOOK-05 | jobs 043, 049 | Optional dedup store keyed by `webhook-id`; optional tolerance, off by default | SATISFIED | Truth 5 |
| HOOK-06 | job 044 | `webhook.Sign` for test payloads | SATISFIED | Truth 2 |

All 6 IDs that REQUIREMENTS.md maps to Phase 4 are accounted for, and none are orphaned.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `AGENTS.md`, `doc.go` (the only covered files changed) | - | TBD/FIXME/XXX/TODO/HACK | none found | `grep` finds nothing |
| `webhook/dedup.go` | 70 | A `Mark` with no deadline of its own can outlive the client | Info | Carried forward (04-SECURITY auditor note 1) |
| `webhooks.go` | 98-104 | A secret echoed in a create error body would reach `*APIError` (T-04-30, open) | Info | Low; tracked |
| `webhook/verifier.go` / `handler.go` | - | A nil option panics at construction (T-04-31, open) | Info | Low; tracked |
| `webhook/sign.go`, `event.go`, `handler.go` | - | IN-01 to IN-06 | Info | Still `open` in 04-REVIEW-DISPOSITION.md |

04-SECURITY.md is unchanged since the previous report (`status: verified`, `threats_open: 0`). The only commit under `.planning/phases/04-webhooks/` since `63fa0d0` is the previous report itself (`2370593`).

### Human Verification Required

None. Phase 4 is a library with no UI. Every behaviour-dependent truth (handler ordering, dedup including the cancelled-client case, tolerance window) has a passing named test at HEAD. The live-delivery item deferred earlier is now confirmed by the recorded Phase 5 sandbox run.

### Gaps Summary

None. The later edits to `AGENTS.md` and `doc.go` (jobs 050 and 051) touch only README wording, the CI timeout and `RequestIBAN`'s 400-as-not-modified handling, and none of them affect a Phase 4 truth. No webhook code, test or shared request-core file has changed since the previous report. All 5 success criteria still hold at HEAD `eac1504`, and vet, gofmt and the full race test run are clean. The Standard Webhooks header and signing assumption, previously deferred to Phase 5, is confirmed by the recorded live sandbox delivery (05-UAT test 2).

---

_Verified: 2026-12-13T11:07:35Z_
_Verifier: Claude (gsd-verifier)_
