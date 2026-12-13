---
phase: 03
review: 03-REVIEW.md
titles: json
findings:
  - id: WR-01
    severity: warning
    disposition: fixed
    title: "Short-IBAN message hides a malformed IBAN; the open STATE.md requirement \"require `Valid()` before `Short()`\" is not implemented"
  - id: WR-02
    severity: warning
    disposition: fixed
    title: "`ExampleClient_PlaceOrder` always fails IBAN validation and teaches the wrong idiom"
  - id: WR-03
    severity: warning
    disposition: fixed
    title: "`PlaceOrder` treats any 2xx body as the placed order: an empty/`null`/`{}` body gives a zero `Order` with no `DecodeError`, and a mismatched order ID is accepted silently"
  - id: WR-04
    severity: warning
    disposition: open
    title: "Impossible-state guard: `crypto/rand.Read` error path in `newOrderID`"
  - id: IN-01
    severity: info
    disposition: open
    title: "A zero `At` silently produces a year-1 timestamp in the signed message"
  - id: IN-02
    severity: info
    disposition: open
    title: "`TestPlaceOrderDeadlineWhileReadingBody` relies on a 50 ms deadline that also covers connect and response headers"
  - id: IN-03
    severity: info
    disposition: open
    title: "`PaymentMeta.ProcessedAt` decodes strictly while `OrderMeta` is lenient"
  - id: IN-04
    severity: info
    disposition: open
    title: "The `account` counterpart standard has no fields, so decoded non-IBAN bank counterparts lose their account data"
open: 5
total: 8
recorded: 2026-12-12T16:24:32.814Z
---

# Phase 03: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| WR-01 | warning | fixed | 4b77d29 (factory job 042) |
| WR-02 | warning | fixed | 4b77d29 (factory job 042) |
| WR-03 | warning | fixed | 4b77d29 (factory job 042) |
| WR-04 | warning | open | - |
| IN-01 | info | open | - |
| IN-02 | info | open | - |
| IN-03 | info | open | - |
| IN-04 | info | open | - |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
Set `deferred` by hand and put the reason in the Source cell; both are preserved. A `|` in the reason is kept as prose and escaped on the next run.
Re-running the gate keeps every row it can. A row the current review no longer reports is kept and its Source cell flagged, so a finding does not leave this record silently. ONE exception: when a finding id is REUSED by a different finding, the earlier decision cannot keep a row — the id is taken — and it is dropped. A RECORDED decision (anything but `open`) is named on the console when that happens; a row still at `open` is replaced silently, because `open` records no decision to lose.
