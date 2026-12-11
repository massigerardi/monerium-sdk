# Project Research Summary

**Project:** monerium-sdk (Go), `github.com/massigerardi/monerium-sdk`
**Domain:** Public, idiomatic Go client SDK for the Monerium v2 REST API (partner/whitelabel, OAuth2 `client_credentials`, e-money orders, IBANs, webhooks)
**Researched:** 2026-12-11
**Confidence:** MEDIUM-HIGH (stack and API surface HIGH from primary artifacts; a handful of Monerium runtime behaviours are LOW and need sandbox confirmation)

## Executive Summary

This is a hand-written REST client library in the go-github / stripe-go mould: one root package `monerium` with a concrete, immutable `*Client`, per-resource service structs over a single unexported request core, one typed `*APIError`, `context.Context` first on every call, and a separate small `webhook` subpackage for inbound pushes. The v2 API is small (~30 endpoints), has no pagination, and uses `oneOf` unions heavily, so codegen, iterators and `*Response` wrappers are all rejected. No maintained Go SDK for Monerium v2 exists (the official Go SDK targets v1 and was abandoned in 2023), and the official JS SDK has real gaps (no webhook verification, no profile close, no order payments). A complete, correct Go SDK is therefore already differentiated.

The recommended stack is deliberately tiny: Go with a `go 1.26.0` floor (CI on 1.26.x and 1.27.x), stdlib, and `golang.org/x/oauth2` v0.38.0 as the only dependency. Auth is an `oauth2.Transport` RoundTripper around `clientcredentials` with `AuthStyleInParams` and a long-lived background context; the request core never sees a token. Money is `type Amount string`, all enums are open string types, and the webhook verifier implements Standard Webhooks HMAC-SHA256 with `hmac.Equal`.

The risks are concentrated in money movement and API drift, not in Go plumbing. The top risks are: (1) the redeem signature message not matching byte-for-byte (fix: one value object produces both the message and the request body, golden tests from the spec examples); (2) `POST /orders` returning 202 with no order id, and blind retries causing double payouts (fix: sum-type result, always send a client-generated UUID `id`, never retry POSTs); (3) Monerium renaming enum values inside "v2" five or more times in 2026 (fix: open string types, lenient decoding, unknown webhook types passed through); (4) webhook verification done like Monerium's own sample (fix: raw bytes, all `v1,` entries, constant time, dedupe on `webhook-id`). Each has a clear, cheap prevention if it is designed in from Phase 1.

## Key Findings

### Recommended Stack

Details: STACK.md. Versions were verified against proxy.golang.org and go.dev on the research date, and the go.mod and `.golangci.yml` were validated locally.

**Core technologies:**
- **Go, `go 1.26.0` directive, CI matrix `[oldstable, stable]`**: two-latest-releases policy; gives `errors.AsType`, `new(expr)`, `omitzero`, `testing/synctest`. Do NOT use 1.27-only APIs (`encoding/json/v2`, `strings.CutLast`, `uuid`, `httptest.NewTestServer`); the `stdversion` vet check fails the build.
- **`golang.org/x/oauth2` v0.38.0 (+ `clientcredentials`)**: the only dependency; token caching and refresh via `ReuseTokenSource`. Its go.mod requires 1.26.0, matching the floor.
- **`encoding/json` v1**: v2 is GA only on 1.27. No `DisallowUnknownFields`.
- **stdlib `crypto/hmac`, `crypto/sha256`, `encoding/base64`, `crypto/rand`**: webhook verification, secret generation, UUIDv4 for idempotency ids.
- **Dev tooling (not in go.mod)**: golangci-lint v2.16 (validated config with bodyclose, noctx, errorlint, musttag, funlen, revive), govulncheck v1.11.0, setup-go v7, golangci-lint-action v9, Dependabot.

### Expected Features

Details: FEATURES.md, Part A (full endpoint catalogue) and Part B.

**Must have (table stakes, v1):**
- Client core with environments, custom `*http.Client`, user agent, `Accept: application/vnd.monerium.api-v2+json` on every request
- `client_credentials` auth plus a pluggable `oauth2.TokenSource`
- Typed `*APIError` (`StatusCode`, `Code`, `Status`, `Message`, `Errors` map) with `errors.As` and a few predicates, plus status-aware results: 201/202 on link address, 200/202 on place order, 202/304 on request IBAN
- Auth context, profiles (list/get/create/close), onboarding (Sumsub `share`, `form`, `verifications`, multipart `POST /files`)
- Addresses (link/list/get), IBANs (request/list/get/move), balances, tokens, pending signatures
- Orders: redeem and cross-chain place, list with filters, get, payments
- Signature message builders (link constant, redeem, cross-chain) bound to the request they sign
- Webhook subscription CRUD (no DELETE; PATCH state) plus `NewWebhookSecret`
- Webhook verification, typed events (unknown types preserved), `http.Handler`
- `httptest` unit tests for every endpoint, gated sandbox integration tests, examples, README/godoc/CI

**Should have (differentiators):**
- Order builder that guarantees message/body consistency, plus auto-generated client UUID `id`
- Chain helpers (chainId to name, sandbox/production equivalents) as explicit helpers, never silent rewriting
- IBAN normalize/shorten helpers
- `webhook.Sign` test helper and an optional dedup interface on the handler
- Profile close, countries and order payments (JS SDK lacks these)

**Defer (v1.x / v2+):**
- Typed KYC-reliance `details` payloads (~96 churning enum codes): v1.x, unless Ambulando uses the reliance model rather than Sumsub
- Issue orders + `POST /orders/{id}/payments` (Beta, scope-gated): v1.x
- Opt-in retry transport for 429/GET 5xx: v1.x, triggered by observed 429s
- Public `moneriumtest` fake-server package: v1.x
- OAuth authorization code/PKCE/SIWE: v2 (the TokenSource covers it meanwhile)
- **Swap endpoints: excluded.** Sandbox-only preview on one chain, contract already replaced once (2026-07-21). Mention as "not yet supported" in the README.
- Polling helpers (`WaitForOrder`): never; Monerium says use webhooks.

### Architecture Approach

Details: ARCHITECTURE.md. A single root package `monerium` holds the client, options, auth wiring, the request core (`request.go`, the only code touching `net/http` request plumbing), errors, shared types, message builders and thin services (each method 5-10 lines calling `c.do`). Resources split into `x.go` and `x_types.go` to respect the 300-line rule. The only subpackage is `webhook/`, which imports root model types one way (root never imports it). Models (`Order`, `Profile`, `IBAN`) are shared between REST responses and webhook payloads, so they must be built before the webhook package. Methods return `(T, error)`, never go-github's `(T, *Response, error)`.

**Major components:**
1. **Client + Options + Auth**: `NewClient(env Environment, opts ...Option)`, options return `error`, auth is an `oauth2.Transport` over a shallow copy of the caller's client.
2. **Request core**: URL/query building, headers, JSON encode/decode, non-2xx to `*APIError` (tolerates HTML, empty and `ServerError` bodies), bounded body reads, drain and close.
3. **Services + models**: Profiles, Files, Addresses, Balances, IBANs, Orders, Signatures, Tokens, Webhooks (subscription CRUD).
4. **Message builders** (`message.go`): pure functions plus constructors that fill `Message` in the request.
5. **`webhook` package**: `NewVerifier`, `Verify`, `Parse`, typed accessors (`Order()`, `Profile()`, `IBAN()`), `Handler`, `Sign`.
6. **`integration/`** (build tag + env vars) and **`examples/`** (main packages, stdlib + SDK only).

### Critical Pitfalls

Details: PITFALLS.md (10 critical, plus moderate/minor and a "looks done but isn't" checklist).

1. **Signature message mismatch**: build message and body from one value object; uppercase currency, normalized IBAN, amount passed through untouched, explicit `time.Time` formatted in UTC with `Z`; golden tests on the three spec examples; one signed sandbox order.
2. **`POST /orders` 202-without-id and double payouts**: `PlaceOrderResult{Order *Order; Accepted bool; ID string}`; always send a client UUID; no retries on any POST; document "GET by id before re-POST".
3. **Closed enums vs Monerium renames**: `type X string` + constants everywhere, no strict decoding, unknown webhook types surface as generic events, optional times as pointers. A closed enum shipped in v1.x needs a breaking change to fix.
4. **x/oauth2 miswiring**: token source built once with `context.Background()` carrying `oauth2.HTTPClient`; `AuthStyleInParams`; token URL derived from the environment; map `*oauth2.RetrieveError` into `*APIError` while keeping the chain.
5. **Webhook verification and reliability**: sign over `id.timestamp.rawBody`, iterate all space-separated `v1,` entries with `hmac.Equal`, `MaxBytesReader`, dedupe on `webhook-id` (not `data.id`), never run caller code on a goroutine after responding, answer `subscription.created` with 200. Webhooks are hints, not a ledger: no replay after deactivation, so document GET-based reconciliation. Also, `GET /orders?state=placed|pending` reportedly returns empty in production (#155): track orders by id, do not ship a "pending orders" helper.

Also design in from Phase 1: `Amount` as a string type (never `float64`), the `Accept` header asserted by test middleware on every handler, secrets redacted from `%+v` and error strings.

## Cross-Cutting Decisions (resolving research conflicts)

| Conflict | Recommendation | Action |
|----------|----------------|--------|
| PROJECT.md lists **"Pagination helpers"**, but all four researchers verified that no v2 list endpoint has page/limit/cursor params | **Re-scope.** Replace with "List endpoints accept typed filter options and return complete typed lists (with `TotalCount` where `X-Total-Count` exists)". Move pagination iterators to Out of Scope until Monerium ships pagination; `iter.Seq2` methods can be added later without breaking anything. | Update PROJECT.md requirement at requirements definition |
| PROJECT.md lists **environment as a functional option**; ARCHITECTURE recommends `NewClient(env Environment, opts...)`; PITFALLS notes the JS SDK defaults to sandbox | **Environment is a required positional argument.** No silent default in a money-moving library. `Environment` is a string type with `Sandbox` and `Production` constants; any other value (e.g. an `httptest` URL) acts as a base-URL override, so `WithBaseURL` is unnecessary. Token URL always derives from it. | Confirm in Phase 1 discussion; update PROJECT.md |
| **Redeem-message timestamp seconds**: spec examples include seconds, the whitelabel guide says "accurate to the minute (no seconds)", the OAuth guide says "seconds are zero", the JS SDK emits local time with seconds and an offset, and ARCHITECTURE's sketch drops seconds entirely (`12:02Z`) | **Emit RFC3339 UTC with seconds zeroed: `2006-01-02T15:04:00Z`.** It satisfies every written rule and is valid RFC3339 (the `12:02Z` form is not). Time is an injected parameter, never `time.Now()` inside the builder. Golden tests still cover the spec's seconds-bearing examples through a lower-level formatter. | Sandbox integration test must confirm acceptance before v0.1.0 |
| **Swap endpoints** appear in the spec | **Exclude from v1** (sandbox-only preview, already replaced once). | Add to Out of Scope |
| **Retries**: FEATURES lists opt-in retry as a differentiator; ARCHITECTURE says no retries in v1 | **No retries in v1.** Expose `StatusCode` and `RetryAfter` on `APIError`; document a caller-side GET-only retry. Opt-in transport moves to v1.x if 429s are observed. | |
| **Webhook timestamp tolerance**: FEATURES/PITFALLS say default 5 min; ARCHITECTURE says opt-in until retries are confirmed to carry fresh timestamps | **Configurable, off by default for v0.1.0**, flipped to 5 min once sandbox confirms retries refresh `webhook-timestamp`. A tolerance that rejects every retry is a silent outage; the HMAC plus `webhook-id` dedupe already cover the main threat. | Phase 6 research flag |
| `AuthStyle` and whether `/auth/token` needs the `Accept` header | `AuthStyleInParams` (JS SDK and spec agree on body credentials); header behaviour verified in sandbox | Phase 1 sandbox check |

## Implications for Roadmap

Each phase is built through `/factory from-gsd <phase>` (spec, build, review, approve), so phases are sized to produce one independently reviewable branch with its own `httptest` suite, and no phase depends on unmerged work from a later one. Suggested: **7 phases**.

### Phase 1: Foundation (client, auth, request core, errors)
**Rationale:** Every other phase depends on it, and the most expensive-to-reverse decisions (enum convention, `Amount` type, error shape, retry policy, environment API) live here.
**Delivers:** go.mod (`go 1.26.0`, oauth2 v0.38.0), `client.go`, `options.go` (`WithClientCredentials`, `WithTokenSource`, `WithHTTPClient`, `WithUserAgent`), `auth.go`, `request.go`, `errors.go`, `types.go` (`Amount`, `Chain`, `Currency` as open string types with constants and a chain table), `setup_test.go` with header-asserting middleware, CI (test matrix, lint, govulncheck), and one tracer endpoint (`GET /auth/context`) proving auth, headers, decoding and errors end to end.
**Addresses:** client core, `client_credentials`, pluggable TokenSource, `context.Context`, typed errors, Accept header.
**Avoids:** Pitfalls 4 (enum convention), 6 (oauth2 wiring), 9 (money type), 10 (Accept header), POST-retry policy, secret logging, non-JSON error bodies.

### Phase 2: Profiles and onboarding
**Rationale:** Whitelabel entry point; an approved profile is a server-side precondition for IBANs and orders. Introduces the first union model (`Profile` personal/corporate) and the only multipart path.
**Delivers:** `ProfilesService` (list, get, create with optional client id, close state, `share`, `form`, `verifications`), `FilesService.Upload(ctx, name, io.Reader)`, countries, profile state constants with observed dates.
**Uses:** request core; multipart reuses `send`.
**Avoids:** closed enums on churning profile states; client-side KYC validation (surface the 400 `errors` map instead).

### Phase 3: Wallets and IBANs (addresses, IBANs, balances, tokens, signatures)
**Rationale:** Completes "link an address, get an IBAN" from the core value. All small leaf endpoints with status-aware results; introduces the link-address message constant.
**Delivers:** `LinkAddressMessage`, Addresses (link returning `Pending` on 202, list, get), IBANs (request returning a result/sentinel for 202/304, list, get, move with normalized and escaped path), Balances (repeatable `currency`), Tokens (tolerant `decimals`), Signatures (with `TotalCount`), IBAN normalize/shorten helpers, explicit chain helpers.
**Avoids:** Pitfall 5 (chain naming, no silent rewriting), decoding empty 202/304 bodies, porting the JS short-IBAN bug.

### Phase 4: Orders and signature messages
**Rationale:** Highest-risk money path; depends on chain/currency/IBAN primitives from Phases 1 and 3. Kept as its own branch so reviewers can focus on correctness.
**Delivers:** `Order`/`Counterpart` union models, `NewRedeemOrder` / `NewCrossChainOrder` value objects producing message and request together, `Orders.Place` returning `PlaceOrderResult` with auto-generated UUID, `List` (filters, with godoc note on the state-filter bug), `Get`, `Payments`, memo/referenceNumber/amount lenient validation, golden tests on the three spec examples, safe-retry godoc example.
**Avoids:** Pitfalls 1, 2, 3, 9.

### Phase 5: Webhooks (subscriptions + receiving)
**Rationale:** Needs the shared models from Phases 2-4 for typed accessors. Verification is pure and security-critical, so it gets its own review.
**Delivers:** root `WebhooksService` (list, create, patch state/types; typed `State`/`DeactivationReason`; clear 409 mapping), `NewWebhookSecret`, `webhook` package (`NewVerifier`, `Verify`, `Parse`, typed accessors, `Handler` with `MaxBytesReader`, 401/400/200/500 semantics, auto-200 on `subscription.created`, optional dedup interface, configurable tolerance off by default, `Sign`).
**Avoids:** Pitfalls 7 and 8.

### Phase 6: Sandbox integration tests
**Rationale:** Closes every LOW-confidence Monerium fact before a tag. Separated from Phase 7 because it needs credentials and real signing, and its findings may send fixes back to earlier phases.
**Delivers:** `integration/` (build tag + env-var skip): auth context, token count/AuthStyle, link address with a test-only key, request IBAN, signed redeem order (zeroed-seconds timestamp), duplicate order `id` behaviour, state-filter assertion, webhook delivery and timestamp-on-retry observation; nightly/`workflow_dispatch` CI job.
**Note:** signing in tests needs a secp256k1 signer. Keep it in a nested test module or a small hand-rolled test helper so the root go.mod stays stdlib + oauth2.

### Phase 7: Docs, examples and release
**Rationale:** Public-module polish depends on a stable surface.
**Delivers:** `doc.go` (quickstart, order lifecycle, async 202 semantics, webhooks-are-hints reconciliation), `example_test.go` (deterministic builders and verification with `// Output:`), `examples/` (link-address, redeem-order, webhook-receiver), README (package name `monerium`, "not yet supported": swap, issue orders), Dependabot, `v0.1.0` tag. Stay on v0.x until Ambulando runs it in production.

### Phase Ordering Rationale

- Dependencies run strictly downward: core, then models with their endpoints, then the order path that needs IBAN/chain primitives, then webhooks that reuse all models, then sandbox verification, then release.
- Phases 2-4 split the "resources" block of ARCHITECTURE's build order by risk and size so each `/factory` review is focused: onboarding, wallet/IBAN leaf endpoints, and money movement.
- The webhook verifier (pure HMAC) could run in parallel with Phases 2-4, but typed accessors need the models, so one branch after Phase 4 is simpler.
- Conventions that are breaking to change later (open enums, `Amount`, error type, environment API, no POST retries) are all fixed in Phase 1.

### Research Flags

Phases likely needing `/gsd-plan-phase --research-phase <N>`:
- **Phase 4 (Orders):** timestamp precision, amount string comparison, order `id` dedupe semantics and the 202 path are contested or undocumented.
- **Phase 5 (Webhooks):** signing input wording conflict ("minified JSON" vs raw body), multi-signature separator, timestamp freshness on retries, order-event retry scope.
- **Phase 6 (Integration):** test-only signing approach without polluting go.mod; sandbox profile approval flow for IBAN/order tests.
- **Phase 2 (Profiles), light:** confirm Ambulando's onboarding path (Sumsub share vs reliance `details`), which decides whether typed details payloads are in v1.

Phases with standard patterns (skip research):
- **Phase 1:** well-documented Go SDK and x/oauth2 idioms; STACK.md already gives validated configs.
- **Phase 3:** simple leaf endpoints fully specified in the OpenAPI spec.
- **Phase 7:** standard Go module publishing.

## Confidence Assessment

| Area | Confidence | Notes |
|------|------------|-------|
| Stack | HIGH | Versions checked against official registries; go.mod and lint config validated locally |
| Features | HIGH (surface) / MEDIUM (prioritization) | Endpoint catalogue from the downloaded OpenAPI spec and JS SDK source at a pinned commit |
| Architecture | MEDIUM-HIGH | Established go-github/stripe-go idioms; Monerium-specific behaviour tagged LOW by seam because it was web-fetched |
| Pitfalls | MEDIUM-HIGH | Enum renames, 202-without-id and webhook scheme from first-party changelog, spec and maintainer comments; retry/dedupe/rate-limit behaviour LOW |

**Overall confidence:** MEDIUM-HIGH. The design is clear; residual uncertainty is about a few server behaviours that only the sandbox can settle.

### Gaps to Address

- **Redeem timestamp acceptance** (zeroed-seconds UTC): verify in Phase 6 before tagging.
- **Order `id` idempotency** (409, existing order, or duplicate): do not advertise retry safety in godoc until Phase 6 tests it.
- **Webhook timestamp on retries** and exact signing input: decides the tolerance default; Phase 5 research plus Phase 6 observation.
- **`/auth/token` Accept header and AuthStyle**: Phase 1 sandbox spot-check.
- **`POST /ibans` extra fields** (`profile`, `emailNotifications` sent by JS but absent from spec): only add if sandbox shows whitelabel needs `profile`.
- **Rate limits and `Retry-After`**: undocumented; decides whether the v1.x retry transport is worth building.
- **`GET /orders` state-filter bug (#155)**: may be fixed; Phase 6 asserts current behaviour.
- **Ambulando's onboarding path**: ask at requirements definition (affects typed KYC details scope).
- **Amount decimal limits per currency** (ISK, 18-decimal tokens): keep validation lenient and request-only.

## Sources

### Primary (HIGH confidence)
- Monerium OpenAPI 3.1 spec, `docs.monerium.com/redocusaurus/api.yaml` and `monerium/js-monorepo/packages/openapi/openapi.yml` (changelog to 2026-12-09): endpoints, headers, message formats, error schemas, enum renames, webhook examples
- `monerium/js-monorepo` at commit `21a084b` (SDK v4.2.0 source and CHANGELOG): parity reference, `placeOrderMessage`, `shortenIban`, chain handling, form-encoded token request
- golang.org/x/oauth2 v0.38.0 source: TokenSource context capture, `ReuseTokenSource`, `AuthStyle`, `RetrieveError`
- go.dev release notes 1.24-1.27, go.dev/dl, proxy.golang.org, GitHub Releases API: versions and API availability

### Secondary (MEDIUM confidence)
- docs.monerium.com whitelabel and OAuth guides, webhooks guide partial: signing scheme, timestamp rules, retries/deactivation, rate-limit advice
- js-monorepo issues #151, #153, #155, #154, #226, #167/#170
- stripe-go v87 and go-github v93 READMEs: client structure patterns

### Tertiary (LOW confidence)
- Hookdeck "Guide to Monerium Webhooks": Standard Webhooks alignment, timestamp tolerance caveat on redeliveries
- pkg.go.dev listings for `monerium/go-sdk` (v1, abandoned) and `CommonsHub/chb/providers/monerium`: competitive landscape

---
*Research completed: 2026-12-11*
*Ready for roadmap: yes*
