---
status: partial
phase: 05-sandbox-verification-release
source: ROADMAP.md Phase 5 success criteria (built via /factory jobs 045, 046, 047, 048; no SUMMARY.md files; MVP user-flow framing and automated UI verification skipped, same decision as Phases 1-4: library with no UI). Criterion 1 split into offline (test 1) and live sandbox (test 2); criterion 4 split into docs/CI (test 5) and the v0.1.0 tag (test 6).
started: 2026-12-13T08:34:20Z
updated: 2026-12-13T08:59:06Z
---

## Current Test

[testing paused — 2 items outstanding]

## Tests

### 1. Integration suite is opt-in and the root go.mod stays clean
expected: With no MONERIUM_* variables set, `cd integration && go test ./...` passes with every sandbox test skipped and a clear skip message naming the missing variables. The root go.mod requires only golang.org/x/oauth2; go-ethereum appears only in integration/go.mod.
result: pass

### 2. Live sandbox suite passes end to end
expected: With the variables from integration/README.md set (sandbox client ID/secret, chain, funded test-only wallet key, redeem IBAN, webhook URL tunnelled to the listen address), `cd integration && go test -count=1 -v ./...` authenticates, links the address, requests an IBAN, places a signed redeem order that Monerium accepts (the reply echoes the client order id, GetOrder(id) finds it, a second POST with the same id creates no second order) and receives a verified webhook. All tests PASS, none skip.
result: pass

### 3. Test your own code against the moneriumtest fake server
expected: Following the moneriumtest package docs/example, a developer starts the fake server, passes its URL to NewClient, and their code receives Monerium-shaped responses (e.g. profiles, orders) and typed errors without any network or credentials. `go test ./moneriumtest/` passes.
result: pass

### 4. Runnable examples and godoc Examples
expected: The programs in examples/link-address, examples/redeem-order and examples/webhook-receiver build and show the main flows (their README/usage text explains the env vars they need), and `go test ./...` runs the godoc Example functions with output checks passing.
result: pass

### 5. README, godoc and CI are green
expected: README explains install, auth (partner and per-user), the main flows and webhooks; `go doc` / pkg.go.dev-style docs read cleanly. After pushing, the GitHub Actions CI run is green: test on Go oldstable and stable (1.26/1.27), golangci-lint, govulncheck, and the offline integration-module check.
result: blocked
blocked_by: release-build
reason: README and godoc accepted, but origin/main (21a0647) is 50 commits behind local main, so no GitHub CI run covers the Phase 2-5 code or job 048's lint and govulncheck jobs. Unblock by pushing main and getting a green CI run.

### 6. v0.1.0 tagged only after the sandbox suite passed
expected: Once test 2 has passed, `v0.1.0` is tagged per RELEASING.md (annotated tag, proxy warmed, GitHub release), and `go list -m github.com/massigerardi/monerium-sdk@v0.1.0` resolves. Not tagged before test 2 passes.
result: skipped
reason: v0.1.0 is not tagged locally or on origin yet; tagging is the human release step in RELEASING.md, after push and green CI (test 5). Revisit after tagging.

## Summary

total: 6
passed: 4
issues: 0
pending: 0
skipped: 1
blocked: 1

## Gaps

[none yet]
