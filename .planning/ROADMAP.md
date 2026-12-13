# Roadmap: monerium-sdk (Go)

## Overview

The SDK grows from a single authenticated, typed client into full Monerium v2 coverage and a tagged public release. Phase 1 fixes the conventions that would be breaking to change later: environment API, `Amount`, open enums, `*APIError`, no retries, the test harness, and both partner and per-user auth. Phases 2 and 3 both build on that foundation and can run in parallel. Phase 2 covers the low-risk leaf endpoints (profiles, addresses, IBANs, balances). Phase 3 covers the money path (signature messages and orders), kept small so its review stays focused. Phase 4 adds webhooks; it depends only on the foundation, so it runs in parallel with Phase 3, and only its typed events (HOOK-03) wait for the Phase 3 order model. Phase 5 proves everything against the live sandbox and then ships `v0.1.0`.

## Phases

**Phase Numbering:**
- Integer phases (1, 2, 3): Planned milestone work
- Decimal phases (2.1, 2.2): Urgent insertions (marked with INSERTED)

Decimal phases appear between their surrounding integers in numeric order.

- [x] **Phase 1: Client Foundation & Authentication** - `NewClient`, partner and per-user OAuth2, request core, typed errors, money/enum types, chain and IBAN helpers, test harness (completed 2026-12-12)
- [x] **Phase 2: Profiles, Addresses & IBANs** - Profiles and onboarding, address linking, IBANs, balances, tokens, pending signatures (completed 2026-12-12)
- [x] **Phase 3: Orders & Signature Messages** - Redeem and cross-chain message builders, safe order placement, order tracking, issue orders (completed 2026-12-12)
- [x] **Phase 4: Webhooks** - Subscription management, signature verification, typed events, `http.Handler` (completed 2026-12-13)
- [x] **Phase 5: Sandbox Verification & Release** - Live sandbox suite, `moneriumtest` fake server, examples, docs, CI, `v0.1.0` (completed 2026-12-13)

## Phase Details

### Phase 1: Client Foundation & Authentication
**Goal:** A Go backend can create a client for sandbox or production, authenticate as a partner or on behalf of a user, and make a typed call whose failures it can inspect.
**Mode:** mvp
**Depends on:** Nothing (first phase)
**Requirements:** CORE-01, CORE-02, CORE-03, CORE-04, CORE-05, CORE-06, AUTH-01, AUTH-02, AUTH-03, AUTH-04, AUTH-05, AUTH-06, HELP-01, HELP-02, QUAL-01
**Success Criteria** (what must be TRUE):
  1. A developer calls `NewClient` with a required environment (Sandbox, Production or an `httptest` URL) and partner credentials, then reads the auth context (`GET /auth/context`); the token comes from the environment's token URL and is reused until it expires.
  2. A developer can run the user flow against a test server: build an authorize URL with PKCE S256, state and optional wallet-linking parameters, exchange the code for tokens, and get a per-user client that refreshes on its own and hands each new token to a persistence callback.
  3. A developer can supply their own `*http.Client`, user agent or `oauth2.TokenSource`; the caller's client is never mutated, every request carries the v2 `Accept` header, and a cancelled context aborts the call.
  4. A failing call returns an `*APIError` reachable with `errors.As` (status, code, message, field errors, Retry-After) for JSON, HTML, empty and non-JSON bodies; nothing is retried, and tokens and secrets never appear in errors, logs or `%+v` output.
  5. Amounts are strings and unknown enum values decode without error; explicit helpers map chain IDs to names, sandbox chains to production chains, and IBANs to normalized and shortened forms; the `httptest` suite (method, path, headers, body) runs in CI with no network.
**Plans**: TBD

### Phase 2: Profiles, Addresses & IBANs
**Goal:** A developer can onboard a profile, link a wallet address, get an IBAN for it, and read balances, tokens and pending signatures, all with typed results.
**Mode:** mvp
**Depends on:** Phase 1
**Requirements:** PROF-01, PROF-02, PROF-03, PROF-04, PROF-05, PROF-06, ADDR-01, ADDR-02, ADDR-03, ADDR-04, ADDR-05, IBAN-01, IBAN-02, IBAN-03
**Success Criteria** (what must be TRUE):
  1. A developer can list, get, create (optionally with their own id) and close profiles, receive personal and corporate profiles as distinct typed shapes, and list supported countries.
  2. A developer can onboard a profile: share a Sumsub token, submit the onboarding form with raw-JSON `details`, list verifications, and upload a file from an `io.Reader`.
  3. A developer can link an address with `LinkAddressMessage` and a signature they produced, tell linked (201) from pending (202), and list or get linked addresses.
  4. A developer can request an IBAN for an address and chain, tell created, pending (202) and not modified (304) apart, then list, get and move IBANs.
  5. A developer can read balances for an address on a chain (filtered by one or more currencies), list supported tokens with contract address and decimals, and list pending signatures with their total count.
**Plans**: TBD

### Phase 3: Orders & Signature Messages
**Goal:** A developer can build the exact message a user signs for a redeem or cross-chain order, place the order without risking a double payout, and track it by id.
**Mode:** mvp
**Depends on:** Phase 1
**Requirements:** ORDR-01, ORDR-02, ORDR-03, ORDR-04, ORDR-05, ORDR-06
**Success Criteria** (what must be TRUE):
  1. One redeem-order value object yields both the signature message and the request body; golden tests reproduce the spec's example message formats byte for byte (uppercase currency, normalized IBAN, injected UTC time); the short-IBAN form is tested with a checksum-valid IBAN, since the spec's short example uses one that fails its checksum and the short form requires `Valid()`.
  2. A cross-chain order produces `Send <CUR> <amount> to <address> on <chain> at <time>` and its request body from one value object in the same way.
  3. Placing an order tells a placed order (200) from accepted-but-pending (202, no body) and always returns the client-generated UUID, so a developer can GET by id instead of re-posting; POSTs are never retried.
  4. A developer can list orders with typed filters, get an order by id, and list its payments.
  5. A developer with the beta scope can place an issue order and add payments to it.
**Plans**: TBD

### Phase 4: Webhooks
**Goal:** A developer can manage webhook subscriptions and receive Monerium webhooks as verified, typed events through a drop-in `http.Handler`.
**Mode:** mvp
**Depends on:** Phase 1, Phase 2
**Requirements:** HOOK-01, HOOK-02, HOOK-03, HOOK-04, HOOK-05, HOOK-06
**Success Criteria** (what must be TRUE):
  1. A developer can create, list and update subscriptions (state, event types) and generate a webhook secret.
  2. A payload signed with `webhook.Sign` verifies; a changed body, timestamp, id or secret is rejected; a header carrying several `v1,` signatures passes if any one matches; the comparison is constant-time.
  3. A verified payload parses into a typed event whose accessors return the order, profile or IBAN; an unknown event type comes back as a generic event, not an error.
  4. The mounted handler answers 401 for a bad signature, 400 for a malformed or oversized body, 500 when the caller's handler fails, and 200 on success and on `subscription.created`, always after the caller's handler has returned.
  5. With a dedup store configured, a redelivered `webhook-id` is acknowledged without a second handler call; timestamp tolerance is off by default and, when enabled, rejects stale deliveries.
**Plans**: TBD

### Phase 5: Sandbox Verification & Release
**Goal:** The SDK is proven against the live Monerium sandbox and published as `v0.1.0`, with docs, runnable examples and a fake server that other developers can test against.
**Mode:** mvp
**Depends on:** Phase 2, Phase 3, Phase 4
**Requirements:** QUAL-02, QUAL-03, QUAL-04, HELP-03
**Success Criteria** (what must be TRUE):
  1. With sandbox credentials set, the opt-in integration suite authenticates, links an address, requests an IBAN, places a signed redeem order that Monerium accepts (its reply echoes the client order id, `GetOrder(id)` finds it, and a second POST with the same id creates no second order), and receives a webhook; without credentials it skips; the root `go.mod` still lists only `golang.org/x/oauth2`.
  2. A developer can start a `moneriumtest` fake server, point `NewClient` at it, and test their own code against Monerium-shaped responses.
  3. A developer can run the `examples/` programs for the main flows (link address, redeem order, webhook receiver), and the godoc `Example` functions pass as tests.
  4. README, godoc and CI (Go 1.26/1.27 matrix, golangci-lint, govulncheck) are green, and `v0.1.0` is tagged only after the sandbox suite has passed.
**Plans**: TBD

## Progress

**Execution Order:**
Phase 1 first. Phases 2 and 3 each depend only on Phase 1 and can run in parallel. Phase 4 depends on Phases 1 and 2 and runs in parallel with Phase 3 (its typed events, HOOK-03, wait for ORDR-04's order model). Phase 5 comes last: 1 → 2 → (3 ∥ 4) → 5

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Client Foundation & Authentication | 0/0 | Complete    | 2026-12-12 |
| 2. Profiles, Addresses & IBANs | 0/0 | Complete    | 2026-12-12 |
| 3. Orders & Signature Messages | 0/0 | Complete    | 2026-12-12 |
| 4. Webhooks | 0/0 | Complete    | 2026-12-13 |
| 5. Sandbox Verification & Release | 0/0 | Complete    | 2026-12-13 |
