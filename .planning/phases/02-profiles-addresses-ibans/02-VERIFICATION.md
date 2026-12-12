---
phase: 02-profiles-addresses-ibans
verified: 2026-12-12T14:52:24Z
status: passed
score: 5/5 must-haves verified
covered_files: ["AGENTS.md", "address_link.go", "address_link_test.go", "addresses.go", "addresses_test.go", "authcode.go", "authcontext.go", "balances.go", "balances_test.go", "countries.go", "countries_test.go", "doc.go", "example_addresses_test.go", "example_files_test.go", "example_ibans_test.go", "example_profiles_test.go", "example_signatures_test.go", "example_test.go", "files.go", "files_test.go", "iban_move.go", "iban_move_test.go", "iban_request.go", "iban_request_test.go", "ibans.go", "ibans_test.go", "profile_close.go", "profile_close_test.go", "profile_create_test.go", "profile_form.go", "profile_form_codes.go", "profile_form_codes_shared.go", "profile_form_test.go", "profile_onboarding.go", "profile_onboarding_test.go", "profile_types.go", "profiles.go", "profiles_test.go", "redact.go", "redact_test.go", "request.go", "request_test.go", "signatures.go", "signatures_test.go", "tokens.go", "tokens_test.go", "types.go"]
covered_digest: "v4:sha256:1d712fd8e81d07aac06abb7e4bfe820d72f95582bc37dc2f2661e4ac012a4071"
behavior_unverified: 0
overrides_applied: 0
---

# Phase 2: Profiles, Addresses & IBANs Verification Report

**Phase Goal:** A developer can onboard a profile, link a wallet address, get an IBAN for it, and read balances, tokens and pending signatures, all with typed results.
**Verified:** 2026-12-12T14:52:24Z
**Status:** passed
**Re-verification:** No, initial verification (HEAD `40e9097`)

**Method note.** This phase was built through the factory workflow (jobs 017-030, one requirement per job), not GSD plans, so there are no PLAN.md or SUMMARY.md files. The must-haves are the 5 roadmap success criteria, cross-checked against the 14 requirement texts. Factory `spec.md` files, `02-UAT.md` and `02-REVIEW.md` were treated as claims only. Evidence comes from reading every Phase 2 source file on `main`, from running the full suite once (`go build`, `go vet`, `go test -race -shuffle=on -count=1 -v ./...`, `gofmt -l`, `golangci-lint run`), from an independent black-box probe in a separate scratch module that imports the SDK only through its public API, and from checking the official OpenAPI spec (`docs.monerium.com/redocusaurus/api.yaml`) where an interpretation was needed. Scope is `4c4f3cc..HEAD` minus the Phase 3 order files from job 031 (`order_redeem.go`, `order_request.go`, `order_redeem_test.go`, `example_orders_test.go`).

**MVP-mode discrepancy (informational).** ROADMAP marks Phase 2 `Mode: mvp`, but the goal is not a user story (`user-story.validate` returns `valid: false`). `02-UAT.md` records that the user chose to skip MVP user-flow framing, as in Phase 1. This report uses standard goal-backward verification against the 5 success criteria, following Phase 1's precedent.

## Goal Achievement

### Observable Truths

| # | Truth (roadmap success criterion) | Status | Evidence |
|---|---|---|---|
| 1 | A developer can list, get, create (optionally with their own id) and close profiles, receive personal and corporate profiles as distinct typed shapes, and list supported countries | ✓ VERIFIED | `ListProfiles` (GET /profiles, `state`/`kind` filters), `GetProfile` (GET /profiles/{id}, escaped, blank-ID guard), `CreateProfile` (POST /profiles, `id` omitted when empty), `CloseProfile` (PATCH /profiles/{id}/state with `state: closed`, `reasonCode`, optional `reason`), `ListCountries` (GET /countries, open `CountryRisk`). **Typed shapes:** one `Profile` struct told apart by a typed open enum `Kind` (`ProfileKindPersonal`/`ProfileKindCorporate`); onboarding inputs are distinct types (`PersonalForm`/`CorporateForm`, `Personal`/`Corporate` fields on each request). The OpenAPI `ProfilePersonal` and `ProfileCorporate` variants have identical field sets and differ only in the `kind` value and verification kinds, so two Go structs would be field-for-field identical. Job 017 recorded this choice, and the user explicitly accepted it in UAT test 1. Tests: `TestGetProfileDecodesFixtures` (personal and corporate), `TestCreateProfileRequestShape` (with and without ID), `TestCloseProfile*`, `TestListProfiles*`, `TestListCountries*` all pass. Probe: `CreateProfile{Kind: corporate, ID: "p1"}` sent `{"kind":"corporate","id":"p1"}` and decoded `Kind == ProfileKindCorporate` |
| 2 | A developer can onboard a profile: share a Sumsub token, submit the onboarding form with raw-JSON `details`, list verifications, and upload a file from an `io.Reader` | ✓ VERIFIED | `ShareProfileKYC` (POST /profiles/{id}/share, body `{"<kind>":{"token":…},"provider":"sumsub"}`, token redacted in `fmt`/`slog`), `UpdateProfileForm` (PATCH …/form with typed `PersonalForm`/`CorporateForm`), `UpdateProfileDetails` (PATCH …/details, `json.RawMessage` passed through; invalid JSON fails before I/O, `TestUpdateProfileDetailsInvalidJSON` asserts 0 requests), `UpdateProfileVerifications` (PATCH …/verifications), `UploadFile(ctx, name, io.Reader)` (multipart POST /files, field `file`, returns typed `*File`). **"List verifications":** the OpenAPI spec defines only `PATCH /profiles/{profile}/verifications`, with no GET, so verifications are read from `GetProfile(...).Verifications` (typed `[]ProfileVerification`) and submitted as a list. Job 020 recorded this, and the user accepted it in UAT test 2. Tests: `TestShareProfileKYCRequestShape`, `TestSecretShareProfileKYC*`, `TestUpdateProfileForm*`, `TestUpdateProfileDetails*`, `TestUpdateProfileVerificationsRequestShape`, `TestOnboarding*`, `TestUploadFile*` (incl. multipart part parsing in `assertFilePart`) pass. Probe: upload from `strings.Reader` produced a `form-data; name="file"; filename="a.pdf"` part and returned file ID `f1`, which was then used in a verification document |
| 3 | A developer can link an address with `LinkAddressMessage` and a signature they produced, tell linked (201) from pending (202), and list or get linked addresses | ✓ VERIFIED | `LinkAddressMessage` const; `LinkAddress` always sends that message plus the caller's signature and never signs; `doStatus` returns the 2xx code and `LinkAddressResult.Pending = status == 202`. `ListAddresses` (profile/chain filters) and `GetAddress` (escaped, blank guard) return typed `Address{Profile, Address, Chains []Chain}`. Spec confirms POST /addresses has `201` and `202` responses. `TestLinkAddressStatus` (201 → false; 202 with and without body → true), `TestLinkAddressRequestShape`, `TestListAddresses*`, `TestGetAddress*` pass. Probe: 202 → `Pending == true`, wire body carried the exact message |
| 4 | A developer can request an IBAN for an address and chain, tell created, pending (202) and not modified (304) apart, then list, get and move IBANs | ✓ VERIFIED | `RequestIBAN` returns `IBANRequestResult.Outcome` ∈ {`created` (other 2xx), `pending` (202), `notModified` (304, mapped from the `*APIError` after `doStatus`)}. `ListIBANs` (profile/chain filters), `GetIBAN` (normalized and escaped via the shared `ibanPath`), `MoveIBAN` (PATCH /ibans/{iban} with address and chain). Spec confirms POST /ibans `202`/`304` and PATCH /ibans/{iban}. `TestRequestIBANStatus` (201, 200, 202, 202-empty, 304), `TestRequestIBANNotModifiedSentOnce` (1 request), `TestListIBANs*`, `TestGetIBAN*`, `TestMoveIBAN*` pass. Probe: 202/304/201 gave pending/notModified/created with exactly one POST each; `GetIBAN("is53 5615")` hit `/ibans/IS535615` |
| 5 | A developer can read balances for an address on a chain (filtered by one or more currencies), list supported tokens with contract address and decimals, and list pending signatures with their total count | ✓ VERIFIED | `GetBalances(ctx, chain, address, currencies...)` sends one `currency` query value per currency (spec: "can be used multiple times") and returns `AddressBalances` with `Amount` strings. `ListTokens` returns `[]Token{Currency, Ticker, Symbol, Chain, Address, Decimals int}`, and the custom `UnmarshalJSON` accepts `18` and `"18"`. `ListPendingSignatures` returns `PendingSignatures{Pending, Total}`. `TestGetBalancesRequestShape` (0, 1 and 3 currencies), `TestListTokens*` (incl. `InvalidDecimals`, `MissingOrNullDecimals`), `TestListPendingSignatures*` (incl. `EmptyResult`) pass. Probe: `?currency=eur&currency=usd`, `Amount == "1.50"`, `Decimals == 18` from a string, `Total == 7` |

**Score:** 5/5 truths verified (0 present, behavior-unverified)

None of the truths is a cancellation, cleanup or ordering invariant. The behavior-bearing claims (201 vs 202, created/pending/not modified, sent once, invalid JSON rejected before I/O) each have a passing named test that exercises them, confirmed again by the black-box probe.

### Required Artifacts

| Artifact | Expected | Status | Details |
|---|---|---|---|
| `profiles.go`, `profile_types.go`, `profile_close.go` | List/get/create/close profiles, typed profile model | ✓ VERIFIED | 89 + 175 + 43 lines; wired to `c.do` |
| `profile_onboarding.go`, `profile_form.go`, `profile_form_codes.go`, `profile_form_codes_shared.go` | Sumsub share, details (raw JSON), form, verifications | ✓ VERIFIED | Typed forms with open-enum codes; `profilePath` escapes ID |
| `files.go` | Multipart upload from `io.Reader` | ✓ VERIFIED | Wired through `doEncoded` with Content-Type and Content-Length |
| `countries.go` | List countries | ✓ VERIFIED | |
| `address_link.go`, `addresses.go` | Link, list, get addresses | ✓ VERIFIED | `LinkAddress` uses `doStatus` |
| `balances.go`, `tokens.go`, `signatures.go` | Balances, tokens, pending signatures | ✓ VERIFIED | |
| `iban_request.go`, `ibans.go`, `iban_move.go` | Request, list, get, move IBANs | ✓ VERIFIED | Shared `ibanPath` helper |
| `request.go` | `doStatus`/`doEncoded`/`receive` split | ✓ VERIFIED | All paths go through `receive`, so `*APIError` mapping, draining and send-once stay in one place |
| `example_{profiles,files,addresses,ibans,signatures}_test.go` | Godoc examples | ✓ VERIFIED | Compile; network examples have no `// Output:` by design |

All Phase 2 files are under 300 lines (largest: `example_test.go`, 291). `gofmt -l` is empty and `golangci-lint run` reports 0 issues.

### Key Link Verification

| From | To | Via | Status | Details |
|---|---|---|---|---|
| `LinkAddress` | 201/202 outcome | `c.doStatus` → `receive` returns `resp.StatusCode` | WIRED | Probe and `TestLinkAddressStatus` |
| `RequestIBAN` | 304 outcome | `doStatus` error → `isNotModified` (`errors.As *APIError`, `StatusCode == 304`) | WIRED | Go's client does not follow 304; one request sent |
| `UploadFile` | POST /files | `encodeFileForm` → `doEncoded` → `newBodyRequest` + Content-Type | WIRED | |
| `UpdateProfileDetails` | raw JSON wire body | `json.RawMessage` fields → `encodeBody` (`json.Marshal` validates before the request is built) | WIRED | |
| `File.ID` | `VerificationDocument.FileID` | caller passes ID | WIRED | Probe chained upload → verifications |
| `GetIBAN`/`MoveIBAN` | `/ibans/{iban}` | `ibanPath` → `NormalizeIBAN` + `url.PathEscape` | WIRED | |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|---|---|---|---|---|
| `ListProfiles`/`GetProfile`/`CreateProfile` | `profileList`, `Profile` | JSON decode of response | Yes | ✓ FLOWING |
| `UploadFile` | `File` | JSON decode of POST /files response | Yes | ✓ FLOWING |
| `ListAddresses`/`GetAddress` | `addressList`, `Address` | JSON decode | Yes | ✓ FLOWING |
| `GetBalances` | `AddressBalances` | JSON decode | Yes (probe) | ✓ FLOWING |
| `ListTokens` | `[]Token` | JSON decode with custom decimals parsing | Yes (probe) | ✓ FLOWING |
| `ListPendingSignatures` | `PendingSignatures.Total` | JSON decode | Yes (probe) | ✓ FLOWING |
| `LinkAddress`/`RequestIBAN` | `Pending`/`Outcome` | HTTP status code | Yes (probe) | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---|---|---|---|
| Build, vet (incl. `stdversion` under the `go 1.26.0` directive) | `go build ./... && go vet ./...` (go1.27.4) | clean | ✓ PASS |
| Full suite, run once | `go test -race -shuffle=on -count=1 -v ./...` | `ok` 1.8s, 429 PASS, 0 FAIL, 13 examples pass | ✓ PASS |
| Phase 2 test families | grep of the saved output | ListProfiles 5, GetProfile 8, CreateProfile 7, CloseProfile 6, ListCountries 4, ShareProfileKYC 3+2 secret, UpdateProfileForm 4, UpdateProfileDetails 4, UpdateProfileVerifications 3, Onboarding 6, UploadFile 10, LinkAddress 9, ListAddresses 5, GetAddress 5, GetBalances 9, ListTokens 13, ListPendingSignatures 7, RequestIBAN 9, ListIBANs 5, GetIBAN 6, MoveIBAN 10 (incl. subtests); 0 failures | ✓ PASS |
| Lint and format | `golangci-lint run`, `gofmt -l .` | 0 issues, no files | ✓ PASS |
| End-to-end black-box flow (public API only, separate module, `GOPROXY=off`) | create corporate profile with ID → upload file → share KYC → details → verifications → link (202) → request IBAN (202/304/201) → get/move IBAN → balances (2 currencies) → tokens → pending signatures | all assertions pass; wire log matches spec paths and bodies | ✓ PASS |

### Probe Execution

Step 7c: no `scripts/*/tests/probe-*.sh` exists and the phase declares none. The ad-hoc black-box probe above was run by the verifier in its own process.

### Requirements Coverage

| Requirement | Source | Description | Status | Evidence |
|---|---|---|---|---|
| PROF-01 | job 017 (`955fc71`, `714c968`) | List profiles, get by id, typed personal or corporate | ✓ SATISFIED | `ListProfiles`, `GetProfile`, typed `Kind` |
| PROF-02 | job 018 (`ae9c632`, `b7b0b3d`) | Create profile, optional client id | ✓ SATISFIED | `CreateProfile`, `ID` omitempty |
| PROF-03 | job 019 (`b668df4`, `eac803a`) | Close profile | ✓ SATISFIED | `CloseProfile` |
| PROF-04 | job 020 (`9e3f339`, `f97d967`) | Sumsub share, onboarding form, verifications, raw-JSON details | ✓ SATISFIED | `ShareProfileKYC`, `UpdateProfileForm`, `UpdateProfileVerifications`, `UpdateProfileDetails`; verifications read via `Profile.Verifications` (no GET endpoint exists) |
| PROF-05 | job 021 (`a5fd186`, `0c62b06`) | Multipart upload from `io.Reader` | ✓ SATISFIED | `UploadFile` |
| PROF-06 | job 022 (`873036d`, `76c2b90`) | List countries | ✓ SATISFIED | `ListCountries` |
| ADDR-01 | job 023 (`9caa346`, `c4f62dc`) | Link address with `LinkAddressMessage`, 201 vs 202 | ✓ SATISFIED | `LinkAddress`, `LinkAddressResult.Pending` |
| ADDR-02 | job 024 (`f59b891`, `901c171`) | List and get addresses | ✓ SATISFIED | `ListAddresses`, `GetAddress` |
| ADDR-03 | job 025 (`42a720a`, `3c51b6f`) | Balances, optional multi-currency filter | ✓ SATISFIED | `GetBalances` variadic currencies |
| ADDR-04 | job 026 (`3022e70`, `5289565`) | Tokens with currency, chain, contract address, decimals | ✓ SATISFIED | `ListTokens` |
| ADDR-05 | job 027 (`bcc1513`, `2ac3f86`) | Pending signatures with total | ✓ SATISFIED | `ListPendingSignatures` |
| IBAN-01 | job 028 (`61e315b`, `228e59e`) | Request IBAN; created / 202 / 304 | ✓ SATISFIED | `RequestIBAN`, `IBANRequestOutcome` |
| IBAN-02 | job 029 (`2dc21b7`, `caa377a`) | List and get IBANs | ✓ SATISFIED | `ListIBANs`, `GetIBAN` |
| IBAN-03 | job 030 (`f4b0ae9`, `a1eb503`) | Move IBAN | ✓ SATISFIED | `MoveIBAN` |

All 14 IDs in the phase brief appear in REQUIREMENTS.md mapped to Phase 2, and REQUIREMENTS.md maps no other IDs to Phase 2. There are no orphaned requirements.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|---|---|---|---|---|
| `ibans_test.go` | 24, 35, 46, 49, 57, 61 | `XXX` match | ℹ️ Info | False positive: the BIC fixture `EAPFESM2XXX` (the `XXX` branch code is part of the real BIC format), not a debt marker |
| `profiles.go`, `profile_close.go`, `profile_onboarding.go`, `addresses.go`, `balances.go`, `ibans.go` | (see 02-REVIEW WR-01) | Path IDs `.`/`..` pass the blank guards and are not escaped | ⚠️ Warning | Input-validation gap; no reachable harmful Monerium endpoint today. Open in 02-REVIEW-DISPOSITION |
| `files.go` | 35-42 (WR-02) | `FileMeta.CreatedAt/UpdatedAt` are `time.Time`; the spec says `format: date` but its example is RFC 3339 | ⚠️ Warning | A date-only value would make a successful upload return an error. The verifier confirmed the spec's inconsistency. The real wire format is unconfirmed until sandbox testing; Phase 5's sandbox suite does not exercise uploads |
| `profile_onboarding.go`, `redact.go` | 18-26 (WR-03) | Sumsub token not hidden from `encoding/json` | ⚠️ Warning | The SDK never marshals the request itself, but JSON-based caller loggers would print the token. This bears on the project constraint "never log tokens or client secrets", and the field doc over-promises |
| `signatures.go`, `profile_onboarding.go`, `files.go`, `tokens.go` | IN-01..IN-05 | Doc contradiction, empty-`Kind` body, unbounded upload buffer, negative decimals, duplicated helpers | ℹ️ Info | Quality items, open |

No `TBD`/`FIXME`/`TODO`/`HACK` markers, placeholder returns or stub handlers exist in Phase 2 files. No blocker-class anti-pattern was found.

### Human Verification Required

None. The two interpretation questions (one `Profile` type for "distinct typed shapes"; reading verifications from `GetProfile`) were already decided by the user in UAT tests 1 and 2, and the OpenAPI spec supports both. All behavior claims have passing automated evidence.

### Gaps Summary

There are no gaps. Every success criterion and all 14 requirements are implemented, wired to the request core, covered by passing request-shape and decoding tests, and confirmed by an independent black-box probe through the public API.

Three review warnings (WR-01 dot-segment IDs, WR-02 date-only upload metadata, WR-03 JSON-visible Sumsub token) remain `open` in `02-REVIEW-DISPOSITION.md`. They do not stop the phase goal from being achieved, but they should be triaged (fix, defer or skip) before the `v0.1.0` release. WR-03 in particular touches the project's "never log tokens" constraint.

---

_Verified: 2026-12-12T14:52:24Z_
_Verifier: Claude (gsd-verifier)_
