---
phase: 03-orders-signature-messages
verified: 2026-12-12T17:20:00Z
status: gaps_found
score: 4/5 must-haves verified
covered_files: ["AGENTS.md", "date.go", "doc.go", "example_orders_test.go", "iban.go", "iban_test.go", "order.go", "order_cross_chain.go", "order_cross_chain_test.go", "order_issue.go", "order_issue_test.go", "order_list.go", "order_list_test.go", "order_payments.go", "order_payments_test.go", "order_place.go", "order_place_decode_test.go", "order_place_test.go", "order_redeem.go", "order_redeem_test.go", "order_request.go", "order_test.go", "request.go", "retry_test.go", "types.go"]
covered_digest: "v4:sha256:63cd3b12a13318a58013e5827544b1f04f012e0c523524e2e4409098a137913f"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: human_needed
  previous_score: 5/5
  gaps_closed:
    - "Human item 2 (WR-01): RedeemOrder.messageIBAN uses Short() only when NormalizeIBAN(iban).Valid(); zero-width and bad-checksum cases tested"
    - "Human item 3 (WR-03): PlaceOrder sets DecodeError (Order nil, err nil) when a non-202 2xx body is empty, null, {} or carries an id other than the sent one; TestPlaceOrderBodyWithoutSentID"
  gaps_remaining: []
  regressions:
    - "Truth 1: the spec's short-IBAN example message 'Send EUR 1.23 to EE12...2602 at 2024-07-12T12:02:49Z' is no longer reproduced by any golden test, and the builder can no longer produce it (side effect of the WR-01 fix)"
gaps:
  - truth: "One redeem-order value object yields both the signature message and the request body; golden tests reproduce the spec's example messages byte for byte (uppercase currency, normalized IBAN, injected UTC time)."
    status: partial
    reason: "Job 042 (WR-01) made the short IBAN form depend on Valid(). The spec's example IBAN EE127310138155512606682602 fails its checksum, so RedeemOrder{IBAN: spec IBAN, ShortIBAN: true}.Message() now gives the full IBAN, never 'EE12...2602'. The test case still named 'spec short IBAN example' now asserts 'Send EUR 1.23 to GB82...5432 at ...', which is not a spec string. 2 of the 3 spec redeem examples are still reproduced byte for byte; the short-form one is not. The deviation looks intentional: it follows the recorded Phase 1 R-05 / STATE.md condition. No code defect, but the roadmap contract is no longer met as written."
    artifacts:
      - path: "order_redeem_test.go"
        issue: "Case 'spec short IBAN example' (lines 36-40) uses GB82WEST12345698765432, not the spec IBAN; no test asserts the spec string 'Send EUR 1.23 to EE12...2602 at 2024-07-12T12:02:49Z'"
      - path: "order_redeem.go"
        issue: "messageIBAN (lines 78-84) can no longer produce the spec's short example, because the spec IBAN is checksum-invalid. This is correct per the WR-01 constraint"
    missing:
      - "A decision. Either accept the deviation with an override in this file's frontmatter (suggested YAML in the report), or reword ROADMAP Phase 3 criterion 1 to 'reproduce the spec's example message formats (short form with a checksum-valid IBAN)'"
      - "Rename the test case 'spec short IBAN example' (for example to 'short IBAN form, checksum-valid IBAN') so it no longer claims to be the spec example"
deferred:
  - truth: "A signed redeem order built by RedeemOrder is accepted by the live Monerium API (message format, seconds in the timestamp, short IBAN form)"
    addressed_in: "Phase 5"
    evidence: "Phase 5 success criterion 1: 'places a signed redeem order that Monerium accepts'"
  - truth: "Monerium stores and honours the client-generated order id (the 200 body echoes it, GetOrder(id) finds it, a repeat POST with the same id creates no second order)"
    addressed_in: "Phase 5"
    evidence: "Phase 5 goal: 'The SDK is proven against the live Monerium sandbox'; criterion 1 places a signed redeem order through PlaceOrder, which since job 042 returns DecodeError unless the body echoes the sent id. The repeat-POST dedupe check is recorded only in STATE.md ('[Phase 5 / sandbox, from Phase 3]') and 03-SECURITY.md T-03-10 (transfer), not in the ROADMAP criteria. Adding it to Phase 5 criterion 1 is recommended."
---

# Phase 3: Orders & Signature Messages Verification Report

**Phase Goal:** A developer can build the exact message a user signs for a redeem or cross-chain order, place the order without risking a double payout, and track it by id.
**Verified:** 2026-12-12T17:20:00Z
**Status:** gaps_found
**Re-verification:** Yes. The previous report (`human_needed`, 5/5) was made stale by hardening job 042 (merge `4b77d29`). This report re-checks HEAD `4ea0afa`.

There are no PLAN or SUMMARY files, because the phase was built by factory jobs 031, 032, 034, 035, 036, 038 and 042. The must-haves are the 5 ROADMAP success criteria and the 6 ORDR requirements. Job 042 touched `order_redeem.go`, `order_place.go`, `doc.go`, `example_orders_test.go`, `AGENTS.md` and four test files. Those were fully re-verified; the rest got a regression check plus a full test run.

## Goal Achievement

### Observable Truths

| # | Truth (ROADMAP success criterion) | Status | Evidence |
|---|-------|--------|----------|
| 1 | One redeem-order value object yields both the signature message and the request body; golden tests reproduce the spec's example messages byte for byte (uppercase currency, normalized IBAN, injected UTC time). | FAILED (partial; override suggested) | The single-value-object part still holds. `Request` sets `Message: o.Message()` and the body IBAN is `NormalizeIBAN(...)`, `At` is a field and there is no clock read. `TestRedeemOrderMessage` and `TestRedeemOrderRequest` pass. Two of the three spec redeem examples are still reproduced byte for byte: the full-IBAN `Send EUR 1.23 to EE127310138155512606682602 at 2024-07-12T12:02:49Z` and the whole-amount `Send EUR 1 ...`. **Regression:** the spec's short-form example `Send EUR 1.23 to EE12...2602 at 2024-07-12T12:02:49Z` (research/PITFALLS.md:41, FEATURES.md:128) is no longer reproduced. A probe at HEAD shows that `NormalizeIBAN("EE127310138155512606682602").Valid() == false` and that `RedeemOrder{IBAN: spec IBAN, ShortIBAN: true}.Message()` gives the full IBAN. The test case named "spec short IBAN example" now asserts `GB82...5432`. This follows from the WR-01 fix, which is correct under the Phase 1 R-05 condition. See the Gaps Summary for the suggested override. |
| 2 | A cross-chain order produces `Send <CUR> <amount> to <address> on <chain> at <time>` and its request body from one value object in the same way. | VERIFIED (regression check) | `order_cross_chain.go` is unchanged since the previous report. `TestCrossChainOrderMessage` reproduces the spec example `Send EUR 1.23 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on ethereum at 2024-07-12T12:02:49Z`. `TestCrossChainOrderRequest` and `ExampleCrossChainOrder` (with `// Output:`) pass. |
| 3 | Placing an order tells a placed order (200) from accepted-but-pending (202, no body) and always returns the client-generated UUID, so a developer can GET by id instead of re-posting; POSTs are never retried. | VERIFIED | `order_place.go:81-93` handles four cases. Status 0 (transport or API error) returns `{ID}` plus err. 202 returns `Pending` with the body ignored. A 2xx decode error returns `DecodeError` with a nil error. A new case, `order.ID != req.ID`, returns `DecodeError` with Order nil and a nil error. Otherwise it returns `Order`. `ID: req.ID` is set on every branch. `receive` (`request.go:60-77`) sends once and returns status 0 for non-2xx responses. Named tests pass: `TestPlaceOrderGeneratesID` (UUIDv4, distinct ids, echo server, `Order.ID == sent id`), `TestPlaceOrderStatus`, `TestPlaceOrderAPIError` (1 request), `TestPlaceOrderCanceledContext`, `TestPlaceOrderUndecodableBody`, `TestPlaceOrderBodyWithoutSentID` (`""`/`null`/`{}`/other id: 1 request, DecodeError) and `TestNoRetryOfPostOnReusedConnection`. The godoc and doc.go now say to re-place with `req.ID = result.ID` and that a 404 soon after a timeout is inconclusive. |
| 4 | A developer can list orders with typed filters, get an order by id, and list its payments. | VERIFIED (regression check) | `order_list.go` and `order_payments.go` are unchanged. The `TestListOrders*`, `TestGetOrder*` and `TestListOrderPayments*` suites pass (request shape, filters, fixture decode, escaping, empty id without I/O, 404 matching `ErrNotFound`). |
| 5 | A developer with the beta scope can place an issue order and add payments to it. | VERIFIED | `order_issue.go` is unchanged. `TestPlaceOrderIssueRequestShape` was updated by job 042 so its sent id (`listedOrderID`) matches the fixture; it now asserts `err == nil && DecodeError == nil` and an issue-kind `Order`. `TestIssueOrderRequest` and the `TestAddOrderPayment*` suite pass. |

**Score:** 4/5 truths verified (0 present but behaviour-unverified). The behaviour-dependent invariants in truth 3 (one POST; the id returned on every path; DecodeError on a mismatched or empty body) each have a named passing test.

### Disposition of the previous human-verification items

| # | Previous item | Result now | Evidence |
|---|---------------|------------|----------|
| 1 | Monerium honours the client order id (sandbox) | **Deferred to Phase 5** | See the reasoning below. |
| 2 | WR-01: `Short()` used without `Valid()` | **Closed in code** | `order_redeem.go:78-84` `messageIBAN` returns `iban.Short()` only if `o.ShortIBAN && iban.Valid()`. A probe gives `RedeemOrder{IBAN: "EE12\u200b7310...", ShortIBAN: true}.Message()` = `"Send EUR 1 to EE12\u200b7310138155512606682602 at ..."`, so the zero-width IBAN is shown in full and no clean short form hides it. The test cases "short IBAN with a zero-width space", "short IBAN with a bad checksum" and "zero-width IBAN in full in message and body" pass. AGENTS.md records the rule. The STATE.md "must" no longer appears under Blockers/Concerns. |
| 3 | WR-03: PlaceOrder trusts any 2xx body | **Closed in code** | `order_place.go:88-90`. A probe at HEAD gives `""`, `null`, `{}` and `{"id":"other"}`, each with `err=nil`, `Order=nil` and `DecodeError="... order id %q does not match the sent id ..."`. A body that echoes the id gives `Order != nil` and `DecodeError == nil`. Fixtures now echo the sent id (`startEchoOrderServer`, `req.ID = placeOrderID`). |

**Why item 1 no longer holds the phase at `human_needed`.** The SDK side is complete and tested. The open question is external: does Monerium honour the client id? It can only be answered against the live sandbox, which is what Phase 5 exists for ("The SDK is proven against the live Monerium sandbox"). Phase 3 has no sandbox credentials or approved profile, so keeping it at `human_needed` would only produce a UAT item nobody can run before Phase 5. The assumption is also recorded with an owner and an escalation trigger:
- STATE.md, under `[Phase 5 / sandbox, from Phase 3]`.
- 03-SECURITY.md T-03-10, as a transfer. The auditor note raises it to high if the sandbox shows no client-id keying.

Job 042 also makes half of the check fall out of Phase 5 criterion 1 automatically. `PlaceOrder` now sets `DecodeError` unless the 200 body echoes the sent id, so "places a signed redeem order that Monerium accepts" with a clean result proves the echo.

**Caveat:** the repeat-POST dedupe half appears only in STATE.md, not in the ROADMAP. This matters more since job 042. If Monerium ignores client ids, every successful `PlaceOrder` returns `DecodeError` and `GetOrder(result.ID)` returns 404, and the documented recovery ("re-place with `req.ID = result.ID`") then creates a second order. Add "a second POST with the same `id` does not create a second order" to Phase 5 criterion 1 so the check cannot get lost.

### Deferred Items

| # | Item | Addressed In | Evidence |
|---|------|-------------|----------|
| 1 | Live acceptance of a signed redeem order (message format, seconds, short IBAN) | Phase 5 | Criterion 1: "places a signed redeem order that Monerium accepts" |
| 2 | Monerium echoes, stores and dedupes the client order id | Phase 5 | Phase goal plus criterion 1 (the echo is implied by a clean `PlaceOrder` result since job 042); dedupe is recorded only in STATE.md and T-03-10, so adding it to the ROADMAP is recommended |

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `order_redeem.go` | RedeemOrder message and body builder with the Valid-gated short form | VERIFIED | 114 lines; `messageIBAN` gated on `Valid()` |
| `order_place.go` | `PlaceOrder`, `PlaceOrderResult`, id-echo check | VERIFIED | 106 lines; five-branch switch; `newOrderID` uses crypto/rand UUIDv4 |
| `order_cross_chain.go` | CrossChainOrder builder | VERIFIED | Unchanged |
| `order_request.go`, `order.go`, `order_list.go`, `order_payments.go`, `order_issue.go`, `types.go`, `date.go` | Wire types, list/get/payments, issue order | VERIFIED | Unchanged; tests pass |
| `request.go` | `doStatus`/`receive`: one send, 2xx status with decode error | VERIFIED | Unchanged |
| `doc.go`, `example_orders_test.go` | Re-placement guidance, IBAN validation idiom | VERIFIED | `NormalizeIBAN("GB82 WEST ...").Valid()` on a checksum-valid IBAN (WR-02 fixed); handles `DecodeError` |

Every phase file is under 300 lines (largest: `order_place_test.go`, 271).

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `RedeemOrder.Request` | `RedeemOrder.Message` | `Message: o.Message()` | WIRED | Asserted in `TestRedeemOrderRequest` |
| `RedeemOrder.messageIBAN` | `IBAN.Valid` / `IBAN.Short` | `if o.ShortIBAN && iban.Valid()` | WIRED | Zero-width and bad-checksum cases |
| `CrossChainOrder.Request` | `CrossChainOrder.Message` | `Message: o.Message()` | WIRED | `TestCrossChainOrderRequest` |
| `PlaceOrder` | `POST /orders` | `c.doStatus(...)` | WIRED | `TestPlaceOrderRequestShape` |
| `PlaceOrder` | `PlaceOrderResult.ID` | `ID: req.ID` on all five branches | WIRED | Tested on success, 202, decode error, id mismatch, API error and a cancelled context |
| `PlaceOrder` | id-echo check | `order.ID != req.ID` gives `DecodeError` | WIRED | `TestPlaceOrderBodyWithoutSentID` |
| `GetOrder` / `ListOrderPayments` / `AddOrderPayment` | `pathSegment` | path id | WIRED | Escape and empty-id tests |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `PlaceOrderResult.Order` | `order` | decoded POST /orders 2xx body, accepted only if `order.ID == req.ID` | Yes (echo server fixture) | FLOWING |
| `ListOrders` / `GetOrder` / `ListOrderPayments` / `AddOrderPayment` | decoded bodies | GET/POST responses | Yes | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Whole module (single full run) | `go vet ./... && gofmt -l . && go test -race -count=1 ./...` | vet clean, gofmt empty, `ok` for root and `webhook` | PASS |
| Phase 3 test set | `go test -count=1 -v -run 'TestRedeemOrder\|TestCrossChainOrder\|TestPlaceOrder\|TestListOrders\|TestGetOrder\|TestListOrderPayments\|TestIssueOrder\|TestAddOrderPayment\|TestNoRetryOfPostOnReusedConnection\|Example.*Order' .` | 40 top-level PASS, 0 FAIL | PASS |
| WR-01 fix (scratch copy, repo untouched) | probe: zero-width IBAN with `ShortIBAN: true` | message shows the full zero-width IBAN, not `EE12...2602` | PASS |
| WR-03 fix (scratch copy) | probe: 200 with `""`, `null`, `{}`, `{"id":"other"}`, echoed id | first four: `err=nil`, `Order=nil`, `DecodeError` set; echoed: `Order` set | PASS |
| Spec short example (scratch copy) | probe: spec IBAN with `ShortIBAN: true` | `Valid()=false`; message has the full IBAN, so the spec's `EE12...2602` string is unreachable | FAIL (truth 1) |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exist and none are declared for this phase, so this step was SKIPPED.

### Requirements Coverage

| Requirement | Source | Description | Status | Evidence |
|-------------|--------|-------------|--------|----------|
| ORDR-01 | jobs 031, 042 | Redeem order from one value object; exact message; injected time; uppercase currency; normalized IBAN | SATISFIED | The requirement text names the format, not the spec examples, and it holds (truth 1, first half). The roadmap's golden-example clause is the open gap. |
| ORDR-02 | job 032 | Cross-chain order the same way | SATISFIED | Truth 2 |
| ORDR-03 | jobs 034, 042 | Place an order; 200 vs 202; always carries the client UUID | SATISFIED | Truth 3 |
| ORDR-04 | job 035 | List orders with typed filters; get by id | SATISFIED | Truth 4 |
| ORDR-05 | job 036 | List payments for an order | SATISFIED | Truth 4 |
| ORDR-06 | job 038 | Issue orders and `POST /orders/{id}/payments` | SATISFIED | Truth 5 |

All 6 IDs that REQUIREMENTS.md maps to Phase 3 are accounted for, and none are orphaned.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| (phase files) | - | TBD/FIXME/XXX/TODO/HACK | none found | - |
| `order_redeem_test.go` | 36-40 | Test case named "spec short IBAN example" asserts a non-spec string (`GB82...5432`) | Warning | Part of the truth 1 gap; the name misleads |
| `order_place.go` | 99-101 | Unreachable `crypto/rand` error path (WR-04, open) | Info | Harmless |
| `order_redeem.go` / `order_cross_chain.go` | Message | Zero `At` renders year 0001 (IN-01 / T-03-05, open) | Info | Low; tracked |
| `order_payments.go` | ProcessedAt | Strict decode (IN-03 / T-03-15, open) | Info | Low; tracked |
| `.planning/STATE.md` | 94 | Says to confirm "RFC3339 UTC, seconds zeroed", but the builder keeps the caller's seconds (only sub-seconds are dropped) | Info | Make the Phase 5 check match the code, or zero the seconds |
| `.planning/STATE.md` | frontmatter | `status: planning`, "Ready to plan Phase 3", which is stale | Info | Bookkeeping |

### Human Verification Required

None for Phase 3. The external client-id behaviour is deferred to Phase 5 (see above).

### Gaps Summary

The phase goal is met in substance. Signature messages are exact and deterministic, and placement is safe as far as the SDK can make it: one POST, the sent id on every path, err == nil on any 2xx, and now an id-echo check. Both open review decisions (WR-01, WR-03) are fixed in code and covered by tests. The client-id question is external and properly deferred to Phase 5.

One contract regression remains. Job 042's WR-01 fix means the builder can no longer produce the spec's short-IBAN example message, because the spec's example IBAN has a bad checksum. The test that claimed to cover that example now checks a different IBAN. ROADMAP criterion 1 promises golden tests for "the spec's example messages byte for byte", so it is no longer met as written. Two recorded contracts conflict here: the Phase 1 R-05 condition (no short form without `Valid()`) and the literal spec example. This needs a decision, not a code change. Accepting the deviation is reasonable: the short-form layout is golden-tested with a checksum-valid IBAN, and `IBAN.Short()` itself is tested to give `EE12...2602` (`iban_test.go:34-35`).

**This looks intentional.** To accept it, add this to this file's frontmatter, then rename the test case and re-run verification:

```yaml
overrides:
  - must_have: "One redeem-order value object yields both the signature message and the request body; golden tests reproduce the spec's example messages byte for byte (uppercase currency, normalized IBAN, injected UTC time)."
    reason: "The spec's short-IBAN example uses a checksum-invalid IBAN (EE127310138155512606682602). Since job 042 (WR-01, Phase 1 R-05 condition) the short form is used only for a valid IBAN, so that one example is golden-tested with a checksum-valid IBAN (GB82...5432); IBAN.Short() is tested to give EE12...2602; the full-IBAN, whole-amount and cross-chain spec examples are reproduced byte for byte."
    accepted_by: "<name>"
    accepted_at: "<ISO timestamp>"
```

The alternative is to reword ROADMAP Phase 3 criterion 1. Either way, rename the `order_redeem_test.go` case "spec short IBAN example".

Also recommended, but not blocking: add the repeat-POST dedupe check to ROADMAP Phase 5 criterion 1. Since job 042, the documented recovery depends on it.

---

_Verified: 2026-12-12T17:20:00Z_
_Verifier: Claude (gsd-verifier)_
