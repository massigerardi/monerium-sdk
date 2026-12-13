---
phase: 04-webhooks
verified: 2026-12-13T08:01:01Z
status: passed
score: 5/5 must-haves verified
covered_files: ["AGENTS.md", "doc.go", "example_webhooks_test.go", "redact.go", "redact_test.go", "types.go", "webhook/dedup.go", "webhook/dedup_test.go", "webhook/dedup_timestamp_test.go", "webhook/doc.go", "webhook/event.go", "webhook/event_accessor_test.go", "webhook/event_test.go", "webhook/example_test.go", "webhook/handler.go", "webhook/handler_flow_test.go", "webhook/handler_test.go", "webhook/redact_test.go", "webhook/sign.go", "webhook/sign_test.go", "webhook/tolerance.go", "webhook/tolerance_test.go", "webhook/verifier.go", "webhook/verifier_test.go", "webhooks.go", "webhooks_test.go"]
covered_digest: "v4:sha256:63a858f53d135e842447143dcdfab06d421e2f0c149d8b043113cd8ada5a99dd"
behavior_unverified: 0
overrides_applied: 0
deferred:
  - truth: "Real Monerium deliveries use the Standard Webhooks header set (webhook-id, webhook-timestamp, webhook-signature with v1, entries) and the id.timestamp.body signing input that Verifier checks"
    addressed_in: "Phase 5"
    evidence: "Phase 5 success criterion 1: 'With sandbox credentials set, the opt-in integration suite ... receives a webhook'"
coincidental_reliance_items:
  - truth: "With a dedup store configured, a redelivered webhook-id is acknowledged without a second handler call"
    reason: undeclared-precondition
    harden: "handleOnce passes r.Context() to store.Mark (webhook/dedup.go:66). The guarantee holds only while the request context is still live when Mark runs. If the sender gives up while a slow handle is still running, a context-aware store fails Mark and the next retry calls handle again (04-REVIEW WR-01). Pass context.WithoutCancel(ctx) to Mark and add a test where handle cancels the context before Mark runs."
---

# Phase 4: Webhooks Verification Report

**Phase Goal:** A developer can manage webhook subscriptions and receive Monerium webhooks as verified, typed events through a drop-in `http.Handler`.
**Verified:** 2026-12-13T08:01:01Z
**Status:** passed
**Re-verification:** No. This is the first verification, done after the build. It checks HEAD `21b40c0`.

There are no PLAN or SUMMARY files, because the phase was built by factory jobs 037, 039, 040, 041, 043 and 044 (merges `92afb47`, `c44ee75`, `4b6cef0`, `2177f73`, `149ae03`, `0674b1b`). The must-haves are the 5 ROADMAP success criteria and the 6 HOOK requirements. `git diff --stat 0674b1b HEAD` over the webhook source files is empty, and the working tree has no uncommitted `.go` changes. So the code checked here is the code the last Phase 4 merge produced.

**MVP-mode discrepancy (informational, as in Phases 1-3).** ROADMAP marks Phase 4 `Mode: mvp`, but the goal is not a user story (`user-story.validate` returns `valid: false`). `04-UAT.md` records that MVP user-flow framing was skipped, the same decision as before. This report follows the Phase 3 precedent and uses standard goal-backward verification against the 5 success criteria.

**Independence from the supporting documents.** 04-UAT, 04-SECURITY and 04-REVIEW were treated as pointers, not as evidence. Each cited test was confirmed to exist and was re-run. The core code paths were read directly. The Standard Webhooks known-answer vector was recomputed with `openssl dgst -sha256 -hmac` outside Go.

## Goal Achievement

### Observable Truths

| # | Truth (ROADMAP success criterion) | Status | Evidence |
|---|-------|--------|----------|
| 1 | A developer can create, list and update subscriptions (state, event types) and generate a webhook secret. | VERIFIED | `webhooks.go`: `ListWebhookSubscriptions` (GET `/webhooks`, decodes `subscriptions`), `CreateWebhookSubscription` (POST `/webhooks` with an unexported wire body that carries `url`, `secret` and `types,omitempty`), `UpdateWebhookSubscription` (PATCH `/webhooks/{pathSegment(id)}` with `state,omitempty` and `types,omitempty`; an empty, `.` or `..` id is rejected before any I/O), and `NewWebhookSecret` (`whsec_` plus the base64 of 32 bytes from `crypto/rand`). The tests check method, path, bearer token, content type and the exact JSON body: `TestCreateWebhookSubscriptionRequestShape` (body includes the secret), `TestCreateWebhookSubscriptionDefaultTypes` (types left out), `TestUpdateWebhookSubscriptionPartialBody` (state-only and types-only bodies), `TestUpdateWebhookSubscriptionEscapesID` (`..%2Fx`), `TestUpdateWebhookSubscriptionEmptyID`, `TestUpdateWebhookSubscriptionNotFound`, `TestListWebhookSubscriptionsRequestShape` and `TestNewWebhookSecret`. All pass. `WebhookSubscriptionState` and `WebhookEventType` are open string enums (`types.go:122-156`). |
| 2 | A payload signed with `webhook.Sign` verifies; a changed body, timestamp, id or secret is rejected; a header carrying several `v1,` signatures passes if any one matches; the comparison is constant-time. | VERIFIED | `sign(key, id, timestamp, body)` (`webhook/verifier.go:131-136`) computes the HMAC-SHA256 of `id.timestamp.` plus the body. `Sign` (`webhook/sign.go`) reuses `decodeSecret` and `sign`, so signer and verifier cannot drift. `matchesSignature` splits the header on whitespace, skips any entry that is not `v1,` and returns true on the first `hmac.Equal` match (`verifier.go:106-117`). `hmac.Equal` is the only signature comparison in the file. **Known answer recomputed outside Go:** the HMAC-SHA256 of `msg_p5jXN8AQM9LWM0D4loKWxJek.1614265330.{"test": 2432232314}` under the decoded `whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw` key gives `g0hM9SsE+OTPJTGt/tmIKtSyZlE3uFJELVlNIOLJ1OE=`. That equals `vectorSignature`, which `TestVerifyKnownAnswer` and `TestSignKnownAnswer` assert. `TestVerifyRejectsTampering` has one case each for a changed body, a trailing newline on the body, the timestamp, the id and the secret, and all are rejected. `TestVerifyMultipleSignatures` covers 8 cases: a match in the first or second `v1` entry passes; a valid MAC under `v1a`, under `v2` or with no version fails; malformed entries before a valid one pass; extra spaces pass. `TestSignRoundTrip` and `TestSignRejectedWhenChanged` pass. |
| 3 | A verified payload parses into a typed event whose accessors return the order, profile or IBAN; an unknown event type comes back as a generic event, not an error. | VERIFIED | `Parse` (`webhook/event.go:50-67`) fails only on non-object JSON, a `null` body or a missing or empty `type`. `Event.Order`, `Profile` and `IBAN` use `decodeData[T]`, which allows only the matching types (`order.created` or `order.updated`; `profile.updated`; `iban.updated`), rejects missing or `null` data, and decodes into the Phase 2 and 3 models `monerium.Order`, `monerium.Profile` and `monerium.IBANDetails`. `TestParseUnknownType` parses `payment.settled` with no error, keeps the type and the raw data, and every accessor errors. `TestEventOrder`, `TestEventProfile`, `TestEventIBAN`, `TestEventAccessorTypeMismatch`, `TestEventAccessorBadData` and `ExampleParse` pass. |
| 4 | The mounted handler answers 401 for a bad signature, 400 for a malformed or oversized body, 500 when the caller's handler fails, and 200 on success and on `subscription.created`, always after the caller's handler has returned. | VERIFIED (behaviour exercised by named tests) | `Handler` / `deliver` (`webhook/handler.go:49-86`) reads the body through `http.MaxBytesReader(1 MiB)` (an error gives 400), then runs `Verify` (failure gives 401), then `Parse` (failure gives 400). `subscription.created` gets 200 without calling `handle`. When `handle` returns an error the answer is 500, otherwise 200. `respond` writes only after `deliver` returns. **The ordering invariant is tested:** `TestHandlerSynchronous` wraps the recorder so that any `WriteHeader` or `Write` sets `written`, and fails if `written` is already true inside `handle`; it asserts exactly one call and 200 or 500. `TestHandlerBodyLimit` sends exactly `MaxBodyBytes` (200, one call) and `MaxBodyBytes+1` (400, no call). `TestHandlerSubscriptionCreated` expects a correctly signed delivery to get 200 with no `handle` call and a wrongly signed one to get 401. `TestHandlerBadSignature`, `TestHandlerVerifyBeforeParse`, `TestHandlerMalformedEnvelope`, `TestHandlerHandleError`, `TestHandlerSuccess`, `TestHandlerErrorBodies` and `TestHandlerRequestContext` pass. |
| 5 | With a dedup store configured, a redelivered `webhook-id` is acknowledged without a second handler call; timestamp tolerance is off by default and, when enabled, rejects stale deliveries. | VERIFIED (coincidental-reliance, advisory) | `handleOnce` (`webhook/dedup.go:56-71`) calls `Seen`; a seen id gets 200 and no `handle` call. Otherwise it calls `handle` and, only if `handle` returns nil, `Mark`. The store is used only after `Verify`, `plainTimestamp` and `Parse`. `TestDedupRedelivery` sends the same delivery twice and asserts one `handle` call, with the store sequence `Seen, Mark, Seen`. `TestDedupHandleError`, `TestDedupMarkError`, `TestDedupUnverified`, `TestDedupOffByDefault`, `TestDedupTimestampShiftedDot` and `TestDedupTimestampNotInteger` pass. **Tolerance:** `checkTimestamp` returns nil when `tolerance <= 0`, and the zero value is the default. `TestToleranceOffByDefault` (no option, zero and negative tolerance) accepts timestamps ±5 years from now under `synctest`. `TestToleranceWindow` accepts ±5 min, rejects ±5m1s and a 12-hour-old timestamp. `TestToleranceStrictInteger` and `TestToleranceHandler` pass. *Advisory:* the "no second call" guarantee also assumes the request context is still live when `Mark` runs (see `coincidental_reliance_items` and WR-01). |

**Score:** 5/5 truths verified (0 present but behaviour-unverified).

### Deferred Items

| # | Item | Addressed In | Evidence |
|---|------|-------------|----------|
| 1 | Real Monerium deliveries use the Standard Webhooks header set and the `id.timestamp.body` signing input. CLAUDE.md rates this MEDIUM confidence; Phase 4 tests it against the Standard Webhooks vector, not a live delivery. | Phase 5 | Criterion 1: the sandbox suite "receives a webhook" |

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `webhooks.go` | Subscription list, create and update; `NewWebhookSecret` | VERIFIED | 138 lines; uses `c.do`, so no retries; secret field tagged `json:"-"` |
| `types.go` | `WebhookEventType` and `WebhookSubscriptionState` open enums | VERIFIED | 5 event constants, 2 state constants |
| `redact.go` | `CreateWebhookSubscriptionRequest` redaction | VERIFIED (with WR-02 caveat) | `String`, `GoString` and `LogValue` redact the secret. `%d`, `%o` and `%b` bypass them (WR-02 / T-04-29). |
| `webhook/verifier.go` | `NewVerifier`, `Verify`, constant-time multi-signature match | VERIFIED | 154 lines |
| `webhook/sign.go` | `Sign` test helper | VERIFIED | 23 lines; shares `decodeSecret` and `sign` with the verifier |
| `webhook/tolerance.go` | `WithTolerance`, off by default; digits-only timestamp parse | VERIFIED | 56 lines |
| `webhook/event.go` | `Parse`, `Event`, typed accessors | VERIFIED | 119 lines |
| `webhook/handler.go` | `Handler`, `MaxBodyBytes`, status mapping | VERIFIED | 97 lines |
| `webhook/dedup.go` | `DedupStore`, `WithDedupStore`, `handleOnce` | VERIFIED | 71 lines |
| `webhook/doc.go`, `example_webhooks_test.go`, `webhook/example_test.go` | Package docs and examples | VERIFIED | `ExampleVerifier_Verify`, `ExampleSign`, `ExampleParse` and `ExampleNewWebhookSecret` run with `// Output:`. `ExampleHandler` and `ExampleWithDedupStore` compile. |

Every file is under 300 lines; the largest test file is `webhook/dedup_test.go` at 242.

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `Handler` | `Verifier.Verify` | `deliver`, before `Parse`, on the same `body` bytes | WIRED | `TestHandlerVerifyBeforeParse` |
| `Handler` | `Parse` → caller's `handle` | `handle(r.Context(), event)` | WIRED | `TestHandlerSuccess`, `TestHandlerRequestContext` |
| `Handler` | `DedupStore` | `WithDedupStore` → `config.store` → `handleOnce` | WIRED | `TestDedupRedelivery`, `TestDedupOffByDefault` |
| `Verifier.Verify` | `checkTimestamp` | Last step, after a signature matches | WIRED | `TestToleranceHandler` |
| `Sign` | `decodeSecret` / `sign` | Shared with the verifier | WIRED | `TestSignKnownAnswer`, `TestSignHandler` |
| `Event.Order` / `Profile` / `IBAN` | Root models | `decodeData[monerium.Order]` and so on | WIRED | Accessor tests decode real fixtures |
| `NewWebhookSecret` output | `NewVerifier` input | `whsec_` prefix and standard base64 | WIRED | `TestNewVerifierAcceptsGeneratedSecrets` |
| `CreateWebhookSubscription` | POST `/webhooks` | `c.do(..., createWebhookSubscriptionBody(req), &out)` | WIRED | `TestCreateWebhookSubscriptionRequestShape` |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `Event` passed to `handle` | `event` | `Parse` of the verified request body | Yes (signed fixtures) | FLOWING |
| `ListWebhookSubscriptions` / `Create` / `Update` | Decoded `WebhookSubscription` | GET, POST and PATCH response bodies | Yes (capture-server fixtures, compared with `reflect.DeepEqual`) | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Whole module (one full run, go1.27.4) | `go vet ./... && gofmt -l . && go test -race -count=1 ./...` | vet clean, gofmt empty; `ok` for the root package, `webhook`, `moneriumtest` and the 3 `examples/` packages | PASS |
| Phase 4 `webhook` package | `go test -count=1 -v ./webhook/` | 60 top-level tests and examples PASS, 0 FAIL | PASS |
| Phase 4 root-package tests | `go test -count=1 -v -run 'Webhook\|Secret' .` | 19 top-level PASS (subscription API, secret generation and redaction), 0 FAIL | PASS |
| Known-answer vector, outside Go | `openssl dgst -sha256 -mac HMAC -macopt hexkey:<decoded key>` over `id.timestamp.body` | `g0hM9SsE+OTPJTGt/tmIKtSyZlE3uFJELVlNIOLJ1OE=`, which equals `vectorSignature` | PASS |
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
| HOOK-05 | job 043 | Optional dedup store keyed by `webhook-id`; optional tolerance, off by default | SATISFIED | Truth 5 |
| HOOK-06 | job 044 | `webhook.Sign` for test payloads | SATISFIED | Truth 2 (`TestSignRoundTrip`, `TestSignKnownAnswer`, `TestSignHandler`, `ExampleSign`) |

All 6 IDs that REQUIREMENTS.md maps to Phase 4 (lines 57-62, 135-140) are accounted for, and none are orphaned.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| (phase files) | - | TBD/FIXME/XXX/TODO/HACK | none found | The only match is the BIC `EAPFESM2XXX` in `webhook/event_test.go:37` test data, a false positive |
| `webhook/dedup.go` | 66 | `Mark` runs on the cancellable request context (04-REVIEW WR-01, open) | Warning | A slow `handle` that outlives the sender's timeout is never marked, so the retry calls `handle` again. `handle` must already be idempotent (documented, AR-04-02/03), so this is not a correctness blocker for Truth 5. Recorded as coincidental reliance. |
| `webhook/verifier.go` / `redact.go` | 138-154 / 74-92 | `%d`, `%o` and `%b` bypass the `String`/`GoString` redaction and print the HMAC key or secret (WR-02 / T-04-29, open) | Warning | Conflicts with the project rule "never log tokens or client secrets", but only for numeric verbs nobody uses on these types. The same gap exists in the Phase 1 types. `webhook/redact_test.go` contains a `%d` assertion that never runs. The security audit rates it low and non-blocking. |
| `webhooks.go` | 98-104 | A secret echoed in a create error body would reach `*APIError` (T-04-30, open) | Info | Low; tracked |
| `webhook/verifier.go` / `handler.go` | 49-51 / 51-53 | A nil option panics at construction (T-04-31, open) | Info | Low; tracked |
| `webhook/sign.go`, `event.go`, `handler.go` | - | IN-01 to IN-06 (zero-time `Sign`, `Data == "null"`, no `subscription.created` constant, doc caveat, duplicated constants, permanent 4xx/5xx) | Info | Documentation and ergonomics; tracked in 04-REVIEW-DISPOSITION.md |
| `.planning/ROADMAP.md` | 18 | Phase 4 checkbox still `[ ]` | Info | Bookkeeping; update when Phase 4 is marked complete |

04-SECURITY.md has `threats_open: 0`. Its 3 open threats (T-04-29, T-04-30, T-04-31) are low severity, below the blocking threshold.

### Human Verification Required

None for Phase 4. It is a library with no UI, and every behaviour-dependent truth (handler ordering, dedup, tolerance window) has a passing named test. Confirming the header set on a live delivery is deferred to Phase 5.

### Gaps Summary

None. The goal is met in code. Developers can manage subscriptions and generate `whsec_` secrets through typed, tested client methods. `webhook.Verifier` implements the Standard Webhooks HMAC scheme with a constant-time match over every `v1,` entry, and the known-answer vector was confirmed with an independent `openssl` computation. `Parse` and its accessors turn verified payloads into the Phase 2 and 3 models and keep unknown types. `webhook.Handler` maps every failure to the required status and writes the response only after `handle` returns, which a test proves through a write-tracking recorder. Dedup and tolerance are opt-in and behave as specified.

Two review warnings stay open and are worth fixing before `v0.1.0`, though neither breaks a success criterion. WR-01: give `Mark` a non-cancelled context. WR-02: implement `fmt.Formatter` on the secret-holding types, including the Phase 1 ones.

---

_Verified: 2026-12-13T08:01:01Z_
_Verifier: Claude (gsd-verifier)_
