---
phase: 02
review: 02-REVIEW.md
titles: json
findings:
  - id: WR-01
    severity: warning
    disposition: fixed
    title: "Dot-segment IDs (`.`/`..`) bypass the ID guards and retarget requests"
  - id: WR-02
    severity: warning
    disposition: fixed
    title: "`FileMeta` timestamps reject the schema's `format: date`, so a successful upload is reported as failed"
  - id: WR-03
    severity: warning
    disposition: fixed
    title: "The Sumsub token leaks through `encoding/json`, despite the \"never printed or logged\" promise"
  - id: IN-01
    severity: info
    disposition: open
    title: "`ListPendingSignatures` doc contradicts itself on nil options"
  - id: IN-02
    severity: info
    disposition: fixed
    title: "`ShareProfileKYC` uses a caller value as a JSON key, so a zero `Kind` sends a malformed body"
  - id: IN-03
    severity: info
    disposition: fixed
    title: "`UploadFile` buffers an unbounded reader"
  - id: IN-04
    severity: info
    disposition: fixed
    title: "`parseDecimals` accepts negative and signed values"
  - id: IN-05
    severity: info
    disposition: open
    title: "Duplicated path and query helpers"
open: 2
total: 8
recorded: 2026-12-12T14:48:43.008Z
---

# Phase 02: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| WR-01 | warning | fixed | 3e0cd0f (factory job 033) |
| WR-02 | warning | fixed | 3e0cd0f (factory job 033) |
| WR-03 | warning | fixed | 3e0cd0f (factory job 033) |
| IN-01 | info | open | - |
| IN-02 | info | fixed | 3e0cd0f (factory job 033) |
| IN-03 | info | fixed | 3e0cd0f (factory job 033) |
| IN-04 | info | fixed | 3e0cd0f (factory job 033) |
| IN-05 | info | open | path half fixed by 3e0cd0f (`pathSegment`); query helpers still duplicated |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
Set `deferred` by hand and put the reason in the Source cell; both are preserved. A `|` in the reason is kept as prose and escaped on the next run.
Re-running the gate keeps every row it can. A row the current review no longer reports is kept and its Source cell flagged, so a finding does not leave this record silently. ONE exception: when a finding id is REUSED by a different finding, the earlier decision cannot keep a row — the id is taken — and it is dropped. A RECORDED decision (anything but `open`) is named on the console when that happens; a row still at `open` is replaced silently, because `open` records no decision to lose.
