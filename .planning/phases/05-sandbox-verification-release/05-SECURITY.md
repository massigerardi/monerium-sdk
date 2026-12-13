---
phase: "05"
slug: "sandbox-verification-release"
status: verified
# threats_open = count of OPEN threats at or above workflow.security_block_on severity (the blocking gate)
threats_open: 0
asvs_level: 1
created: "2026-12-13"
---

# Phase 05 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.
> Register built retroactively (STRIDE from implementation): Phase 5 was built by factory jobs 045, 046, 047 and 048 plus commit 23d5764 (retract v0.1.0/v0.1.1), with no PLAN.md threat model. Audited at HEAD 6d873f5. Root `go vet ./...` and `go test -race -count=1 ./...` pass (6 packages); `integration/` vet passes and its tests skip cleanly with no `MONERIUM_*` set, each skip naming only the missing variables.

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| Maintainer shell → integration tests and examples | Credentials read from the environment | `MONERIUM_CLIENT_SECRET`, `MONERIUM_PRIVATE_KEY`, `MONERIUM_WEBHOOK_SECRET`, payout IBAN, webhook URL (high) |
| Integration tests and examples → Monerium sandbox | Partner client_credentials over https | Bearer token, signed link and redeem messages, `whsec_` secret in the subscription POST, IBAN and counterpart name (high) |
| Internet (tunnel or public host) → integration webhook listener and `examples/webhook-receiver` | Unauthenticated until the HMAC check | Webhook headers and body up to 1 MiB (high) |
| Caller's tests → `moneriumtest.Server` on loopback | Fake API that accepts any credentials | Client ID and secret, canned responses (low) |
| GitHub push or PR (including forks) → CI runner | Untrusted code with a read-only `GITHUB_TOKEN` | Repo contents, action code, module downloads (medium) |
| Third-party modules and actions → maintainer machine and CI | Supply chain (go-ethereum and its indirect modules, oauth2, actions) | Code running inside the test process, which holds the key and secret (medium) |
| Maintainer → git tags, module proxy, checksum DB → SDK users | Publishing and retracting versions | Tags, the go.mod `retract` line (medium) |
| Example user → stdin and flags → `LinkAddress` / `PlaceOrder` | Signature pasted by a human | Signature, address, IBAN, amount (medium) |

---

## Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation | Status |
|-----------|----------|-----------|----------|-------------|------------|--------|
| T-05-01 | I | Partner client secret printed by integration tests or examples | high | mitigate | Env only; `requireEnv` prints names only (`integration/env_test.go:23-41`); redacting `Credentials` (`integration/client_test.go:25-28`); examples' `requireValue` prints the name only (`examples/link-address/main.go:55-56,75-82`, `examples/redeem-order/main.go:69-70,110-117`) | closed |
| T-05-02 | I | Test-wallet private key in test output | high | mitigate | `HexToECDSA` error dropped, name only (`integration/client_test.go:61-68`); every print site uses `w.address` (`client_test.go:45,53,56`, `iban_test.go:15-21`, `order_test.go:78`); no `%+v`/`%#v` in `integration/` | closed |
| T-05-03 | I | Webhook secret leaked by the integration test or the example receiver | high | mitigate | Fresh secret per run, never printed (`integration/webhook_test.go:30`); example reads env (`examples/webhook-receiver/main.go:53-58`); fixed `NewVerifier` errors (T-04-14). Residual: T-04-30 at `webhook_test.go:38` | closed |
| T-05-04 | I | IBAN or counterpart name in integration failure output | medium | mitigate | Order mismatches print IDs only (`integration/order_test.go:49-69`, job 045 rework-1); `*APIError` control characters stripped (`errors.go:94-103`) | closed |
| T-05-05 | I | Malformed `MONERIUM_WEBHOOK_URL` printed via the `url.JoinPath` error, contradicting `integration/README.md:20` | low | mitigate | Drop `err` at `integration/webhook_test.go:104`, as `loadWallet` does | open — below high threshold (non-blocking) |
| T-05-06 | E/T | Live tests or examples move production money | high | mitigate | Only `monerium.NewClient(monerium.Sandbox, …)` (`integration/client_test.go:25`, `examples/link-address/main.go:58`, `examples/redeem-order/main.go:72`); no `Production` in `integration/` (`integration/README.md:3`) | closed |
| T-05-07 | S | Test wallet's link signature reusable on any EVM chain or profile | medium | transfer | Test-only wallet required (`integration/README.md:27`); `TestLinkAddress` uses a fresh key (`integration/address_test.go:14-22`) | closed |
| T-05-08 | T/R | Example redeem placed twice | high | mitigate | One `PlaceOrder`, at most one `GetOrder(result.ID)`, no retry (`examples/redeem-order/main.go:136-139,192-214`); `TestRedeemFailureLooksUpOnce` | closed |
| T-05-09 | T | Signed message and sent body differ | medium | mitigate | Both from one `RedeemOrder` value (`examples/redeem-order/main.go:123-136`, `integration/order_test.go:14-27`) | closed |
| T-05-10 | S | Forged delivery accepted by a receiver | high | mitigate | Both serve `webhook.Handler` (verify before parse) (`examples/webhook-receiver/main.go:74-82`, `integration/webhook_test.go:55-75`); `TestReceiverRejectsWrongSignature` | closed |
| T-05-11 | D | Large bodies to the receivers | medium | mitigate | 1 MiB `MaxBytesReader` in `webhook.Handler` (T-04-10) | closed |
| T-05-12 | D | Slow-body or idle connections held open on the receivers | low | mitigate | Add `ReadTimeout`/`WriteTimeout`/`IdleTimeout` (`examples/webhook-receiver/main.go:65`, `integration/webhook_test.go:75`; job 046 review, review IN item) | open — below high threshold (non-blocking) |
| T-05-13 | R/T | Replay against the example receiver | low | transfer | Doc comment tells production code to add `WithDedupStore` and why tolerance is off (`examples/webhook-receiver/main.go:25-30`); AR-04-01; the receiver only logs | closed |
| T-05-14 | I | Example receiver logs full IBAN, profile ID and address | low | mitigate | Log IDs or masked values (`examples/webhook-receiver/main.go:117-118,128,138-139`); no human acceptance recorded | open — below high threshold (non-blocking) |
| T-05-15 | T | Log injection in the example receiver | low | mitigate | Only verified data is logged; `webhook-id` is signed (`main.go:93,103`); rejection test asserts no log output (`main_test.go:51-53`) | closed |
| T-05-16 | S/E | `moneriumtest` mistaken for production, exposed beyond loopback, or accepting any token | low | mitigate | `httptest.NewServer` on loopback (`moneriumtest/server.go:48-53`); documented (`moneriumtest/doc.go:12-17`); plain http only for loopback (`environment.go:53-64`); not in the SDK's dependency graph (`AGENTS.md:10`) | closed |
| T-05-17 | I | `moneriumtest` keeps or prints client secrets | low | mitigate | Reads no request bodies, logs nothing, keeps no state (`moneriumtest/server.go:104-129`, `doc.go:41-42`) | closed |
| T-05-18 | T | Request path reflected in the `moneriumtest` 404 | low | mitigate | `json.Marshal`-escaped, `application/json`, loopback (`moneriumtest/server.go:133-153`) | closed |
| T-05-19 | E | Fork PR gains privileges or sees secrets in CI | high | mitigate | `push: main` and `pull_request` only, `contents: read`, no `secrets.`/`pull_request_target`, tests under `unshare --net` (`.github/workflows/ci.yml:3-9,32-49`); live suite never runs in CI | closed |
| T-05-20 | T | Actions pinned by movable tags, not commit SHAs | medium | mitigate | Pin by SHA (`ci.yml:18,19,54,55,72,76,84,85`); Phase 1 R-02 deferred this to QUAL-04, which did not do it (STATE.md concern) | open — below high threshold (non-blocking) |
| T-05-21 | I | `actions/checkout` persists `GITHUB_TOKEN` in `.git/config` | low | mitigate | Add `persist-credentials: false` (`ci.yml:18,54,84`; R-02) | open — below high threshold (non-blocking) |
| T-05-22 | D | CI jobs have no `timeout-minutes` | low | mitigate | `timeout-minutes: 15` on the `test`, `lint` and `vuln` jobs (2290c6c, job 050; review WR-03) | closed |
| T-05-23 | T | Vulnerable dependency in the shipped module unnoticed | medium | mitigate | `vuln` job runs govulncheck on the root module (`ci.yml:81-88`); closes Phase 1 R-03 / T-01-27 | closed |
| T-05-24 | T/I | Malicious or vulnerable module among go-ethereum's indirect dependencies runs in the test process that holds the key and secret | medium | accept | Confined to `integration/go.mod:7-25` (root `go list -deps` has no ethereum); pinned by `go.sum` with a tidy check (`ci.yml:68-70`) — AR-05-01 | closed |
| T-05-25 | T | govulncheck does not scan `integration/` | low | mitigate | Add a `govulncheck -test ./...` run in `integration/`; job 048 scoped it out and the owner merged without being asked directly (`factory/jobs/048-release-readiness/decision.md:21`) | open — below high threshold (non-blocking) |
| T-05-26 | T/R | Retraction of v0.1.0/v0.1.1 not visible to every consumer | medium | mitigate | `go.mod:7-8` retracts both; the unchanged `v0.1.1` tag (23d5764) was re-pushed to origin, so proxy and direct fetchers alike see both versions retracted; README states there is no installable release and RELEASING.md requires keeping every `retract` line (2290c6c, job 050). Residual: as a public repo, `GOPROXY=direct` still resolves the newest `main` commit as a pseudo-version — the owner chose to stay public | closed |
| T-05-27 | T | Published version changed after release | medium | transfer | Proxy and checksum DB are immutable; RELEASING.md says fix forward with `retract` (`RELEASING.md:46-50`); `gh release create --verify-tag` | closed |
| T-05-28 | T | Release tagged without the sandbox gate or with the wrong version | medium | mitigate | All tests PASS, none SKIP before tagging (`RELEASING.md:13-19`); version check (`:21-25`); `client.go:15` is `0.1.1` | closed |
| T-05-29 | E | An agent creates or pushes tags or releases | low | mitigate | `AGENTS.md:90` policy; RELEASING.md human-only steps (tags v0.1.0/v0.1.1 were made by the orchestrator on explicit owner instruction) | closed |
| T-05-30 | I | Secrets typed inline end up in shell history; README shows secrets as Go literals | low | mitigate | Suggest loading from an uncommitted file or secrets manager (`README.md:37-42,72`, `RELEASING.md:13`, `examples/*/main.go:17,22,34`; job 048 optional follow-up) | open — below high threshold (non-blocking) |
| T-05-31 | I | Secrets or keys committed to the repo | high | mitigate | `git ls-files` finds no `.env`, key, `.pem` or secret files; tests use `NewWebhookSecret()` or `"test-token"` | closed |
| T-05-32 | D/S | Integration webhook listener exposed through a public tunnel | low | mitigate | Verifying, capped `webhook.Handler`; `ReadHeaderTimeout`; random path per run; shutdown in cleanup; 3-minute bounded wait; non-blocking channel send (`integration/webhook_test.go:19,65-68,75-136`) | closed |

*Status: open · closed · open — below high threshold (non-blocking)*
*Severity: critical > high > medium > low — only open threats at or above workflow.security_block_on count toward threats_open*
*Disposition: mitigate (implementation required) · accept (documented risk) · transfer (third-party)*

**Auditor notes**

1. **Retraction (T-05-26, review CR-01/WR-02):** done — the unchanged `v0.1.1` tag is back on origin. The next release (v0.1.2+) must **keep** `retract [v0.1.0, v0.1.1]`: Go reads retractions only from the newest version's go.mod, so dropping the line would un-retract both. It also needs `client.go` `version` raised to match.
2. **CI hardening is still open:** SHA pins, `persist-credentials: false` and `timeout-minutes` (T-05-20..22); no Dependabot config; the govulncheck action installs the latest govulncheck. Impact stays limited (read-only token, no CI secrets, manual releases), but pin by SHA before any secret or sandbox job is added.
3. **Server-controlled error text** from Monerium is printed by the integration tests (`order_test.go:49,74`, `client_test.go:45,53`, `webhook_test.go:38`); control characters are stripped, echoed fields would show (T-04-30 for the webhook secret).
4. **Smaller hardening:** `.gitignore` has no `.env*` entry.
5. **Out of scope:** the `sudo sysctl` AppArmor relaxation for `unshare` (`ci.yml:27-31`) predates this phase (Phase 1, d001615).
6. **Accepted-risk candidates needing an owner decision:** T-05-25 (no govulncheck on `integration/`, only implicitly accepted via job 048) and T-05-14 (example logs full IBAN; never put to a human). Both stay open until decided.

---

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
|---------|------------|-----------|-------------|------|
| AR-05-01 | T-05-24 | go-ethereum and its indirect modules are needed for real signing in the sandbox suite; they are confined to the nested `integration/` module (never in the shipped module's graph) and pinned by `go.sum` with a tidy check | Project owner: escalated job 045 "Approve the dependency" (`factory/jobs/045-sandbox-integration-tests/decision.md`), merged as dcbe5cd | 2026-12-12 |

*Accepted risks do not resurface in future audit runs.*

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-12-13 | 32 | 23 | 9 (T-05-05, 12, 14, 20, 21, 22, 25, 26, 30; low/medium, non-blocking) | gsd-security-auditor (retroactive STRIDE, ASVS L1) |
| 2026-12-13 | 32 | 25 | 7 (T-05-05, 12, 14, 20, 21, 25, 30; low/medium, non-blocking) | factory job 050 (2290c6c) + v0.1.1 tag re-push, reviewed by reviewer-security |

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed
- [x] `status: verified` set in frontmatter

**Approval:** verified 2026-12-13 (auditor verdict SECURED; T-05-22 and T-05-26 closed by job 050 and the v0.1.1 re-push; 7 low/medium non-blocking threats open)
