# Project Retrospective

*A living document updated after each milestone. Lessons feed forward into future planning.*

## Milestone: v0.1.0 — Monerium v2 SDK

**Completed:** 2026-12-13 (tagged releases retracted until production-tested)
**Phases:** 5 | **Plans:** 0 (built as 51 factory jobs) | **Sessions:** not tracked

### What Was Built
- Client foundation: required environment, partner and per-user OAuth2, typed `*APIError`, `Amount` and open enums, no POST retries
- Profiles, addresses, IBANs, balances, tokens and pending signatures with typed outcomes
- Orders: message builders whose signed text equals the body, and `PlaceOrder` with a client id returned on every path
- Webhooks: constant-time Standard Webhooks verification, typed events and a drop-in `http.Handler`
- A live sandbox suite (6/6), the `moneriumtest` fake server, runnable examples and CI on Go 1.26/1.27

### What Worked
- The factory loop (spec → build → four review lenses → approver) caught real problems before merge, such as secret leaks through fmt verbs (job 049) and an unsafe example retry (job 050).
- Retroactive phase close-out (UAT from ROADMAP criteria, STRIDE audit, code review with a disposition ledger, verifier) gave factory-built phases the same evidence trail as planned ones.
- The opt-in sandbox suite in a nested module kept go-ethereum out of the SDK's go.mod while still signing real orders.
- A temporary read-only diagnostic test pinned down three sandbox mismatches in one run before any fix was written.

### What Was Inefficient
- The first tag was published before production use, which led to a retraction, a deleted GitHub release, a deleted and re-pushed tag, and a hardening job. Public module versions are permanent once fetched.
- Sandbox behaviour the docs don't describe (a 400 instead of 304 for a repeat IBAN request, an address filter that returns nothing, duplicate detection by signed message) surfaced only at the end. Fixing it made the reports of phases 1–4 stale, so they had to be verified again.
- A UAT result was once recorded as passing ahead of its evidence (CI before any push) and had to be corrected.

### Patterns Established
- Factory-built phases close with UAT → SECURITY → REVIEW plus DISPOSITION → VERIFICATION → transition, and a hardening job when review finds real issues.
- Owner decisions that deviate from a phase goal are recorded as `overrides:` entries in VERIFICATION.md, not only in prose.
- Sandbox credentials live in a gitignored `integration/.env.sandbox`, loaded with `source integration/sandbox-env.sh`; values are never printed.
- Every later go.mod keeps `retract [v0.1.0, v0.1.1]`.

### Key Lessons
1. Run the live sandbox suite early, at the end of the first endpoint phase, not only in the release phase. Undocumented API behaviour should drive the design, not patch it afterwards.
2. Don't tag a public Go module before production use; the proxy and checksum DB keep it forever, and retraction is the only way to withdraw it.
3. Treat Monerium's error message text as an API contract only where it must be, document the dependency, and keep every other non-2xx as an error.
4. Record a UAT result only once its evidence exists.

### Cost Observations
- Model mix: not tracked
- Sessions: not tracked
- Notable: re-verifying four phases in parallel after late fixes cost about four verifier runs, and turned a stale-report override into a fully verified close.

---

## Cross-Milestone Trends

### Process Evolution

| Milestone | Sessions | Phases | Key Change |
|-----------|----------|--------|------------|
| v0.1.0 | n/a | 5 | GSD for planning, `/factory` for building; retroactive phase close-out for factory-built phases |

### Cumulative Quality

| Milestone | Tests | Coverage | Zero-Dep Additions |
|-----------|-------|----------|-------------------|
| v0.1.0 | about 412 top-level tests in the root module, plus the 6-test sandbox suite | not measured | 1 dependency (`golang.org/x/oauth2`); go-ethereum only in `integration/` |

### Top Lessons (Verified Across Milestones)

1. (Needs a second milestone to confirm.)
