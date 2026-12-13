---
phase: "03"
slug: "orders-signature-messages"
status: verified
# threats_open = count of OPEN threats at or above workflow.security_block_on severity (the blocking gate)
threats_open: 0
asvs_level: 1
created: "2026-12-12"
---

# Phase 03 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.
> Register built retroactively (STRIDE from implementation): Phase 3 was built by factory jobs 031, 032, 034, 035, 036 and 038 with no PLAN.md threat model. Audited at HEAD 1994145 (only Phase 4 commits after the review snapshot; no Phase 3 file changed).

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| Caller → order builders | `RedeemOrder`, `CrossChainOrder`, `IssueOrder` fields become both the signed text and the POST body | Amount, IBAN, wallet addresses, chains, names, `At` (high) |
| Builder message → user's wallet → caller | The user signs `Message()`; the signature returns through the caller into `Request(signature)` | Signed permission to burn and pay out (high) |
| SDK → Monerium `POST /orders`, `POST /orders/{id}/payments` | Money-moving POSTs with a bearer token, sent once | Order body, client order ID, signature, payer IBAN (high) |
| Monerium response → `PlaceOrderResult` / `Order` / `Payment` | 200 / 202 / undecodable 2xx / non-2xx decides whether the caller places again | Order ID, state, meta timestamps (high) |
| Caller IDs and filters → request path and query | Order IDs in `/orders/{id}[/payments]`; `ListOrders` filters in the query | Path segments, query values (medium) |

---

## Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation | Status |
|-----------|----------|-----------|----------|-------------|------------|--------|
| T-03-01 | T | Signed message and POST body drift apart | high | mitigate | One value builds both (`Message: o.Message()` in order_redeem.go, order_cross_chain.go); IBAN normalized in both; tests assert message == body message plus full JSON | closed |
| T-03-02 | S/T | `ShortIBAN` uses `Short()` without `Valid()`: a zero-width/homoglyph IBAN shows clean in the signed text while the body carries the malformed IBAN (review WR-01; STATE.md "must"; condition of R-05/T-01-29) | medium | mitigate | `messageIBAN` uses the short form only when `NormalizeIBAN(iban).Valid()` holds, otherwise the full normalized IBAN; zero-width and bad-checksum test cases (4b77d29) | closed |
| T-03-03 | T | Amount, address, currency, IBAN go into signed text with no SDK validation | medium | transfer (caller) | Documented in builder and `PlaceOrder` godoc and doc.go ("The builders validate nothing…"); job 031 human sign-off; Monerium compares message with body | closed |
| T-03-04 | T | Example teaches a non-working validation idiom (`IBAN(spaced).Valid()` on a bad-checksum IBAN) so it always hits `log.Fatal` (WR-02) | low | mitigate | `ExampleClient_PlaceOrder` and the godoc validate with `NormalizeIBAN(s).Valid()` on a checksum-valid IBAN (4b77d29) | closed |
| T-03-05 | T | Zero `At` renders `0001-01-01T00:00:00Z` in the signed message (IN-01) | low | mitigate | None yet: no `IsZero` guard or doc warning | open — below high threshold (non-blocking) |
| T-03-06 | S/R | Signed message is a bearer permission: no nonce or order binding, valid until a far-future `At` | low | transfer (Monerium protocol) | Documented in builder godoc; builders never read the clock | closed |
| T-03-07 | T/R | SDK retries or replays `POST /orders` or `POST /orders/{id}/payments` | high | mitigate | Single `httpClient.Do` in `send` (request.go), no loop; no Idempotency-Key; request-count tests (`TestPlaceOrderAPIError`, `TestPlaceOrderUndecodableBody`, `TestAddOrderPaymentErrors`, retry_test.go) | closed |
| T-03-08 | R/T | Ambiguous `PlaceOrder` outcome read as failure, caller places again | high | mitigate | ID set before send and returned on every branch; 202 → `Pending`, undecodable 2xx → `DecodeError`, both nil error; lenient meta; recovery documented; 7 tests | closed |
| T-03-09 | S/T | `PlaceOrder` trusts any 2xx body (`""`, `null`, `{}` → zero `Order`, no `DecodeError`); echoed `Order.ID` not compared with the sent ID (WR-03; extends T-02-17) | medium | mitigate | A 2xx (non-202) whose order ID differs from the sent ID (incl. `""`, `null`, `{}`) sets `DecodeError`, `Order` nil, nil error; fixtures echo the sent ID; `TestPlaceOrderBodyWithoutSentID` (4b77d29) | closed |
| T-03-10 | R/T | Recovery by ID can wrongly report "not placed" (404 if Monerium doesn't key by client ID, or POST still processing); re-placement sends a fresh UUID, defeating any dedupe | medium | transfer (Monerium ID handling) + mitigate (guidance) | Godoc, doc.go and examples: re-place with the request ID set to `result.ID`; a 404 soon after a timeout is inconclusive. Monerium honouring the client ID remains a Phase 5 sandbox check (transfer) (4b77d29). Confirmed by the live sandbox run at c3830a5 (05-UAT test 2): the client ID is echoed, `GetOrder(id)` finds it, and a same-ID re-POST is refused | closed |
| T-03-11 | T/R | Double mint via repeated `AddOrderPayment` | high | mitigate + transfer | Sent once; Monerium allows one payment per order and answers a repeat with 400 (`ErrValidation`), documented and tested | closed |
| T-03-12 | T/S | Order IDs in paths retarget GET or money-moving POST | high | mitigate | `pathSegment` (request.go) in `GetOrder`, `ListOrderPayments`, `AddOrderPayment`; escape and empty/`.`/`..` tests | closed |
| T-03-13 | T | `ListOrders` filters inject query parameters | medium | mitigate | `url.Values.Set`; `TestListOrdersFiltered` | closed |
| T-03-14 | S | Generated order IDs predictable or colliding | medium | mitigate | `crypto/rand` UUIDv4 with version/variant bits; no `math/rand`; `TestPlaceOrderGeneratesID` | closed |
| T-03-15 | D | Strict `PaymentMeta.ProcessedAt` decode fails all of `ListOrderPayments` on one odd value (IN-03) | low | accept | Reason in job 036 spec; no Accepted Risks Log entry yet | open — below high threshold (non-blocking) |
| T-03-16 | I | Order PII, signed message or signature leak via SDK errors or logs | low | mitigate | SDK writes no logs; errors carry only method and path | closed |

*Status: open · closed · open — below high threshold (non-blocking)*
*Severity: critical > high > medium > low — only open threats at or above workflow.security_block_on count toward threats_open*
*Disposition: mitigate (implementation required) · accept (documented risk) · transfer (third-party)*

**Auditor notes**
- **Double payout:** SDK retry is ruled out (T-03-07) and ambiguous outcomes always return the sent ID (T-03-08). The residual risk is T-03-10, which depends on Monerium's handling of the client ID. Raise it to high (blocking) if blinx re-places automatically after a 404, or if the Phase 5 sandbox check shows Monerium does not key orders by the client ID. The T-03-09 ID-echo check is the cheapest early warning.
- **Double mint:** closed (T-03-11), but "one payment per order" is from the spec, not yet sandbox-confirmed, and the `AddOrderPayment` godoc does not say an error can still mean the payment was added.
- **Phase 1 R-05 / T-01-29** was accepted on condition that Phase 3 builders require `Valid()` before `Short()`. Met by job 042 (T-03-02 closed).
- **T-01-37** ("validate before Phase 3 signing") is met only through the caller transfer in T-03-03.
- **T-01-33** (2xx bodies decoded with no size cap) is unchanged and now also covers the five order calls.

---

## Accepted Risks Log

No accepted risks.

*Accepted risks do not resurface in future audit runs.*

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-12-12 | 16 | 10 | 6 (all below high; non-blocking) | gsd-security-auditor (retroactive STRIDE, ASVS L1) |
| 2026-12-12 | 16 | 14 | 2 (T-03-05, T-03-15; low, non-blocking) | factory job 042 (4b77d29), reviewed by reviewer-security |

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed
- [x] `status: verified` set in frontmatter

**Approval:** verified 2026-12-12 (auditor verdict SECURED; T-03-02/04/09/10 closed by job 042; 2 low non-blocking threats open)
