---
phase: 05-sandbox-verification-release
verified: 2026-12-13T11:01:45Z
status: passed
score: 4/4 must-haves verified
covered_files: [".github/workflows/ci.yml", ".gitignore", ".golangci.yml", "AGENTS.md", "README.md", "RELEASING.md", "client.go", "doc.go", "example_orders_test.go", "examples/link-address/main.go", "examples/link-address/main_test.go", "examples/redeem-order/main.go", "examples/redeem-order/main_test.go", "examples/webhook-receiver/main.go", "examples/webhook-receiver/main_test.go", "go.mod", "iban_request.go", "iban_request_test.go", "integration/README.md", "integration/address_test.go", "integration/auth_test.go", "integration/client_test.go", "integration/env_test.go", "integration/go.mod", "integration/iban_test.go", "integration/order_test.go", "integration/sandbox-env.sh", "integration/signer_test.go", "integration/webhook_test.go", "moneriumtest/doc.go", "moneriumtest/example_test.go", "moneriumtest/lists_test.go", "moneriumtest/raw_test.go", "moneriumtest/server.go", "moneriumtest/server_test.go", "moneriumtest/status_test.go", "moneriumtest/types.go", "moneriumtest/user_test.go", "order_list.go", "order_place.go", "order_redeem.go"]
covered_digest: "v4:sha256:dcc8df326ebc35f556a1d8f8a119abfe3f82e81e77628c0b117242dffd4a3a1f"
behavior_unverified: 0
overrides_applied: 1
overrides:
  - must_have: "README, godoc and CI (Go 1.26/1.27 matrix, golangci-lint, govulncheck) are green, and v0.1.0 is tagged only after the sandbox suite has passed"
    reason: "v0.1.0 was tagged after the live sandbox pass and published to proxy.golang.org, then deliberately retracted with v0.1.1 (go.mod retract [v0.1.0, v0.1.1]) because the SDK is not yet tested in production; the first production release will be v0.1.2 or later. Accepted in 05-UAT test 6."
    accepted_by: "massi"
    accepted_at: "2026-12-13T11:00:01Z"
re_verification:
  previous_status: human_needed
  previous_score: 2/4
  gaps_closed:
    - "Truth 1 (live sandbox suite): owner re-ran the suite at c3830a5 after job 051; all six tests PASS, none skip (05-UAT test 2 note, commit 39c583c). Root SDK and integration/ code at HEAD are identical to c3830a5."
    - "Truth 4 (release): owner recorded the override for the retracted v0.1.0 (commit 82f428e); CI run 49101168428 on 39c583c is green on all 4 jobs."
  gaps_remaining: []
  regressions: []
coincidental_reliance_items:
  - truth: "With sandbox credentials set, the opt-in integration suite authenticates, links an address, requests an IBAN, places a signed redeem order that Monerium accepts (its reply echoes the client order id, GetOrder(id) finds it, and a second POST with the same id creates no second order), and receives a webhook"
    reason: undeclared-precondition
    harden: "TestRedeemOrder's ordersWithID check assumes ListOrders filtered by profile returns the newest order. Job 051 observed the unfiltered list capped at 315 orders and missing the newest one; the profile list held 12 orders. Each full run adds about 3 orders to the sandbox profile, so the profile list will eventually reach the same cap and the count check will fail spuriously. Declare the precondition in integration/README.md, or check membership with a query that cannot be capped."
---

# Phase 5: Sandbox Verification & Release Verification Report

**Phase Goal:** The SDK is proven against the live Monerium sandbox and published as `v0.1.0`, with docs, runnable examples and a fake server that other developers can test against.
**Verified:** 2026-12-13T11:01:45Z
**Status:** passed
**Re-verification:** Yes. The previous report (`5a81481`, at HEAD `cafa971`) was `human_needed` with a score of 2/4. This one runs at HEAD `82f428e`.

There are no PLAN or SUMMARY files. Factory jobs 045 to 048 built the phase, commit 23d5764 added the retraction, and two follow-up jobs came after: hardening job 050 (`2290c6c`) and sandbox-findings job 051 (`c3830a5`). The must-haves are the 4 ROADMAP success criteria and the 4 requirements (QUAL-02, QUAL-03, QUAL-04, HELP-03).

**MVP-mode discrepancy (informational, unchanged).** ROADMAP marks Phase 5 `Mode: mvp`, but the goal is not a user story. 05-UAT.md records that MVP framing was skipped because this is a library with no UI, so this report uses standard goal-backward verification.

## What changed since the previous report

`git diff --stat cafa971 HEAD` shows these changes:

- **Job 051 code.** `iban_request.go` now maps a 400 whose message starts with "IBAN already requested or provisioned" to `IBANRequestNotModified`, and `iban_request_test.go` gains 3 new tests or cases.
- **Godoc only.** `order_list.go`, `order_place.go`, `order_redeem.go` and `doc.go` changed comments only.
- **Example.** `example_orders_test.go` now filters `ListOrders` by `Profile`.
- **Integration tests.** `integration/order_test.go` lists by profile and takes the amount as a parameter. `integration/webhook_test.go` places an EUR 2 order.
- **Env loader.** `integration/sandbox-env.sh` and its tracked template were added. `.gitignore` now ignores local env files.
- **Docs.** `integration/README.md` and `AGENTS.md` were updated.
- **Planning.** Commit `39c583c` updated 05-UAT.md, and commit `82f428e` added the override.

`git diff --stat c3830a5 HEAD` touches only `.planning/` (05-UAT.md and 05-VERIFICATION.md). The code the owner ran live is therefore byte-identical to HEAD.

## Goal Achievement

### Observable Truths

| # | Truth (ROADMAP success criterion) | Status | Evidence |
|---|-------|--------|----------|
| 1 | With sandbox credentials set, the opt-in integration suite authenticates, links an address, requests an IBAN, places a signed redeem order that Monerium accepts (its reply echoes the client order id, `GetOrder(id)` finds it, and a second POST with the same id creates no second order), and receives a webhook. Without credentials it skips. The root `go.mod` still lists only `golang.org/x/oauth2`. | VERIFIED (live half owner-reported; coincidental-reliance advisory) | See the breakdown below the table. |
| 2 | A developer can start a `moneriumtest` fake server, point `NewClient` at it, and test their own code against Monerium-shaped responses. | VERIFIED | Regression check passed: `moneriumtest/` is unchanged since `cafa971`, `go test -race ./moneriumtest` is ok, and `ExampleNewServer` passes. |
| 3 | A developer can run the `examples/` programs for the main flows (link address, redeem order, webhook receiver), and the godoc `Example` functions pass as tests. | VERIFIED | Regression check passed: the 3 example packages pass `go test -race`. `go test -run '^Example' -v ./...` gives 19 PASS and 0 FAIL. `ExampleClient_ListOrders` now filters by `Profile`, matching the new guidance, and `go vet` is clean. |
| 4 | README, godoc and CI (Go 1.26/1.27 matrix, golangci-lint, govulncheck) are green, and `v0.1.0` is tagged only after the sandbox suite has passed. | PASSED (override) | Override: "v0.1.0 was tagged after the live sandbox pass and published to proxy.golang.org, then deliberately retracted with v0.1.1 ... the first production release will be v0.1.2 or later." Accepted by massi on 2026-12-13T11:00:01Z, in commit `82f428e` by the owner, whose timestamp matches `accepted_at`. See the breakdown below the table. |

**Score:** 4/4 truths verified (3 VERIFIED, 1 PASSED (override)), 0 behaviour-unverified, 0 failed.

**Truth 1 evidence.**

- **Verified locally at HEAD:**
  - `integration/` is a nested module, with go-ethereum and `replace ../`.
  - With no `MONERIUM_*` variables set, `go vet` is clean and `go test -count=1 -v ./...` gives 5 SKIPs, each naming only its missing variables. `TestSignMessage` passes.
  - The root `go.mod` requires only `golang.org/x/oauth2 v0.38.0`, and `go mod tidy -diff` is clean in both modules.
  - `TestRedeemOrder` checks, in order: that `result.Order.ID == result.ID`; that `GetOrder(result.ID)` finds the order and it has a non-empty `Profile`; a second `PlaceOrder` with the same ID through `assertPlacedAgain`, which requires a 4xx or the same order; and `ordersWithID(profile) == 1`.
  - `TestRequestIBAN` accepts the outcomes created, pending and notModified. The SDK now maps the sandbox's 400 to notModified: `TestRequestIBANStatus/400_already_requested`, `TestRequestIBANAlreadyRequestedSentOnce` and `TestRequestIBANOtherBadRequestMessage` pass, so any other 400 still returns `*APIError`.
- **Live half:** the previous human-verification item asked for a live re-run.
  - The owner did it. 05-UAT test 2 records that the run at `69ceeab` failed 3 of 6, that job 051 fixed the causes, and that the re-run at `c3830a5` passed all six tests with none skipped. `TestRequestIBAN` returned notModified, and `TestRedeemOrder`'s same-ID and profile-list checks and `TestWebhookDelivery` passed.
  - Job 051's spec lists sandbox observations that only a live run produces: the exact 400 body, 315 orders unfiltered against 12 by profile, and the "Duplicate order" refusal. Those observations match the code changes.
  - The verifier has no credentials, so the live half rests on the owner's recorded run. That run covers byte-identical code.

**Truth 4 evidence (evaluated before the override applied).**

- **Met:**
  - **CI:** `gh run view 49101168428` shows head `39c583c` (= origin/main per `git ls-remote`), event push, conclusion success on all 4 jobs: vuln, lint, test (oldstable), test (stable). `82f428e` is local-only and changes only `.planning/`.
  - **Local checks:** `go vet`, `gofmt -l`, `go test -race -shuffle=on` and `go mod tidy -diff` are clean in the root module. golangci-lint v2.15 reports 0 issues in both modules.
  - **Tag ordering:** annotated tag `v0.1.0` → `667f9d4` came after that commit's 05-UAT test 2 pass, and `v0.1.0` and `v0.1.1` are both on origin.
  - **Retraction:** `go list -m -retracted -json ...@v0.1.0` returns `Retracted: ["Not yet tested in production. ..."]`.
- **Not met as worded:**
  - The goal says "published as v0.1.0". v0.1.0 is retracted, the GitHub release is deleted, and README says there is no installable release.
  - The retraction is now also justified on substance. v0.1.0 lacks job 051's fix for the IBAN 400, so the code proven live at `c3830a5` has no published version yet.

### Deferred Items

None. Phase 5 is the last phase in the roadmap.

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `integration/go.mod`, `integration/*_test.go`, `integration/README.md` | Opt-in nested-module sandbox suite | VERIFIED | Env-gated skips; README matches job 051 (EUR 1 / EUR 2, about 4 EURe, profile-filtered check, the 400 as not modified) |
| `integration/sandbox-env.sh` + tracked template | Local credential loader | VERIFIED | Sources a gitignored file and reports only the names of empty variables, never values. `git ls-files integration` tracks only the `*.example` template |
| `iban_request.go` | RequestIBAN maps 304 and the sandbox 400 to notModified | VERIFIED | `isIBANAlreadyRequested` runs after `doStatus` using an unexported prefix constant; request core unchanged; 87 lines |
| `order_list.go`, `order_place.go`, `order_redeem.go`, `doc.go` | Sandbox-behaviour godoc | VERIFIED | Comments only; caveats on address filter, capped list, "Duplicate order" by message |
| `moneriumtest/*` | Public fake server | VERIFIED | Unchanged; tests pass |
| `examples/*` | Runnable main-flow programs | VERIFIED | Unchanged; tests pass |
| `.github/workflows/ci.yml`, `.golangci.yml` | CI matrix, lint, govulncheck | VERIFIED | Run 49101168428 green, 4/4 jobs |
| `README.md`, `RELEASING.md`, `go.mod` | Docs, release procedure, retraction | VERIFIED | `retract [v0.1.0, v0.1.1]`; only oauth2 required |
| Tags `v0.1.0`, `v0.1.1` | Tag after the sandbox pass | PRESENT (retracted, covered by the override) | On origin |

Every covered file is under 300 lines. The largest are `examples/redeem-order/main.go` (263) and `doc.go` (252).

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `RequestIBAN` | `IBANRequestNotModified` | `isNotModified(err) \|\| isIBANAlreadyRequested(err)` after `doStatus` | WIRED | Unit tests pass; owner's live run got notModified |
| `TestRedeemOrder` | `ListOrders{Profile: order.Profile}` | profile taken from `GetOrder` | WIRED | Fails clearly when the profile is empty |
| `TestWebhookDelivery` | `signedRedeemOrder(..., "2")` | Different amount, so the signed message differs from TestRedeemOrder's | WIRED | Avoids the message-based "Duplicate order" refusal |
| `integration` module | root SDK | `replace ... => ../` | WIRED | Compiles against the working-tree SDK |
| `moneriumtest.Server.Environment()` | `monerium.NewClient` | `Environment(s.URL)` | WIRED | Unchanged |
| `go.mod` retract | Proxy consumers | v0.1.1 go.mod | WIRED | Retraction visible via the proxy |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `moneriumtest.Server` responses | `response.body` | JSON the caller registers with `Respond` | Yes | FLOWING |
| `TestWebhookDelivery` `orderIDs` | `order.ID` | `event.Order()` of a verified live delivery | Owner-reported live pass at `c3830a5` | FLOWING (owner-reported) |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Root module (go1.27.4) | `go vet ./... && gofmt -l . && go test -race -shuffle=on -count=1 ./...` | vet clean; gofmt empty; 6 packages `ok` | PASS |
| IBAN 400 mapping | `go test -count=1 -run TestRequestIBAN -v .` | 6 tests, incl. `400_already_requested`, `AlreadyRequestedSentOnce`, `OtherBadRequestMessage`, PASS | PASS |
| Integration module, no credentials | `cd integration && go vet ./... && go test -count=1 -v ./...` | 5 SKIP naming the missing variables, `TestSignMessage` PASS | PASS |
| Tidy / footprint | `go mod tidy -diff` (both modules) | Clean; root requires only oauth2 | PASS |
| Lint | `golangci-lint run ./...` (v2.15), root and `integration/` | 0 issues, 0 issues | PASS |
| godoc Examples | `go test -run '^Example' -v ./...` | 19 PASS, 0 FAIL | PASS |
| CI on pushed main | `gh run view 49101168428 --json headSha,conclusion` | `39c583c`, success; vuln, lint, test oldstable, test stable all succeed | PASS |
| Retraction | `go list -m -retracted -json ...@v0.1.0` | `Retracted` present | PASS |
| Live sandbox suite | needs credentials | Not run by the verifier; owner's run at `c3830a5` (= HEAD code) is 6/6 PASS | owner-reported |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exist and none are declared, so this step was SKIPPED.

### Requirements Coverage

| Requirement | Source | Description | Status | Evidence |
|-------------|--------|-------------|--------|----------|
| QUAL-02 | jobs 045, 050, 051 | Opt-in nested-module sandbox tests with a go-ethereum signer covering auth, linking, IBAN, signed redeem order and webhook delivery | SATISFIED | Truth 1 |
| QUAL-03 | jobs 046, 047, 050, 051 | Runnable `examples/` and godoc `Example` functions | SATISFIED | Truth 3 |
| QUAL-04 | job 048, tags | README, godoc, CI and a `v0.1.0` tag | SATISFIED as worded: the tag exists on origin. The release is retracted under the override | Truth 4 |
| HELP-03 | job 047 | Public `moneriumtest` fake server | SATISFIED | Truth 2 |

REQUIREMENTS.md maps exactly these 4 IDs to Phase 5, and all four are marked Complete. None are orphaned.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| Files changed since `cafa971` | - | TBD/FIXME/XXX/TODO/HACK | none | No matches |
| `iban_request.go` | 12, 96 | The 400 is recognised by prefix-matching Monerium's message text | Info | Documented in the godoc, AGENTS.md and doc.go. If Monerium rewords the message, the response falls back to `*APIError`, which fails safe |
| `integration/order_test.go` | 35-47, 116 | `ordersWithID` assumes the profile-filtered list is not capped | Info (advisory) | See `coincidental_reliance_items`. This can make the test fail spuriously later; it does not affect the SDK |
| `moneriumtest`, `examples`, CI | - | IN-01..07 and T-05-20/-21/-25 (carried from the previous report) | Info | Still `open` / below threshold in 05-REVIEW-DISPOSITION and 05-SECURITY |
| `.planning/ROADMAP.md` | 19 | Phase 5 still unchecked | Info | Bookkeeping for the orchestrator's phase transition |
| `05-UAT.md` | 6 | `updated: 2026-12-13T15:00:00Z` is later than the commit that wrote it (`39c583c`, 10:58Z) | Info | Hand-entered timestamp; no effect on the verdict |

There are no blockers and no unreferenced debt markers. The evidence gate (re-verification) found no new-scope blocker candidates, so `advisory:` is empty.

### Advisory (New Scope, Unevidenced)

None.

### Human Verification Required

None. All three items from the previous report are resolved:

1. **Live sandbox re-run at HEAD.** The owner re-ran it at `c3830a5`: 6/6 PASS, none skipped. HEAD's code is identical.
2. **The "published as v0.1.0" decision.** It is recorded as an `overrides:` entry by the owner in `82f428e`.
3. **Push main and get a green CI run.** main was pushed (`39c583c`), and run 49101168428 succeeded on all 4 jobs. The only unpushed commit, `82f428e`, is `.planning/`-only.

### Gaps Summary

There are no gaps. The phase goal holds as follows:

- **Proven against the live sandbox:** an owner-run 6/6 pass, on code byte-identical to HEAD, after job 051 aligned the SDK and the tests with observed sandbox behaviour.
- **Docs, runnable examples and a fake server:** all verified locally.
- **CI:** green on the pushed head.
- **"Published as v0.1.0":** met only as tagged, published and then retracted. The owner explicitly accepted this through an override, so it counts as PASSED (override), not VERIFIED.

The proven code (`c3830a5`) has no published version yet. Retracted v0.1.0 lacks the IBAN 400 fix. The first usable release is the planned v0.1.2.

One advisory, which does not change the status or the score: TestRedeemOrder's profile-list count depends on the profile's order list staying below Monerium's list cap. That precondition is not declared anywhere.

---

_Verified: 2026-12-13T11:01:45Z_
_Verifier: Claude (gsd-verifier)_
