---
phase: 05
review: 05-REVIEW.md
titles: json
findings:
  - id: CR-01
    severity: critical
    disposition: fixed
    title: "The v0.1.1 tag was deleted from origin, so the retraction is invisible to direct-mode consumers"
  - id: WR-01
    severity: warning
    disposition: fixed
    title: "The README install command fails now that every published version is retracted"
  - id: WR-02
    severity: warning
    disposition: fixed
    title: "RELEASING.md does not cover the retraction, and its v0.1.0 examples are now wrong"
  - id: WR-03
    severity: warning
    disposition: fixed
    title: "No CI job sets `timeout-minutes`"
  - id: WR-04
    severity: warning
    disposition: fixed
    title: "redeem-order treats every PlaceOrder failure as ambiguous, and gives no way to re-place with the same ID"
  - id: WR-05
    severity: warning
    disposition: fixed
    title: "TestRedeemOrder's count-delta check is flaky across runs, and the second POST is never asserted"
  - id: IN-01
    severity: info
    disposition: open
    title: "`Server.Respond` accepts invalid status codes, and they fail later at request time"
  - id: IN-02
    severity: info
    disposition: open
    title: "Impossible-state guard: the `notFound` marshal error"
  - id: IN-03
    severity: info
    disposition: open
    title: "`linkedWallet` does not check that the address is linked on `MONERIUM_CHAIN`"
  - id: IN-04
    severity: info
    disposition: open
    title: "webhook-receiver sets only `ReadHeaderTimeout`"
  - id: IN-05
    severity: info
    disposition: open
    title: "The example tests import `golang.org/x/oauth2`, which AGENTS.md says examples do not"
  - id: IN-06
    severity: info
    disposition: open
    title: "redeem-order accepts a zero amount"
  - id: IN-07
    severity: info
    disposition: open
    title: "The sandbox suite never runs in CI"
open: 7
total: 13
recorded: 2026-12-13T09:24:18.890Z
---

# Phase 05: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| CR-01 | critical | fixed | v0.1.1 tag re-pushed to origin (same commit 23d5764), owner decision 2026-12-13 |
| WR-01 | warning | fixed | 2290c6c (factory job 050) |
| WR-02 | warning | fixed | 2290c6c (factory job 050) |
| WR-03 | warning | fixed | 2290c6c (factory job 050) |
| WR-04 | warning | fixed | 2290c6c (factory job 050) |
| WR-05 | warning | fixed | 2290c6c (factory job 050) |
| IN-01 | info | open | - |
| IN-02 | info | open | - |
| IN-03 | info | open | - |
| IN-04 | info | open | - |
| IN-05 | info | open | - |
| IN-06 | info | open | - |
| IN-07 | info | open | - |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
Set `deferred` by hand and put the reason in the Source cell; both are preserved. A `|` in the reason is kept as prose and escaped on the next run.
Re-running the gate keeps every row it can. A row the current review no longer reports is kept and its Source cell flagged, so a finding does not leave this record silently. ONE exception: when a finding id is REUSED by a different finding, the earlier decision cannot keep a row — the id is taken — and it is dropped. A RECORDED decision (anything but `open`) is named on the console when that happens; a row still at `open` is replaced silently, because `open` records no decision to lose.
