---
phase: 04-webhooks
reviewed: 2026-12-13T07:58:47Z
depth: standard
files_reviewed: 26
files_reviewed_list:
  - AGENTS.md
  - doc.go
  - example_webhooks_test.go
  - redact.go
  - redact_test.go
  - types.go
  - webhooks.go
  - webhooks_test.go
  - webhook/dedup.go
  - webhook/dedup_test.go
  - webhook/dedup_timestamp_test.go
  - webhook/doc.go
  - webhook/event.go
  - webhook/event_accessor_test.go
  - webhook/event_test.go
  - webhook/example_test.go
  - webhook/handler.go
  - webhook/handler_flow_test.go
  - webhook/handler_test.go
  - webhook/redact_test.go
  - webhook/sign.go
  - webhook/sign_test.go
  - webhook/tolerance.go
  - webhook/tolerance_test.go
  - webhook/verifier.go
  - webhook/verifier_test.go
findings:
  critical: 0
  warning: 2
  info: 6
  total: 8
  necessity: 0
status: issues_found
---

# Phase 4: Code Review Report

**Reviewed:** 2026-12-13T07:58:47Z
**Depth:** standard
**Files Reviewed:** 26
**Status:** issues_found

## Summary

I reviewed what the Phase 4 merges (factory jobs 037, 039, 040, 041, 043 and 044) changed in the 26 listed files:
- the subscription API (`ListWebhookSubscriptions`, `CreateWebhookSubscription`, `UpdateWebhookSubscription`, `NewWebhookSecret`);
- the webhook-related redaction in `redact.go` and the new enums in `types.go`;
- the whole `webhook/` package: `Verifier`, `WithTolerance`, `Sign`, `Parse` with the `Event` accessors, `Handler` and `WithDedupStore`;
- their tests and examples, and the webhook text in `doc.go`, `webhook/doc.go` and AGENTS.md.

In the shared root files I looked only at the webhook parts.

The baseline is green. `go vet ./...`, `go test -race -count=1 ./webhook/ .`, `gofmt -l .` and `golangci-lint run ./...` all pass (0 issues), and every file is under 300 lines. I checked these and found them sound:
- The HMAC input `id.timestamp.body` and the `hmac.Equal` comparison.
- Version filtering: only `v1,` entries are checked, and malformed entries are skipped.
- `Verify` rejects a nil or zero-key verifier and missing or empty headers.
- `Handler` reads the body once and runs Verify before Parse on the same bytes.
- `Handler` sends status-text-only error bodies and acknowledges `subscription.created` only after the signature check.
- `parseUnixSeconds` accepts digits only. Its int64 handling is safe: `time.Unix` with a huge value wraps into the far past and is rejected by the window, never landing near "now".
- The dedup dot-shift guard: with a store, the id/timestamp/body split can no longer be moved, because the timestamp must be all digits and the body starts with `{`.

I confirmed two behaviours with throwaway probe tests on a copy of the module (since deleted). First, a cancelled request context makes `Mark` fail after `handle` succeeded (WR-01). Second, numeric verbs print the raw key (WR-02).

The open low-severity threats T-04-30 (secret echoed in `*APIError`) and T-04-31 (nil `VerifierOption` / `HandlerOption` panics) in `04-SECURITY.md` still apply. I confirmed them in the code and do not list them again here. T-04-29 is listed as WR-02 because I found a test assertion that hides it. No necessity findings: every guard I checked sits on a trust boundary (network headers and body) or on a zero value of an exported type that callers can actually construct.

## Warnings

### WR-01: `Mark` runs on the request context, so a delivery that Monerium abandons mid-`handle` is never marked and `handle` runs again

**File:** `webhook/dedup.go:56-70` (called from `webhook/handler.go:81`)
**Issue:** `handleOnce` passes `r.Context()` to `handle` and then to `store.Mark`. `net/http` cancels that context when the client goes away. Suppose Monerium's delivery times out while a slow `handle` finishes its side effects and returns nil. Then `Mark` gets an already-cancelled context, any context-aware store (SQL driver, Redis client) fails at once, and the handler answers 500 to a closed connection. The ID stays unmarked, so Monerium's retry calls `handle` a second time for an event that was fully processed.

A probe confirmed it: a `handle` that cancels the request context and returns nil gives `status=500 calls=1 markErr=context canceled`. AR-04-03 accepts "a failed Mark answers 500". Here, though, the SDK causes the Mark failure itself, and in the most likely real case (a slow handler hitting the sender's timeout). The dedup store exists to absorb exactly this case. `TestDedupRequestContext` only checks context *values*, which `context.WithoutCancel` keeps.
**Fix:** Keep the request's values but drop its cancellation for the bookkeeping write:
```go
if err := handle(ctx, event); err != nil {
	return http.StatusInternalServerError
}
if err := store.Mark(context.WithoutCancel(ctx), event.ID); err != nil {
	return http.StatusInternalServerError
}
```
Optionally bound it with `context.WithTimeout(context.WithoutCancel(ctx), …)`. Document on `DedupStore.Mark` that it may run after the request context is done, and add a test like the probe above that expects `Mark` to see a live context.

### WR-02: Numeric format verbs print the HMAC key and the subscription secret, and the test meant to catch it can never fail (T-04-29)

**File:** `webhook/verifier.go:138-154`, `redact.go:74-92`, `webhook/redact_test.go:17-18,68-81`
**Issue:** `fmt` calls `String()` only for `%v %s %x %X %q`. A probe confirmed that `fmt.Sprintf("%d", *verifier)` prints `{[49 242 144 246 …] 0}`, the raw decoded HMAC key. `%d` on `CreateWebhookSubscriptionRequest` prints `%!d(string=whsec_…)`. Both break the project rule "never log tokens or client secrets". T-04-29 already records this.

What is new is that `assertSecretRedacted` already checks `strings.Contains(text, fmt.Sprintf("%d", verifier.key))`, which reads like `%d` coverage. But `formatVerifier` never formats with `%d` (or `%o`, `%b`), so that branch is dead and the suite reports the leak as covered when it is not.
**Fix:** Implement `fmt.Formatter` on the secret-holding types so every verb goes through the redacted form, then add `%d`, `%o` and `%b` to `formatVerifier` and to the root formatting tests:
```go
// Format implements fmt.Formatter so every verb prints the redacted form.
func (v Verifier) Format(state fmt.State, verb rune) {
	if verb == 'v' && state.Flag('#') {
		_, _ = io.WriteString(state, v.GoString())
		return
	}
	_, _ = io.WriteString(state, v.String())
}
```
Apply the same to `CreateWebhookSubscriptionRequest`, and to the Phase 1 `Credentials`, `AuthCodeRequest` and `ShareProfileKYCRequest`.

## Info

### IN-01: `Sign` with the zero `time.Time` or a pre-1970 time makes a delivery that `Handler` rejects, despite the doc's promise

**File:** `webhook/sign.go:8-22`, `webhook/doc.go:72-74`
**Issue:** `webhook/doc.go` says `Sign`'s signature is one "which a [Verifier] or [Handler] built from the same secret accepts". `Sign(secret, id, time.Time{}, body)` signs timestamp `-62135596800`. A probe confirmed that `Handler(..., WithDedupStore(store))` answers 401 to it: the minus sign is not a digit, so `plainTimestamp` fails. `WithTolerance` rejects it too. Callers' tests that leave the time at its zero value get a confusing 401.
**Fix:** Have `Sign` return an error for `timestamp.Unix() < 0`, or narrow the doc to "a Verifier without tolerance accepts; use a current time for a Handler with WithDedupStore or WithTolerance".

### IN-02: `Event.Data` doc says nil when there is no data, but `"data": null` gives the bytes `null`

**File:** `webhook/event.go:31-33`
**Issue:** The field doc says Data "is nil when the envelope has no data". For an explicit `"data":null`, `json.RawMessage` stores the literal: a probe showed `Data == "null"` and `Data != nil`. The accessors cope (`decodeData` checks for `null`), but a caller who follows the doc and reads Data directly with `if event.Data == nil` treats `null` as present.
**Fix:** Normalize in `Parse` (`if bytes.Equal(parsed.Data, []byte("null")) { parsed.Data = nil }`), or document both forms.

### IN-03: There is no exported constant for `subscription.created`, so callers who write their own handler must hard-code it

**File:** `webhook/handler.go:15-18`, `types.go:144-156`
**Issue:** The manual path in `webhook/doc.go:30-40` asks callers to write their own handler. Such a handler must answer 200 to `subscription.created`, or `CreateWebhookSubscription` fails. Only `Handler` knows this, through the unexported `subscriptionCreated`. The open `WebhookEventType` set in `types.go` has no constant for it, so callers copy the string literal.
**Fix:** Add `WebhookEventSubscriptionCreated WebhookEventType = "subscription.created"` to `types.go`, use it in `handler.go`, and name it in the manual-path section of `webhook/doc.go`.

### IN-04: The manual-handler docs call `webhook-id` "the key to dedup on" without the all-digit timestamp caveat (T-04-09)

**File:** `webhook/event.go:21-24`, `webhook/doc.go:52-55`
**Issue:** A caller who dedups on `Event.ID` in their own handler, with tolerance off, is still open to the `.`-shift that gives a replay a new key. `Handler` closes that hole with `plainTimestamp`, but the docs that steer manual handlers to `Event.ID` do not say so. Auditor note 3 in `04-SECURITY.md` asks for this sentence. Also, `webhook/doc.go:55` is a 130-character line that was never re-wrapped after an edit.
**Fix:** Add "only when webhook-timestamp is all digits (Handler checks this when a DedupStore is set)" to both comments, and re-wrap `webhook/doc.go:55`.

### IN-05: The `whsec_` prefix and `[REDACTED]` constants are defined twice, so they can drift

**File:** `webhooks.go:12`, `webhook/verifier.go:16`, `redact.go:15`, `webhook/verifier.go:22`
**Issue:** `NewWebhookSecret` builds secrets with `webhookSecretPrefix` and `decodeSecret` checks them with `secretPrefix`. The two literals are kept equal by hand. `TestNewVerifierAcceptsGeneratedSecrets` catches drift in the prefix, but nothing ties the two `redacted` strings together.
**Fix:** Export `monerium.WebhookSecretPrefix` (`webhook` already imports the root package) and use it in both places, or add a test that checks the two `redacted` values are equal.

### IN-06: Authentic but unprocessable deliveries are answered 400 or 500 for good, which can get the whole subscription deactivated

**File:** `webhook/handler.go:73-76`, `webhook/example_test.go:102-105`
**Issue:** A correctly signed body that `Parse` rejects gets 400. `ExampleHandler` returns the `event.Order()` decode error, which gives 500. Both failures repeat on every retry. Monerium retries for up to 12 hours and then deactivates the subscription ("max delivery attempts reached", `webhooks.go:25`). Events missed while it is inactive are not replayed (`webhooks.go:110`), so one malformed or schema-changed event can stop all event delivery. Whether Monerium retries 4xx answers is unconfirmed, so this is a judgment call. Still, the example teaches the pattern that triggers it.
**Fix:** Document the trade-off on `Handler`. In `ExampleHandler`, log and return nil for a decode error that will never succeed, and keep returning errors for transient failures (database, network) only.

---

_Reviewed: 2026-12-13T07:58:47Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
