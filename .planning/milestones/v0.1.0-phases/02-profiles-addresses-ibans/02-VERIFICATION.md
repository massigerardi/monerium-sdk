---
phase: 02-profiles-addresses-ibans
verified: 2026-12-13T11:11:29Z
status: passed
score: 5/5 must-haves verified
covered_files: ["AGENTS.md", "address_link.go", "address_link_test.go", "addresses.go", "addresses_test.go", "authcode.go", "authcontext.go", "balances.go", "balances_test.go", "countries.go", "countries_test.go", "date.go", "doc.go", "example_addresses_test.go", "example_files_test.go", "example_ibans_test.go", "example_profiles_test.go", "example_signatures_test.go", "example_test.go", "files.go", "files_test.go", "iban_move.go", "iban_move_test.go", "iban_request.go", "iban_request_test.go", "ibans.go", "ibans_test.go", "profile_close.go", "profile_close_test.go", "profile_create_test.go", "profile_form.go", "profile_form_codes.go", "profile_form_codes_shared.go", "profile_form_test.go", "profile_onboarding.go", "profile_onboarding_test.go", "profile_types.go", "profiles.go", "profiles_test.go", "redact.go", "redact_format_test.go", "redact_test.go", "request.go", "request_path_test.go", "request_test.go", "signatures.go", "signatures_test.go", "tokens.go", "tokens_test.go", "types.go"]
covered_digest: "v4:sha256:19303518fe713ff17d604cafa459790019f2a181c02584a8cf8e6a140b5d0f3a"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 5/5
  previous_head: 40e9097
  reason: "Stale fingerprint: jobs 033, 034, 049 and 051 (plus doc commits) edited 28 covered files after the 2026-12-12 report"
  gaps_closed: []
  gaps_remaining: []
  regressions: []
---

# Phase 2: Profiles, Addresses & IBANs Verification Report

**Phase Goal:** A developer can onboard a profile, link a wallet address, get an IBAN for it, and read balances, tokens and pending signatures, all with typed results.
**Verified:** 2026-12-13T11:11:29Z (HEAD `eac1504`)
**Status:** passed
**Re-verification:** Yes. The previous report (2026-12-12, HEAD `40e9097`, passed 5/5, no gaps, no overrides) went stale because later commits changed the files it covered.

**Method note.** Phase 2 was built by factory jobs 017-030, so there are no PLAN.md or SUMMARY.md files. The must-haves are the 5 ROADMAP success criteria. This run re-checks every truth against the code at HEAD. It concentrates on the changes made after `40e9097`: `git diff --stat 40e9097..HEAD` shows 28 covered files changed (618+/164-), from these sources:

- **Job 033** (hardening Phase 2): the `pathSegment` guard for blank, `.` and `..` IDs, `json:"-"` on secret fields, lenient `FileMeta` dates, a 16 MiB upload cap, rejection of signed token decimals, and rejection of a blank or `provider` KYC kind.
- **Job 034**: `doStatus` now returns the 2xx status alongside a decode error.
- **Job 049**: `Format` methods that redact secrets under every `fmt` verb.
- **Job 051**: `RequestIBAN` now also maps a 400 "IBAN already requested or provisioned" to not modified.
- Doc and AGENTS.md edits.

Factory specs, UAT and REVIEW files were treated as claims. The evidence is:

- the current source, read directly;
- one full run of the test suite;
- `go vet` of the root and `integration/` modules;
- `gofmt` and `golangci-lint`;
- a fresh black-box probe in a separate scratch module that uses only the public API.

**MVP-mode discrepancy (informational, unchanged).** ROADMAP marks Phase 2 `Mode: mvp`, but its goal is not a user story. The user chose standard goal-backward verification in UAT, as in Phase 1.

## Goal Achievement

### Observable Truths

| # | Truth (roadmap success criterion) | Status | Evidence |
|---|---|---|---|
| 1 | A developer can list, get, create (optionally with their own id) and close profiles, receive personal and corporate profiles as distinct typed shapes, and list supported countries | ✓ VERIFIED | Unchanged behaviour. The only edits since `40e9097` are in `profiles.go` and `profile_close.go`, where ID guarding moved to the shared `pathSegment` (job 033, WR-01). It now rejects `""`, `.` and `..` with no I/O and escapes every other value. The single `Profile` type with the open `Kind` enum is still in place, as the user accepted in UAT test 1. All `TestListProfiles*` (5), `TestGetProfile*` (8), `TestCreateProfile*` (7), `TestCloseProfile*` (6) and `TestListCountries*` (4) tests pass, as do the `request_path_test.go` guard tests |
| 2 | A developer can onboard a profile: share a Sumsub token, submit the onboarding form with raw-JSON `details`, list verifications, and upload a file from an `io.Reader` | ✓ VERIFIED | **Job 033** put `json:"-"` on `ShareProfileKYCRequest.Token`. `ShareProfileKYC` still builds the wire body by hand (`map{kind: shareKYCToken{Token: req.Token}, "provider": "sumsub"}`), so the token still reaches Monerium. `TestShareProfileKYCRequestShape` asserts the exact body, and the probe saw `{"personal":{"token":"SECRET-TOK"},"provider":"sumsub"}` on the wire. **Job 049** added `Format`, which redacts the token under every verb. The probe found no leak with `%v %+v %#v %s %q %x %d`, by value or through a pointer, and `TestSecretShareProfileKYCRequestFormatting` and `TestSecretShareProfileKYCRequestLogging` pass. **Job 033** also lets `UploadFile` accept date-only `FileMeta` dates and caps the read at 16 MiB (documented; larger readers return an error). This narrows `io.Reader` uploads to KYC-document sizes without breaking the criterion. Verifications are still read through `GetProfile(...).Verifications`, as accepted in UAT test 2. `TestUploadFile*` (15), `TestUpdateProfile{Form,Details,Verifications}*`, `TestOnboarding*` (6) and `TestShareProfileKYC*` (4 + 2 secret) pass |
| 3 | A developer can link an address with `LinkAddressMessage` and a signature they produced, tell linked (201) from pending (202), and list or get linked addresses | ✓ VERIFIED | `address_link.go` is unchanged. **Job 034** changed `receive` so that a decode error on a 2xx response now carries that status. `LinkAddress` passes `out == nil`, so `receive` returns before decoding and the change cannot reach it. `TestLinkAddress*` (13, including 201 → `Pending == false` and 202 with and without a body → `true`), `TestListAddresses*` and `TestGetAddress*` pass |
| 4 | A developer can request an IBAN for an address and chain, tell created, pending (202) and not modified (304) apart, then list, get and move IBANs | ✓ VERIFIED | Full detail is in "IBAN outcome re-check" below. **Job 051** added one mapping and left every existing one in place: a 304 is still not modified, a 202 is still pending, other 2xx are still created. A 400 whose `APIError.Message` starts with "IBAN already requested or provisioned" is now not modified too. Any other 400 or non-2xx is still an `*APIError` with a zero result. The mapping happens after `doStatus`; `request.go` and `errors.go` were not changed by job 051. All `TestRequestIBAN*` cases pass: `Status` covers 201, 200, 202, 202-empty, 304 and 400-already-requested; `NotModifiedSentOnce`, `AlreadyRequestedSentOnce`, `BadRequest` (bodyless 400) and `OtherBadRequestMessage` pass; `moneriumtest`'s `TestRequestIBANOutcomes` passes. The black-box probe agreed, with exactly one POST per case. `TestListIBANs*`, `TestGetIBAN*` and `TestMoveIBAN*` (10) pass, and the IBAN paths now go through `pathSegment` |
| 5 | A developer can read balances for an address on a chain (filtered by one or more currencies), list supported tokens with contract address and decimals, and list pending signatures with their total count | ✓ VERIFIED | `balances.go` changed only its path guard (job 033). **Job 033** made `tokens.go` reject signed decimals (IN-04); unsigned `18` and `"18"` still decode. `TestGetBalancesRequestShape` (0, 1 and 3 currencies), `TestListTokens*` (18, including `InvalidDecimals` and `MissingOrNullDecimals`) and `TestListPendingSignatures*` (7) pass |

**Score:** 5/5 truths verified (0 present, behavior-unverified)

The behaviour-bearing claims have passing named tests that exercise them, and the black-box probe re-confirmed the IBAN outcomes. Those claims are: 201 vs 202; created, pending and not modified; the request sent once; invalid JSON rejected before I/O; the token sent on the wire but never printed. None of the truths is a cancellation, cleanup or ordering invariant.

### IBAN outcome re-check (job 051)

| Server answer | Outcome | Error | Requests | Source |
|---|---|---|---|---|
| 201 `{}` / 200 `{}` | `created` | nil | 1 | unit tests + probe |
| 202 (empty or JSON body) | `pending` | nil | 1 | unit tests + probe |
| 304 | `notModified` | nil | 1 | unit tests + probe (unchanged path) |
| 400 `message: "IBAN already requested or provisioned for this profile"` (the sandbox body) | `notModified` | nil | 1 | `TestRequestIBANStatus/400_already_requested`, `TestRequestIBANAlreadyRequestedSentOnce`, probe |
| 400 lowercase `"iban already requested…"` | zero | `*APIError` | 1 | probe (case-sensitive prefix, as specified) |
| 400 `"Address not linked"` / bodyless 400 | zero | `*APIError` 400 | 1 | `TestRequestIBANOtherBadRequestMessage`, `TestRequestIBANBadRequest`, probe |
| 409 with the same text, 422 | zero | `*APIError` | 1 | probe (the match is limited to status 400) |

The phase 5 UAT records a separate live-sandbox re-run at `c3830a5`, in which `TestRequestIBAN` returned `notModified`. That is user-run evidence. This verifier did not re-run the live suite (it needs sandbox credentials), but the integration module still vets cleanly, and `integration/iban_test.go` accepts all three outcomes.

### Required Artifacts

| Artifact | Expected | Status | Details |
|---|---|---|---|
| `profiles.go`, `profile_types.go`, `profile_close.go` | List/get/create/close profiles, typed model | ✓ VERIFIED | Wired to `c.do`; IDs go through `pathSegment` |
| `profile_onboarding.go`, `profile_form*.go` | Sumsub share, form, raw-JSON details, verifications | ✓ VERIFIED | Token is `json:"-"` but sent through the hand-built body |
| `files.go`, `date.go` | Multipart upload from `io.Reader` | ✓ VERIFIED | 16 MiB cap; lenient `parseDate` for `FileMeta` |
| `countries.go` | List countries | ✓ VERIFIED | Unchanged |
| `address_link.go`, `addresses.go` | Link, list, get addresses | ✓ VERIFIED | `LinkAddress` uses `doStatus` with nil `out` |
| `balances.go`, `tokens.go`, `signatures.go` | Balances, tokens, pending signatures | ✓ VERIFIED | |
| `iban_request.go`, `ibans.go`, `iban_move.go` | Request, list, get, move IBANs | ✓ VERIFIED | 97 lines; `isNotModified` and `isIBANAlreadyRequested` both apply after `doStatus` |
| `request.go` | `doStatus`/`doEncoded`/`receive`, `pathSegment` | ✓ VERIFIED | One choke point for `*APIError` mapping and send-once |
| `redact.go` | Redaction of secret-holding types | ✓ VERIFIED | `String`/`GoString`/`LogValue`/`Format` for `ShareProfileKYCRequest` |
| `example_*_test.go` | Godoc examples | ✓ VERIFIED | Compile; all examples pass |

Every `.go` file is under 300 lines (the largest is `exchange_test.go` at 298). `gofmt -l .` prints nothing, and `golangci-lint run ./...` reports 0 issues.

### Key Link Verification

| From | To | Via | Status | Details |
|---|---|---|---|---|
| `LinkAddress` | 201/202 outcome | `doStatus` → `receive` (nil `out`, so no decode) | WIRED | `TestLinkAddress*` |
| `RequestIBAN` | 304 outcome | `doStatus` error → `isNotModified` | WIRED | Unchanged; tests and probe |
| `RequestIBAN` | 400 "already requested" outcome | `doStatus` error → `isIBANAlreadyRequested` (`errors.As`, status 400, `strings.HasPrefix(Message, const)`) | WIRED | `APIError.Message` is decoded from the JSON `message` field (`errors.go:217`) |
| `ShareProfileKYCRequest.Token` | wire body | hand-built `shareKYCToken{Token}` (not the `json:"-"` struct field) | WIRED | Shape test and probe |
| `ShareProfileKYCRequest` | fmt output | `Format` → `formatRedacted` | WIRED | Probe: 7 verbs × value/pointer show no leak |
| path IDs | URL | `pathSegment` → `url.PathEscape` | WIRED | `request_path_test.go` |
| `UploadFile` | POST /files | `encodeFileForm` (`LimitReader` 16 MiB + 1) → `doEncoded` | WIRED | |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|---|---|---|---|---|
| Profiles / addresses / IBANs / tokens / balances / signatures | typed structs | JSON decode of the response | Yes | ✓ FLOWING |
| `LinkAddress` / `RequestIBAN` | `Pending` / `Outcome` | HTTP status, or `*APIError` status + message | Yes (probe) | ✓ FLOWING |
| `UploadFile` | `File` | JSON decode of the POST /files response | Yes | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---|---|---|---|
| Build and vet (root, go1.27.4, `go 1.26.0` directive) | `go build ./... && go vet ./...` | clean | ✓ PASS |
| Vet of the integration module | `cd integration && go vet ./...` | clean | ✓ PASS |
| Full suite, run once | `go test -race -count=1 -v ./...` | 6 packages `ok`, 749 PASS lines, 0 FAIL | ✓ PASS |
| Phase 2 test families (grep of the saved output) | — | ListProfiles 5, GetProfile 8, CreateProfile 7, CloseProfile 6, ListCountries 4, ShareProfileKYC 4 + 2 secret, UpdateProfileForm 4, UpdateProfileDetails 4, UpdateProfileVerifications 3, Onboarding 6, UploadFile 15, LinkAddress 13, ListAddresses 5, GetAddress 5, GetBalances 9, ListTokens 18, ListPendingSignatures 7, RequestIBAN 15, ListIBANs 5, GetIBAN 6, MoveIBAN 10; 0 failures | ✓ PASS |
| Lint and format | `golangci-lint run ./...`, `gofmt -l .` | 0 issues, no files | ✓ PASS |
| Black-box probe (scratch module, public API only, `GOPROXY=off`) | `go test -v` | 8 IBAN answer cases matched the expected outcome/error with exactly 1 request each; the KYC token was on the wire and absent from all fmt output | ✓ PASS |

### Probe Execution

Step 7c: no `scripts/*/tests/probe-*.sh` exists and the phase declares none. The black-box probe above was written and run by this verifier in its own process.

### Requirements Coverage

| Requirement | Source | Description | Status | Evidence |
|---|---|---|---|---|
| PROF-01 | job 017 | List profiles, get by id, typed personal or corporate | ✓ SATISFIED | Truth 1 |
| PROF-02 | job 018 | Create profile, optional client id | ✓ SATISFIED | Truth 1 |
| PROF-03 | job 019 | Close profile | ✓ SATISFIED | Truth 1 |
| PROF-04 | job 020 (+033, 049) | Sumsub share, onboarding form, verifications, raw-JSON details | ✓ SATISFIED | Truth 2 |
| PROF-05 | job 021 (+033) | Multipart upload from `io.Reader` | ✓ SATISFIED | Truth 2 (16 MiB cap documented) |
| PROF-06 | job 022 | List countries | ✓ SATISFIED | Truth 1 |
| ADDR-01 | job 023 | Link address, 201 vs 202 | ✓ SATISFIED | Truth 3 |
| ADDR-02 | job 024 (+033) | List and get addresses | ✓ SATISFIED | Truth 3 |
| ADDR-03 | job 025 (+033) | Balances, multi-currency filter | ✓ SATISFIED | Truth 5 |
| ADDR-04 | job 026 (+033) | Tokens with contract address and decimals | ✓ SATISFIED | Truth 5 |
| ADDR-05 | job 027 | Pending signatures with total | ✓ SATISFIED | Truth 5 |
| IBAN-01 | job 028 (+051) | Request IBAN; created / 202 / 304 | ✓ SATISFIED | Truth 4 + the IBAN outcome re-check |
| IBAN-02 | job 029 (+033) | List and get IBANs | ✓ SATISFIED | Truth 4 |
| IBAN-03 | job 030 (+033) | Move IBAN | ✓ SATISFIED | Truth 4 |

REQUIREMENTS.md maps exactly these 14 IDs to Phase 2, all marked Complete. None is orphaned.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|---|---|---|---|---|
| `iban_request.go` | 12, 94-96 | Not modified is recognised by a case-sensitive prefix match on Monerium's 400 message text | ℹ️ Info | Required by the job 051 spec and documented in the godoc, `doc.go` and AGENTS.md. If Monerium rewords the message, the repeat-request case falls back to an `*APIError`, which fails safe because no outcome is invented. In production, the "not modified" half of truth 4 now rests on this text, since the sandbox never sends 304 |
| `moneriumtest/doc.go` | 38 | The fake-server doc still describes the not-modified case only as a 304 | ℹ️ Info | Left out of scope by job 051 on purpose. The fake still produces the outcome correctly through 304 |
| `ibans_test.go` | — | `XXX` match | ℹ️ Info | False positive: the BIC fixture `EAPFESM2XXX` |
| `signatures.go` / query helpers | — | IN-01 (nil-options doc contradiction) and IN-05 (duplicated query helpers) | ℹ️ Info | Still `open` in `02-REVIEW-DISPOSITION.md`. Not blockers |

There are no unreferenced `TBD`/`FIXME`/`TODO`/`HACK` debt markers in the covered files. The three review warnings from the previous report (WR-01, WR-02, WR-03) are now fixed by job 033 (`3e0cd0f`), and this run's tests and probe confirmed the fixes. No blockers were found.

### Human Verification Required

None. The two interpretation questions (one `Profile` type for "distinct typed shapes"; verifications read from `GetProfile`) were decided by the user in UAT tests 1 and 2 and have not changed.

### Gaps Summary

There are no gaps, and the later changes did not break or weaken any Phase 2 truth:

- **IBAN outcomes (job 051).** The change only adds a mapping. The 304, 202 and other-2xx paths behave exactly as before. The new 400 mapping is narrow: status 400 plus the case-sensitive message prefix. Every other error is still surfaced as an `*APIError`, and the request is still sent once. The change makes truth 4 hold against the real Monerium sandbox, which never sends 304.
- **Format redaction (job 049).** It hides the Sumsub token from every `fmt` verb, and the token still reaches the wire.
- **Job 033 hardening** (path guards, `json:"-"`, lenient dates, upload cap, decimals) closed the three earlier review warnings without regressions.
- **The `doStatus` decode-error change (job 034)** cannot reach `LinkAddress` or `RequestIBAN`, because both pass a nil `out`.

---

_Verified: 2026-12-13T11:11:29Z_
_Verifier: Claude (gsd-verifier)_
