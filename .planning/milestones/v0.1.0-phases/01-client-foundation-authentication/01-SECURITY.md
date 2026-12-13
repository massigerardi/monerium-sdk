---
phase: "01"
slug: "client-foundation-authentication"
status: verified
# threats_open = count of OPEN threats at or above workflow.security_block_on severity (the blocking gate)
threats_open: 0
asvs_level: 1
created: "2026-12-12"
---

# Phase 01 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.
> Register built retroactively (STRIDE from implementation): Phase 1 was built by factory jobs 001–016 with no PLAN.md threat model.

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| Caller ↔ SDK | Go code constructing clients, formatting/logging SDK values | Client secret, tokens, PKCE verifier (high) |
| SDK ↔ Monerium API / `/auth/token` | HTTPS calls to sandbox/production | Bearer tokens, client credentials, auth codes, money data (high) |
| SDK ↔ caller-supplied `http.Client` / `TokenSource` / `RefreshFunc` | Caller code that sees requests, tokens and errors | Token form bodies, refreshed tokens (high) |
| CI ↔ GitHub | Actions workflow on push/PR | `GITHUB_TOKEN` (read-only), source (low) |

---

## Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation | Status |
|-----------|----------|-----------|----------|-------------|------------|--------|
| T-01-01 | I | Credentials formatting/logging | high | mitigate | redact.go String/GoString/LogValue; redact_test.go | closed |
| T-01-02 | I | Client formatting (%+v/%#v) | high | mitigate | client.go holds no secret/token field; auth_test.go, tokensource_test.go, user_test.go | closed |
| T-01-03 | I | client_secret echoed in /auth/token errors | high | mitigate | redactingTokenSource (auth.go, redact.go); redact_test.go | closed |
| T-01-04 | I | Token form rebuilt from RetrieveError.Response.Request | high | mitigate | withoutRequestBody (redact.go) on all three token paths | closed |
| T-01-05 | I | Auth code / PKCE verifier echoed in Exchange errors | high | mitigate | exchange.go scrub; exchange_test.go | closed |
| T-01-06 | I | Refresh token echoed in refresh errors | high | mitigate | user.go sanitizes with latest refresh token; user_errors_test.go | closed |
| T-01-07 | I | Bearer/credentials/code leaked to another host on redirect | high | mitigate | same-origin redirect policy (auth.go) wired into all 5 HTTP paths; redirect tests | closed |
| T-01-08 | S/I | Credentials sent to attacker-chosen or cleartext token URL | high | mitigate | token URL only from validated environment (environment.go: https except loopback, no userinfo/query/fragment) | closed |
| T-01-09 | T/S | Path concatenation changes request host | high | mitigate | request.go requires leading '/'; Phase 2 must url.PathEscape ids (STATE.md) | closed |
| T-01-10 | E | Partner token used on user requests / sent to /auth/token | high | mitigate | ForUser builds on baseHTTPClient (user.go, client.go); tests | closed |
| T-01-11 | T/R | Automatic retry of money-moving POST or token request | high | mitigate | request.go sends once; no retry loop; retry_test.go | closed |
| T-01-12 | S | Login CSRF / code interception in auth-code flow | high | mitigate + transfer | crypto/rand state, PKCE S256 (authcode.go); state check documented as caller's job | closed |
| T-01-13 | I | PKCE verifier printed/logged | medium | mitigate | AuthCodeRequest redaction (redact.go); authcode_test.go | closed |
| T-01-14 | I | Query/redirect Location leaked via *url.Error | medium | mitigate | request.go URL scrubbing; errors.go keeps path only; errors_test.go | closed |
| T-01-15 | T | Log/ANSI injection via server text in Error() | low | mitigate | control characters replaced in errors.go; redact_test.go | closed |
| T-01-16 | T | Header injection via WithUserAgent | medium | mitigate | options.go validation; options_test.go | closed |
| T-01-17 | D | Memory exhaustion from oversized error body | medium | mitigate | 64 KiB LimitReader + 512-byte excerpt (errors.go); errors_test.go | closed |
| T-01-18 | D | Nil-pointer panic on response without Request (CR-01) | high | mitigate | factory job 016 (e2eff1f): request.go passes sent req; errors.go guards; errors_test.go | closed |
| T-01-19 | D | Token source captures request ctx | low | mitigate | context.Background() in auth.go/user.go; auth_test.go | closed |
| T-01-20 | I | Secrets echoed in validation errors | medium | mitigate | fixed error strings (auth.go, environment.go); auth_test.go | closed |
| T-01-21 | T | Silent sandbox/production chain rewriting | medium | mitigate | chain helpers never called by SDK code | closed |
| T-01-22 | T | Money precision loss via floats | medium | mitigate | type Amount string; no float/json.Number; exponent DoS blocked (amount.go) | closed |
| T-01-23 | I | *oauth2.Token prints tokens with %v | medium | accept | godoc warnings; see R-01 | closed |
| T-01-24 | T | CI actions pinned by tag, not SHA | medium | accept | see R-02 (QUAL-04) | closed |
| T-01-25 | I | checkout persists read-only GITHUB_TOKEN | low | accept | see R-02 (QUAL-04) | closed |
| T-01-26 | E | Fork PR privilege escalation in CI | high | mitigate | pull_request (not _target), contents: read, no secrets, tests under unshare --net (ci.yml) | closed |
| T-01-27 | T | Vulnerable dependency, no govulncheck yet | low | accept | single pinned dependency + go.sum; see R-03 | closed |
| T-01-28 | D | Unbounded RetryAfter | low | accept | SDK never sleeps on it; see R-04 | closed |
| T-01-29 | T | Zero-width chars in IBAN make Short() differ | low | accept | Valid() rejects; see R-05 (Phase 3) | closed |
| T-01-30 | D | 401 invalid_client on refresh reported as ErrReauthorizationRequired (WR-02) | low | accept | see R-06 | closed |
| T-01-31 | D/I | RefreshFunc runs under lock with no deadline; error wrapped as-is | medium | transfer | godoc follow-up in STATE.md not yet written (user.go) | open — below high threshold (non-blocking) |
| T-01-32 | T | RefreshFunc receives SDK's cached token pointer (WR-04) | medium | mitigate | pass a copy at user.go:114 | open — below high threshold (non-blocking) |
| T-01-33 | D | 2xx bodies decoded without size limit | low | accept | request.go has no LimitReader on success path; needs recorded acceptance or cap | open — below high threshold (non-blocking) |
| T-01-34 | I | Redaction misses JSON-escaped secrets (IN-06); bearer echoed in API error bodies | low | mitigate | redact.go handles raw + query-escaped only; doc.go claim too strong | open — below high threshold (non-blocking) |
| T-01-35 | I | Caller transport sees token form bodies; WithTokenSource error bodies unredacted | low | transfer | document in WithTokenSource / doc.go | open — below high threshold (non-blocking) |
| T-01-36 | I | Default client shares http.DefaultTransport (IN-03) | low | mitigate | clone transport at client.go:81 | open — below high threshold (non-blocking) |
| T-01-37 | T | AmountFromRat allows negatives, panics on nil (WR-07) | low | mitigate | validate before Phase 3 signing | open — below high threshold (non-blocking) |
| T-01-38 | D | CI job has no timeout-minutes (WR-06) | low | mitigate | add timeout-minutes to ci.yml | closed — job 050 (2290c6c) set `timeout-minutes: 15` on every CI job |

*Status: open · closed · open — below high threshold (non-blocking)*
*Severity: critical > high > medium > low — only open threats at or above workflow.security_block_on count toward threats_open*
*Disposition: mitigate (implementation required) · accept (documented risk) · transfer (third-party)*

---

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
|---------|------------|-----------|-------------|------|
| R-01 | T-01-23 | `*oauth2.Token` is the oauth2 library type; godoc warns callers; revisit before tagging v0.1.0 | Recorded in STATE.md (session decision) | 2026-12-12 |
| R-02 | T-01-24, T-01-25 | CI hardening (SHA pins, `persist-credentials: false`) deferred to QUAL-04 | Recorded in STATE.md (session decision) | 2026-12-12 |
| R-03 | T-01-27 | govulncheck planned under QUAL-04; single pinned dependency meanwhile | Accepted by user (deferred to Phase 5 / QUAL-04) | 2026-12-12 |
| R-04 | T-01-28 | `RetryAfter` is informational; SDK never sleeps on it; cap considered for v2 | Recorded in STATE.md (session decision) | 2026-12-12 |
| R-05 | T-01-29 | Phase 3 signature builders must require `Valid()` before `Short()` | Recorded in STATE.md (session decision) | 2026-12-12 |
| R-06 | T-01-30 | Refresh 400/401 mapped to `ErrReauthorizationRequired` (AUTH-04 decision); revisit after Phase 5 sandbox check | Recorded in STATE.md (session decision) | 2026-12-12 |

*Accepted risks do not resurface in future audit runs.*

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-12-12 | 38 | 30 | 8 (all below high; non-blocking) | gsd-security-auditor (retroactive STRIDE, ASVS L1) |

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed
- [x] `status: verified` set in frontmatter

**Approval:** verified 2026-12-12 (auditor verdict SECURED; R-03 accepted by user 2026-12-12, govulncheck deferred to Phase 5 / QUAL-04)
