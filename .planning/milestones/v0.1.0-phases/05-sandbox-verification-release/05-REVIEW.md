---
phase: 05-sandbox-verification-release
reviewed: 2026-12-13T09:22:03Z
depth: standard
files_reviewed: 33
files_reviewed_list:
  - .github/workflows/ci.yml
  - .golangci.yml
  - AGENTS.md
  - client.go
  - doc.go
  - examples/link-address/main.go
  - examples/link-address/main_test.go
  - examples/redeem-order/main.go
  - examples/redeem-order/main_test.go
  - examples/webhook-receiver/main.go
  - examples/webhook-receiver/main_test.go
  - go.mod
  - integration/address_test.go
  - integration/auth_test.go
  - integration/client_test.go
  - integration/env_test.go
  - integration/go.mod
  - integration/iban_test.go
  - integration/order_test.go
  - integration/README.md
  - integration/signer_test.go
  - integration/webhook_test.go
  - moneriumtest/doc.go
  - moneriumtest/example_test.go
  - moneriumtest/lists_test.go
  - moneriumtest/raw_test.go
  - moneriumtest/server.go
  - moneriumtest/server_test.go
  - moneriumtest/status_test.go
  - moneriumtest/types.go
  - moneriumtest/user_test.go
  - README.md
  - RELEASING.md
findings:
  critical: 1
  warning: 5
  info: 7
  total: 13
  necessity: 1
status: issues_found
---

# Phase 5: Code Review Report

**Reviewed:** 2026-12-13T09:22:03Z
**Depth:** standard
**Files Reviewed:** 33
**Status:** issues_found

## Summary

I reviewed what factory jobs 045, 046, 047 and 048 changed, plus commit 23d5764 (the retraction):
- the nested `integration/` module and its README;
- the three `examples/` programs and their tests;
- package `moneriumtest`;
- the CI workflow and `.golangci.yml`;
- README.md and RELEASING.md;
- the Phase 5 parts of AGENTS.md, doc.go, client.go (`version`) and go.mod (`retract`).

The baseline is green. These all pass, and every file is under 300 lines:
- root: `go vet ./...`, `go test -race -count=1 ./examples/... ./moneriumtest/`, `gofmt -l .` and `golangci-lint run ./...`;
- `integration/`: `go vet`, `go test` (sandbox tests skip) and `golangci-lint`.

I checked these and found them sound:
- the EIP-191 signer (V + 27, recovery round-trip);
- `requireEnv` (it never prints values);
- `loadWallet`, which does not print the key-parse error;
- webhook test cleanup order: the subscription is deactivated before the server shuts down;
- `moneriumtest` locking and `json.RawMessage` pass-through;
- the network-blocked CI step.

The main problems are in the release state, not the Go code. I checked them against the live module proxy and the origin remote:
- **The retraction does not work for everyone.** Tag `v0.1.1` is in the proxy, but it has been deleted from `origin`. With `GOPROXY=direct`, `go get` installs v0.1.0 silently and shows no retraction (CR-01).
- **The README install command fails.** With every published version retracted, `go get github.com/massigerardi/monerium-sdk` now ends with `no matching versions for query "upgrade"` (WR-01).
- **RELEASING.md still describes v0.1.0.** It says nothing about keeping the `retract` directive. The orchestrator assumed the next real release must drop the retract line; that is wrong. The go command reads retractions only from the go.mod of the latest version, so dropping the line in v0.1.2 would un-retract v0.1.0 and v0.1.1 (WR-02).

## Narrative Findings (AI reviewer)

## Critical Issues

### CR-01: The v0.1.1 tag was deleted from origin, so the retraction is invisible to direct-mode consumers

**File:** `go.mod:7-8` (and the rule in `RELEASING.md:46`)
**Issue:** v0.1.1 is the version that carries `retract [v0.1.0, v0.1.1]`. Commit 23d5764 is on `origin/main`, and `proxy.golang.org` serves v0.1.1 with Origin `refs/tags/v0.1.1` at `23d5764f…`. But `git ls-remote origin 'refs/tags/*'` lists only `v0.1.0`. The v0.1.1 tag exists only locally; the UAT note says the GitHub release was deleted, probably with `--cleanup-tag`. The result, which I checked:
- **Through the proxy:** `go list -m -retracted -versions` shows `v0.1.0 v0.1.1`, and both are retracted.
- **With `GOPROXY=direct`:** `go list -m -retracted -versions` shows only `v0.1.0`. `GOPROXY=direct go get github.com/massigerardi/monerium-sdk` prints `go: added github.com/massigerardi/monerium-sdk v0.1.0` with no retraction warning.

So `GOPRIVATE`/`GONOPROXY` users, direct mode, and corporate proxies that mirror from VCS all get exactly the untested version the retraction exists to hide. The origin repo also no longer matches what the proxy and checksum DB recorded, and RELEASING.md step 8 ("never move, delete or re-push" a pushed tag) has been broken.
**Fix:** Push the existing local annotated tag back. It points at the same commit the proxy recorded, so the module hash is unchanged:
```sh
git push origin v0.1.1
GOPROXY=direct go list -m -retracted -versions github.com/massigerardi/monerium-sdk   # want: v0.1.0 v0.1.1
```
In RELEASING.md, add that removing a GitHub release must not delete its tag: use `gh release delete vX.Y.Z` without `--cleanup-tag`.

## Warnings

### WR-01: The README install command fails now that every published version is retracted

**File:** `README.md:11-19`
**Issue:** `go get github.com/massigerardi/monerium-sdk` resolves `@upgrade`, which skips retracted versions. I ran it in a fresh module through the default proxy with go1.27.4, and it fails with `go: github.com/massigerardi/monerium-sdk: no matching versions for query "upgrade"`. Nothing in the README says that no release is installable yet. The Quick start and the Examples section assume the module installs.
**Fix:** Add a status note until v0.1.2 ships, for example:
```markdown
**Status:** pre-1.0. v0.1.0 and v0.1.1 are retracted (not yet tested in production); there is no installable release yet. Until one is published, use `go get github.com/massigerardi/monerium-sdk@main`.
```
Remove the note when the first non-retracted version is tagged.

### WR-02: RELEASING.md does not cover the retraction, and its v0.1.0 examples are now wrong

**File:** `RELEASING.md:3, 21-24, 29-43, 46-50`
**Issue:** Every command uses `v0.1.0`, a version that is published, retracted and cannot be re-tagged. Step 4 says `version` must be `0.1.0`, but client.go now holds `0.1.1`, a version that retracts itself. Nothing says that `retract` directives add up over releases. The go command applies only the retractions in the go.mod of the **latest** version. So a v0.1.2 that drops `retract [v0.1.0, v0.1.1]`, which is what the orchestrator's note assumes, would un-retract both versions. A later edit that widened the range to cover the version being released would retract the new release too. No step checks for either mistake.
**Fix:**
- Use `vX.Y.Z` in the examples (or v0.1.2) and state that the next version must be above v0.1.1.
- In step 4, require bumping `version` to the new tag, for example `0.1.2`.
- Add a step before tagging: "go.mod's `retract` directives are cumulative. Keep every existing one, and check that the version being released is not inside any retracted range."
- After step 6, add `go list -m -retracted -versions github.com/massigerardi/monerium-sdk` so the maintainer confirms the new version is listed and not retracted.

### WR-03: No CI job sets `timeout-minutes`

**File:** `.github/workflows/ci.yml:12, 51, 81`
**Issue:** `test`, `lint` and `vuln` all have `runs-on:` and no job-level `timeout-minutes`. A hung step, such as `unshare` or a test stuck on the race detector, holds the runner for the 6-hour default.
**Fix:** Add `timeout-minutes: 15` (or another bound you pick) to each of the three jobs.

### WR-04: redeem-order treats every PlaceOrder failure as ambiguous, and gives no way to re-place with the same ID

**File:** `examples/redeem-order/main.go:13-16, 136-139, 189-214`
**Issue:** On any error, `reportFailedOrder` looks the order up. On a 404 it prints "The outcome is inconclusive … do not place it again with a new ID." The PlaceOrder doc (`order_place.go`) limits that advice to timeouts, transport errors and 5xx. A definitive 4xx `*APIError` (400, 401, 422) means the order was not placed. The likeliest interactive failure is 422: the user takes more than about 5 minutes to sign, so the message timestamp is stale. The program then tells the user not to retry with a new ID. Yet the program always lets PlaceOrder generate a fresh ID and has no flag to reuse one, so following its advice is impossible. Users copy this example into production, and the wrong lesson spreads with it.
**Fix:**
- Treat a non-2xx `*APIError` with `StatusCode < 500`, other than 408, 409 and 429, as a rejection. Print "Monerium rejected the order; it was not placed. Fix the input and run again." and skip the lookup.
- Look the order up only for transport errors, 5xx, 408, 409 and 429.
- Add an optional `-id` flag that sets `PlaceOrderRequest.ID`, so a re-placement after an inconclusive outcome can reuse `result.ID`.
```go
if apiErr, ok := errors.AsType[*monerium.APIError](err); ok && definitiveRejection(apiErr.StatusCode) {
	return fmt.Errorf("order %s rejected, not placed: %w", result.ID, err)
}
return reportFailedOrder(ctx, client, result.ID, err, out)
```
Add a test with a 422 POST that asserts no GET and no "inconclusive" text.

### WR-05: TestRedeemOrder's count-delta check is flaky across runs, and the second POST is never asserted

**File:** `integration/order_test.go:44, 72-79`
**Issue:** The test asserts `after == before+1` over every order on the shared funded wallet. Any other order created on that address in between fails the run: a second suite run (another maintainer, or a re-run) or an incoming issue order. The test that guards tagging is therefore not reliable. The second `PlaceOrder` with the same ID is only logged (`t.Logf`), so a 2xx that returns a different order is never flagged.
**Fix:** Tag each run's order with a unique memo and count only those orders. This also catches a duplicate that Monerium created with a different ID:
```go
order.Memo = "sdk-it-" + hex.EncodeToString(random[:8])
...
orders, err := client.ListOrders(t.Context(), &monerium.ListOrdersOptions{Address: w.address, Memo: memo})
if len(orders) != 1 { t.Fatalf(...) }
```
Also assert that the second call either returns a non-nil error or a result with `Order == nil || Order.ID == result.ID`.

## Info

### IN-01: `Server.Respond` accepts invalid status codes, and they fail later at request time

**File:** `moneriumtest/server.go:76-84, 146-153`
**Issue:** `Respond` panics at registration when a body cannot be encoded, but it accepts any status. For a status below 100 or above 999 (for example a zero-value `status` from a table test), `w.WriteHeader` panics inside the handler (`net/http` `checkWriteHeaderCode`). The server recovers and drops the connection, so the client returns an EOF transport error far from the faulty `Respond` call.
**Fix:** In `Respond`, `if status < 100 || status > 999 { panic(fmt.Sprintf("moneriumtest: Respond %s %s: invalid status %d", method, path, status)) }`.

### IN-02: Impossible-state guard: the `notFound` marshal error

**File:** `moneriumtest/server.go:105-113, 131-143`
**Category:** necessity
**Issue:** `notFound` marshals an `Error` with only `int`, `string` and `map[string]string` fields (`moneriumtest/types.go:8-18`), which `encoding/json` cannot fail to encode. The error return and the `http.Error(…, 500)` branch in `serveHTTP` cannot run. I rate this Info and not Warning, because the project convention to handle every error explicitly explains why the guard is there.
**Fix:** Optional. Drop the error return, or build the 404 body with a helper that has no error path. Leaving it is acceptable under the project's error-handling convention.

### IN-03: `linkedWallet` does not check that the address is linked on `MONERIUM_CHAIN`

**File:** `integration/client_test.go:40-43`
**Issue:** Any successful `GetAddress` counts as "linked". If the test wallet was linked earlier on a different chain, the IBAN, redeem and webhook tests continue and fail later with a less obvious API error. This applies only if Monerium links per chain. `Address.Chains` exists for exactly this information.
**Fix:** `if err == nil && slices.Contains(linked.Chains, w.chain) { return w }`. Otherwise link the address, or fail with a message naming the chain.

### IN-04: webhook-receiver sets only `ReadHeaderTimeout`

**File:** `examples/webhook-receiver/main.go:65`
**Issue:** The body read is bounded in size (`MaxBytesReader`) but not in time, so a slow client can hold a connection open indefinitely. The example is meant to be copied into production; its doc comment already gives production advice about the dedup store.
**Fix:** Also set `ReadTimeout`, `WriteTimeout` and `IdleTimeout`, for example 15s, 15s and 60s.

### IN-05: The example tests import `golang.org/x/oauth2`, which AGENTS.md says examples do not

**File:** `examples/link-address/main_test.go:13`, `examples/redeem-order/main_test.go:14`, `AGENTS.md:11`
**Issue:** AGENTS.md says the examples "import only the SDK and the stdlib", but both tests import `oauth2` for `StaticTokenSource`. This is harmless, since the root module already requires oauth2, but the convention text is inaccurate.
**Fix:** Change AGENTS.md to "`main.go` imports only the SDK and the stdlib", or build the test client with `moneriumtest`/`WithCredentials`.

### IN-06: redeem-order accepts a zero amount

**File:** `examples/redeem-order/main.go:149-152`
**Issue:** `ParseAmount` accepts `"0"` and `"0.00"`. The user is asked to sign "Send EUR 0 to …", and Monerium then rejects the order. With WR-04 unfixed, the program also reports that rejection as inconclusive. The PlaceOrder doc tells callers to add their own limits.
**Fix:** After `ParseAmount`, reject amounts below 0.01: `if amount.Rat().Cmp(big.NewRat(1, 100)) < 0 { return …, fmt.Errorf("amount %s is below 0.01", amount) }`.

### IN-07: The sandbox suite never runs in CI

**File:** `.github/workflows/ci.yml:3-6`
**Issue:** The stack plan in CLAUDE.md calls for a `workflow_dispatch` or nightly integration job with sandbox secrets. Only the offline skip run exists, so drift in the sandbox API is caught only when a human runs RELEASING step 3.
**Fix:** Add a `workflow_dispatch` and `schedule` job that runs `cd integration && go test -count=1 -v ./...` with repository secrets and never runs on fork PRs. Alternatively, record in AGENTS.md that this is deliberately manual.

---

_Reviewed: 2026-12-13T09:22:03Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
