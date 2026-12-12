---
phase: 03-orders-signature-messages
verified: 2026-12-12T16:26:49Z
status: human_needed
score: 5/5 must-haves verified
covered_files: ["date.go", "doc.go", "example_orders_test.go", "order.go", "order_cross_chain.go", "order_cross_chain_test.go", "order_issue.go", "order_issue_test.go", "order_list.go", "order_list_test.go", "order_payments.go", "order_payments_test.go", "order_place.go", "order_place_decode_test.go", "order_place_test.go", "order_redeem.go", "order_redeem_test.go", "order_request.go", "order_test.go", "request.go", "retry_test.go", "types.go"]
covered_digest: "v4:sha256:36df141cd80b042d87b04f9cad923a9234e2f03e5704db7cd1ea758ce7efce56"
behavior_unverified: 0
overrides_applied: 0
deferred:
  - truth: "A signed redeem order built by RedeemOrder is accepted by the live Monerium API (message format, seconds in the timestamp, short IBAN form)"
    addressed_in: "Phase 5"
    evidence: "Phase 5 success criterion 1: 'places a signed redeem order that Monerium accepts'"
  - truth: "ExampleClient_PlaceOrder runs as a test (today it compiles only, and would log.Fatal on its IBAN check; review WR-02)"
    addressed_in: "Phase 5"
    evidence: "Phase 5 success criterion 3: 'the godoc Example functions pass as tests'"
human_verification:
  - test: "Against the Monerium sandbox, place a redeem order with a known client id (PlaceOrderRequest.ID), then GET /orders/{that id}. Also POST a second order with the same id."
    expected: "The 200 body echoes the sent id; GetOrder(sent id) returns the order; a repeat POST with the same id is rejected (e.g. 409) or returns the existing order, never a second order."
    why_human: "The SDK's double-payout protection (always send an id, return it on every path, never retry, tell the caller to GET by id before re-posting) is fully implemented and tested offline, but it only works if Monerium stores and honours the client id. STATE.md and research/PITFALLS.md record this as unconfirmed (LOW confidence), and Phase 5 criterion 1 places a signed order but does not test lookup or dedupe by client id. This is external-service behaviour no offline test can show."
  - test: "Decide the open STATE.md Phase 3 constraint: 'Message builders must require Valid() on the full IBAN before using Short()' (03-REVIEW WR-01). Either implement it (for example, fall back to the full normalized IBAN when ShortIBAN is set and the IBAN is invalid, plus a test with a zero-width character) or record a waiver in STATE.md / 03-REVIEW-DISPOSITION.md."
    expected: "STATE.md no longer lists the constraint as an open 'must', either because the code enforces it or because the waiver is recorded with a reason."
    why_human: "Verified by probe: RedeemOrder{IBAN: \"EE12\\u200b7310138155512606682602\", ShortIBAN: true}.Message() = \"Send EUR 1 to EE12...2602 at ...\" while the body carries the zero-width IBAN and NormalizeIBAN(...).Valid() is false. It is not a Roadmap success criterion and does not create a double payout (Monerium should reject the invalid IBAN), so it does not fail the phase, but a recorded 'must' cannot be closed silently. It is a scope decision."
  - test: "Decide 03-REVIEW WR-03: should PlaceOrder report DecodeError (or an id-mismatch signal) when a 200 body is empty, null, {} or carries an order id different from the one sent?"
    expected: "Either PlaceOrder checks the echoed id and the empty-body case (with fixtures that echo the sent id), or the disposition records why this is accepted."
    why_human: "Verified by probe: bodies \"\", \"null\" and \"{}\" give err=nil, DecodeError=nil and a non-nil Order with ID \"\"; a mismatched echoed id is accepted silently, and the 200 fixture in TestPlaceOrderStatus/TestPlaceOrderGeneratesID already has a different id from the one sent. This does not make a re-post likely (the caller sees a placed order, err == nil, and result.ID is always the sent id), but the id check is the SDK's cheapest early warning if Monerium ignores client ids. Scope decision for the developer."
---

# Phase 3: Orders & Signature Messages Verification Report

**Phase Goal:** A developer can build the exact message a user signs for a redeem or cross-chain order, place the order without risking a double payout, and track it by id.
**Verified:** 2026-12-12T16:26:49Z
**Status:** human_needed
**Re-verification:** No (initial verification)

Phase 3 was built through `/factory` jobs 031, 032, 034, 035, 036 and 038. There are no PLAN or SUMMARY files, so the must-haves are the 5 Roadmap success criteria plus the 6 ORDR requirement lines. Each was checked against the code on `main` (HEAD `2ef0305`). The MVP User Flow Coverage table is skipped, the same as in Phases 1 and 2 and in 03-UAT.md.

## Goal Achievement

### Observable Truths

| # | Truth (Roadmap success criterion) | Status | Evidence |
|---|-------|--------|----------|
| 1 | One redeem-order value object yields both the signature message and the request body; golden tests reproduce the spec's example messages byte for byte (uppercase currency, normalized IBAN, injected UTC time). | VERIFIED | `order_redeem.go`: `RedeemOrder.Message()` builds `"Send " + ToUpper(Currency) + " " + Amount + " to " + messageIBAN() + " at " + At.UTC().Format(RFC3339)`. `Request(signature)` sets `Message: o.Message()` and `Counterpart.Identifier.IBAN: NormalizeIBAN(...)`, so the body and the message come from the same value. No clock read (`At` is a field). `TestRedeemOrderMessage` asserts the three spec strings from research/PITFALLS.md:40-41 byte for byte (`Send EUR 1.23 to EE127310138155512606682602 at 2024-07-12T12:02:49Z`, the `EE12...2602` short form and the `Send EUR 1` form), plus a spaced lowercase IBAN, a CEST time, a sub-second time and GBP. `TestRedeemOrderRequest` asserts the full JSON body and `req.Message == order.Message()`. Both pass, and so does `ExampleRedeemOrder` (with `// Output:`). |
| 2 | A cross-chain order produces `Send <CUR> <amount> to <address> on <chain> at <time>` and its request body from one value object in the same way. | VERIFIED | `order_cross_chain.go`: `CrossChainOrder.Message()` follows the format exactly. `Request` builds a `standard: chain` counterpart from `ToAddress`/`ToChain` with `Message: o.Message()`. `TestCrossChainOrderMessage` reproduces the spec example `Send EUR 1.23 to 0x4B4c...7760 on ethereum at 2024-07-12T12:02:49Z` (PITFALLS.md:42) and covers unknown chains, non-UTC and sub-second times. `TestCrossChainOrderRequest` and `ExampleCrossChainOrder` (with `// Output:`) pass. |
| 3 | Placing an order tells a placed order (200) from accepted-but-pending (202, no body) and always returns the client-generated UUID, so a developer can GET by id instead of re-posting; POSTs are never retried. | VERIFIED | `order_place.go`: `PlaceOrder` fills an empty `req.ID` with a `crypto/rand` UUIDv4 (version and variant bits set) and returns `ID: req.ID` on every branch: transport/API error (status 0), 202 (`Pending: true`, body ignored), undecodable 2xx (`DecodeError`, nil error) and placed (`Order`). `doStatus`/`receive` (`request.go:36-77`) send once and pass back the 2xx status together with a decode error. Tests: `TestPlaceOrderGeneratesID` (UUIDv4 pattern, two calls give different ids, result.ID == sent id), `TestPlaceOrderStatus` (200 vs 202 with a JSON, empty or HTML body), `TestPlaceOrderAPIError` (400/500 give `*APIError`, exactly 1 request, result.ID == sent id), `TestPlaceOrderCanceledContext` (ID returned on error), `TestPlaceOrderUndecodableBody`/`DeadlineWhileReadingBody` (1 request, DecodeError, nil error), and `TestNoRetryOfPostOnReusedConnection` (`retry_test.go`, a POST is sent once). All pass. Caveats WR-03 and the upstream id behaviour are below and in Human Verification. |
| 4 | A developer can list orders with typed filters, get an order by id, and list its payments. | VERIFIED | `order_list.go`: `ListOrders(ctx, *ListOrdersOptions)` with typed `Address`, `TxHash`, `Profile`, `Memo`, `State OrderState` (nil-safe `query()`). `GetOrder` goes through `pathSegment`. `order_payments.go`: `ListOrderPayments` returns `*OrderPayments{Payments, Total}` with typed `Payment`, `PaymentDirection`, `PaymentType`, also through `pathSegment`. The `TestListOrders*`, `TestGetOrder*` and `TestListOrderPayments*` suites (request shape, filters, fixture decode, escaping, empty id without I/O, 404 matching `ErrNotFound`) pass. |
| 5 | A developer with the beta scope can place an issue order and add payments to it. | VERIFIED | `order_issue.go`: `IssueOrder.Request()` builds `kind: issue` with no message or signature and a normalized payer IBAN, placed through `PlaceOrder`. `AddOrderPayment` sends `POST /orders/{id}/payments` (through `pathSegment`) and returns `*Order`. `TestIssueOrderRequest`, `TestPlaceOrderIssueRequestShape` and `TestAddOrderPayment*` (request shape, decode, empty and escaped ids, 400 matching `ErrValidation`, 403 as `*APIError`) pass. The scope gate is server-side; the SDK correctly surfaces the 403. |

**Score:** 5/5 truths verified (0 present but behaviour-unverified). The behaviour-dependent invariants in truth 3 (POST sent once; ID returned on the error, 202 and decode-error paths) are each exercised by a named passing test, not by presence alone.

### Position on "without risking a double payout" (WR-01, WR-03)

**Neither WR-01 nor WR-03 blocks the goal.** As far as the SDK's own code goes, the double-payout risk is a caller re-posting an order that was in fact placed. Every path that could lead there is covered:
- Nothing is retried; one request is tested on 400, 500, undecodable bodies and reused connections.
- Every outcome returns the id that was sent, including errors.
- Any 2xx returns `err == nil`, so a naive `if err != nil { retry }` caller never re-posts an order that was placed.
- The godoc says to GET by id before placing again.

- **WR-03** (empty, `null` or `{}` 200 body gives a zero `Order`; a mismatched echoed id is accepted). The caller still sees a placed order with `err == nil`, and `result.ID` stays the sent id, so neither case pushes a caller toward re-posting. What WR-03 really points at is an assumption the SDK cannot check offline: Monerium must store and honour the client id. If it does not, `GET /orders/{result.ID}` after a timeout returns 404, and the documented recovery would invite a duplicate. That is external-service behaviour, unconfirmed per STATE.md and PITFALLS.md ("Server dedupe on a repeated `id`: LOW"), and Phase 5's criteria do not test it explicitly. It goes to Human Verification item 1. Adding the echoed-id check is a worthwhile cheap canary, but it is a scope decision (item 3), not a missing must-have.
- **WR-01** (`Short()` used without `Valid()`) concerns the integrity of the message text, not double payouts. The message is the exact deterministic output for the given fields, which is what criterion 1 promises. A zero-width or homoglyph IBAN gives an invalid IBAN that Monerium should reject, not a misdirected payout. It does leave an explicit STATE.md "must" for Phase 3 open, so it is escalated for a fix-or-waive decision (item 2) rather than absorbed into `passed`.

### Deferred Items

| # | Item | Addressed In | Evidence |
|---|------|-------------|----------|
| 1 | Live acceptance of a signed redeem order (message format with seconds, short IBAN form) | Phase 5 | Criterion 1: "places a signed redeem order that Monerium accepts" |
| 2 | `ExampleClient_PlaceOrder` actually runs (WR-02: `IBAN("EE12 7310 ...").Valid()` is always false, because the value is not normalized and the checksum is bad) | Phase 5 | Criterion 3: "the godoc Example functions pass as tests" |

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `order_redeem.go` | RedeemOrder message and body builder | VERIFIED | 109 lines; used by tests, the example and `PlaceOrder` tests |
| `order_cross_chain.go` | CrossChainOrder message and body builder | VERIFIED | 96 lines; wired the same way |
| `order_request.go` | `PlaceOrderRequest`, `Counterpart*` wire types | VERIFIED | 82 lines; `id,omitempty`, `message/signature omitempty` for issue orders |
| `order_place.go` | `PlaceOrder`, `PlaceOrderResult`, `newOrderID` | VERIFIED | 95 lines; calls `doStatus` |
| `order.go` | `Order`, lenient `OrderMeta` | VERIFIED | 78 lines; `parseDate` from `date.go` |
| `order_list.go` | `ListOrders`, `ListOrdersOptions`, `GetOrder` | VERIFIED | 84 lines |
| `order_payments.go` | `ListOrderPayments`, `Payment`, open enums | VERIFIED | 114 lines |
| `order_issue.go` | `IssueOrder`, `AddOrderPayment` | VERIFIED | 105 lines |
| `request.go` | `doStatus` returns the 2xx status with a decode error | VERIFIED | `receive` lines 60-77 |
| `types.go` | `OrderKind`, `OrderState`, counterpart standards (open string enums) | VERIFIED | |

Every file is under 300 lines (largest: `order_place_test.go`, 263).

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `RedeemOrder.Request` | `RedeemOrder.Message` | `Message: o.Message()` | WIRED | Same value, so the body and message cannot drift; asserted in `TestRedeemOrderRequest` |
| `CrossChainOrder.Request` | `CrossChainOrder.Message` | `Message: o.Message()` | WIRED | Asserted in `TestCrossChainOrderRequest` |
| `RedeemOrder` / `IssueOrder` | `NormalizeIBAN` | body counterpart IBAN | WIRED | Spaced lowercase input gives a normalized body |
| `PlaceOrder` | `POST /orders` | `c.doStatus(..., req, &order)` | WIRED | `TestPlaceOrderRequestShape` asserts method, path, bearer, content type and the full body including `id` |
| `PlaceOrder` | `PlaceOrderResult.ID` | `ID: req.ID` on all four branches | WIRED | Tested on success, 202, decode error, API error and a cancelled context |
| `GetOrder` / `ListOrderPayments` / `AddOrderPayment` | `pathSegment` | path id | WIRED | Escape and empty-id tests pass (STATE.md path-segment rule honoured) |
| `ListOrdersOptions` | query string | `opts.query()` | WIRED | `TestListOrdersFiltered` |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `PlaceOrderResult.Order` | `order` | decoded POST /orders 2xx body | Yes (fixture with unknown field; lenient meta) | FLOWING, but see WR-03 for empty/null/{} bodies |
| `ListOrders` return | `out.Orders` | GET /orders body | Yes | FLOWING |
| `GetOrder` return | `out` | GET /orders/{id} body | Yes | FLOWING |
| `ListOrderPayments` return | `out` (`Payments`, `Total`) | GET /orders/{id}/payments body | Yes | FLOWING |
| `AddOrderPayment` return | `out` | POST /orders/{id}/payments body | Yes | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Whole module: vet, format, race tests (single full run) | `go vet ./... && gofmt -l . && go test -race -count=1 ./...` | vet clean, gofmt empty, `ok` for root and `webhook` | PASS |
| Phase 3 test set | `go test -count=1 -v -run 'TestRedeemOrder\|TestCrossChainOrder\|TestPlaceOrder\|TestListOrders\|TestGetOrder\|TestListOrderPayments\|TestIssueOrder\|TestAddOrderPayment\|Example.*Order' .` | 38 PASS, 0 FAIL | PASS |
| POST never retried on a reused connection | `go test -count=1 -run 'TestNoRetryOfPostOnReusedConnection$' .` | PASS | PASS |
| WR-03 reproduction (scratch copy, repo untouched) | probe test posting a 200 with `""`, `null`, `{}` | `err=nil decodeErr=nil order.ID=""` for all three | Confirms the warning |
| WR-01 reproduction (scratch copy) | probe with zero-width IBAN and `ShortIBAN: true` | `valid=false`, message shows `EE12...2602`, body IBAN contains `​` | Confirms the warning |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exist and none are declared for this phase. SKIPPED.

### Requirements Coverage

| Requirement | Source | Description | Status | Evidence |
|-------------|--------|-------------|--------|----------|
| ORDR-01 | job 031 | Redeem order from one value object; exact message; injected time; uppercase currency; normalized IBAN | SATISFIED | Truth 1 |
| ORDR-02 | job 032 | Cross-chain order the same way | SATISFIED | Truth 2 |
| ORDR-03 | job 034 | Place an order; 200 vs 202; always carries the client-generated UUID | SATISFIED | Truth 3 |
| ORDR-04 | job 035 | List orders with typed filters; get an order by id | SATISFIED | Truth 4 |
| ORDR-05 | job 036 | List payments for an order | SATISFIED | Truth 4 |
| ORDR-06 | job 038 | Issue orders (beta) and `POST /orders/{id}/payments` | SATISFIED | Truth 5 |

All 6 IDs that REQUIREMENTS.md maps to Phase 3 are accounted for, and none are orphaned.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| (phase files) | - | TBD/FIXME/XXX/TODO/HACK | none found | - |
| `order_redeem.go` | 72-77 | `Short()` without `Valid()` (WR-01; open STATE.md "must") | Warning | Escalated: Human Verification item 2 |
| `order_place.go` | 71-81 | Any 2xx body trusted; echoed id not checked (WR-03) | Warning | Escalated: Human Verification item 3 |
| `order_place_test.go` | 21-28, 137-198 | 200 fixture's id differs from the sent id, so tests treat a mismatch as normal | Warning | Part of WR-03 |
| `example_orders_test.go` | 70-73 | Example always reaches `log.Fatal("invalid IBAN")` (WR-02) | Warning | Deferred to Phase 5 criterion 3; also misleads copy-paste callers now |
| `order_place.go` | 86-90 | Unreachable `crypto/rand` error path (WR-04) | Info | Harmless |
| `order_payments.go` | 83-87 | Strict `ProcessedAt` decode (IN-03) | Info | One bad payment date fails the whole list |
| `order_redeem.go` / `order_cross_chain.go` | Message | Zero `At` renders year 1 (IN-01) | Info | Wasted signing prompt, not a correctness bug |

Also noted: research/SUMMARY.md recommended zeroing the seconds of the timestamp. The builder keeps the seconds of the injected `At`, which matches the spec's own examples and criterion 1. The caller controls the seconds. Live acceptance is Phase 5 criterion 1.

### Human Verification Required

### 1. Monerium honours the client-generated order id

**Test:** In the sandbox, place a redeem order with a known `PlaceOrderRequest.ID`. Call `GetOrder(thatID)`. Then POST a second order with the same id.
**Expected:** The 200 body echoes the id, `GetOrder` finds the order under that id, and a repeat POST with the same id never creates a second order.
**Why human:** This is the load-bearing upstream assumption behind "GET by id instead of re-posting". It is unconfirmed (STATE.md, PITFALLS.md: LOW), and Phase 5's criteria do not test it explicitly. Consider adding it to the Phase 5 integration suite.

### 2. Disposition of the STATE.md "Valid() before Short()" constraint (WR-01)

**Test:** Decide whether to implement the guard (short form only when `NormalizeIBAN(iban).Valid()`, with a zero-width test case) or to waive it in STATE.md and 03-REVIEW-DISPOSITION.md.
**Expected:** The constraint is either enforced in `order_redeem.go` or recorded as waived, with a reason.
**Why human:** It is a recorded project constraint, not a Roadmap criterion, so whether it applies is a scope decision.

### 3. Disposition of PlaceOrder's 2xx body handling (WR-03)

**Test:** Decide whether `PlaceOrder` should set `DecodeError` (or an id-mismatch signal) for empty, `null` or `{}` bodies and for an echoed id that differs from the sent one, with fixtures that echo the sent id.
**Expected:** Implemented with table cases, or accepted with a recorded reason.
**Why human:** It does not create a re-post path on its own, but it is the SDK's only offline early warning that item 1's assumption is false.

### Gaps Summary

There are no blocking gaps. All 5 Roadmap success criteria and all 6 ORDR requirements are implemented, wired and exercised by passing tests. The test suite, vet and gofmt are clean, and the behavioural invariants for safe order placement (one request, the id returned on every path, `err == nil` on any 2xx) each have a named passing test.

The status is `human_needed`, not `passed`, for two reasons:
- The SDK's double-payout protection rests on Monerium honouring the client order id, which only a sandbox check can confirm.
- Two review warnings stay open: WR-01 leaves an explicit STATE.md "must" unmet, and WR-03 is the cheap guard against item 1's assumption being false. Both need a fix-or-waive decision from the developer, not a silent pass.

WR-02 (broken example) is deferred to Phase 5 criterion 3. It is a one-line fix worth making sooner, because it is the copy-paste snippet for the money-moving call.

---

_Verified: 2026-12-12T16:26:49Z_
_Verifier: Claude (gsd-verifier)_
