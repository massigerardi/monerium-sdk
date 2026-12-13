---
phase: 01
review: 01-REVIEW.md
titles: json
findings:
  - id: CR-01
    severity: critical
    disposition: fixed
    title: "Nil-pointer panic when a non-2xx response has no `Request`"
  - id: WR-01
    severity: warning
    disposition: open
    title: "A JSON error body that is not in Monerium's shape is discarded"
  - id: WR-02
    severity: warning
    disposition: open
    title: "Refresh failures with 400 or 401 are all reported as `ErrReauthorizationRequired`"
  - id: WR-03
    severity: warning
    disposition: open
    title: "A token endpoint that answers 2xx with an OAuth error yields an `*APIError` with `StatusCode` 200"
  - id: WR-04
    severity: warning
    disposition: open
    title: "`RefreshFunc` receives the SDK's cached token pointer, so caller changes corrupt the client"
  - id: WR-05
    severity: warning
    disposition: fixed
    title: "`do` fails on a 2xx response with an empty body when `out` is non-nil"
  - id: WR-06
    severity: warning
    disposition: fixed
    title: "CI job has no `timeout-minutes`"
  - id: WR-07
    severity: warning
    disposition: open
    title: "`AmountFromRat` returns amounts that the SDK's own validator rejects, and panics on nil"
  - id: IN-01
    severity: info
    disposition: open
    title: "Unreachable error branches in `Exchange` and `Amount.Rat`"
  - id: IN-02
    severity: info
    disposition: open
    title: "The zero-value `Client` panics on use"
  - id: IN-03
    severity: info
    disposition: open
    title: "The default client shares `http.DefaultTransport`, contrary to the docs"
  - id: IN-04
    severity: info
    disposition: open
    title: "The capture-server channel holds one request, so a regression hangs instead of failing"
  - id: IN-05
    severity: info
    disposition: open
    title: "`WithCredentials` checks the trimmed values but stores the untrimmed ones"
  - id: IN-06
    severity: info
    disposition: open
    title: "Secret redaction misses the JSON-escaped form"
open: 12
total: 14
recorded: 2026-12-12T10:06:37.016Z
---

# Phase 01: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| CR-01 | critical | fixed | factory job 016 (merge e2eff1f) |
| WR-01 | warning | open | - |
| WR-02 | warning | open | - |
| WR-03 | warning | open | - |
| WR-04 | warning | open | - |
| WR-05 | warning | fixed | factory job 016 (merge e2eff1f) |
| WR-06 | warning | fixed | factory job 050 (merge 2290c6c): `timeout-minutes: 15` on test, lint and vuln |
| WR-07 | warning | open | - |
| IN-01 | info | open | - |
| IN-02 | info | open | - |
| IN-03 | info | open | - |
| IN-04 | info | open | - |
| IN-05 | info | open | - |
| IN-06 | info | open | - |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
Set `deferred` by hand and put the reason in the Source cell; both are preserved. A `|` in the reason is kept as prose and escaped on the next run.
Re-running the gate keeps every row it can. A row the current review no longer reports is kept and its Source cell flagged, so a finding does not leave this record silently. ONE exception: when a finding id is REUSED by a different finding, the earlier decision cannot keep a row — the id is taken — and it is dropped. A RECORDED decision (anything but `open`) is named on the console when that happens; a row still at `open` is replaced silently, because `open` records no decision to lose.
