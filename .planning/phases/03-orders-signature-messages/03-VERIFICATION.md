---
phase: 03-orders-signature-messages
verified: 2026-12-13T11:11:24Z
status: passed
score: 5/5 must-haves verified
covered_files: ["AGENTS.md", "date.go", "doc.go", "example_orders_test.go", "iban.go", "iban_test.go", "integration/order_test.go", "order.go", "order_cross_chain.go", "order_cross_chain_test.go", "order_issue.go", "order_issue_test.go", "order_list.go", "order_list_test.go", "order_payments.go", "order_payments_test.go", "order_place.go", "order_place_decode_test.go", "order_place_test.go", "order_redeem.go", "order_redeem_test.go", "order_request.go", "order_test.go", "request.go", "retry_test.go", "types.go"]
covered_digest: "v4:sha256:076d1feea58a89ec39c8418c37248358173baaba82a5301133b89f6184c08dab"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 5/5
  gaps_closed: []
  gaps_remaining: []
  regressions: []
---

# Phase 3: Orders & Signature Messages Verification Report

**Phase Goal:** A developer can build the exact message a user signs for a redeem or cross-chain order, place the order without risking a double payout, and track it by id.
**Verified:** 2026-12-13T11:11:24Z
**Status:** passed
**Re-verification:** Yes. The previous report (`passed`, 5/5, at `469cb4b`, verified 2026-12-12T16:59:04Z) went stale because later factory jobs edited files it covered. This report checks HEAD `eac1504`.

There are no PLAN or SUMMARY files, because the phase was built by factory jobs 031, 032, 034, 035, 036, 038 and 042. The must-haves are the 5 ROADMAP success criteria and the 6 ORDR requirements. The previous report had no `overrides:` entry, so none are carried forward.

## What changed since the previous report

`git diff 469cb4b HEAD` over the previously covered files touches 6 of them. Every production-code change is a comment.

| File | Change | Commit(s) | Effect on Phase 3 truths |
|------|--------|-----------|--------------------------|
| `order_list.go` | Godoc only. `ListOrdersOptions.Address` and `ListOrders` now say the sandbox returned no orders for the address filter and that callers should filter by `Profile`, and that an unfiltered list may be capped. `query()` is unchanged and still sends `address=` (the parameter name in the spec, `.planning/research/FEATURES.md:99`). | `ed1009c` (job 051) | None. The typed filter is still sent as given (`TestListOrdersRequestShape` passes). The caveat is about server behaviour. |
| `order_place.go` | Godoc only. New paragraph: Monerium refuses an order whose signed message matches an earlier one with a 400 "Duplicate order", even with a new ID, so a fresh ID never makes a re-placement safe; reuse `result.ID`. | `ed1009c` | Strengthens truth 3's guidance. It is consistent with the existing "look up by `result.ID` before placing again" text and with `doc.go:161-166`. |
| `order_redeem.go` | Godoc only. The same "Duplicate order" note on `RedeemOrder`. | `ed1009c` | None. The message builder code is unchanged. |
| `example_orders_test.go` | `ExampleClient_ListOrders` filters by `Profile` instead of `Address` (one line). | `ed1009c` | None. The example compiles, and its guidance matches the new godoc. |
| `doc.go` | Two edits outside the orders section: a pointer to `moneriumtest`, and the `RequestIBAN` 400 "already requested" outcome. | `d92d943`, `833f200` | None. The orders paragraph (`doc.go:154-172`) is unchanged. |
| `AGENTS.md` | Integration module, moneriumtest, examples, CI, webhook dedup, `Format` redaction and RequestIBAN 400 conventions. | several | None. The order conventions (single send, ID always sent and returned, ID-echo check, message built only by the value object, `Valid()` before `Short()`) are unchanged. |

No other covered file changed. The working tree has no uncommitted `.go` changes; only `factory/backlog.md` is modified.

## Goal Achievement

### Observable Truths

| # | Truth (ROADMAP success criterion) | Status | Evidence |
|---|-------|--------|----------|
| 1 | One redeem-order value object yields both the signature message and the request body; golden tests reproduce the spec's example message formats byte for byte (uppercase currency, normalized IBAN, injected UTC time); the short-IBAN form is tested with a checksum-valid IBAN, since the spec's short example uses one that fails its checksum and the short form requires `Valid()`. | VERIFIED | `order_redeem.go` gained only a doc paragraph; `Message`, `messageIBAN` and `Request` are byte-identical to `469cb4b`. All 9 `TestRedeemOrderMessage` subtests pass, among them `spec_example` (`Send EUR 1.23 to EE127310138155512606682602 at 2024-07-12T12:02:49Z`), `spec_whole_amount_example`, `short_IBAN_form,_checksum-valid_IBAN`, `short_IBAN_with_a_bad_checksum`, `spaced_lowercase_IBAN`, `non-UTC_time`, `sub-second_time` and `other_currency`. `TestRedeemOrderRequest` (which asserts `req.Message == order.Message()`) and `ExampleRedeemOrder` (with `// Output:`) also pass. **Live evidence (new):** the Phase 5 sandbox run at `c3830a5` placed a `RedeemOrder`-built, wallet-signed order that Monerium accepted (`integration/order_test.go:15-31`, 05-UAT test 2). |
| 2 | A cross-chain order produces `Send <CUR> <amount> to <address> on <chain> at <time>` and its request body from one value object in the same way. | VERIFIED (regression check) | `order_cross_chain.go` and its test are unchanged. `TestCrossChainOrderMessage`, `TestCrossChainOrderRequest` and `ExampleCrossChainOrder` (output `Send EUR 1.23 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on ethereum at 2024-07-12T12:02:49Z`) pass. |
| 3 | Placing an order tells a placed order (200) from accepted-but-pending (202, no body) and always returns the client-generated UUID, so a developer can GET by id instead of re-posting; POSTs are never retried. | VERIFIED | The code in `order_place.go` is unchanged (only lines 63-68 of godoc were added) and so is `request.go`. The behaviour-dependent invariants each have a passing named test: `TestPlaceOrderGeneratesID`, `TestPlaceOrderStatus`, `TestPlaceOrderAPIError`, `TestPlaceOrderCanceledContext`, `TestPlaceOrderUndecodableBody`, `TestPlaceOrderBodyWithoutSentID` (4 subtests), `TestPlaceOrderDeadlineWhileReadingBody` and `TestNoRetryOfPostOnReusedConnection`. **Live evidence (resolves the old report's deferred client-ID item):** in the sandbox run at `c3830a5`, `TestRedeemOrder` asserted `result.Order.ID == result.ID` (Monerium echoes the client ID), `GetOrder(result.ID)` returned that order (GET by ID works), a second `PlaceOrder` with the same request and ID was refused with a 4xx or returned the same order (`assertPlacedAgain`), and `ListOrders(profile)` held exactly one order with that ID. All six sandbox tests passed and none skipped (05-UAT test 2; 05-VERIFICATION truth 1). The new "Duplicate order" godoc is consistent with this: it tells callers to reuse `result.ID` and never to rely on a fresh ID. |
| 4 | A developer can list orders with typed filters, get an order by id, and list its payments. | VERIFIED | `ListOrders`, `query()`, `GetOrder` and `order_payments.go` are unchanged in code. The `TestListOrders*`, `TestGetOrder*` and `TestListOrderPayments*` suites pass. The new godoc caveat (the sandbox's address filter returned nothing) does not remove or alter a filter: all 5 typed filters are still sent as given. The `Profile` filter and `GetOrder` were exercised live in the sandbox run (`ordersWithID` and `GetOrder` in `integration/order_test.go`). |
| 5 | A developer with the beta scope can place an issue order and add payments to it. | VERIFIED (regression check) | `order_issue.go` and its tests are unchanged. `TestIssueOrderRequest`, `TestPlaceOrderIssueRequestShape` and the `TestAddOrderPayment*` suite pass. |

**Score:** 5/5 truths verified (0 present but behaviour-unverified).

### Resolved Deferred Items (from the previous report)

| # | Previously deferred item | Resolution |
|---|--------------------------|------------|
| 1 | Monerium stores and honours the client-generated order ID: it echoes the ID, `GetOrder(id)` finds the order, and a repeat POST with the same ID creates no second order. | **Resolved.** The sandbox re-run at `c3830a5` passed all three checks (05-UAT test 2 note: "Monerium honours the client order id"). STATE/SECURITY threat T-03-10 ("Monerium doesn't key by client ID") is resolved by the same evidence. |
| 2 | A signed redeem order built by `RedeemOrder` is accepted by the live Monerium API (message format, seconds in the timestamp, short IBAN form). | **Resolved for the default path.** Monerium accepted a full-IBAN redeem order whose message came from `RedeemOrder.Message()`. The live run truncates `At` to the minute (`integration/order_test.go:28`) and does not set `ShortIBAN`, so it did not exercise non-zero seconds or the short-IBAN form live. Both match the spec's own examples (`12:02:49Z`, `EE12...2602`) and are golden-tested offline. No later phase covers them, and they are not Phase 3 must-haves, so this is recorded as Info below rather than as a gap. |

The old report had no human-verification items. Its only open client-order-ID item was the deferred item 1 above, which is now closed.

### Advisory (New Scope, Unevidenced)

None. This pass raised no new-scope blocker.

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `order_redeem.go` | RedeemOrder message and body builder, with a short form gated on `Valid()` | VERIFIED | Code unchanged since `469cb4b`; +6 doc lines; 120 lines |
| `order_redeem_test.go` | Golden message and body tests | VERIFIED | Unchanged; 9 message and 5 body cases pass |
| `order_cross_chain.go` | CrossChainOrder builder | VERIFIED | Unchanged |
| `order_place.go`, `request.go` | `PlaceOrder`: one send, the ID on every path, an ID-echo check | VERIFIED | Code unchanged; +7 doc lines in `order_place.go` |
| `order_list.go` | Typed filters, `GetOrder` | VERIFIED | Code unchanged; +8 doc lines |
| `order_request.go`, `order.go`, `order_payments.go`, `order_issue.go`, `types.go`, `date.go`, `iban.go` | Wire types, payments, issue order, IBAN helpers | VERIFIED | Unchanged; tests pass |
| `doc.go`, `example_orders_test.go`, `AGENTS.md` | Re-placement guidance, examples, conventions | VERIFIED | The orders section is unchanged; the ListOrders example now filters by Profile; examples pass |
| `integration/order_test.go` | Live evidence for client-ID handling (new evidence file) | VERIFIED | Asserts echo, `GetOrder(id)`, the same-ID re-POST and the single-order count. It passed live at `c3830a5` (05-UAT test 2); it was not run in this pass because it needs sandbox credentials. |

All Go files stay under 300 lines (the largest covered file is `order_place_test.go`, 271 lines).

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `RedeemOrder.Request` | `RedeemOrder.Message` | `Message: o.Message()` | WIRED | Asserted in every `TestRedeemOrderRequest` case |
| `RedeemOrder.messageIBAN` | `IBAN.Valid` / `IBAN.Short` | `if o.ShortIBAN && iban.Valid()` | WIRED | Valid-checksum, bad-checksum and zero-width cases |
| `CrossChainOrder.Request` | `CrossChainOrder.Message` | `Message: o.Message()` | WIRED | `TestCrossChainOrderRequest` |
| `PlaceOrder` | `POST /orders` | `c.doStatus(...)` | WIRED | `TestPlaceOrderRequestShape`; live sandbox run |
| `PlaceOrder` | `PlaceOrderResult.ID` | `ID: req.ID` on every branch | WIRED | Success, 202, decode-error, ID-mismatch, API-error and cancelled-context tests; live echo check |
| `ListOrdersOptions` | `GET /orders` query | `opts.query()` | WIRED | `TestListOrdersRequestShape` (`address=...&memo=...&profile=...`) |
| `GetOrder` / `ListOrderPayments` / `AddOrderPayment` | `pathSegment` | path ID | WIRED | Escape and empty-ID tests |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `PlaceOrderResult.Order` | `order` | Decoded 2xx body from POST /orders, accepted only if `order.ID == req.ID` | Yes (echo-server fixture; live sandbox echo) | FLOWING |
| `ListOrders` / `GetOrder` / `ListOrderPayments` / `AddOrderPayment` | Decoded bodies | GET/POST responses | Yes (fixtures; `ListOrders(profile)` and `GetOrder` live) | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Whole module, one full run (go1.27.4 darwin/arm64) | `go vet ./... && gofmt -l . && go test -race -count=1 ./...` | vet clean, gofmt prints nothing, `ok` for root, `examples/link-address`, `examples/redeem-order`, `examples/webhook-receiver`, `moneriumtest`, `webhook` | PASS |
| Phase 3 test set | `go test -count=1 -v -run 'TestRedeemOrder\|TestCrossChainOrder\|TestPlaceOrder\|TestListOrders\|TestGetOrder\|TestListOrderPayments\|TestIssueOrder\|TestAddOrderPayment\|TestNoRetryOfPostOnReusedConnection\|Example.*Order\|TestIBAN' .` | 44 top-level PASS, 0 FAIL (the same count as the previous report) | PASS |
| Criterion 1 and 3 invariants | `go test -count=1 -v -run 'TestRedeemOrderMessage\|TestPlaceOrderGeneratesID\|TestPlaceOrderBodyWithoutSentID\|TestNoRetryOfPostOnReusedConnection\|TestListOrdersRequestShape' .` | All 9 `TestRedeemOrderMessage` and 4 `TestPlaceOrderBodyWithoutSentID` subtests pass, as do the other named tests | PASS |
| Live client-ID handling | Sandbox suite (`integration/`, needs credentials) | Not re-run here. The owner's run at `c3830a5` passed 6/6, none skipped (05-UAT test 2). Root SDK code at HEAD is identical to `c3830a5`: the commits after it touch only `.planning/`. | PASS (recorded) |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exist and none are declared for this phase, so this step was SKIPPED.

### Requirements Coverage

| Requirement | Source | Description | Status | Evidence |
|-------------|--------|-------------|--------|----------|
| ORDR-01 | jobs 031, 042 | Redeem order from one value object; exact message; injected time; uppercase currency; normalized IBAN | SATISFIED | Truth 1 |
| ORDR-02 | job 032 | Cross-chain order built the same way | SATISFIED | Truth 2 |
| ORDR-03 | jobs 034, 042 | Place an order; 200 vs 202; always carries the client UUID | SATISFIED | Truth 3, plus live echo |
| ORDR-04 | job 035 (doc caveats in 051) | List orders with typed filters; get by ID | SATISFIED | Truth 4 |
| ORDR-05 | job 036 | List payments for an order | SATISFIED | Truth 4 |
| ORDR-06 | job 038 | Issue orders and `POST /orders/{id}/payments` | SATISFIED | Truth 5 |

All 6 IDs that REQUIREMENTS.md maps to Phase 3 (lines 48-53, 129-134) are accounted for, and none are orphaned.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| (all covered files) | - | TBD/FIXME/XXX/TODO/HACK/PLACEHOLDER | none found | - |
| `order_place.go` / `order_redeem.go` | 67-68 / 26-27 | The new godoc says two orders "signed within the same minute" must differ in their message. The message carries seconds (`At` keeps seconds and drops sub-seconds), so orders whose `At` differs by a second already differ. The "minute" wording comes from the integration helper, which truncates `At` to the minute. The statement is still true, but it hints at minute granularity. | Info | Doc precision only; consider "with the same At". |
| `doc.go` | 167-168 | The package overview still lists the address filter without the sandbox caveat that `ListOrders` and `ListOrdersOptions.Address` now carry. | Info | Minor doc inconsistency; the method-level godoc is authoritative. |
| `integration/order_test.go` | 112-114 | The same-ID re-POST resends the identical signed message, so Monerium's refusal cannot tell ID-based dedupe from the message-based "Duplicate order" check. The ID echo and `GetOrder(id)` prove Monerium keys orders by the client ID. Whether a same-ID re-POST with a re-signed (new `At`) message is refused is not proven, and the SDK does not claim it is. | Info | Residual for T-03-10. Callers should keep following the godoc: look the order up by `result.ID` first, and re-place the same request within the 5-minute window. |
| `integration/order_test.go` | 28 | The live run used only `At` with zero seconds and the full-IBAN form; the short-IBAN form and non-zero seconds are proven offline only. | Info | Low; both match the spec's examples. |
| `order_place.go` | `newOrderID` | Unreachable `crypto/rand` error path (WR-04, open) | Info | Harmless; tracked in 03-REVIEW-DISPOSITION.md |
| `order_redeem.go` / `order_cross_chain.go` | `Message` | A zero `At` renders year 0001 (IN-01 / T-03-05, open) | Info | Low; tracked |
| `order_payments.go` | `ProcessedAt` | Strict decode (IN-03 / T-03-15, open) | Info | Low; tracked |
| `.planning/phases/03-orders-signature-messages/03-SECURITY.md` | T-03-10 | Still says "Monerium honouring the client ID remains a Phase 5 sandbox check". The Phase 5 evidence now closes that transfer condition. | Info | Bookkeeping; update the threat note when SECURITY is next touched. |

03-SECURITY.md has `threats_open: 0`. Its open threats (T-03-05, T-03-15) are below the blocking threshold. The SECURITY escalation trigger for T-03-10 ("raise to high if the Phase 5 sandbox check shows Monerium does not key orders by the client ID") did not fire: the sandbox check passed.

### Human Verification Required

None. The client-order-ID behaviour the previous report deferred to Phase 5 has been verified live (05-UAT test 2, run at `c3830a5`), and every other truth is covered by passing automated tests at HEAD.

### Gaps Summary

None. Since `469cb4b`, the covered production files changed only in doc comments, plus one example line that now filters by `Profile`. No builder, placement, list, payment or issue-order code changed, and the full race-enabled suite, `go vet` and `gofmt` are clean at HEAD. The job 051 docs strengthen the phase goal's "without risking a double payout" guidance rather than weaken it: they tell callers that a fresh ID never makes a re-placement safe. The address-filter caveat describes server behaviour; the SDK still sends the filter, under the parameter name the spec uses. The live sandbox evidence closes the previous report's deferred client-ID item: Monerium echoes the client ID, finds the order by it, and a same-ID re-POST creates no second order. The phase goal is achieved.

---

_Verified: 2026-12-13T11:11:24Z_
_Verifier: Claude (gsd-verifier)_
