---
phase: 03-orders-signature-messages
verified: 2026-12-12T16:59:04Z
status: passed
score: 5/5 must-haves verified
covered_files: ["AGENTS.md", "date.go", "doc.go", "example_orders_test.go", "iban.go", "iban_test.go", "order.go", "order_cross_chain.go", "order_cross_chain_test.go", "order_issue.go", "order_issue_test.go", "order_list.go", "order_list_test.go", "order_payments.go", "order_payments_test.go", "order_place.go", "order_place_decode_test.go", "order_place_test.go", "order_redeem.go", "order_redeem_test.go", "order_request.go", "order_test.go", "request.go", "retry_test.go", "types.go"]
covered_digest: "v4:sha256:0c2e7ae2fa22ec320610a25ff1d03101e6f329b10134fa1bd1b070c98de0a3ee"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: gaps_found
  previous_score: 4/5
  gaps_closed:
    - "Truth 1 (golden redeem messages). ROADMAP Phase 3 criterion 1 was reworded by developer decision (469cb4b): it now asks for the spec's message formats byte for byte, with the short-IBAN form tested on a checksum-valid IBAN. The test case was renamed to 'short IBAN form, checksum-valid IBAN' and asserts 'Send EUR 1.23 to GB82...5432 at 2024-07-12T12:02:49Z'. The case 'short IBAN with a bad checksum' shows that the spec IBAN falls back to the full form. Both pass."
  gaps_remaining: []
  regressions: []
deferred:
  - truth: "A signed redeem order built by RedeemOrder is accepted by the live Monerium API (message format, seconds in the timestamp, short IBAN form)"
    addressed_in: "Phase 5"
    evidence: "Phase 5 success criterion 1: 'places a signed redeem order that Monerium accepts'"
  - truth: "Monerium stores and honours the client-generated order id (the 200 body echoes it, GetOrder(id) finds it, a repeat POST with the same id creates no second order)"
    addressed_in: "Phase 5"
    evidence: "Phase 5 success criterion 1 (reworded in 469cb4b): 'places a signed redeem order that Monerium accepts (its reply echoes the client order id, `GetOrder(id)` finds it, and a second POST with the same id creates no second order)'"
---

# Phase 3: Orders & Signature Messages Verification Report

**Phase Goal:** A developer can build the exact message a user signs for a redeem or cross-chain order, place the order without risking a double payout, and track it by id.
**Verified:** 2026-12-12T16:59:04Z
**Status:** passed
**Re-verification:** Yes. The previous report (`gaps_found`, 4/5, commit `d35ca25`) is closed by `469cb4b`. This report checks HEAD `469cb4b`.

There are no PLAN or SUMMARY files, because the phase was built by factory jobs 031, 032, 034, 035, 036, 038 and 042. The must-haves are the 5 ROADMAP success criteria and the 6 ORDR requirements.

**What changed since the previous report.** `git diff d35ca25 HEAD` touches only `.planning/ROADMAP.md`, `.planning/STATE.md` and one line of `order_redeem_test.go`: the test-case name changed from "spec short IBAN example" to "short IBAN form, checksum-valid IBAN". No production code changed, and the working tree has no uncommitted `.go` changes. The gap (truth 1) was fully re-verified against the reworded criterion. The other truths got a regression check plus one full test run.

**Timestamp note.** The previous report's `verified: 2026-12-12T17:20:00Z` is later than the real UTC time of that commit (`469cb4b` is 16:58Z), so it was probably local time labelled as Z. This report uses `date -u`.

**MVP-mode discrepancy (informational, carried forward).** ROADMAP marks Phase 3 `Mode: mvp`, but the goal is not a user story (`user-story.validate` returns `valid: false`). `03-UAT.md` records that MVP user-flow framing was skipped, the same decision as in Phases 1 and 2. Following that precedent, this report uses standard goal-backward verification against the 5 success criteria.

## Goal Achievement

### Observable Truths

| # | Truth (ROADMAP success criterion) | Status | Evidence |
|---|-------|--------|----------|
| 1 | One redeem-order value object yields both the signature message and the request body; golden tests reproduce the spec's example message formats byte for byte (uppercase currency, normalized IBAN, injected UTC time); the short-IBAN form is tested with a checksum-valid IBAN, since the spec's short example uses one that fails its checksum and the short form requires `Valid()`. | VERIFIED | **One value object:** `RedeemOrder.Request` sets `Message: o.Message()` and the body IBAN to `NormalizeIBAN(...)` (`order_redeem.go:94-114`). Every `TestRedeemOrderRequest` case asserts `req.Message == order.Message()` and the exact JSON body. **Byte-for-byte formats** (exact `got != want` string comparison): `spec_example` gives `Send EUR 1.23 to EE127310138155512606682602 at 2024-07-12T12:02:49Z`, and `spec_whole_amount_example` gives `Send EUR 1 ...`. **Uppercase currency:** `CurrencyEUR` is `"eur"` on the wire (body `"currency":"eur"`) and `EUR` in the message; `other_currency` covers GBP. **Normalized IBAN:** `spaced_lowercase_IBAN` passes. **Injected UTC time:** `At` is a field and nothing reads the clock; the `non-UTC_time` (CEST) and `sub-second_time` cases pass. **Short form on a checksum-valid IBAN:** `short_IBAN_form,_checksum-valid_IBAN` asserts `Send EUR 1.23 to GB82...5432 at 2024-07-12T12:02:49Z`. Reaching `Short()` needs `Valid()` (`messageIBAN`, `order_redeem.go:78-84`), so `GB82WEST12345698765432` must pass the checksum. The request-body case `short IBAN in message only` puts the full IBAN in the body. **Spec IBAN fails its checksum:** `short_IBAN_with_a_bad_checksum` (spec IBAN with `ShortIBAN: true`) gives the full-IBAN spec message. The short layout `EE12...2602` itself is golden-tested in `TestIBANShort` (`iban_test.go:34-35`). All of these pass. |
| 2 | A cross-chain order produces `Send <CUR> <amount> to <address> on <chain> at <time>` and its request body from one value object in the same way. | VERIFIED (regression check) | `order_cross_chain.go` is unchanged. `TestCrossChainOrderMessage` reproduces the spec example `Send EUR 1.23 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on ethereum at 2024-07-12T12:02:49Z`. `TestCrossChainOrderRequest` and `ExampleCrossChainOrder` pass. |
| 3 | Placing an order tells a placed order (200) from accepted-but-pending (202, no body) and always returns the client-generated UUID, so a developer can GET by id instead of re-posting; POSTs are never retried. | VERIFIED (regression check; behaviour covered by named tests) | `order_place.go` and `request.go` are unchanged. The behaviour-dependent invariants (a single POST, the id returned on every path, `DecodeError` on an empty or mismatched body) each have a passing named test: `TestPlaceOrderGeneratesID`, `TestPlaceOrderStatus`, `TestPlaceOrderAPIError`, `TestPlaceOrderCanceledContext`, `TestPlaceOrderUndecodableBody`, `TestPlaceOrderBodyWithoutSentID`, `TestPlaceOrderDeadlineWhileReadingBody` and `TestNoRetryOfPostOnReusedConnection`. |
| 4 | A developer can list orders with typed filters, get an order by id, and list its payments. | VERIFIED (regression check) | `order_list.go` and `order_payments.go` are unchanged. The `TestListOrders*` (5), `TestGetOrder*` (5) and `TestListOrderPayments*` (7) suites pass. |
| 5 | A developer with the beta scope can place an issue order and add payments to it. | VERIFIED (regression check) | `order_issue.go` is unchanged. `TestIssueOrderRequest`, `TestPlaceOrderIssueRequestShape` and the `TestAddOrderPayment*` (5) suite pass. |

**Score:** 5/5 truths verified (0 present but behaviour-unverified).

### Deferred Items

These items are not met yet, but later phases of the milestone cover them explicitly.

| # | Item | Addressed In | Evidence |
|---|------|-------------|----------|
| 1 | Live acceptance of a signed redeem order (message format, seconds in the timestamp, short IBAN form) | Phase 5 | Criterion 1: "places a signed redeem order that Monerium accepts" |
| 2 | Monerium echoes, stores and dedupes the client order id | Phase 5 | Criterion 1 now names all three checks explicitly (469cb4b): reply echoes the id, `GetOrder(id)` finds it, a second POST with the same id creates no second order |

The previous report's recommendation to put the dedupe check in the ROADMAP is done. The Phase 5 note in STATE.md now describes the timestamp the way the code builds it ("caller's seconds kept, sub-seconds dropped").

### Advisory (New Scope, Unevidenced)

None. This pass raised no new-scope blocker.

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `order_redeem.go` | RedeemOrder message and body builder, with a short form gated on `Valid()` | VERIFIED | Unchanged since `d35ca25`; 114 lines |
| `order_redeem_test.go` | Golden message and body tests | VERIFIED | The renamed case no longer claims to be a spec example; 9 message and 5 body cases pass |
| `order_cross_chain.go` | CrossChainOrder builder | VERIFIED | Unchanged |
| `order_place.go`, `request.go` | `PlaceOrder`: one send, the id on every path, an id-echo check | VERIFIED | Unchanged |
| `order_request.go`, `order.go`, `order_list.go`, `order_payments.go`, `order_issue.go`, `types.go`, `date.go` | Wire types, list/get/payments, issue order | VERIFIED | Unchanged; tests pass |
| `doc.go`, `example_orders_test.go`, `AGENTS.md` | Re-placement guidance, IBAN validation idiom | VERIFIED | Unchanged; examples pass |

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `RedeemOrder.Request` | `RedeemOrder.Message` | `Message: o.Message()` | WIRED | Asserted in every `TestRedeemOrderRequest` case |
| `RedeemOrder.messageIBAN` | `IBAN.Valid` / `IBAN.Short` | `if o.ShortIBAN && iban.Valid()` | WIRED | Valid-checksum, bad-checksum and zero-width cases |
| `CrossChainOrder.Request` | `CrossChainOrder.Message` | `Message: o.Message()` | WIRED | `TestCrossChainOrderRequest` |
| `PlaceOrder` | `POST /orders` | `c.doStatus(...)` | WIRED | `TestPlaceOrderRequestShape` |
| `PlaceOrder` | `PlaceOrderResult.ID` | `ID: req.ID` on every branch | WIRED | Success, 202, decode-error, id-mismatch, API-error and cancelled-context tests |
| `GetOrder` / `ListOrderPayments` / `AddOrderPayment` | `pathSegment` | path id | WIRED | Escape and empty-id tests |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `PlaceOrderResult.Order` | `order` | Decoded 2xx body from POST /orders, accepted only if `order.ID == req.ID` | Yes (echo-server fixture) | FLOWING |
| `ListOrders` / `GetOrder` / `ListOrderPayments` / `AddOrderPayment` | Decoded bodies | GET/POST responses | Yes | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Whole module (one full run, go1.27.4) | `go vet ./... && gofmt -l . && go test -race -count=1 ./...` | vet clean, gofmt empty, `ok` for the root package and `webhook` | PASS |
| Phase 3 test set | `go test -count=1 -v -run 'TestRedeemOrder\|TestCrossChainOrder\|TestPlaceOrder\|TestListOrders\|TestGetOrder\|TestListOrderPayments\|TestIssueOrder\|TestAddOrderPayment\|TestNoRetryOfPostOnReusedConnection\|Example.*Order\|TestIBAN' .` | 44 top-level PASS, 0 FAIL | PASS |
| Reworded criterion 1 | `go test -count=1 -v -run 'TestRedeemOrderMessage\|TestIBANShort$\|TestIBANValid' .` | All 9 `TestRedeemOrderMessage` subtests pass, including `short_IBAN_form,_checksum-valid_IBAN` and `short_IBAN_with_a_bad_checksum`; `TestIBANShort` and `TestIBANValid` pass | PASS |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exist and none are declared for this phase, so this step was SKIPPED.

### Requirements Coverage

| Requirement | Source | Description | Status | Evidence |
|-------------|--------|-------------|--------|----------|
| ORDR-01 | jobs 031, 042 | Redeem order from one value object; exact message; injected time; uppercase currency; normalized IBAN | SATISFIED | Truth 1 |
| ORDR-02 | job 032 | Cross-chain order built the same way | SATISFIED | Truth 2 |
| ORDR-03 | jobs 034, 042 | Place an order; 200 vs 202; always carries the client UUID | SATISFIED | Truth 3 |
| ORDR-04 | job 035 | List orders with typed filters; get by id | SATISFIED | Truth 4 |
| ORDR-05 | job 036 | List payments for an order | SATISFIED | Truth 4 |
| ORDR-06 | job 038 | Issue orders and `POST /orders/{id}/payments` | SATISFIED | Truth 5 |

All 6 IDs that REQUIREMENTS.md maps to Phase 3 (lines 48-53, 129-134) are accounted for, and none are orphaned.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| (phase files) | - | TBD/FIXME/XXX/TODO/HACK | none found | - |
| `order_place.go` | `newOrderID` | Unreachable `crypto/rand` error path (WR-04, open) | Info | Harmless; tracked in 03-REVIEW-DISPOSITION.md |
| `order_redeem.go` / `order_cross_chain.go` | `Message` | A zero `At` renders year 0001 (IN-01 / T-03-05, open) | Info | Low; tracked |
| `order_payments.go` | `ProcessedAt` | Strict decode (IN-03 / T-03-15, open) | Info | Low; tracked |
| `.planning/STATE.md` | frontmatter | Still says `status: planning` and `stopped_at: Phase 2 complete, ready to plan Phase 3`, which is stale | Info | Bookkeeping; update when Phase 3 is marked complete |
| `.planning/ROADMAP.md` | Progress table | Phase 3 row reads "Not started" | Info | Bookkeeping |

03-SECURITY.md has `threats_open: 0`. Its open threats (T-03-05, T-03-15) are below the blocking threshold.

### Human Verification Required

None for Phase 3. The external client-id and live-acceptance behaviour is deferred to Phase 5, whose criterion 1 now names each check.

### Gaps Summary

None. The single previous gap was a contract conflict, not a code defect. The spec's short-IBAN example uses an IBAN that fails its checksum, and the Phase 1 R-05 condition allows the short form only for a valid IBAN. The developer resolved it by rewording ROADMAP criterion 1 and renaming the misleading test case. The current code and tests meet the reworded criterion exactly: the spec's full-IBAN and whole-amount messages are reproduced byte for byte; the short form is golden-tested on a checksum-valid IBAN; and the spec IBAN visibly falls back to its full form. The phase goal is achieved. Developers get exact, deterministic signature messages for redeem and cross-chain orders. Placement sends a single POST and always returns the client id. Orders can be tracked by id. Proving that Monerium honours the client id is a Phase 5 sandbox check.

---

_Verified: 2026-12-12T16:59:04Z_
_Verifier: Claude (gsd-verifier)_
