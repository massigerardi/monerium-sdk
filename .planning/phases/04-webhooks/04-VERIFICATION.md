---
phase: 04-webhooks
verified: 2026-12-13T08:18:52Z
status: passed
score: 5/5 must-haves verified
covered_files: ["AGENTS.md", "doc.go", "example_webhooks_test.go", "redact.go", "redact_format_test.go", "redact_test.go", "types.go", "webhook/dedup.go", "webhook/dedup_cancel_test.go", "webhook/dedup_test.go", "webhook/dedup_timestamp_test.go", "webhook/doc.go", "webhook/event.go", "webhook/event_accessor_test.go", "webhook/event_test.go", "webhook/example_test.go", "webhook/handler.go", "webhook/handler_flow_test.go", "webhook/handler_test.go", "webhook/redact_test.go", "webhook/sign.go", "webhook/sign_test.go", "webhook/tolerance.go", "webhook/tolerance_test.go", "webhook/verifier.go", "webhook/verifier_test.go", "webhooks.go", "webhooks_test.go"]
covered_digest: "v4:sha256:32ab139d6636f4d098739945c302b23508d3152574148c2aae9ceee6b4fb622e"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 5/5
  gaps_closed:
    - "Advisory WR-01 (coincidental reliance on Truth 5): handleOnce now passes context.WithoutCancel(ctx) to store.Mark (webhook/dedup.go:70). TestDedupMarkAfterClientGone cancels the request context inside handle and asserts 200, a live Mark context that keeps the request's values, and one handle call across a redelivery. With the fix reverted in a scratch copy, the test fails (500, 'context canceled', handle called 2 times)."
    - "Advisory WR-02 / T-04-29 (numeric verbs print secrets): value-receiver Format methods on webhook.Verifier, CreateWebhookSubscriptionRequest, Credentials, AuthCodeRequest and ShareProfileKYCRequest write GoString for %#v and String for every other verb. TestSecretVerifierFormatting and TestSecret*Formatting format 17 verbs by value and by pointer. With Verifier.Format or CreateWebhookSubscriptionRequest.Format removed in a scratch copy, the tests fail on %d, %o, %O, %b, %x, %X and 6 other verbs, by value and by pointer."
  gaps_remaining: []
  regressions: []
deferred:
  - truth: "Real Monerium deliveries use the Standard Webhooks header set (webhook-id, webhook-timestamp, webhook-signature with v1, entries) and the id.timestamp.body signing input that Verifier checks"
    addressed_in: "Phase 5"
    evidence: "Phase 5 success criterion 1: 'With sandbox credentials set, the opt-in integration suite ... receives a webhook'"
---

# Phase 4: Webhooks Verification Report

**Phase Goal:** A developer can manage webhook subscriptions and receive Monerium webhooks as verified, typed events through a drop-in `http.Handler`.
**Verified:** 2026-12-13T08:18:52Z
**Status:** passed
**Re-verification:** Yes. The previous report (`passed`, 5/5, HEAD `21b40c0`) became stale when hardening job 049 merged (`b40ac51`). This report checks HEAD `63fa0d0`.

There are no PLAN or SUMMARY files, because the phase was built by factory jobs 037, 039, 040, 041, 043 and 044, then hardened by job 049. The must-haves are the 5 ROADMAP success criteria and the 6 HOOK requirements.

**What changed since the previous report.** Outside `.planning/`, `git diff --stat 21b40c0 HEAD` touches 8 files:

- `webhook/dedup.go` (+6/-3): `store.Mark(context.WithoutCancel(ctx), event.ID)`, plus doc comments.
- `webhook/verifier.go` (+15/-2): a value-receiver `Verifier.Format`, and an `io` import.
- `redact.go` (+57/-8): `Format` on `Credentials`, `AuthCodeRequest`, `ShareProfileKYCRequest` and `CreateWebhookSubscriptionRequest`, through a shared `formatRedacted` helper.
- `AGENTS.md` (2 lines): the conventions now mention `Format` and the `WithoutCancel` `Mark`.
- Tests: `webhook/dedup_cancel_test.go` (new) and `redact_format_test.go` (new). `redact_test.go` lost its three `*Formatting` tests, which moved into `redact_format_test.go` with 17 verbs instead of 5. `webhook/redact_test.go` was rewritten to cover the same 17 verbs.

`sign`, `matchesSignature`, `Verify`, the handler, the event parser, tolerance and the subscription API have no code changes. The only shift in `verifier.go` is a one-line offset from the new import. The working tree has no uncommitted `.go` changes; only `factory/backlog.md` is modified. The 2 advisory warnings (WR-01, WR-02) were re-verified in full, including a fail-first check. The other truths got a regression check plus one full test run.

**MVP-mode discrepancy (informational, carried forward).** ROADMAP marks Phase 4 `Mode: mvp`, but the goal is not a user story. `04-UAT.md` records that MVP user-flow framing was skipped. As in Phases 1-3, this report uses standard goal-backward verification against the 5 success criteria.

**Independence from the supporting documents.** 04-REVIEW-DISPOSITION and 04-SECURITY say WR-01, WR-02 and T-04-29 are fixed. They were treated as claims. The diff was read, the new tests were read and re-run, and each fix was reverted in a throwaway `git archive` copy under the scratchpad to confirm the new tests fail without it. The repository was not modified.

## Goal Achievement

### Observable Truths

| # | Truth (ROADMAP success criterion) | Status | Evidence |
|---|-------|--------|----------|
| 1 | A developer can create, list and update subscriptions (state, event types) and generate a webhook secret. | VERIFIED (regression check) | `webhooks.go` has not changed since `21b40c0`. `ListWebhookSubscriptions`, `CreateWebhookSubscription`, `UpdateWebhookSubscription` (with an id rejected before any I/O by `pathSegment`) and `NewWebhookSecret` (`whsec_` plus the base64 of 32 bytes from `crypto/rand`) are unchanged. All 9 subscription tests (`TestListWebhookSubscriptionsRequestShape`, `TestCreateWebhookSubscriptionRequestShape`, `TestCreateWebhookSubscriptionDefaultTypes`, `TestUpdateWebhookSubscriptionRequestShape`, `TestUpdateWebhookSubscriptionPartialBody`, `TestUpdateWebhookSubscriptionEscapesID`, `TestUpdateWebhookSubscriptionEmptyID`, `TestUpdateWebhookSubscriptionNotFound`, `TestNewWebhookSecret`) and `ExampleNewWebhookSecret` pass. The new `CreateWebhookSubscriptionRequest.Format` changes only formatting; the wire body is still the unexported `createWebhookSubscriptionBody`, and `TestCreateWebhookSubscriptionRequestShape` still asserts the exact JSON with the secret. |
| 2 | A payload signed with `webhook.Sign` verifies; a changed body, timestamp, id or secret is rejected; a header carrying several `v1,` signatures passes if any one matches; the comparison is constant-time. | VERIFIED (regression check) | The `verifier.go` diff only adds `Format` and the `io` import. `sign` (`webhook/verifier.go:132-137`) and `matchesSignature` (`:108-119`) are unchanged, and `hmac.Equal` (`:114`) is still the only signature comparison in the package's non-test code. `TestVerifyKnownAnswer` (the Standard Webhooks vector `g0hM9SsE+OTPJTGt/tmIKtSyZlE3uFJELVlNIOLJ1OE=`, recomputed with `openssl` in the previous report; the inputs are unchanged), `TestSignKnownAnswer`, `TestVerifyRejectsTampering`, `TestVerifyMultipleSignatures`, `TestSignRoundTrip` and `TestSignRejectedWhenChanged` pass. |
| 3 | A verified payload parses into a typed event whose accessors return the order, profile or IBAN; an unknown event type comes back as a generic event, not an error. | VERIFIED (regression check) | `webhook/event.go` is unchanged. `TestParseUnknownType`, `TestEventOrder`, `TestEventProfile`, `TestEventIBAN`, `TestEventAccessorTypeMismatch`, `TestEventAccessorBadData` and `ExampleParse` pass. |
| 4 | The mounted handler answers 401 for a bad signature, 400 for a malformed or oversized body, 500 when the caller's handler fails, and 200 on success and on `subscription.created`, always after the caller's handler has returned. | VERIFIED (behaviour exercised by named tests) | `webhook/handler.go` is unchanged. `TestHandlerSynchronous` (the ordering invariant, checked with a write-tracking recorder), `TestHandlerBodyLimit`, `TestHandlerSubscriptionCreated`, `TestHandlerBadSignature`, `TestHandlerVerifyBeforeParse`, `TestHandlerMalformedEnvelope`, `TestHandlerHandleError`, `TestHandlerSuccess`, `TestHandlerErrorBodies` and `TestHandlerRequestContext` pass. |
| 5 | With a dedup store configured, a redelivered `webhook-id` is acknowledged without a second handler call; timestamp tolerance is off by default and, when enabled, rejects stale deliveries. | VERIFIED (behaviour exercised by named tests; previous coincidental-reliance advisory closed) | `handleOnce` (`webhook/dedup.go:59-74`) still calls `Seen` first, answers 200 without calling `handle` for a seen id, and calls `Mark` only after `handle` returns nil. `Mark` now gets `context.WithoutCancel(ctx)` (`:70`), so the guarantee no longer depends on the request context still being live when `Mark` runs. **New behavioural evidence:** `TestDedupMarkAfterClientGone` cancels the request context inside `handle`. Its store's `Mark` fails if its context is done. The test asserts 200, the store sequence `Seen, Mark`, a nil context error inside `Mark`, the request's context value still visible in `Mark`, and exactly one `handle` call after a redelivery. **Fail-first:** with `Mark(ctx, ...)` restored in a scratch copy, the test fails with `status = 500`, `Mark context error = context canceled` and `handle called 2 times, want 1`. `TestDedupRedelivery`, `TestDedupHandleError`, `TestDedupMarkError`, `TestDedupUnverified`, `TestDedupOffByDefault`, `TestDedupTimestampShiftedDot`, `TestDedupTimestampNotInteger`, `TestToleranceOffByDefault`, `TestToleranceWindow`, `TestToleranceStrictInteger` and `TestToleranceHandler` pass. `tolerance.go` is unchanged. |

**Score:** 5/5 truths verified (0 present but behaviour-unverified, 0 coincidental-reliance).

### Review Findings Re-checked

| Finding | Claimed | Code evidence | Test evidence | Fail-first | Result |
|---------|---------|---------------|---------------|------------|--------|
| WR-01 (`Mark` on a cancellable context) | fixed (job 049) | `webhook/dedup.go:70`: `store.Mark(context.WithoutCancel(ctx), event.ID)`. The `DedupStore.Mark` doc says it gets the request context's values without its cancellation. | `TestDedupMarkAfterClientGone` PASS | Reverted, the test FAILS (3 assertions) | FIXED |
| WR-02 / T-04-29 (`%d`, `%o`, `%b` print the key or secret; a `%d` assertion that never ran) | fixed (job 049) | `Verifier.Format` (`webhook/verifier.go:160-167`). `Credentials.Format`, `AuthCodeRequest.Format`, `ShareProfileKYCRequest.Format` and `CreateWebhookSubscriptionRequest.Format` (`redact.go:41,67,93,121`) call `formatRedacted` (`redact.go:134`). All are value receivers, so they apply to values and pointers alike. `%#v` writes `GoString()`; every other verb writes `String()`. | `TestSecretVerifierFormatting`, `TestSecretCredentialsFormatting`, `TestSecretAuthCodeRequestFormatting`, `TestSecretShareProfileKYCRequestFormatting` and `TestSecretCreateWebhookSubscriptionRequestFormatting` PASS. Each formats 17 verbs by value and by pointer. It fails if `[REDACTED]` is missing, if the raw secret appears, or if the secret formatted with the same verb appears (key string, key bytes and base64 for `Verifier`). The `%+v` and `%#v` outputs are pinned exactly. | Without `Verifier.Format`, 24 cases fail (12 verbs by value and by pointer, including `%d`, `%o`, `%O`, `%b`, `%x`, `%X`). Without `CreateWebhookSubscriptionRequest.Format`, the same 24 cases fail. | FIXED |

The old `webhook/redact_test.go` `%d` assertion that could never fail has been replaced. The new assertion checks the verb-formatted secret, and the fail-first run shows it fires.

### Deferred Items

| # | Item | Addressed In | Evidence |
|---|------|-------------|----------|
| 1 | Real Monerium deliveries use the Standard Webhooks header set and the `id.timestamp.body` signing input. CLAUDE.md rates this MEDIUM confidence; Phase 4 tests it against the Standard Webhooks vector, not a live delivery. | Phase 5 | Criterion 1: the sandbox suite "receives a webhook" |

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `webhooks.go` | Subscription list, create and update; `NewWebhookSecret` | VERIFIED | Unchanged since `21b40c0` |
| `types.go` | `WebhookEventType` and `WebhookSubscriptionState` open enums | VERIFIED | Unchanged |
| `redact.go` | Redaction for `CreateWebhookSubscriptionRequest` (and the Phase 1/2 secret types) | VERIFIED | 200 lines. `String`, `GoString`, `LogValue` and now `Format` redact under every verb. The WR-02 caveat is closed. |
| `webhook/verifier.go` | `NewVerifier`, `Verify`, constant-time multi-signature match, redaction | VERIFIED | 167 lines; `Format` added |
| `webhook/sign.go` | `Sign` test helper | VERIFIED | Unchanged; shares `decodeSecret` and `sign` |
| `webhook/tolerance.go` | `WithTolerance`, off by default | VERIFIED | Unchanged |
| `webhook/event.go` | `Parse`, `Event`, typed accessors | VERIFIED | Unchanged |
| `webhook/handler.go` | `Handler`, `MaxBodyBytes`, status mapping | VERIFIED | Unchanged |
| `webhook/dedup.go` | `DedupStore`, `WithDedupStore`, `handleOnce` | VERIFIED | 74 lines; `Mark` uses `WithoutCancel` |
| `webhook/dedup_cancel_test.go` | Fail-first test for WR-01 | VERIFIED | 45 lines; fails when the fix is reverted |
| `redact_format_test.go`, `webhook/redact_test.go` | Every-verb redaction tests for WR-02 | VERIFIED | 69 and 113 lines; fail when `Format` is removed |
| `webhook/doc.go`, `example_webhooks_test.go`, `webhook/example_test.go` | Package docs and examples | VERIFIED | Unchanged; the examples with `// Output:` pass |

Every file is under 300 lines; the largest is `webhook/dedup_test.go` at 242.

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `Handler` | `Verifier.Verify` | `deliver`, before `Parse`, on the same `body` bytes | WIRED | `TestHandlerVerifyBeforeParse` |
| `Handler` | `Parse` → caller's `handle` | `handle(r.Context(), event)` | WIRED | `TestHandlerSuccess`, `TestHandlerRequestContext` |
| `Handler` | `DedupStore` | `WithDedupStore` → `config.store` → `handleOnce` | WIRED | `TestDedupRedelivery`, `TestDedupOffByDefault` |
| `handleOnce` | `DedupStore.Mark` | `context.WithoutCancel(ctx)` after `handle` returns nil | WIRED | `TestDedupMarkAfterClientGone` (values kept, cancellation dropped) |
| `Verifier.Verify` | `checkTimestamp` | Last step, after a signature matches | WIRED | `TestToleranceHandler` |
| `Sign` | `decodeSecret` / `sign` | Shared with the verifier | WIRED | `TestSignKnownAnswer`, `TestSignHandler` |
| `Event.Order` / `Profile` / `IBAN` | Root models | `decodeData[monerium.Order]` and so on | WIRED | Accessor tests decode real fixtures |
| `NewWebhookSecret` output | `NewVerifier` input | `whsec_` prefix and standard base64 | WIRED | `TestNewVerifierAcceptsGeneratedSecrets` |
| `CreateWebhookSubscription` | POST `/webhooks` | `c.do(..., createWebhookSubscriptionBody(req), &out)` | WIRED | `TestCreateWebhookSubscriptionRequestShape` |
| `fmt` verbs on secret types | `String` / `GoString` | `Format` → `formatRedacted` (root) or inline (`webhook`) | WIRED | Every-verb tests and the fail-first runs |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `Event` passed to `handle` | `event` | `Parse` of the verified request body | Yes (signed fixtures) | FLOWING |
| `ListWebhookSubscriptions` / `Create` / `Update` | Decoded `WebhookSubscription` | GET, POST and PATCH response bodies | Yes (capture-server fixtures, compared with `reflect.DeepEqual`) | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Whole module (one full run, go1.27.4) | `go vet ./... && gofmt -l . && go test -race -count=1 ./...` | vet clean; gofmt prints nothing; `ok` for the root package, `webhook`, `moneriumtest`, `examples/link-address`, `examples/redeem-order` and `examples/webhook-receiver` | PASS |
| Phase 4 `webhook` package | `go test -count=1 -v ./webhook/` | 61 top-level tests and examples PASS (60 before plus `TestDedupMarkAfterClientGone`), 0 FAIL | PASS |
| Root-package subscription and redaction tests | `go test -count=1 -v -run 'Formatting\|Logging\|Webhook\|Secret' .` | 20 top-level PASS, including the new `TestSecretAuthCodeRequestFormatting`; 0 FAIL | PASS |
| WR-01 fail-first | Scratch `git archive` copy, `Mark(ctx, ...)` restored, `go test -run TestDedupMarkAfterClientGone ./webhook/` | FAIL: `status = 500`, `context canceled`, `handle called 2 times` | PASS (the test catches the regression) |
| WR-02 fail-first | Scratch copy without `Verifier.Format`, then without `CreateWebhookSubscriptionRequest.Format` | Each fails on 12 verbs by value and by pointer, including `%d`, `%o`, `%b` | PASS (the tests catch the regression) |
| Dependency footprint | `cat go.mod` | Only `golang.org/x/oauth2 v0.38.0`; `go 1.26.0` | PASS |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exist and none are declared for this phase, so this step was SKIPPED.

### Requirements Coverage

| Requirement | Source | Description | Status | Evidence |
|-------------|--------|-------------|--------|----------|
| HOOK-01 | job 037 | Create, list and update subscriptions (state, event types); generate a webhook secret | SATISFIED | Truth 1 |
| HOOK-02 | job 039 | Standard Webhooks verification: HMAC-SHA256 over `id.timestamp.rawBody`, every `v1,` signature checked, constant-time comparison | SATISFIED | Truth 2 |
| HOOK-03 | job 040 | Typed event with order, profile and IBAN accessors; unknown types kept | SATISFIED | Truth 3 |
| HOOK-04 | job 041 | `http.Handler`: body limit, 401/400/200/500, synchronous handle, 200 for `subscription.created` | SATISFIED | Truth 4 |
| HOOK-05 | jobs 043, 049 | Optional dedup store keyed by `webhook-id`; optional tolerance, off by default | SATISFIED | Truth 5 |
| HOOK-06 | job 044 | `webhook.Sign` for test payloads | SATISFIED | Truth 2 (`TestSignRoundTrip`, `TestSignKnownAnswer`, `TestSignHandler`, `ExampleSign`) |

All 6 IDs that REQUIREMENTS.md maps to Phase 4 (lines 57-62, 135-140) are accounted for, and none are orphaned.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| Job 049 files | - | TBD/FIXME/XXX/TODO/HACK | none found | `grep` over `redact.go`, `redact_format_test.go`, `webhook/dedup.go`, `webhook/dedup_cancel_test.go`, `webhook/verifier.go`, `webhook/redact_test.go` and `AGENTS.md` finds nothing. The `XXX` in `webhook/event_test.go:37` is the BIC `EAPFESM2XXX`, a false positive. |
| `webhook/verifier.go` | 160-167 | `Verifier.Format` repeats `formatRedacted`'s logic, because `webhook` cannot use the root package's unexported helper | Info | Same kind of duplication as IN-05 (the `whsec_` and `[REDACTED]` constants); both copies are covered by every-verb tests |
| `webhook/dedup.go` | 70 | A `Mark` with no deadline of its own can now outlive the client | Info | Noted by the job 049 security review (04-SECURITY auditor note 1); store implementations should set their own timeout |
| `webhooks.go` | 98-104 | A secret echoed in a create error body would reach `*APIError` (T-04-30, open) | Info | Low; tracked |
| `webhook/verifier.go` / `handler.go` | 49-51 / 51-53 | A nil option panics at construction (T-04-31, open) | Info | Low; tracked |
| `webhook/sign.go`, `event.go`, `handler.go` | - | IN-01 to IN-06 (zero-time `Sign`, `Data == "null"`, no `subscription.created` constant, doc caveat, duplicated constants, permanent 4xx/5xx) | Info | Documentation and ergonomics; still `open` in 04-REVIEW-DISPOSITION.md |

04-SECURITY.md has `threats_open: 0`, with 29 of 31 threats closed. The 2 still open (T-04-30, T-04-31) are low severity, below the blocking threshold. 04-REVIEW-DISPOSITION.md records WR-01 and WR-02 as `fixed` (b40ac51). This report confirms both from the code and the tests.

### Human Verification Required

None for Phase 4. It is a library with no UI, and every behaviour-dependent truth (handler ordering, dedup including the cancelled-client case, tolerance window) has a passing named test. Confirming the header set on a live delivery is deferred to Phase 5.

### Gaps Summary

None. The goal is still met after the hardening job, with no regressions. Subscription management, Standard Webhooks verification, typed events, the `http.Handler` status mapping and opt-in dedup and tolerance all match the five success criteria. The only code changes since the last report are the two job 049 fixes.

Both warnings the previous report carried as advisories are closed:

- **WR-01:** `Mark` now gets a context without cancellation, so the "no second handler call" guarantee in Truth 5 no longer depends on the request context. The previous `coincidental_reliance_items` entry is removed.
- **WR-02 / T-04-29:** every secret-holding type now implements `fmt.Formatter`, so numeric verbs print `[REDACTED]`.

Each fix has a test that fails when the fix is reverted. Only info-level items remain open: IN-01 to IN-06, T-04-30, T-04-31, and the new note that a `Mark` with no deadline can outlive the client.

---

_Verified: 2026-12-13T08:18:52Z_
_Verifier: Claude (gsd-verifier)_
