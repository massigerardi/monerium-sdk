---
phase: 03-orders-signature-messages
reviewed: 2026-12-12T16:23:09Z
depth: standard
files_reviewed: 24
files_reviewed_list:
  - AGENTS.md
  - date.go
  - doc.go
  - example_orders_test.go
  - files.go
  - order.go
  - order_cross_chain.go
  - order_cross_chain_test.go
  - order_issue.go
  - order_issue_test.go
  - order_list.go
  - order_list_test.go
  - order_payments.go
  - order_payments_test.go
  - order_place.go
  - order_place_decode_test.go
  - order_place_test.go
  - order_redeem.go
  - order_redeem_test.go
  - order_request.go
  - order_test.go
  - request.go
  - request_test.go
  - types.go
findings:
  critical: 0
  warning: 4
  info: 4
  total: 8
  necessity: 1
status: issues_found
---

# Phase 3: Code Review Report

**Reviewed:** 2026-12-12T16:23:09Z
**Depth:** standard
**Files Reviewed:** 24
**Status:** issues_found

## Summary

I reviewed what the Phase 3 merges (jobs 031, 032, 034, 035, 036 and 038) changed in the 24 listed files:
- the `RedeemOrder` and `CrossChainOrder` message/body builders and `IssueOrder`;
- `PlaceOrder` with its client-generated UUID and the 200/202/`DecodeError` split;
- the `doStatus` change that returns the 2xx status alongside a decode error;
- `parseDate` and the lenient `OrderMeta` decoder;
- `ListOrders`, `GetOrder`, `ListOrderPayments` and `AddOrderPayment`;
- their tests, examples, and the `doc.go` and AGENTS.md text.

I left out the job-033 hardening (`pathSegment`, the `files.go` upload cap and the `FileMeta` decoder) and the Phase 4 webhook text, except where Phase 3 code calls them.

The baseline is green. `go build`, `go vet`, `go test -race -shuffle=on -count=1 ./...`, `gofmt -l` and `golangci-lint run` all pass (0 issues), and every file is under 300 lines. The `doStatus` change is safe for its existing callers: `LinkAddress` and `RequestIBAN` pass `out == nil`, so they can never get a decode error. I checked the UUIDv4 generation (version and variant bits, formatting), the message formats, the use of `pathSegment` on every order-ID path, and the nil-`opts` handling in `ListOrders`.

There are four warnings:
- **The STATE.md IBAN concern is still open (WR-01).** The message builders never check `Valid()` before using `Short()`. With `ShortIBAN`, an IBAN containing a zero-width character produces the clean-looking message `EE12...2602`, while the body carries the corrupted IBAN.
- **The canonical `ExampleClient_PlaceOrder` cannot work (WR-02).** It calls `.Valid()` on a spaced, non-normalized IBAN, and that IBAN also fails the checksum, so the example always reaches `log.Fatal("invalid IBAN")`. It also teaches the validation idiom STATE.md warns against.
- **`PlaceOrder` trusts any 2xx body as "the placed order" (WR-03).** An empty, `null` or `{}` 200 body gives a non-nil zero `Order` with no `DecodeError`. A returned `Order.ID` that differs from the ID sent is accepted silently, and the tests encode that mismatch as the expected behavior. The SDK's whole "look it up by ID before placing again" recovery depends on that ID.
- **Necessity (WR-04).** The `crypto/rand` error path in `newOrderID` cannot occur on the Go 1.26 floor.

I reproduced WR-01, WR-02, WR-03 and IN-03 with throwaway probe tests in a scratchpad copy of the repo, which I have since deleted. No repo files were modified. Probe output is quoted in the findings.

### Examined, not counted (documented decisions)

- **No builder validation of amount, address or currency.** The user was asked this in job 031 (decision item 3), and the `PlaceOrder` godoc pushes validation to callers. Monerium compares the message with the body, so a malformed amount or address gets the order rejected; it does not misdirect funds. WR-01 is narrower: it is about the open STATE.md requirement for the short IBAN form.
- **`Order.Counterpart` reuses the request `Counterpart` type.** The job 035 spec deliberately deferred the extra fields of the response-only `account` identifier. See IN-04 for the visible effect.
- **Phase 1/2 known issue: `do` decodes an empty 2xx body into a zero value.** It is still present. WR-03 reports it only for `PlaceOrder`, whose godoc makes a specific promise about undecodable 2xx bodies.

## Narrative Findings (AI reviewer)

## Warnings

### WR-01: Short-IBAN message hides a malformed IBAN; the open STATE.md requirement "require `Valid()` before `Short()`" is not implemented

**File:** `order_redeem.go:67-79` (`Message`, `messageIBAN`), `order_redeem.go:89-100` (`Request`)
**Issue:** STATE.md (Phase 3 concern from the job 014 security review) says: "`NormalizeIBAN` does not strip zero-width characters, so `Short()` can return a clean-looking value from bad input. Message builders must require `Valid()` on the full IBAN before using `Short()`." `messageIBAN` calls `o.IBAN.Short()` with no check. Probe output for `IBAN: "EE12\u200b7310138155512606682602", ShortIBAN: true`:

```
NormalizeIBAN(...).Valid() = false
Message()                  = "Send EUR 1 to EE12...2602 at 1970-01-01T00:00:00Z"
Request(...).IBAN          = "EE12\u200b7310138155512606682602"
```

The user signs a message that shows a clean IBAN, while the body sends a different byte string. Without `ShortIBAN`, the zero-width character goes into the signed text, where the user cannot see it. Homoglyphs behave the same way: a Cyrillic `Е` survives `NormalizeIBAN` and looks identical in `Short()`. Monerium most likely rejects such an IBAN when the order is placed, so funds are probably not misdirected. But this is the money path, the requirement is recorded as "must", and nothing in code, tests or godoc closes it. `RedeemOrder` docs say only that the IBAN "is normalized". The job 031 "no validation" decision covered amount, address and currency, not this STATE.md item.
**Fix:** Keep `Message()` infallible, but never hide an invalid IBAN behind the short form, and give callers an explicit check:

```go
// messageIBAN returns the IBAN as it appears in the message: normalized, or
// its short form when ShortIBAN is true and the full IBAN is valid.
func (o RedeemOrder) messageIBAN() string {
	full := NormalizeIBAN(string(o.IBAN))
	if o.ShortIBAN && full.Valid() {
		return o.IBAN.Short()
	}
	return string(full)
}

// Validate reports whether o can be shown for signing: a valid IBAN, a
// well-formed amount and a non-zero At.
func (o RedeemOrder) Validate() error {
	if !NormalizeIBAN(string(o.IBAN)).Valid() {
		return errors.New("monerium: RedeemOrder: invalid IBAN")
	}
	if _, err := ParseAmount(string(o.Amount)); err != nil {
		return err
	}
	if o.At.IsZero() {
		return errors.New("monerium: RedeemOrder: At is not set")
	}
	return nil
}
```

Add a `TestRedeemOrderMessage` case with a zero-width IBAN and `ShortIBAN: true` that asserts the short form is not used. Then record in STATE.md that the concern is resolved.

### WR-02: `ExampleClient_PlaceOrder` always fails IBAN validation and teaches the wrong idiom

**File:** `example_orders_test.go:70-73`; also `order_place.go:56-62` (godoc "the IBAN with [IBAN.Valid]")
**Issue:** The example does this:

```go
iban := monerium.IBAN("EE12 7310 1381 5551 2606 6826 02")
if !iban.Valid() {
	log.Fatal("invalid IBAN")
}
```

It is wrong in two ways:
1. `IBAN.Valid` requires the value to be normalized already (`iban.go:50-53`: `s == string(NormalizeIBAN(s))`), so any spaced input returns false. STATE.md (HELP-02) records that callers must use `NormalizeIBAN(s).Valid()`.
2. The IBAN has a bad checksum. `iban_test.go:74` labels it "Monerium doc example, bad checksum", and its mod-97 remainder is 20.

Probe: `spaced Valid=false normalized Valid=false`. The example has no `// Output:`, so it compiles but never runs, and the suite stays green. This is the canonical copy-paste snippet for the money-moving call. As written it always exits. A developer who "fixes" it by deleting the check loses the IBAN validation entirely. A developer who keeps `IBAN(userInput).Valid()` rejects every real IBAN typed with spaces. The `PlaceOrder` godoc ("the IBAN with [IBAN.Valid]") points callers to the same raw-value call.
**Fix:**

```go
iban := monerium.NormalizeIBAN("GB82 WEST 1234 5698 7654 32") // a checksum-valid IBAN
if !iban.Valid() {
	log.Fatal("invalid IBAN")
}
```

In the `PlaceOrder` godoc and the `doc.go` orders paragraph, say "the IBAN with `NormalizeIBAN(s).Valid()`". If WR-01's `Validate` is added, point to that instead.

### WR-03: `PlaceOrder` treats any 2xx body as the placed order: an empty/`null`/`{}` body gives a zero `Order` with no `DecodeError`, and a mismatched order ID is accepted silently

**File:** `order_place.go:71-81`; tests `order_place_test.go:137-157,159-198`
**Issue:**
1. **Empty and `null` bodies.** `receive` treats `io.EOF` as success (`request.go:72-75`), and `null` decodes into a struct as a no-op. Probe results for a 200 response:

   ```
   body=""     err=<nil> order=&{ID: Kind: ... State: ...} decodeErr=<nil>
   body="null" err=<nil> order=&{ID: ...}                  decodeErr=<nil>
   body="{}"   err=<nil> order=&{ID: ...}                  decodeErr=<nil>
   ```

   The godoc promises "When the body of a 2xx other than 202 cannot be read or decoded, PlaceOrder returns ... the result's DecodeError set" and "Order is the placed order". Here a caller gets a non-nil `Order` with `ID == ""` and `State == ""`. The examples print `result.Order.ID`, so a caller that stores `result.Order.ID` (not `result.ID`) loses the only handle for later lookup.

2. **Order ID mismatch.** `PlaceOrder` never checks that the returned `Order.ID` equals the `id` it sent. The SDK's recovery story (godoc, `doc.go`, AGENTS.md, both examples) is "after a failure look the order up by `result.ID`". STATE.md notes that Monerium's handling of the client `id` is unconfirmed. If Monerium ignores or replaces the client ID, a timed-out order's `GET /orders/{result.ID}` returns 404. The caller then concludes the order was not placed and places it again: a double redeem. The 200 response is the one place where the SDK can detect this cheaply, and it does not. The tests encode the mismatch as expected behavior: `TestPlaceOrderGeneratesID` and `TestPlaceOrderStatus` send a random UUID, get back `placedOrderBody` whose ID is the fixed `placeOrderID`, and pass (`assertPlacedOrder` even asserts `order.ID == placeOrderID`).

**Fix:** Validate the decoded order before reporting it as placed, and surface a mismatch without failing the call, because the order was placed either way:

```go
case err != nil:
	return PlaceOrderResult{ID: req.ID, DecodeError: err}, nil
}
if order.ID != req.ID {
	return PlaceOrderResult{ID: req.ID, DecodeError: fmt.Errorf(
		"monerium: POST /orders: response order id %q does not match the sent id %q", order.ID, req.ID)}, nil
}
return PlaceOrderResult{ID: req.ID, Order: &order}, nil
```

An alternative is to keep `Order` and add a separate `IDMismatch` signal. Either way, change the 200 fixtures so they echo the sent ID, and add table cases for `""`, `null`, `{}` and a mismatched ID.

### WR-04: Impossible-state guard: `crypto/rand.Read` error path in `newOrderID`

**File:** `order_place.go:64-69`, `order_place.go:86-90`
**Category:** necessity
**Issue:** `newOrderID` returns `(string, error)` and `PlaceOrder` wraps and returns a `crypto/rand` failure. That state cannot occur on this module's floor. `go.mod:3` declares `go 1.26.0`, and since Go 1.24 `crypto/rand.Read` "never returns an error, and always fills b entirely ... crashes the program irrecoverably if an error is returned" (`go doc crypto/rand.Read`). The branch is untested and untestable. It adds an error path to the `PlaceOrder` contract ("returns ... `generate order ID`") that callers must reason about for nothing. The job 034 spec (requirement 5a) mandated it, but that requirement rests on pre-1.24 behavior.
**Fix:** Make `newOrderID() string`, call `_, _ = rand.Read(random[:])` with a comment citing the Go 1.24 guarantee, and drop the error branch in `PlaceOrder`. Removing it is a scope decision for a human. The code is harmless as it stands.

## Info

### IN-01: A zero `At` silently produces a year-1 timestamp in the signed message

**File:** `order_redeem.go:67-70`, `order_cross_chain.go:64-67`
**Issue:** With `At` unset, `Message()` renders `... at 0001-01-01T00:00:00Z` (probe). The user is asked to sign a message that Monerium will reject as too old. The cost is a wasted wallet prompt rather than a correctness bug. `At` is the only required field with a natural zero value that is never valid.
**Fix:** Cover it with the `Validate` method from WR-01, or document on `At` that the zero value is rejected by Monerium.

### IN-02: `TestPlaceOrderDeadlineWhileReadingBody` relies on a 50 ms deadline that also covers connect and response headers

**File:** `order_place_decode_test.go:59-78`
**Issue:** The test assumes the response headers arrive within 50 ms, so the deadline fires while the body is being read. On a loaded CI runner under `-race`, the deadline can fire earlier, during connect or before headers. In that case `doStatus` returns status 0, `PlaceOrder` returns a non-nil error, and `assertAcceptedUndecoded` fails with `t.Fatalf`. `len(reached)` can also be 0. The test is timing-dependent, so it can flake.
**Fix:** Cancel explicitly after the headers are seen. For example, have the handler signal on a channel after `Flush()`, and have the test call `cancel()` when that signal arrives, with no fixed timeout. Assert `context.Canceled` instead of `DeadlineExceeded`.

### IN-03: `PaymentMeta.ProcessedAt` decodes strictly while `OrderMeta` is lenient

**File:** `order_payments.go:83-87`
**Issue:** `ListOrderPayments` fails completely if any payment has `"processedAt": ""` or a date-only value. Probe: `parsing time "" as "2006-01-02T15:04:05Z07:00": cannot parse "" as "2006"`, and the same error for `"2024-07-12"`. The job 036 spec chose this deliberately: the spec says RFC 3339, and the endpoint is read-only. It is still inconsistent with `OrderMeta` and `FileMeta`, and one odd payment hides every other payment of the order.
**Fix:** Optional. Give `PaymentMeta` the same `UnmarshalJSON` through `parseDate` (about 10 lines), or document the strictness on `ProcessedAt`.

### IN-04: The `account` counterpart standard has no fields, so decoded non-IBAN bank counterparts lose their account data

**File:** `types.go:117-119`, `order_request.go:51-64`
**Issue:** `CounterpartStandardAccount` is exported, but `CounterpartIdentifier` has no field for an account number, sort code or BIC. A probe order with `{"standard":"scan","sortCode":"123456","accountNumber":"12345678"}` and `details.name` decodes without error to `{Standard:scan IBAN: Address: Chain:}` with empty details. A GBP payout counterpart is therefore unreadable through `GetOrder`, `ListOrders` and `ListOrderPayments`. Job 035 recorded the deferral, but the exported constant suggests the type is supported.
**Fix:** Either add the response-only fields (`AccountNumber`, `SortCode`, `BIC`, `Name`) with `omitempty`, or note on `CounterpartStandardAccount` that its identifier fields are not decoded yet.

---

_Reviewed: 2026-12-12T16:23:09Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
