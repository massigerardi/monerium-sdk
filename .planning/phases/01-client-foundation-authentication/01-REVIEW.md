---
phase: 01-client-foundation-authentication
reviewed: 2026-12-12T10:05:14Z
depth: standard
files_reviewed: 39
files_reviewed_list:
  - .github/workflows/ci.yml
  - amount.go
  - amount_test.go
  - auth.go
  - auth_errors_test.go
  - auth_test.go
  - authcode.go
  - authcode_test.go
  - authcontext.go
  - authcontext_test.go
  - chain.go
  - chain_test.go
  - client.go
  - client_test.go
  - doc.go
  - environment.go
  - errors.go
  - errors_test.go
  - example_test.go
  - exchange.go
  - exchange_test.go
  - go.mod
  - iban.go
  - iban_test.go
  - options.go
  - options_test.go
  - redact.go
  - redact_test.go
  - request.go
  - request_body_test.go
  - request_test.go
  - retry_test.go
  - setup_test.go
  - tokensource_test.go
  - types.go
  - types_test.go
  - user.go
  - user_errors_test.go
  - user_test.go
findings:
  critical: 1
  warning: 7
  info: 6
  total: 14
  necessity: 0
status: issues_found
---

# Phase 1: Code Review Report

**Reviewed:** 2026-12-12T10:05:14Z
**Depth:** standard
**Files Reviewed:** 39
**Status:** issues_found

## Summary

I reviewed all 39 files from Phase 1: the request core, partner/token-source/user authentication, the authorization-code flow, the error model, redaction, the money/chain/IBAN helpers, the tests and the CI workflow. The baseline is green: `go vet`, `go test -race`, `gofmt -l` and `golangci-lint run` all pass.

The main problem is a crash. `newAPIErrorFromBody` dereferences `resp.Request` without a nil check. `net/http.Client` does not set `Response.Request`, so the field is nil whenever a caller's custom `RoundTripper` (injected through `WithHTTPClient`) or a `WithTokenSource` source returns a response without it. The result is a nil-pointer panic inside an SDK call instead of an `*APIError`. A probe test in a scratch copy of the repo reproduced this on both paths.

The other findings concern the error model:
- JSON error bodies that are not in Monerium's shape are dropped.
- A token endpoint that answers 2xx with an OAuth `error` becomes an `*APIError` with status 200.
- The user-refresh path reports any 400 or 401 as `ErrReauthorizationRequired`. That includes `invalid_client`, which re-authorizing the user cannot fix.

There are also these problems:
- The `RefreshFunc` receives the SDK's own cached token pointer.
- `do` fails on an empty 2xx body.
- `AmountFromRat` can return amounts that `ParseAmount` rejects.
- The CI job has no timeout.

All findings were checked against the source, and the runtime claims for CR-01, WR-01, WR-03, WR-04, WR-05 and WR-07 were reproduced with throwaway probe tests (since deleted; no repo files were modified).

No necessity findings: every guard I examined either sits on a trust boundary (network responses, caller-supplied token sources and transports) or is reachable.

### Previously known (STATE.md Blockers/Concerns) — confirmed, not counted

These issues are still in the code. They are already tracked, so they are not counted again here:

- **CORE-04 `unwrapURLError`** (`request.go:106-112`): the loop strips every `*url.Error` layer, including ones nested under a caller's `RefreshFunc`/`TokenSource` error, so the caller's wrapper is lost. Confirmed.
- **AUTH-04 lock held across refresh and callback** (`user.go:101-118`): `s.mu` is held while `s.source.Token()` (the refresh HTTP call) and `s.onRefresh` run, with no deadline of their own. Confirmed.
- **QUAL-04 CI hardening** (`ci.yml:18-19`): actions are pinned by tag, not SHA, and `persist-credentials: false` is not set. Confirmed. The lint and govulncheck jobs are also deferred to QUAL-04.
- **AUTH-03 / D-02** (`exchange.go:29`): `Exchange` returns `*oauth2.Token`, which prints its secrets with `%v`. Confirmed.
- **Phase 3 `NormalizeIBAN`** (`iban.go:25-27`): zero-width characters are not stripped. Confirmed.

## Narrative Findings (AI reviewer)

## Critical Issues

### CR-01: Nil-pointer panic when a non-2xx response has no `Request`

**File:** `errors.go:165-166` (reached from `request.go:37` and `errors.go:185`)
**Issue:** `newAPIErrorFromBody` reads `resp.Request.Method` and `resp.Request.URL.Path` without checking `resp.Request`. Only `http.Transport` fills that field. `http.Client` does not set it for other `RoundTripper`s (see `net/http/client.go` `send`). The panic can be reached in two ways:
1. **`WithHTTPClient` with a custom transport.** Recording/replay transports, fault injectors, caches and test doubles often build `&http.Response{StatusCode: 500, Body: ...}` with no `Request`. `do` then calls `newAPIError(resp)` (`request.go:37`) and panics. The probe `NewClient(..., WithHTTPClient(&http.Client{Transport: bareRT{500, ""}}))` followed by `AuthContext` gave `runtime error: invalid memory address or nil pointer dereference`.
2. **`WithTokenSource` returning `&oauth2.RetrieveError{Response: &http.Response{StatusCode: 401}}`.** The error passes through `redactingTokenSource`, then `withoutRequestBody` (which keeps the nil `Request`), then `send`, then `newTokenAPIError` (`errors.go:185`), and panics in the same way. This was reproduced too.

In both cases a library call crashes the caller's goroutine, and the whole process if nothing recovers, when it should return an error.
**Fix:** Pass the request the SDK actually sent into the error builder, and treat `resp.Request` as optional:
```go
// request.go
if resp.StatusCode < 200 || resp.StatusCode > 299 {
	return newAPIError(req, resp)
}

// errors.go
func newAPIErrorFromBody(req *http.Request, resp *http.Response, data []byte) *APIError {
	if req == nil {
		req = resp.Request
	}
	apiErr := &APIError{StatusCode: resp.StatusCode, /* ... */}
	if req != nil {
		apiErr.Method = req.Method
		if req.URL != nil {
			apiErr.Path = req.URL.Path
		}
	}
	// ...
}
```
In `newTokenAPIError`, pass `nil` for `req` so the code falls back to `resp.Request` and leaves Method/Path empty when that is nil too. Add regression tests for both paths.

## Warnings

### WR-01: A JSON error body that is not in Monerium's shape is discarded

**File:** `errors.go:192-202`
**Issue:** `setBody` treats any body that `json.Unmarshal` accepts into `errorBody` as a "Monerium JSON error". That covers every JSON object, plus `null`. A gateway body such as `{"error":"upstream timeout"}` therefore leaves `Code`, `Status`, `Message`, `Errors` and `Body` all empty. The probe got `monerium: GET /auth/context: 502 Bad Gateway`, `Body=""`, `Message=""`. The OAuth token-endpoint error shape `{"error":"invalid_client","error_description":"..."}` is affected the same way: every partner credential or refresh failure surfaces as a bare `POST /auth/token: 401 Unauthorized`, and the description is only reachable by unwrapping to `*oauth2.RetrieveError`. This breaks the documented contract at `errors.go:68-71` ("Body holds the first 512 bytes of a body that is not a Monerium JSON error") and removes the diagnostic information that callers and support need.
**Fix:** Count the body as Monerium-shaped only when at least one known field is set. Otherwise keep the excerpt. For token errors, fall back to the OAuth fields:
```go
if err := json.Unmarshal(data, &decoded); err != nil || decoded == (errorBody{}) /* compare fields; map is not comparable */ {
	e.Body = string(data[:min(len(data), maxErrorBodyExcerpt)])
	return
}
```
(Use `decoded.Code == 0 && decoded.Status == "" && decoded.Message == "" && decoded.Errors == nil`.) In `newTokenAPIError`, set `apiErr.Message` from `retrieveErr.ErrorDescription` (or from `ErrorCode`) when it is empty. The sanitized copy is already redacted, so this is safe.

### WR-02: Refresh failures with 400 or 401 are all reported as `ErrReauthorizationRequired`

**File:** `user.go:151-152`
**Issue:** `reauthorizationRequired` is true for any 400 or 401 from `/auth/token`. RFC 6749 §5.2 assigns a revoked or expired refresh token to `invalid_grant` (400). `401` is `invalid_client`, a problem with the partner's client authentication, and a 400 can also be `invalid_request` or `unsupported_grant_type`. When re-authorizing the user cannot help, the SDK still tells the caller that the user must log in again, and the caller will typically discard the stored token. This matters now because STATE.md open question (b) asks whether the refresh grant needs `client_secret`, which this SDK does not send. If it does, every refresh fails with 400/401 `invalid_client`/`invalid_request`. Every user would then be pushed into re-authorization, the new token would fail on its first refresh in the same way, and the real cause would be hidden.
**Fix:** Mark the error as reauthorization-required only for `invalid_grant`, and keep 401 out:
```go
apiErr.reauthorizationRequired = sanitized.ErrorCode == "invalid_grant" ||
	(sanitized.ErrorCode == "" && apiErr.StatusCode == http.StatusBadRequest)
```
Then confirm Monerium's error codes in the Phase 5 sandbox check and update the `ErrReauthorizationRequired` godoc (`errors.go:35-40`) to match.

### WR-03: A token endpoint that answers 2xx with an OAuth error yields an `*APIError` with `StatusCode` 200

**File:** `errors.go:177-188`
**Issue:** `golang.org/x/oauth2` v0.38.0 (`internal/token.go` `doTokenRoundTrip`) returns a `*RetrieveError` when the response is 2xx but carries an `error` field ("some unorthodox servers respond 200 in error case"). `newTokenAPIError` turns it into an `*APIError` with `StatusCode: 200`. The probe got `monerium: POST /auth/token: 200 OK`. That contradicts the type contract at `errors.go:43` ("returned for an HTTP response outside 200-299"), produces a confusing message, and never matches any sentinel. That includes `ErrReauthorizationRequired` on the user path, even for `invalid_grant`.
**Fix:** Classify token errors by `ErrorCode` as well as by status (see WR-02). Then either do not build an `*APIError` for a 2xx status (return `fmt.Errorf("monerium: POST %s: token error %q: %w", path, ErrorCode, sanitized)`), or document that a token-endpoint `*APIError` may carry a 2xx status. Add the `ErrorCode`/`ErrorDescription` to the message as in WR-01.

### WR-04: `RefreshFunc` receives the SDK's cached token pointer, so caller changes corrupt the client

**File:** `user.go:110-117`
**Issue:** The `token` passed to `s.onRefresh` is the same `*oauth2.Token` that `oauth2.ReuseTokenSource` caches and that `oauth2.Transport` reads for every later request. The `RefreshFunc` godoc asks the caller to store `tok`. If the callback changes it, for example by encrypting `AccessToken` in place before persisting, zeroing secrets afterwards, or keeping it and later changing it from another goroutine, the SDK uses the changed value. The probe blanked `tok.AccessToken` in the callback, and every following request was sent with `Authorization: Bearer` (empty), with a refresh on every call. Changing it later from another goroutine is also a data race with `SetAuthHeader`. `ForUser` promises "modifies neither c nor token" for the input token, but nothing protects the token it hands out.
**Fix:** Hand the callback a copy:
```go
if !s.persisted {
	handed := *token
	if err := s.onRefresh(context.Background(), &handed); err != nil {
		return nil, fmt.Errorf("refresh callback: %w", err)
	}
	s.persisted = true
}
```
(`Raw` stays shared in a shallow copy. Document that, or set `handed.Raw = nil` if `Raw` is not part of the contract.)

### WR-05: `do` fails on a 2xx response with an empty body when `out` is non-nil

**File:** `request.go:39-44`
**Issue:** `json.NewDecoder(resp.Body).Decode(out)` returns `io.EOF` for an empty body, so a `204 No Content`, or a `200`/`201`/`202` with no body, returns `monerium: DELETE /x: decode response: EOF`. The probe reproduced this. The request succeeded on the server, but the caller sees a failure. For order and webhook-subscription calls in later phases, that invites a manual retry of a money-moving POST, which the project forbids the SDK from doing. `do` is the request core that every later endpoint uses, so this is a defect in shared code, not in one endpoint.
**Fix:**
```go
if out == nil || resp.StatusCode == http.StatusNoContent {
	return nil
}
if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
	if errors.Is(err, io.EOF) {
		return nil // empty 2xx body: nothing to decode
	}
	return fmt.Errorf(...)
}
```
Add a `TestDoEmptySuccessBody` case.

### WR-06: CI job has no `timeout-minutes`

**File:** `.github/workflows/ci.yml:12-13`
**Issue:** The `test` job sets no `timeout-minutes`, so a hung test gets GitHub's 360-minute default. Hangs are plausible here: tests block on unbuffered handoffs (see IN-04), `startBlockingServer`, and a `sudo sysctl` / `unshare` setup that can stall. Each hang burns runner minutes and holds the PR check for six hours.
**Fix:**
```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    timeout-minutes: 15
```
You can also pass `-timeout 5m` to `go test`.

### WR-07: `AmountFromRat` returns amounts that the SDK's own validator rejects, and panics on nil

**File:** `amount.go:40-45`
**Issue:** `AmountFromRat` returns `Amount(r.FloatString(decimals))` without validation. A negative `r` yields `"-1.50"`, which `ParseAmount` rejects ("want digits with an optional fractional part"); the probe confirmed this. A nil `r` panics inside `FloatString`. Callers who do arithmetic (for example fee subtraction) and convert back get a typed `Amount` that looks valid but carries a sign. Phase 3 order requests will then send it to Monerium or embed it in a signature message. The type exists to stop this class of money-formatting bug.
**Fix:** Return an error, which is acceptable at v0.x:
```go
func AmountFromRat(r *big.Rat, decimals int) (Amount, error) {
	if r == nil || r.Sign() < 0 {
		return "", errors.New("monerium: amount must be a non-negative number")
	}
	return Amount(r.FloatString(decimals)), nil
}
```
At minimum, document that the result must be checked with `ParseAmount`.

## Info

### IN-01: Unreachable error branches in `Exchange` and `Amount.Rat`

**File:** `exchange.go:33-36`, `amount.go:33-36`
**Issue:** `Exchange` parses `c.tokenURL` again on every call only to get its path. The string is `baseURL + tokenPath`, built from a URL that `normalizeEnvironment` already parsed (`environment.go:35`, `client.go:60`), so the error branch cannot run. Likewise `Amount.Rat` checks `isDecimal` first, so `big.Rat.SetString` cannot return `!ok`.
**Fix:** Store the token path on `Client` (or use `tokenPath` together with the base path) and drop the parse. In `Rat`, ignore `ok` with a short comment, or keep the guard with a comment explaining why it exists.

### IN-02: The zero-value `Client` panics on use

**File:** `client.go:22-39`, `request.go:79`
**Issue:** `Client` is an exported struct, so `var c monerium.Client; c.AuthContext(ctx)` compiles. It builds a relative URL and then panics on the nil `c.httpClient` in `send`. The godoc does not say that the zero value is unusable.
**Fix:** Add "The zero value is not usable; create a Client with [NewClient]." to the `Client` doc. Alternatively, have `send` return an error when `c.httpClient == nil`.

### IN-03: The default client shares `http.DefaultTransport`, contrary to the docs

**File:** `client.go:77-82`, `doc.go:19-20`
**Issue:** `resolveHTTPClient` returns `&http.Client{Timeout: defaultTimeout}` with a nil `Transport`, so every SDK client uses the process-wide `http.DefaultTransport` and its connection pool and proxy settings. Anything else in the process that changes `http.DefaultTransport` changes the SDK too. `doc.go` says the client is "never one shared with other clients", and the stack decision in CLAUDE.md says "with `http.DefaultTransport` cloned".
**Fix:** `&http.Client{Timeout: defaultTimeout, Transport: http.DefaultTransport.(*http.Transport).Clone()}`. Or change the doc wording to say that only the `*http.Client` is not shared.

### IN-04: The capture-server channel holds one request, so a regression hangs instead of failing

**File:** `setup_test.go:40-46`
**Issue:** `captured` has capacity 1, and each test reads it once. If a regression makes the SDK send a second request (for example a retry or a duplicated token fetch, which `TestNoRetry*`-style tests are meant to catch), the handler blocks forever on the send. `srv.Close` in `t.Cleanup` then waits for that handler, so the test hangs until the 10-minute `go test` timeout instead of failing with a clear assertion.
**Fix:** Use a non-blocking send that records an error:
```go
select {
case captured <- req:
default:
	t.Errorf("unexpected extra request %s %s", r.Method, r.URL.Path)
}
```

### IN-05: `WithCredentials` checks the trimmed values but stores the untrimmed ones

**File:** `auth.go:41-47`
**Issue:** `WithCredentials` validates `strings.TrimSpace(c.ClientID)` and `strings.TrimSpace(c.ClientSecret)` but stores `c` unchanged. A value read from an env file with a trailing newline or space passes validation and is sent as-is, which produces an opaque `invalid_client` from `/auth/token`.
**Fix:** Either reject values that differ from their trimmed form ("client ID has leading or trailing whitespace"), or document that values are sent exactly as given.

### IN-06: Secret redaction misses the JSON-escaped form

**File:** `redact.go:90-98`
**Issue:** `redactSecrets` replaces the raw and `url.QueryEscape` forms of each secret. A token-endpoint JSON body that echoes the secret, code or verifier holds it JSON-escaped: `<`, `>`, `&` become `<...`, and `"` and `\` are backslash-escaped. Such an echo survives into `APIError`/`RetrieveError.Body`. Monerium client secrets and PKCE verifiers are probably alphanumeric (verifiers are base64url), so the risk is low. The refresh token and authorization code formats are not under the SDK's control, though.
**Fix:** Also replace the JSON-escaped form: `b, _ := json.Marshal(secret); text = strings.ReplaceAll(text, string(b[1:len(b)-1]), redacted)`. Add a test with a secret containing `<&"`.

---

_Reviewed: 2026-12-12T10:05:14Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
