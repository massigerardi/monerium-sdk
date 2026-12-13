---
phase: 02-profiles-addresses-ibans
reviewed: 2026-12-12T14:47:11Z
depth: standard
files_reviewed: 45
files_reviewed_list:
  - address_link.go
  - address_link_test.go
  - addresses.go
  - addresses_test.go
  - authcode.go
  - authcontext.go
  - balances.go
  - balances_test.go
  - countries.go
  - countries_test.go
  - doc.go
  - example_addresses_test.go
  - example_files_test.go
  - example_ibans_test.go
  - example_profiles_test.go
  - example_signatures_test.go
  - example_test.go
  - files.go
  - files_test.go
  - iban_move.go
  - iban_move_test.go
  - iban_request.go
  - iban_request_test.go
  - ibans.go
  - ibans_test.go
  - profile_close.go
  - profile_close_test.go
  - profile_create_test.go
  - profile_form.go
  - profile_form_codes.go
  - profile_form_codes_shared.go
  - profile_form_test.go
  - profile_onboarding.go
  - profile_onboarding_test.go
  - profile_types.go
  - profiles.go
  - profiles_test.go
  - redact.go
  - redact_test.go
  - request.go
  - request_test.go
  - signatures.go
  - signatures_test.go
  - tokens.go
  - tokens_test.go
findings:
  critical: 0
  warning: 3
  info: 5
  total: 8
  necessity: 0
status: issues_found
---

# Phase 2: Code Review Report

**Reviewed:** 2026-12-12T14:47:11Z
**Depth:** standard
**Files Reviewed:** 45
**Status:** issues_found

## Summary

I reviewed all 45 files that Phase 2 changed since `4c4f3cc`: the profile, onboarding, form, close, address, link, balance, token, signature, country, file and IBAN endpoints; the `doStatus`/`doEncoded`/`receive` split in `request.go`; the `ShareProfileKYCRequest` redaction; and their tests and examples. The baseline is green: `go build`, `go vet`, `go test -race -shuffle=on`, `gofmt -l` and `golangci-lint run` all pass, and every file is under 300 lines.

The request-core refactor is sound. `do`, `doStatus` and `doEncoded` all go through `receive`, so `*APIError` mapping, draining and the "sent once" rule stay in one place. `RequestIBAN`'s 304 handling maps the error after `doStatus`, as AGENTS.md requires. Phase 1's CR-01 (nil `resp.Request`) is fixed: `newAPIError` now receives the request that was sent, and `setRequest` tolerates nil.

There are three warnings:
- **Dot segments.** A path ID of `.` or `..` passes every "needs an ID" guard and `url.PathEscape` leaves it unescaped, so the request goes to a different endpoint once the server or a proxy normalizes the path. The escaping tests only use `../auth/context`, where the `/` gets escaped, so they miss this case.
- **Upload response decoding.** `FileMeta` decodes the upload response's date fields as RFC 3339 `time.Time`, but the OpenAPI schema declares them `format: date`. A date-only value turns a successful upload into an error and loses the file ID.
- **Token redaction.** It covers `fmt` and `slog` but not `encoding/json`, so JSON-based loggers print the Sumsub token.

I reproduced WR-01, WR-02 and WR-03 with throwaway probe tests in a scratchpad copy of the repo, which I have since deleted. No repo files were modified.

No necessity findings. Every guard I examined sits on a trust boundary (caller-supplied IDs, network responses), and `doEncoded`/`doStatus` each have a real caller that AGENTS.md routes through the request core.

### Previously known: confirmed, not counted

- **Phase 1 WR on `do` and empty 2xx bodies** (`request.go:70-73`). An empty 2xx body still decodes to a zero value without error, so `GetProfile`, `GetIBAN`, `GetAddress` and `UploadFile` can return a zero-value struct and nil error. This is unchanged behavior; Phase 2 only added more callers.
- **`Credentials.ClientSecret` / `AuthCodeRequest.Verifier` have no `json:"-"` tag** (`auth.go:25`, `authcode.go:39`). This is the same JSON-redaction gap as WR-03, but it predates this phase. It is listed in WR-03's fix so the change stays consistent.

## Narrative Findings (AI reviewer)

## Warnings

### WR-01: Dot-segment IDs (`.`/`..`) bypass the ID guards and retarget requests

**File:** `profiles.go:57-61`, `profile_close.go:38-42`, `profile_onboarding.go:102-107,122-125,138-141,157-160,165-167`, `addresses.go:67-71`, `balances.go:36-42`, `ibans.go:90-95` (also reached by `iban_move.go:26-30`)
**Issue:** Every ID-in-path method guards only against blank input (`strings.TrimSpace(x) == ""`) and relies on `url.PathEscape` to keep the value inside its own segment. `PathEscape` escapes `/`, which the `*EscapesID` tests check with `../auth/context`. It does not escape `.`, so `.` and `..` reach the wire as real dot segments. Go's client does not clean them; this probe output shows exactly what the server received:

```
GET   /profiles/..            (GetProfile(ctx, ".."))
PATCH /profiles/../state      (CloseProfile(ctx, "..", ...))
PATCH /profiles/../form       (UpdateProfileForm(ctx, "..", ...))
PATCH /ibans/..               (MoveIBAN(ctx, "..", ...); NormalizeIBAN("..") == "..")
GET   /balances/../profiles   (GetBalances(ctx, "..", "profiles"))
GET   /addresses/.            (GetAddress(ctx, "."))
```

A server or reverse proxy that normalizes per RFC 3986 §5.2.4 resolves these paths to other endpoints, and the request still carries the partner bearer token:
- `PATCH /profiles/../state` becomes `PATCH /state`.
- `GET /balances/../profiles` becomes `GET /profiles`.
- `GetBalances(ctx, "..", "..")` climbs two levels, which escapes a custom base URL's path prefix (`https://gateway/monerium/balances/../..` resolves to `/`). That breaks the guarantee `newBodyRequest` documents: "the request can never go to a host other than the base URL's". It is still the same host, but no longer under the base URL.

Wallet addresses, chains and IBANs commonly come from end-user input in the target consumer (the blinx backend), so this is a real input-validation gap. It is not just a theoretical one. I found no reachable Monerium endpoint where this causes harm today. That is why it is a Warning and not Critical.
**Fix:** Centralize segment building in one helper that rejects blank and dot segments before any I/O, and use it everywhere an ID goes into a path:
```go
// pathSegment returns value escaped as one path segment. It rejects blank
// values and the dot segments "." and "..", which servers resolve.
func pathSegment(method, name, value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || trimmed == "." || trimmed == ".." {
		return "", fmt.Errorf("monerium: %s needs a valid %s", method, name)
	}
	return url.PathEscape(value), nil
}
```
Then add `"."` and `".."` cases to each `*EmptyID` / `*EmptyIBAN` / `*BlankChainOrAddress` test, asserting zero requests.

### WR-02: `FileMeta` timestamps reject the schema's `format: date`, so a successful upload is reported as failed

**File:** `files.go:35-42` (decoded through `request.go:70-73`)
**Issue:** `FileMeta.CreatedAt`/`UpdatedAt` are `time.Time`, whose `UnmarshalJSON` accepts only RFC 3339. The job spec (`factory/jobs/021-upload-onboarding-file/spec.md:203-207`) records that the OpenAPI schema declares these fields `format: date`. It chose `time.Time` because the spec's examples happen to be timestamps. If Monerium sends a date-only value, which its own schema allows, the whole response fails to decode. The probe gave `json.Unmarshal({"id":"abc","meta":{"createdAt":"2024-07-15"}}, &File{})`, which returned `parsing time "2024-07-15" as "2006-01-02T15:04:05Z07:00": cannot parse "" as "T"`. `receive` then returns `monerium: POST /files: decode response: ...` and `UploadFile` returns `nil`.

By then Monerium has already stored the file. The caller gets an error for a non-idempotent POST that succeeded and has no file ID. The obvious reaction is to upload again, which creates duplicates. Decorative metadata should not be able to fail a money/KYC-path write. The same risk applies to `PendingSignature.CreatedAt` (`signatures.go:45`) if Monerium ever sends an empty or date-only value, but there it only fails a read.
**Fix:** Decode the metadata leniently so the file ID always survives. For example, keep the wire value and offer parsing on demand:
```go
type FileMeta struct {
	UploadedBy string `json:"uploadedBy"`
	// CreatedAt is the upload time exactly as Monerium sent it: an RFC 3339
	// timestamp or a date (YYYY-MM-DD).
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}
```
Alternatively, use a small `Timestamp` type whose `UnmarshalJSON` tries `time.RFC3339Nano`, then `time.DateOnly`, and never returns an error for an unparseable value. Add a `TestUploadFileDateOnlyMeta` case with `"createdAt":"2024-07-15"` that asserts the ID is returned.

### WR-03: The Sumsub token leaks through `encoding/json`, despite the "never printed or logged" promise

**File:** `profile_onboarding.go:18-26`, `redact.go:56-72`
**Issue:** `ShareProfileKYCRequest.Token`'s doc says it is "replaced by [REDACTED] when the request is printed or logged". `String`, `GoString` and `LogValue` cover `fmt` and `slog`. But the struct has exported fields and no JSON tags, so `json.Marshal(req)` gives `{"Kind":"personal","Token":"secret-tok"}` (probe output). Any logger that serializes fields with `encoding/json` sends the credential straight to the logs. That includes logrus' `JSONFormatter` (`WithField("req", req)`), zap's reflection fallback (`zap.Any`), and audit or event stores that `json.Marshal` request structs. This violates the project's security constraint ("never log tokens or client secrets"), and the doc promises something the code does not deliver.

The SDK never marshals `ShareProfileKYCRequest` itself; the wire body is built from `shareKYCToken` at `profile_onboarding.go:105`. Excluding the field from JSON therefore costs nothing.
**Fix:** Hide the secret from `encoding/json`, and do the same for the Phase 1 types so the redaction rule in AGENTS.md is uniform:
```go
type ShareProfileKYCRequest struct {
	Kind  ProfileKind `json:"kind"`
	Token string      `json:"-"` // or a MarshalJSON that writes "[REDACTED]"
}
// auth.go: ClientSecret string `json:"-"`; authcode.go: Verifier string `json:"-"`
```
Add a `json` case to `TestSecretShareProfileKYCRequestFormatting` that asserts the token is absent from `json.Marshal(req)`. Also extend the AGENTS.md redaction rule to name `encoding/json`.

## Info

### IN-01: `ListPendingSignatures` doc contradicts itself on nil options

**File:** `signatures.go:65-67,72-73`
**Issue:** The method doc says "nil returns every pending request", but the `Profile` field doc says "Monerium defaults to the user's default profile". With nil options no `profile` is sent, so per the field doc only the default profile's requests come back, not every request. A partner that relies on the method doc to find all pending Safe signatures across profiles will silently miss some.
**Fix:** Reword the method doc to say that nil applies no filters, so Monerium returns the requests of the default profile. Recommend setting `Profile` explicitly when the client acts for several profiles.

### IN-02: `ShareProfileKYC` uses a caller value as a JSON key, so a zero `Kind` sends a malformed body

**File:** `profile_onboarding.go:105-106`
**Issue:** `map[string]any{string(req.Kind): ...}` with the zero-value `Kind` sends `{"":{"token":"…"},"provider":"sumsub"}`. That transmits the credential under an empty key, for a request that can only fail. `Kind == "provider"` would be overwritten on line 106, silently dropping the token. Every other method rejects its obviously-missing required input before I/O (for example the blank-ID checks).
**Fix:** Reject an empty `Kind` before any network I/O (`if strings.TrimSpace(string(req.Kind)) == "" { return errors.New("monerium: ShareProfileKYC needs a profile kind") }`). Keep sending other values as given, to respect the open-enum convention.

### IN-03: `UploadFile` buffers an unbounded reader

**File:** `files.go:72-85`
**Issue:** `io.Copy(part, file)` reads the whole reader into a `bytes.Buffer` with no cap. A backend that forwards an end-user's upload stream (`r.Body`) can be made to allocate without limit, even though Monerium rejects anything over 5 MB. The job spec deliberately left size validation to Monerium, but bounding memory is a different concern from validation.
**Fix:** Copy through `io.LimitReader(file, maxUploadBytes+1)` with a generous cap (for example 16 MiB), and return a `monerium: UploadFile: file exceeds …` error when the cap is hit. Alternatively, document prominently that callers must bound the reader themselves (`http.MaxBytesReader`).

### IN-04: `parseDecimals` accepts negative and signed values

**File:** `tokens.go:95-99`
**Issue:** `strconv.Atoi` accepts `"-6"` and `"+6"`, so a malformed `decimals` decodes to a negative `Token.Decimals`. Callers that compute `10^Decimals` or scale amounts by it then get nonsense without any error. Non-integer values are already rejected (`TestListTokensInvalidDecimals`), so the rejection is inconsistent.
**Fix:** After `Atoi`, return an error when `decimals < 0`, and add `"-6"`/`-6` to `TestListTokensInvalidDecimals`.

### IN-05: Duplicated path and query helpers

**File:** `profiles.go:61`, `profile_close.go:42`, `profile_onboarding.go:165-167`, `addresses.go:48-60`, `ibans.go:56-68`
**Issue:**
- `profilePath` exists, but `GetProfile` and `CloseProfile` build `"/profiles/"+url.PathEscape(...)` by hand.
- The blank-ID guard is copied into eight methods, plus `ibanPath`.
- `ListAddressesOptions.query` and `ListIBANsOptions.query` are line-for-line identical.

The copies are why WR-01 has to be fixed in about ten places, not one.
**Fix:** Route every ID-in-path method through the single helper proposed in WR-01. Consider one unexported `profileChainQuery(profile string, chain Chain) url.Values` shared by the two `query` methods.

---

_Reviewed: 2026-12-12T14:47:11Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
