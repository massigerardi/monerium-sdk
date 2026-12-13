---
phase: 04
review: 04-REVIEW.md
titles: json
findings:
  - id: WR-01
    severity: warning
    disposition: fixed
    title: "`Mark` runs on the request context, so a delivery that Monerium abandons mid-`handle` is never marked and `handle` runs again"
  - id: WR-02
    severity: warning
    disposition: fixed
    title: "Numeric format verbs print the HMAC key and the subscription secret, and the test meant to catch it can never fail (T-04-29)"
  - id: IN-01
    severity: info
    disposition: open
    title: "`Sign` with the zero `time.Time` or a pre-1970 time makes a delivery that `Handler` rejects, despite the doc's promise"
  - id: IN-02
    severity: info
    disposition: open
    title: "`Event.Data` doc says nil when there is no data, but `\"data\": null` gives the bytes `null`"
  - id: IN-03
    severity: info
    disposition: open
    title: "There is no exported constant for `subscription.created`, so callers who write their own handler must hard-code it"
  - id: IN-04
    severity: info
    disposition: open
    title: "The manual-handler docs call `webhook-id` \"the key to dedup on\" without the all-digit timestamp caveat (T-04-09)"
  - id: IN-05
    severity: info
    disposition: open
    title: "The `whsec_` prefix and `[REDACTED]` constants are defined twice, so they can drift"
  - id: IN-06
    severity: info
    disposition: open
    title: "Authentic but unprocessable deliveries are answered 400 or 500 for good, which can get the whole subscription deactivated"
open: 6
total: 8
recorded: 2026-12-13T07:59:49.783Z
---

# Phase 04: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| WR-01 | warning | fixed | b40ac51 (factory job 049) |
| WR-02 | warning | fixed | b40ac51 (factory job 049) |
| IN-01 | info | open | - |
| IN-02 | info | open | - |
| IN-03 | info | open | - |
| IN-04 | info | open | - |
| IN-05 | info | open | - |
| IN-06 | info | open | - |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
Set `deferred` by hand and put the reason in the Source cell; both are preserved. A `|` in the reason is kept as prose and escaped on the next run.
Re-running the gate keeps every row it can. A row the current review no longer reports is kept and its Source cell flagged, so a finding does not leave this record silently. ONE exception: when a finding id is REUSED by a different finding, the earlier decision cannot keep a row — the id is taken — and it is dropped. A RECORDED decision (anything but `open`) is named on the console when that happens; a row still at `open` is replaced silently, because `open` records no decision to lose.
