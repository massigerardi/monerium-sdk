---
status: complete
phase: 04-webhooks
source: ROADMAP.md Phase 4 success criteria (built via /factory jobs 037, 039, 040, 041, 043, 044; no SUMMARY.md files; MVP user-flow framing and automated UI verification skipped, same decision as Phases 1-3: library with no UI)
started: 2026-12-13T07:44:35Z
updated: 2026-12-13T07:47:50.988Z
---

## Current Test

[testing complete]

## Tests

### 1. Manage webhook subscriptions
expected: ListWebhookSubscriptions, CreateWebhookSubscription and UpdateWebhookSubscription send the right method, path and body; create defaults to all event types; update sends only the changed fields and escapes the ID (blank ID rejected, 404 matches ErrNotFound). NewWebhookSecret returns "whsec_" + base64 of 32 random bytes, and the secret is never written to JSON, fmt output or logs. Evidence: TestListWebhookSubscriptionsRequestShape, TestCreateWebhookSubscription*, TestUpdateWebhookSubscription*, TestNewWebhookSecret, TestSecretCreateWebhookSubscriptionRequest*, ExampleNewWebhookSecret pass.
result: pass

### 2. Sign and verify webhook payloads
expected: webhook.Sign(secret, id, timestamp, body) returns a "v1,<base64>" header that Verify accepts and that matches the Standard Webhooks known-answer vector. Changing the body, timestamp, id or secret is rejected with ErrInvalidSignature; a header with several space-separated "v1," signatures passes if any one matches; signatures are compared with hmac.Equal (constant time, webhook/verifier.go:113); errors never contain the secret. Evidence: TestSignRoundTrip, TestSignKnownAnswer, TestSignRejectedWhenChanged, TestVerifyKnownAnswer, TestVerifyRejectsTampering, TestVerifyMultipleSignatures, TestVerifyErrorsHideSecret, ExampleSign, ExampleVerifier_Verify pass.
result: pass

### 3. Typed webhook events
expected: webhook.Parse turns a verified payload into an Event{ID, Type, Timestamp, Data}; Order() returns the order for order.created/order.updated, Profile() the profile for profile.updated, IBAN() the IBAN for iban.updated; an accessor called on the wrong type returns an error naming the type; an unknown event type parses as a generic Event, not an error. Evidence: TestEventOrder, TestEventProfile, TestEventIBAN, TestEventAccessorTypeMismatch, TestParseUnknownType, TestParseLenientFields, ExampleParse pass.
result: pass

### 4. Drop-in http.Handler
expected: webhook.Handler(verifier, handle) answers 401 for a bad signature (checked before parsing), 400 for a malformed envelope or a body over MaxBodyBytes (1 MiB), 500 when handle returns an error, and 200 on success and on subscription.created (handle not called); handle runs synchronously with the request context, and error responses carry only the status text. Evidence: TestHandlerBadSignature, TestHandlerVerifyBeforeParse, TestHandlerMalformedEnvelope, TestHandlerBodyLimit, TestHandlerHandleError, TestHandlerSuccess, TestHandlerSubscriptionCreated, TestHandlerSynchronous, TestHandlerErrorBodies pass.
result: pass

### 5. Dedup store and timestamp tolerance
expected: With WithDedupStore(store), a redelivered webhook-id gets 200 without a second handle call; the ID is marked only after handle succeeds; a failed Seen/Mark answers 500; with a store set, a non-integer webhook-timestamp gets 401 even with tolerance off (dot-shift bypass closed). Tolerance is off by default; WithTolerance(d) accepts only all-digit timestamps within ±d and rejects stale or future ones with 401. Evidence: TestDedupRedelivery, TestDedupFirstDelivery, TestDedupHandleError, TestDedupMarkError, TestDedupOffByDefault, TestDedupTimestampShiftedDot, TestDedupTimestampNotInteger, TestToleranceOffByDefault, TestToleranceWindow, TestToleranceStrictInteger, TestToleranceHandler pass.
result: pass

## Summary

total: 5
passed: 5
issues: 0
pending: 0
skipped: 0

## Gaps

[none yet]
