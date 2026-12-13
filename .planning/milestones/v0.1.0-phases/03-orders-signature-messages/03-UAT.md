---
status: complete
phase: 03-orders-signature-messages
source: ROADMAP.md Phase 3 success criteria (built via /factory jobs 031, 032, 034, 035, 036, 038; no SUMMARY.md files; MVP user-flow framing skipped, same decision as Phases 1 and 2)
started: 2026-12-12T16:07:21Z
updated: 2026-12-12T16:19:21.413Z
---

## Current Test

[testing complete]

## Tests

### 1. Redeem order message and body
expected: One RedeemOrder value object gives both Message() and Request(). The golden test reproduces the spec's example byte for byte: "Send EUR 1.23 to EE127310138155512606682602 at 2024-07-12T12:02:49Z" (uppercase currency, normalized IBAN, injected time rendered in UTC). Evidence: TestRedeemOrderMessage, TestRedeemOrderRequest, ExampleRedeemOrder pass.
result: pass

### 2. Cross-chain order message and body
expected: One CrossChainOrder value object gives "Send <CUR> <amount> to <address> on <chain> at <time>" and the matching request body; the golden test reproduces the spec's "Send EUR 1.23 to 0x4B4c…7760 on ethereum at 2024-07-12T12:02:49Z", and unknown chains pass through. Evidence: TestCrossChainOrderMessage, TestCrossChainOrderRequest, ExampleCrossChainOrder pass.
result: pass

### 3. Place an order safely
expected: PlaceOrder always sends an ID (the caller's, or a generated UUIDv4) and returns it in PlaceOrderResult.ID even on 202 or decode failure. Pending is true for 202 (no order body); Order is set for other 2xx; DecodeError is set when a 2xx body can't be read, telling the caller to GET by ID instead of re-posting. The POST is sent exactly once, never retried. Evidence: TestPlaceOrderGeneratesID, TestPlaceOrderStatus, TestPlaceOrderUndecodableBody, TestPlaceOrderDeadlineWhileReadingBody, TestPlaceOrderRequestShape, TestPlaceOrderAPIError pass; ExampleClient_PlaceOrder compiles.
result: pass

### 4. List orders, get an order, list its payments
expected: ListOrders takes typed ListOrdersOptions filters and returns typed orders; GetOrder fetches one by ID (blank/./.. rejected, ID escaped, 404 matches ErrNotFound); ListOrderPayments returns OrderPayments{Payments, Total} with typed Payment, PaymentDirection and PaymentType. Evidence: TestListOrders*, TestGetOrder*, TestListOrderPayments* pass; ExampleClient_ListOrders, ExampleClient_GetOrder, ExampleClient_ListOrderPayments compile.
result: pass

### 5. Issue orders and adding payments
expected: IssueOrder builds an unsigned kind:"issue" body (no message or signature keys, payer IBAN normalized) placed through PlaceOrder; AddOrderPayment sends POST /orders/{id}/payments once and returns the updated Order; a 400 matches ErrValidation, a missing beta scope comes back as an *APIError with status 403. Evidence: TestIssueOrderRequest, TestPlaceOrderIssueRequestShape, TestAddOrderPayment* pass; ExampleClient_AddOrderPayment compiles.
result: pass

## Summary

total: 5
passed: 5
issues: 0
pending: 0
skipped: 0
blocked: 0

## Gaps
