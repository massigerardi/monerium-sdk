---
phase: 05-sandbox-verification-release
verified: 2026-12-13T09:55:11Z
status: human_needed
score: 2/4 must-haves verified
covered_files: [".github/workflows/ci.yml", ".golangci.yml", "AGENTS.md", "README.md", "RELEASING.md", "client.go", "doc.go", "examples/link-address/main.go", "examples/link-address/main_test.go", "examples/redeem-order/main.go", "examples/redeem-order/main_test.go", "examples/webhook-receiver/main.go", "examples/webhook-receiver/main_test.go", "go.mod", "integration/README.md", "integration/address_test.go", "integration/auth_test.go", "integration/client_test.go", "integration/env_test.go", "integration/go.mod", "integration/iban_test.go", "integration/order_test.go", "integration/signer_test.go", "integration/webhook_test.go", "moneriumtest/doc.go", "moneriumtest/example_test.go", "moneriumtest/lists_test.go", "moneriumtest/raw_test.go", "moneriumtest/server.go", "moneriumtest/server_test.go", "moneriumtest/status_test.go", "moneriumtest/types.go", "moneriumtest/user_test.go"]
covered_digest: "v4:sha256:24f269de98b0af16b3448494f7cce50bb399ed993dca07bcedfdfaafb297c804"
behavior_unverified: 1
overrides_applied: 0
overrides:
  - must_have: "README, godoc and CI (Go 1.26/1.27 matrix, golangci-lint, govulncheck) are green, and v0.1.0 is tagged only after the sandbox suite has passed"
    reason: "v0.1.0 was tagged after the live sandbox pass and published to proxy.golang.org, then deliberately retracted with v0.1.1 (go.mod retract [v0.1.0, v0.1.1]) because the SDK is not yet tested in production; the first production release will be v0.1.2 or later. Accepted in 05-UAT test 6."
    accepted_by: "massi"
    accepted_at: "2026-12-13T11:00:01Z"
behavior_unverified_items:
  - truth: "With sandbox credentials set, the opt-in integration suite authenticates, links an address, requests an IBAN, places a signed redeem order that Monerium accepts (its reply echoes the client order id, GetOrder(id) finds it, and a second POST with the same id creates no second order), and receives a webhook"
    test: "At HEAD cafa971, with the variables from integration/README.md set, run `cd integration && go test -count=1 -v ./...`"
    expected: "TestAuthContext, TestLinkAddress, TestRequestIBAN, TestRedeemOrder, TestSignMessage and TestWebhookDelivery all PASS and none SKIP. In TestRedeemOrder, the second PlaceOrder with the same ID returns a 4xx *APIError or the same order (assertPlacedAgain), and ListOrders holds exactly 1 order with that ID."
    why_human: "Needs live sandbox credentials and a tunnelled webhook URL; the verifier has neither. The owner's pass (05-UAT test 2) ran at 667f9d4. Job 050 later turned the second POST from a t.Logf into a hard assertion and replaced the count-delta check (integration/order_test.go, +43/-9), and that stricter test has never run against Monerium."
human_verification:
  - test: "Re-run the live sandbox suite at HEAD (`cd integration && go test -count=1 -v ./...` with every MONERIUM_* variable from integration/README.md set)"
    expected: "All six tests PASS, none SKIP; TestRedeemOrder's new assertPlacedAgain and ordersWithID checks pass"
    why_human: "Live external service with credentials; the job 050 version of TestRedeemOrder has not run against the sandbox"
  - test: "Decide how the roadmap's 'published as v0.1.0' is recorded: v0.1.0 was tagged after the sandbox pass and resolves on proxy.golang.org, but it and v0.1.1 are retracted (go.mod `retract [v0.1.0, v0.1.1]`, 'not yet tested in production'), the GitHub release is deleted, and README says there is no installable release"
    expected: "Either record the owner's UAT test 6 acceptance as an `overrides:` entry in this file (suggested text in the report), or treat 'a usable published release' as an open gap that a v0.1.2 release closes"
    why_human: "Product and release decision; the UAT note records the acceptance in prose, but no override entry exists, and the verifier must not invent one"
  - test: "Push main (11 local commits ahead of origin/main 23d5764, including job 050's `timeout-minutes` CI change) and confirm the GitHub Actions run for HEAD is green: test (oldstable), test (stable), lint, vuln"
    expected: "All four jobs succeed on HEAD"
    why_human: "Agents do not push (AGENTS.md policy). Locally go vet, gofmt, go test -race, go mod tidy -diff and golangci-lint v2.15 are clean, but govulncheck was not run locally and CI uses golangci-lint v2.16"
---

# Phase 5: Sandbox Verification & Release Verification Report

**Phase Goal:** The SDK is proven against the live Monerium sandbox and published as `v0.1.0`, with docs, runnable examples and a fake server that other developers can test against.
**Verified:** 2026-12-13T09:55:11Z
**Status:** human_needed
**Re-verification:** No. This is the initial verification, at HEAD `cafa971`.

There are no PLAN or SUMMARY files. Factory jobs 045, 046, 047 and 048 built the phase, commit 23d5764 added the retraction, and hardening job 050 (`2290c6c`) followed. The must-haves are the 4 ROADMAP success criteria and the 4 requirements (QUAL-02, QUAL-03, QUAL-04, HELP-03).

**MVP-mode discrepancy (informational, as in Phases 1-4).** ROADMAP marks Phase 5 `Mode: mvp`, but the goal is not a user story. 05-UAT.md records that MVP user-flow framing was skipped because this is a library with no UI. This report uses standard goal-backward verification against the 4 success criteria.

**Independence from the supporting documents.** 05-UAT (6/6), 05-SECURITY (`threats_open: 0`) and 05-REVIEW-DISPOSITION (CR-01 and WR-01..05 fixed) were treated as claims. The code was read, and the root and integration suites, the examples and golangci-lint were run locally. Tags, origin, the CI runs and the module proxy were checked read-only. Two things the verifier cannot check itself are labelled as owner-reported: the live sandbox pass and the owner's acceptance of the retraction. Nothing was pushed, tagged, modified or committed.

**What the sandbox pass covers.** The owner ran the live suite before tagging v0.1.0 at `667f9d4`. `git diff --stat 667f9d4 HEAD -- integration/` shows only `integration/order_test.go` (+43/-9) and `integration/README.md` changed since. The root SDK code is unchanged apart from `client.go`'s `version` constant (0.1.0 → 0.1.1, commit 23d5764). The SDK code the owner ran is therefore the code at HEAD. So are the auth, link, IBAN, signer and webhook tests. Only TestRedeemOrder is stricter now.

## Goal Achievement

### Observable Truths

| # | Truth (ROADMAP success criterion) | Status | Evidence |
|---|-------|--------|----------|
| 1 | With sandbox credentials set, the opt-in integration suite authenticates, links an address, requests an IBAN, places a signed redeem order that Monerium accepts (its reply echoes the client order id, `GetOrder(id)` finds it, and a second POST with the same id creates no second order), and receives a webhook. Without credentials it skips. The root `go.mod` still lists only `golang.org/x/oauth2`. | PRESENT_BEHAVIOR_UNVERIFIED | **Verified locally:** `integration/` is a nested module (`integration/go.mod`, with go-ethereum v1.17.11 and `replace ../`). Each step has a real test: `TestAuthContext` (`AuthContext`, non-empty UserID), `TestLinkAddress` (fresh key, EIP-191 signature, 201 and not pending, `GetAddress` reads it back), `TestRequestIBAN` (created, pending or notModified), `TestRedeemOrder` (`result.Order.ID == result.ID`, `GetOrder(result.ID)`, a second POST with the same ID through `assertPlacedAgain`, then `ordersWithID == 1`), `TestWebhookDelivery` (`webhook.Handler` on a local listener, `CreateWebhookSubscription` with a fresh `whsec_` secret, a redeem order, a 3-minute wait for a verified `order.*` event carrying that order ID, and deactivation on cleanup). `TestSignMessage` checks V is 27 or 28 and recovers the signer's address. With no `MONERIUM_*` variables, `go vet` is clean and `go test -count=1 -v ./...` gives 5 SKIPs, each naming only the missing variables, and TestSignMessage PASS. The root `go.mod` requires only `golang.org/x/oauth2 v0.38.0`. `go mod tidy -diff` is clean in both modules, and `go list -deps ./...` at the root contains no ethereum package. **Live half:** the owner reported a pass (05-UAT test 2) at `667f9d4`, before tagging. That run predates job 050's stricter TestRedeemOrder, so the redeem assertions at HEAD have never met Monerium. See Human Verification 1. |
| 2 | A developer can start a `moneriumtest` fake server, point `NewClient` at it, and test their own code against Monerium-shaped responses. | VERIFIED | `moneriumtest/server.go` (154 lines) runs `httptest.NewServer` with a mutex-guarded route table and `Respond(method, path, status, body)`. It issues a default token for POST `/auth/token` and answers unregistered routes with a 404 `Error` that the client maps to `ErrNotFound`. `Environment()` feeds `NewClient` directly. The list envelope types are in `types.go`. `ExampleNewServer` (with `// Output: processed 10.50`) and 20 tests pass, among them `TestPartnerCredentialsGetOrder`, `TestExchangeThenForUser`, `TestForUserRefreshesExpiredToken`, `TestPlaceOrderWithRegisteredID`, `TestLinkAddressOutcomes`, `TestRequestIBANOutcomes` and `TestRespondConcurrentWithRequests`. The package doc (`moneriumtest/doc.go`) explains usage, envelopes, statelessness and the PlaceOrder ID rule. |
| 3 | A developer can run the `examples/` programs for the main flows (link address, redeem order, webhook receiver), and the godoc `Example` functions pass as tests. | VERIFIED | `examples/link-address`, `examples/redeem-order` and `examples/webhook-receiver` each have a substantive `main.go` (134, 263 and 141 lines) whose package doc gives the env vars, the flags and a `go run` line. All three `go build`. Their tests pass, driving the real flow functions against a test server: `TestLinkAddressLinked`; `TestRedeemPlaced`, `TestRedeemFailureLooksUpOnce`, `TestRedeemRejectionSkipsLookup`, `TestRedeemSendsGivenID` and `TestRedeemRejectsInvalidInput` (job 050's WR-04 fix); `TestReceiverAcceptsSignedDelivery` and `TestReceiverRejectsWrongSignature`. Across the module there are 47 godoc `Example` functions, covering `NewClient`, `LinkAddress`, `PlaceOrder`, `RedeemOrder`, `Handler`, `Sign`, `NewServer` and others. The 19 that have `// Output:` run as tests and PASS; the rest compile. |
| 4 | README, godoc and CI (Go 1.26/1.27 matrix, golangci-lint, govulncheck) are green, and `v0.1.0` is tagged only after the sandbox suite has passed. | UNCERTAIN (owner-accepted deviation on "published"; needs a recorded decision) | **README/godoc:** README covers status, quick start, auth, the flows and webhooks, and since job 050 says there is no installable release and that v0.1.0 and v0.1.1 are retracted. Every package has a `doc.go`. golangci-lint v2.15 reports 0 issues in both modules. **CI:** the workflow has a `[oldstable, stable]` test matrix (vet and race tests with the network blocked, plus the integration module offline), a lint job (gofmt, tidy, golangci-lint v2.16 for both modules) and a vuln job (govulncheck); permissions are `contents: read`. `gh run view` shows run 49090160591 (`667f9d4`) and run 49090610335 (`23d5764`) with conclusion success on all 4 jobs. HEAD is 11 commits ahead of origin/main (`23d5764`) and has no CI run (Human Verification 3). **Tag ordering:** annotated tag `v0.1.0` points at `667f9d4`. That commit's 05-UAT.md already records test 2 (live sandbox) as `pass` (updated 08:59:06Z), and the tag is dated 09:02:26Z, so the tag came after the sandbox pass. Both `v0.1.0` and `v0.1.1` are on origin (`git ls-remote`). **"Published as v0.1.0":** `go list -m ...@v0.1.0` resolves through proxy.golang.org. Both the proxy and `GOPROXY=direct` report v0.1.0 as `Retracted: "Not yet tested in production..."` (CR-01 confirmed fixed), and the GitHub release was deleted. The version was published and then deliberately withdrawn. The owner accepted this in UAT test 6, but no `overrides:` entry records it (Human Verification 2). |

**Score:** 2/4 truths verified (1 present but behaviour-unverified, 1 uncertain pending an owner decision, 0 failed).

### Suggested override for Truth 4 (not applied)

**This looks intentional.** UAT test 6 records the owner's acceptance. To make that acceptance count in this report, add it to the frontmatter:

```yaml
overrides:
  - must_have: "README, godoc and CI (Go 1.26/1.27 matrix, golangci-lint, govulncheck) are green, and v0.1.0 is tagged only after the sandbox suite has passed"
    reason: "v0.1.0 was tagged after the live sandbox pass and published to proxy.golang.org, then deliberately retracted with v0.1.1 (go.mod retract [v0.1.0, v0.1.1]) because the SDK is not yet tested in production; the first production release will be v0.1.2 or later. Accepted in 05-UAT test 6."
    accepted_by: "<owner>"
    accepted_at: "<ISO timestamp>"
```

### Deferred Items

None to defer. Phase 5 is the last phase in the roadmap, so no later phase covers the open items.

**Phase 4 deferred item.** The Standard Webhooks header set and the `id.timestamp.body` signing input are confirmed by the owner-reported sandbox pass. `TestWebhookDelivery` accepts a delivery only through `webhook.Handler`'s verifier, and `integration/webhook_test.go` is unchanged since `667f9d4`. This confirmation rests on the owner's report, not on a run by the verifier.

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `integration/go.mod`, `integration/*.go`, `integration/README.md` | Opt-in nested-module sandbox suite with a go-ethereum signer | VERIFIED (substantive, wired to the SDK via `replace ../`) | 9 files, 543 lines; env-gated skips; no `Production` |
| `moneriumtest/server.go`, `types.go`, `doc.go` | Public fake server | VERIFIED | Used by its own tests, by `ExampleNewServer` and by the example tests |
| `examples/link-address`, `examples/redeem-order`, `examples/webhook-receiver` | Runnable main-flow programs | VERIFIED | Build; tested |
| `example*_test.go`, `webhook/example_test.go`, `moneriumtest/example_test.go` | godoc Examples | VERIFIED | 47 functions; 19 with Output PASS |
| `.github/workflows/ci.yml`, `.golangci.yml` | CI matrix, lint, govulncheck | VERIFIED | Green on `667f9d4` and `23d5764`; job 050 `timeout-minutes` not yet run |
| `README.md`, `RELEASING.md`, `doc.go` | Docs and release procedure | VERIFIED | RELEASING is version-generic and has a cumulative-retract rule (WR-02 fixed) |
| `go.mod` | Only oauth2; retraction | VERIFIED | `require golang.org/x/oauth2 v0.38.0`; `retract [v0.1.0, v0.1.1]` |
| Tags `v0.1.0`, `v0.1.1` | Release tag after the sandbox pass | PRESENT (retracted) | Annotated, on origin; see Truth 4 |

Every covered file is under 300 lines; the largest is `examples/redeem-order/main.go` at 263.

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `integration` module | root SDK | `replace github.com/massigerardi/monerium-sdk => ../` | WIRED | The integration tests compile against the working-tree SDK |
| `TestWebhookDelivery` | `webhook.Handler` / `NewVerifier` | Local listener with a fresh `whsec_` secret, the same secret as in `CreateWebhookSubscription` | WIRED | Only verified `order.*` events reach the channel |
| `TestRedeemOrder` | `RedeemOrder.Request` → `PlaceOrder` → `GetOrder` → second `PlaceOrder` → `ListOrders` | One `RedeemOrder` value signed with `signMessage` | WIRED | Code path read; live behaviour at HEAD unverified (Truth 1) |
| `moneriumtest.Server.Environment()` | `monerium.NewClient` | `Environment(s.URL)`, loopback http allowed | WIRED | `ExampleNewServer` output |
| `examples/redeem-order` | `PlaceOrder`, `GetOrder` | `redeem` → `failureOutcome` → `definiteRejection` / `lookupOutcome` | WIRED | `TestRedeemRejectionSkipsLookup`, `TestRedeemFailureLooksUpOnce` |
| CI `test` job | `integration/` offline run | `cd integration && go vet && go test` inside `unshare --net` | WIRED | Green on `23d5764` |
| `go.mod` retract | Proxy and direct consumers | v0.1.1 go.mod, with the v0.1.1 tag back on origin | WIRED | `go list -m -retracted` shows the retraction both via the proxy and with `GOPROXY=direct` |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `moneriumtest.Server` responses | `response.body` | JSON the caller registers with `Respond` (stateless by design) | Yes; decoded into typed models in the tests | FLOWING |
| `TestWebhookDelivery` `orderIDs` | `order.ID` | `event.Order()` of a verified live delivery | Owner-reported only | UNVERIFIED (live) |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Root module (go1.27.4) | `go vet ./... && gofmt -l . && go test -race -count=1 ./...` | vet clean; gofmt empty; `ok` for the root, `examples/link-address`, `examples/redeem-order`, `examples/webhook-receiver`, `moneriumtest` and `webhook` | PASS |
| Integration module, no credentials | `cd integration && go vet ./... && go test -count=1 -v ./...` | vet clean; 5 SKIP naming the missing variables; `TestSignMessage` PASS; `ok` | PASS |
| Dependency footprint | `go mod tidy -diff` (both modules); `go list -deps ./...` | Tidy; root requires only oauth2; no ethereum in the root graph | PASS |
| Lint | `golangci-lint run ./...` (v2.15) in root and `integration/` | 0 issues, 0 issues | PASS |
| Examples build | `go build ./examples/<each>` | 3/3 OK | PASS |
| godoc Examples | `go test -run '^Example' -v ./...` | 19 PASS, 0 FAIL | PASS |
| CI runs | `gh run view 49090160591`, `gh run view 49090610335` | success, 4/4 jobs each (`667f9d4`, `23d5764`) | PASS |
| Retraction visible | `go list -m -retracted -json ...@v0.1.0` (proxy and `GOPROXY=direct`) | `Retracted: ["Not yet tested in production. ..."]` both ways | PASS |
| govulncheck | not installed locally | Not run locally; green in CI for `23d5764`, and go.mod/go.sum are unchanged since | SKIP |
| Live sandbox suite | needs credentials | Not run by the verifier | SKIP → Human Verification 1 |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exist and none are declared for this phase, so this step was SKIPPED.

### Requirements Coverage

| Requirement | Source | Description | Status | Evidence |
|-------------|--------|-------------|--------|----------|
| QUAL-02 | job 045 (+050) | Opt-in sandbox tests in a nested module with a go-ethereum signer, kept out of the root go.mod, covering auth, linking, IBAN, a signed redeem order and webhook delivery | SATISFIED (code); live run at HEAD pending | Truth 1 |
| QUAL-03 | jobs 046, 047 (+050) | Runnable `examples/` programs and godoc `Example` functions for the main flows | SATISFIED | Truth 3 |
| QUAL-04 | job 048 (+050), tags | README, godoc, CI (1.26/1.27, golangci-lint, govulncheck) and a `v0.1.0` tag | SATISFIED as worded (the tag exists on origin and resolves); the release is retracted, see Truth 4 / Human Verification 2 | Truth 4 |
| HELP-03 | job 047 | Public `moneriumtest` fake server package | SATISFIED | Truth 2 |

REQUIREMENTS.md maps exactly these 4 IDs to Phase 5 (lines 68, 73-75, 143, 145-147). All are accounted for, and none are orphaned.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| Phase 5 files (33) | - | TBD/FIXME/XXX/TODO/HACK/placeholder | none | The only hit is `moneriumtest/lists_test.go:43`, the BIC `EAPFESM2XXX`, a false positive |
| `integration/order_test.go` | 33-46 | `ordersWithID` counts only orders with the run's ID, so a duplicate Monerium created under a different ID would not show in the count | Info | `assertPlacedAgain` requires the second response to be a 4xx or the same order ID, which covers the realistic case. The review's memo-based count (WR-05 fix text) was not adopted |
| `moneriumtest/server.go`, `integration/client_test.go`, `examples/*` | - | IN-01..07 (Respond accepts invalid status codes, an impossible-error guard, `linkedWallet` chain check, receiver timeouts, the AGENTS.md oauth2 note, zero amount, the sandbox suite never runs in CI) | Info | `open` in 05-REVIEW-DISPOSITION.md |
| `.github/workflows/ci.yml` | - | Actions pinned by tag, not SHA; no `persist-credentials: false`; govulncheck does not scan `integration/` (T-05-20, -21, -25) | Info | Low or medium, below the block threshold; 05-SECURITY `threats_open: 0` |
| `.planning/ROADMAP.md` | 19, 98 | Phase 5 still shows unchecked / "Not started" | Info | Bookkeeping for the orchestrator's phase transition |

No blockers. 05-REVIEW-DISPOSITION records CR-01 and WR-01..05 as fixed. The checks confirm each one:

- **CR-01:** the `v0.1.1` tag is on origin, and the retraction shows with `GOPROXY=direct`.
- **WR-01:** README has the status notice.
- **WR-02:** RELEASING.md step 5 has the cumulative-retract rule.
- **WR-03:** `timeout-minutes: 15` is on all 3 jobs.
- **WR-04:** `definiteRejection`, the `-id` flag and `TestRedeemRejectionSkipsLookup` are in place.
- **WR-05:** `assertPlacedAgain` is in place. Its live run is pending.

### Human Verification Required

#### 1. Re-run the live sandbox suite at HEAD

**Test:** With every `MONERIUM_*` variable from `integration/README.md` set (and the webhook URL tunnelled to the listen address), run `cd integration && go test -count=1 -v ./...` at `cafa971`.
**Expected:** All 6 tests PASS and none SKIP. In TestRedeemOrder, the second POST with the same ID gets a 4xx or the same order, and ListOrders holds exactly one order with that ID.
**Why human:** It needs live credentials and a public webhook URL. The owner's pass predates job 050's stricter TestRedeemOrder, which turned a logged second POST into a hard assertion. If Monerium answers the duplicate POST with a 5xx or a pending result, the test now fails and RELEASING step 3 would block the next release.

#### 2. Decide how "published as v0.1.0" is recorded

**Test:** Review Truth 4. v0.1.0 was tagged after the sandbox pass and published to the proxy, then retracted together with v0.1.1. The GitHub release is deleted, and README says there is no installable release.
**Expected:** Choose one:
- Add the suggested `overrides:` entry. The phase then counts as complete with the release deferred to v0.1.2 or later.
- Keep "a usable published release" open as a gap until v0.1.2 ships.

**Why human:** This is a release-policy decision. UAT test 6 records the acceptance in prose, but an override needs the owner's name and a timestamp.

#### 3. Push main and confirm CI is green on HEAD

**Test:** Push the 11 local commits (job 050 and the docs) and watch the GitHub Actions run.
**Expected:** test (oldstable), test (stable), lint and vuln all succeed, now with `timeout-minutes: 15`.
**Why human:** Agents do not push. The local equivalents pass, but CI uses golangci-lint v2.16 (v2.15 locally) and govulncheck was not run locally.

### Gaps Summary

No failed truths, missing or stub artifacts, unwired links or blockers.

The offline half of the phase is proven from the code:

- the nested sandbox suite with its skips and the clean root `go.mod`;
- the `moneriumtest` fake server;
- three runnable, tested examples;
- 19 executed godoc Examples;
- docs, lint and a CI workflow that was green on the two pushed commits.

The tag ordering also checks out. `v0.1.0` was created after the commit that records the sandbox pass, and it is on origin.

The phase is still not `passed`, for two reasons the codebase cannot settle:

1. **"Proven against the live sandbox"** rests on the owner's report for `667f9d4`. The redeem test has since become stricter and has not run live (behaviour-unverified, Human Verification 1).
2. **"Published as v0.1.0"** holds only as tagged, published and then retracted. The owner accepted that state in UAT test 6, but no override records it (Human Verification 2).

Pushing main for a CI run on HEAD is the remaining release-hygiene step (Human Verification 3).

---

_Verified: 2026-12-13T09:55:11Z_
_Verifier: Claude (gsd-verifier)_
