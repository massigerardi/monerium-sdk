---
phase: "02"
slug: "profiles-addresses-ibans"
status: verified
# threats_open = count of OPEN threats at or above workflow.security_block_on severity (the blocking gate)
threats_open: 0
asvs_level: 1
created: "2026-12-12"
---

# Phase 02 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.
> Register built retroactively (STRIDE from implementation): Phase 2 was built by factory jobs 017–030 with no PLAN.md threat model. Scope: `4c4f3cc..HEAD`, excluding job 031's `order_*` files (Phase 3).

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| Caller → SDK | IDs, request structs, `io.Reader` uploads, Sumsub token passed to SDK methods | Profile/address/IBAN IDs, KYC details, Sumsub token (high) |
| SDK → Monerium API | Bearer-authenticated path, query and body | Bearer token, KYC data, wallet signatures (high) |
| Monerium response → SDK → caller | Typed decode of responses, `*APIError` on non-2xx | Profile/IBAN/balance data, echoed error text (medium) |
| Caller-supplied IDs/readers → request path/body | Values placed in URL segments, query params, multipart parts | Path segments, file names, file bytes (medium) |

---

## Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation | Status |
|-----------|----------|-----------|----------|-------------|------------|--------|
| T-02-01 | T/S | ID-in-path and filter values (`/ ? # % &`) | high | mitigate | `url.PathEscape` at all 10 ID-in-path methods; `url.Values` for queries; leading-`/` guard (request.go); `*EscapesID`/`*EscapesPath` tests. Meets the T-01-09 hand-off | closed |
| T-02-02 | T | Dot-segment IDs `.`/`..` reach another endpoint or climb above the base-URL prefix (review WR-01) | medium | mitigate | `pathSegment` (request.go) rejects blank, `.` and `..` before any request and escapes the rest; used by every ID-in-path method; request_path_test.go (3e0cd0f) | closed |
| T-02-03 | S/T | Blank ID collapses onto the collection endpoint | medium | mitigate | `TrimSpace` guards in every ID method and `ibanPath`; tests assert 0 requests | closed |
| T-02-04 | I | Sumsub token printed via `fmt` or `slog` | high | mitigate | `String`/`GoString`/`LogValue` (redact.go); redact_test.go text and JSON slog handlers | closed |
| T-02-05 | I | Sumsub token serialized by `encoding/json`-based loggers (review WR-03) | medium | mitigate | `json:"-"` on `ShareProfileKYCRequest.Token` (wire body built from an internal type), also on `Credentials.ClientSecret` and `AuthCodeRequest.Verifier`; marshal tests in redact_test.go (3e0cd0f) | closed |
| T-02-06 | I | Token or KYC details echoed in SDK-built errors | medium | mitigate | Fixed guard strings; encode/transport errors carry only method and escaped path (request.go) | closed |
| T-02-07 | I | Server-echoed Sumsub token or KYC value in `*APIError` text (extends T-01-34) | low | mitigate | None yet: `redactSecrets` covers token-endpoint paths only | open — below high threshold (non-blocking) |
| T-02-08 | D | `UploadFile` buffers an unbounded reader (review IN-03) | low | mitigate | `UploadFile` reads through `io.LimitReader`, rejects files over 16 MiB before any request (3e0cd0f) | closed |
| T-02-09 | T | Multipart part-header injection via file name | medium | mitigate | `multipart.CreateFormFile` escapes `"`, `\`, CR/LF on go1.26.0 (probe confirmed); blank-name guard | closed |
| T-02-10 | T/R | Retry/replay duplicates a non-idempotent call | high | mitigate | All 21 Phase 2 call sites go through `do`/`doStatus`/`doEncoded` → single `send` (request.go); no retry loop; retry_test.go, send-once tests | closed |
| T-02-11 | T | 201/202/304 outcomes misreported, prompting re-link or re-request | medium | mitigate | address_link.go status mapping; `isNotModified` (iban_request.go); `TestLinkAddressStatus`, `TestRequestIBANStatus` | closed |
| T-02-12 | T/S | Caller- or attacker-chosen link message | medium | mitigate | `LinkAddressRequest` has no Message field; body always uses constant `LinkAddressMessage` | closed |
| T-02-13 | T | Raw-JSON `details` break out of their key, or invalid JSON is sent | medium | mitigate | `json.Marshal` validates `RawMessage` before the request is built; probe sent 0 requests on invalid input | closed |
| T-02-14 | T | Caller `Kind` used as body key: empty Kind sends token under `""`, `"provider"` drops it (review IN-02) | low | mitigate | `ShareProfileKYC` rejects blank Kind and `"provider"` before any request; error never contains the token (3e0cd0f) | closed |
| T-02-15 | T/D | Date-only file meta reports a successful upload as failed, inviting duplicate KYC uploads (review WR-02) | low | mitigate | `FileMeta.UnmarshalJSON` accepts RFC 3339 and date-only; unparseable dates become zero time, so the file ID is always returned (3e0cd0f) | closed |
| T-02-16 | T | Negative or signed token `decimals` decoded silently (review IN-04) | low | mitigate | `parseDecimals` accepts plain digits only; signed values fail to decode (3e0cd0f) | closed |
| T-02-17 | S/T | Empty or non-matching 2xx body yields a zero-value result with nil error (with T-02-02, `GetAddress(".")` returns `&Address{}`) | low | mitigate | None yet: inherited Phase 1 `io.EOF` acceptance (request.go), not recorded as accepted | open — below high threshold (non-blocking) |
| T-02-18 | T | Money and chain fidelity in new types | medium | mitigate | `Amount` (string) in balances and signatures; no float, `json.Number` or `ParseFloat` in Phase 2 code | closed |
| T-02-19 | S | Link signature replayable: Monerium's message is constant, with no nonce or profile binding | low | transfer | Monerium protocol; no caller guidance yet in address_link.go or doc.go | open — below high threshold (non-blocking) |

*Status: open · closed · open — below high threshold (non-blocking)*
*Severity: critical > high > medium > low — only open threats at or above workflow.security_block_on count toward threats_open*
*Disposition: mitigate (implementation required) · accept (documented risk) · transfer (third-party)*

**Auditor notes**
- T-02-02 is rated medium because no reachable Monerium endpoint is harmed today and the host never changes. If blinx treats end-user wallet input as hostile, raising it to high makes it the one blocker (`threats_open: 1`).
- Phase 1 gap seen in passing: `Credentials.ClientSecret` (auth.go) and `AuthCodeRequest.Verifier` (authcode.go) have the same `encoding/json` exposure as T-02-05, and 01-SECURITY.md has no entry for it.
- T-01-33 (2xx bodies decoded without a size cap) is unchanged and now covers 13 more Phase 2 decode call sites.

---

## Accepted Risks Log

No accepted risks.

*Accepted risks do not resurface in future audit runs.*

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-12-12 | 19 | 10 | 9 (all below high; non-blocking) | gsd-security-auditor (retroactive STRIDE, ASVS L1) |
| 2026-12-12 | 19 | 16 | 3 (T-02-07, T-02-17, T-02-19; all low, non-blocking) | factory job 033 (3e0cd0f), reviewed by reviewer-security |

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed
- [x] `status: verified` set in frontmatter

**Approval:** verified 2026-12-12 (auditor verdict SECURED; 6 threats closed by job 033; 3 low non-blocking threats open)
