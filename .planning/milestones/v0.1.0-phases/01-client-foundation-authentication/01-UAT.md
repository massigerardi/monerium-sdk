---
status: complete
phase: 01-client-foundation-authentication
source: ROADMAP.md Phase 1 success criteria (built via /factory jobs 001-015; no SUMMARY.md files)
started: 2026-12-12T09:51:14Z
updated: 2026-12-12T10:44:02.551Z
---

## Current Test

[testing complete]

## Tests

### 1. Partner client reads the auth context
expected: NewClient(Sandbox | Production | httptest URL) with WithCredentials, then client.AuthContext(ctx) returns a typed AuthContext. The token is fetched once from the environment's /auth/token and reused until it expires. Evidence: TestAuthContextDecodesFixture, TestAuthContextReusesPartnerToken, TestPartnerAuthReusesToken, TestPartnerAuthRefreshesExpiredToken, TestNewClientDerivesURLs all pass.
result: pass

### 2. User flow end to end against a test server
expected: AuthCodeURL returns an /auth URL with PKCE S256, a fresh state and optional address/signature/chain; Exchange trades code + verifier for tokens; ForUser returns a client that refreshes an expired token once and hands the new token to the RefreshFunc before the request. Evidence: TestAuthCodeURL*, TestExchangeVerifierMatchesAuthCodeURLChallenge, TestExchangeReturnsUserTokens, TestForUserRefreshesExpiredToken, TestForUserCallbackRunsBeforeRequest, TestForUserConcurrentCallsRefreshOnce, ExampleClient_ForUser all pass.
result: pass

### 3. Caller-supplied HTTP client, user agent and token source
expected: WithHTTPClient, WithUserAgent and WithTokenSource are honoured; the caller's *http.Client is never mutated; every request carries Accept: application/vnd.monerium.api-v2+json; a cancelled context aborts the call. Evidence: TestWithHTTPClientDoesNotMutateCaller, TestWithUserAgentAppends, TestTokenSourceSendsToken, TestDoSendsAcceptAndUserAgent, TestDoPreCancelledContext, TestDoCancelWhileWaitingForHeaders all pass.
result: pass

### 4. Typed errors, no retries, no secrets in output
expected: A failing call returns *APIError via errors.As (status, code, message, field errors, Retry-After) for JSON, HTML, empty and non-JSON bodies; nothing is retried; tokens and secrets never appear in errors, logs or %+v. Evidence: TestAPIError*, TestNoRetry*, TestSecret*, TestExchangeScrubsCodeAndVerifier, TestForUserScrubsRefreshToken, TestAuthCodeRequestRedactsVerifier all pass.
result: pass

### 5. Money/enum types, chain and IBAN helpers, offline test suite
expected: Amount is string-backed; unknown enum values decode without error; ChainFromID / ProductionEquivalent / SandboxEquivalent and NormalizeIBAN / Short / Valid behave as documented; the full suite passes with no network. Evidence: TestParseAmount, TestEnumsDecodeUnknownValues, TestChain*, TestIBAN*, chain/IBAN examples pass; docker run --network none (AGENTS.md) passed vet + race tests locally. Not yet observed: the GitHub Actions run of .github/workflows/ci.yml (nothing pushed).
result: pass

### 6. First GitHub Actions run of ci.yml (from 01-VERIFICATION.md human_verification)
expected: After main is pushed, both matrix jobs (oldstable, stable) pass on GitHub and the no-network step logs "outbound network is blocked". Evidence: run https://github.com/massigerardi/monerium-sdk/actions/runs/48964385069 on 77a4f01 — test (oldstable) go1.26.12 success, test (stable) go1.27.5 success, both logs print "outbound network is blocked" and "ok github.com/massigerardi/monerium-sdk".
result: pass

## Summary

total: 6
passed: 6
issues: 0
pending: 0
skipped: 0
blocked: 0

## Gaps

[none yet]
