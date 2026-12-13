---
phase: "04"
slug: "webhooks"
status: verified
# threats_open = count of OPEN threats at or above workflow.security_block_on severity (the blocking gate)
threats_open: 0
asvs_level: 1
created: "2026-12-13"
---

# Phase 04 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.
> Register built retroactively (STRIDE from implementation): Phase 4 was built by factory jobs 037, 039, 040, 041, 043 and 044 with no PLAN.md threat model. Audited at HEAD 3fe9678 (no webhook file changed since the last Phase 4 merge, 0674b1b). `go test -race -count=1 ./webhook/` and `go test -race -run 'Webhook|Secret' .` pass.

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| Monerium or any internet client → `webhook.Handler` | HTTP request with no authentication yet | `webhook-id`, `webhook-timestamp`, `webhook-signature` headers; body up to 1 MiB (high) |
| Headers + raw body → `Verifier.Verify` | Decides whether a delivery is authentic, using the `whsec_` key | HMAC key, signed content `id.timestamp.body` (high) |
| Verified payload → `Parse` / `Event.Order`, `Profile`, `IBAN` | Envelope decoded into the root models | Event type, timestamp, data (medium) |
| `Handler` → caller's `handle` and `DedupStore` | The returned status decides whether Monerium retries; the dedup key is the signed `webhook-id` | Event, request context, store keys (high) |
| Caller → subscription API → Monerium | Create, list and update subscriptions | `whsec_` secret in the POST body, URL, subscription ID in the path (high) |
| Caller's tests → `webhook.Sign` | Builds signed test deliveries | Secret, id, timestamp, body (low) |

---

## Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation | Status |
|-----------|----------|-----------|----------|-------------|------------|--------|
| T-04-01 | S | Forged or unsigned delivery reaches `handle` | high | mitigate | `Verify` runs first, failure → 401 (`webhook/handler.go:67-69`); HMAC-SHA256 over `id.timestamp.body` (`webhook/verifier.go:99-101,131-136`); `TestHandlerBadSignature`, `TestVerifyRejectsTampering`, `TestVerifyKnownAnswer` | closed |
| T-04-02 | I | Timing leak in signature comparison | high | mitigate | `hmac.Equal` is the only signature comparison (`webhook/verifier.go:113`) | closed |
| T-04-03 | S | Verifier fails open | high | mitigate | Nil/zero-key verifier, missing/empty headers and empty key rejected (`verifier.go:67-69,84-98,122-128`); `TestVerifyEmptyKeyVerifier`, `TestVerifyMissingHeaders`, `TestHandlerNilAndZeroVerifier`, `TestNewVerifierErrors` | closed |
| T-04-04 | T | `Verify` and `Parse` see different bytes | high | mitigate | Body read once (`handler.go:63`), verified then parsed (`:67`, `:73`); `TestHandlerVerifyBeforeParse` | closed |
| T-04-05 | S | Version downgrade / unversioned signatures | medium | mitigate | Only `v1,` entries checked (`verifier.go:108-112`); `TestVerifyMultipleSignatures` | closed |
| T-04-06 | S | `subscription.created` acknowledged without authentication | medium | mitigate | 200 only after `Verify` and `Parse` (`handler.go:67-79`); `TestHandlerSubscriptionCreated`, `TestDedupSubscriptionCreated` | closed |
| T-04-07 | R/T | Replay of a captured delivery (tolerance and dedup off by default) | medium | accept | Opt-in `WithTolerance` / `WithDedupStore` (`tolerance.go:18-40`, `dedup.go:38-42`), documented (`webhook/doc.go:17-28`) — AR-04-01 | closed |
| T-04-08 | T/R | Replay gets a new dedup key by shifting a `.` between id and timestamp | medium | mitigate | With a store, non-digit timestamp → 401 (`handler.go:70-72`, `dedup.go:49-52`, `tolerance.go:44-56`); `TestDedupTimestampShiftedDot`, `TestDedupTimestampNotInteger`, `TestToleranceShiftedDot` | closed |
| T-04-09 | T/R | Callers deduping on `Event.ID` themselves, tolerance off, still open to the dot shift | low | transfer | Caller responsibility; docs say replay protection needs both features (`webhook/doc.go:24-25`, `dedup.go:16-18`) | closed |
| T-04-10 | D | Large unauthenticated bodies exhaust memory | medium | mitigate | `http.MaxBytesReader` 1 MiB, over-limit → 400 (`handler.go:13,63-66`); doc snippet bounded (`doc.go:36`); `TestHandlerBodyLimit` | closed |
| T-04-11 | I | Error responses leak details | low | mitigate | Status text only (`handler.go:89-97`); `TestHandlerErrorBodies`, `TestDedupErrorBodies` | closed |
| T-04-12 | I | Subscription `Secret` leaks via fmt/slog/JSON | high | mitigate | `json:"-"` (`webhooks.go:41`), unexported wire body (`webhooks.go:65-69,100`), `String`/`GoString`/`LogValue` redact (`redact.go:74-92`); `TestSecretCreateWebhookSubscriptionRequest*`, `TestSecretFieldsLeftOutOfJSON` (residual: T-04-29) | closed |
| T-04-13 | I | `Verifier` key leaks via fmt/slog/JSON | high | mitigate | Unexported fields, redacting `String`/`GoString`/`LogValue` (`verifier.go:33-36,140-154`); `TestSecretVerifierFormatting`, `TestSecretVerifierLogging` (residual: T-04-29) | closed |
| T-04-14 | I | Secret, key or expected MAC in error text | medium | mitigate | Fixed error strings, base64 error not wrapped (`verifier.go:58-71,100,125`); `TestNewVerifierErrors`, `TestSignErrors`, `TestVerifyErrorsHideSecret` | closed |
| T-04-15 | S | Weak or predictable generated secret | high | mitigate | `crypto/rand`, 32 bytes (`webhooks.go:133-138`); `TestNewWebhookSecret` | closed |
| T-04-16 | T | Path traversal through subscription ID | medium | mitigate | `pathSegment` (`webhooks.go:117-120`); `TestUpdateWebhookSubscriptionEscapesID`, `TestUpdateWebhookSubscriptionEmptyID` | closed |
| T-04-17 | R/I | Subscription POST retried or body in errors | low | mitigate | Only `c.do`, no retries; errors carry method and path only (`request.go:84,109,138`) | closed |
| T-04-18 | T | One event kind's data decoded as another | low | mitigate | Type allow-list and null check (`event.go:107-113`); `TestEventAccessorTypeMismatch`, `TestEventAccessorBadData` | closed |
| T-04-19 | D | Unknown event types rejected → retries → deactivation | low | mitigate | Only missing/empty type is an error (`event.go:58-66`); `TestParseUnknownType` | closed |
| T-04-20 | T | Log injection via event type | low | mitigate | Printed with `%q` (`event.go:109,112,116`), parsed only after `Verify` | closed |
| T-04-21 | R | Early or async acknowledgement loses events | medium | mitigate | Response written after `deliver` returns, `handle` synchronous with `r.Context()` (`handler.go:54-56,83`); `TestHandlerSynchronous`, `TestHandlerRequestContext` | closed |
| T-04-22 | S/T | Unauthenticated requests read or pre-mark the dedup store | high | mitigate | Store used only after `Verify`, `plainTimestamp`, `Parse` and the `subscription.created` return (`handler.go:67-81`); key is the signed `webhook-id`; `TestDedupUnverified` | closed |
| T-04-23 | R | Failed `handle` marked as handled | medium | mitigate | `Mark` only after `handle` returns nil (`dedup.go:64-69`); `TestDedupHandleError`, `TestDedupFirstDelivery` | closed |
| T-04-24 | R | `Seen`/`Mark` not atomic: concurrent duplicates both reach `handle` | low | accept | Documented (`dedup.go:13-16`, `handler.go:45-47`, `doc.go:21-22`) — AR-04-02 | closed |
| T-04-25 | R | Failed `Mark` → 500 → retry → `handle` runs again | low | accept | `dedup.go:67-69`, `TestDedupMarkError` — AR-04-03 | closed |
| T-04-26 | S/D | Tolerance bypass (sign, overflow, non-integer) or checked before auth | medium | mitigate | Digits-only parse, symmetric window, checked after signature match (`tolerance.go:35-56`, `verifier.go:99-102`); `TestToleranceStrictInteger`, `TestToleranceWindow`, `TestToleranceHandler` | closed |
| T-04-27 | T | `webhook.Sign` drifts from the verifier | low | mitigate | Reuses `decodeSecret` and `sign` (`sign.go:17-22`); one `hmac.New`, one `DecodeString`; `TestSignKnownAnswer` | closed |
| T-04-28 | D | Nil `handle` panics per request | low | transfer | Caller responsibility, documented (`handler.go:40`); `net/http` recovers per request | closed |
| T-04-29 | I | Numeric format verbs (`%d`, `%o`, `%b`) bypass redaction and print the HMAC key bytes / secret | low | mitigate | Value-receiver `Format` on `webhook.Verifier`, `CreateWebhookSubscriptionRequest`, `Credentials`, `AuthCodeRequest` and `ShareProfileKYCRequest`: `%#v` writes `GoString()`, every other verb writes the redacted `String()`; tests format 17 verbs by value and pointer and fail on the raw or verb-formatted secret (`redact_format_test.go`, `webhook/redact_test.go`) (b40ac51, job 049) | closed |
| T-04-30 | I | Monerium echoing the secret in a create error body would put it in `*APIError` | low | mitigate | Scrub `req.Secret` from the returned `*APIError`, like `sanitizeRetrieveError` (`webhooks.go:98-104`, `errors.go:99-101`, `redact.go:112-137`) | open — below high threshold (non-blocking) |
| T-04-31 | D | Nil `VerifierOption` / `HandlerOption` panics at construction | low | mitigate | Skip nil options or document the panic (`webhook/verifier.go:49-51`, `webhook/handler.go:51-53`) | open — below high threshold (non-blocking) |

*Status: open · closed · open — below high threshold (non-blocking)*
*Severity: critical > high > medium > low — only open threats at or above workflow.security_block_on count toward threats_open*
*Disposition: mitigate (implementation required) · accept (documented risk) · transfer (third-party)*

**Auditor notes**

1. **`Mark` without cancellation (job 049, review WR-01):** `Mark` now receives `context.WithoutCancel(ctx)`, so a `DedupStore` whose `Mark` blocks with no deadline of its own can hold a handler goroutine after the client has gone. Store implementations should set their own timeout (non-blocking note from the job 049 security review).
2. **Replay in the default setup (T-04-07):** the blinx/Ambulando receiver should enable both `WithDedupStore` and `WithTolerance` once the Phase 5 sandbox run confirms how retry timestamps behave. Raise T-04-07 to high if the blinx order handlers are not idempotent.
3. **Weak caller-supplied secrets:** `NewVerifier` and `CreateWebhookSubscription` accept any non-empty key; the 24–64 byte rule exists only on Monerium's side. `NewWebhookSecret` always generates 32 bytes.
4. **T-04-09:** `event.go:21-24` and `webhook/doc.go:52-55` call `webhook-id` "the key to dedup on" without saying the timestamp must be all digits; one sentence would close this for manual handlers.
5. **Out of scope:** `examples/webhook-receiver` (job 046) and `moneriumtest` (job 047) belong to Phase 5.

---

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
|---------|------------|-----------|-------------|------|
| AR-04-01 | T-04-07 | Tolerance is off by default: it is unconfirmed whether Monerium's retries (up to 12 h) carry a fresh `webhook-timestamp`, and a short window would reject real retries. `WithTolerance` and `WithDedupStore` are opt-in and documented | Project owner: HOOK-05 "(off by default)" and approval of escalated job 043 (merge 149ae03) | 2026-12-12 |
| AR-04-02 | T-04-24 | `Seen` and `Mark` are separate calls, so `handle` must be idempotent; documented | Project owner, job 043 rework-1 | 2026-12-12 |
| AR-04-03 | T-04-25 | A failed `Mark` answers 500 on purpose, so the delivery is retried rather than lost | Project owner, job 043 rework-1 ("Keep 500 on a failed Mark") | 2026-12-12 |

*Accepted risks do not resurface in future audit runs.*

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-12-13 | 31 | 28 | 3 (T-04-29, T-04-30, T-04-31; low, non-blocking) | gsd-security-auditor (retroactive STRIDE, ASVS L1) |
| 2026-12-13 | 31 | 29 | 2 (T-04-30, T-04-31; low, non-blocking) | factory job 049 (b40ac51), reviewed by reviewer-security |

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed
- [x] `status: verified` set in frontmatter

**Approval:** verified 2026-12-13 (auditor verdict SECURED; T-04-29 closed by job 049; 2 low non-blocking threats open)
