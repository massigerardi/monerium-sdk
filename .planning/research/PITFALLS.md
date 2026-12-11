# Pitfalls Research

**Domain:** Go client SDK for the Monerium v2 REST API (partner / whitelabel, OAuth2 `client_credentials`)
**Researched:** 2026-12-11
**Confidence:** MEDIUM overall. Most Monerium findings come from first-party artifacts: the official OpenAPI spec (`packages/openapi/openapi.yml`), the official JS SDK source (`packages/sdk/src/*`), both changelogs, the webhooks guide partial, and `docs.monerium.com/api`, all cross-checked against each other. The `classify-confidence` seam rates the web-fetch channel LOW, which is why each claim below carries its own tag. Rate limits, the retry/duplicate behaviour of `POST /orders` with a client `id`, and webhook timestamp tolerance are undocumented and tagged **LOW**. Verify them in sandbox.

**Phase names used below are suggestions for the roadmapper:**
- **P1 Core client:** transport, auth, errors, headers
- **P2 Resources:** profiles, addresses, IBANs, balances, tokens
- **P3 Orders & signature messages**
- **P4 Webhooks**
- **P5 Release:** integration tests, docs, semver

---

## Critical Pitfalls

### Pitfall 1: Redeem/cross-chain signature message doesn't match byte-for-byte

**What goes wrong:**
`POST /orders` is rejected (or the signature fails to verify) because the `message` the wallet owner signed differs from what Monerium reconstructs from the order fields.

**Why it happens:**
The format looks trivial, but there are many places to diverge:
- **Redeem format:** `Send <CURRENCY> <AMOUNT> to <IBAN> at <TIMESTAMP>`.
- **Cross-chain format:** `Send <CURRENCY> <AMOUNT> to <ADDRESS> on <CHAIN> at <TIMESTAMP>`.
- **Currency** must be uppercase (`EUR`). The JSON `currency` field is lowercase (`eur`).
- **IBAN** must be either uppercase with no spaces, or the 11-char short form `EE12...2602` (first 4 + `...` + last 4).
- **Short form is EUR-only in the JS SDK.** Its `placeOrderMessage` only applies `shortenIban` when currency is EUR. For GBP it passes the receiver through raw. The docs say either form is accepted, but don't say per-currency.
- **Amount** is embedded as-is. `"1"`, `"1.0"` and `"1.00"` are different strings. Monerium's examples use both `Send EUR 1 to …` and `Send EUR 1.23 to …`, and an issue example uses `100.00`.
- **Timestamp** must be RFC3339, "accurate to the minute", within 5 minutes of now or any time in the future. The doc examples still include seconds (`2024-07-12T12:02:49Z`). The JS SDK emits seconds plus the *local* timezone offset (`+01:00`), not `Z`.
- **Chain** in cross-chain messages is the Monerium chain *name* (`gnosis`, `ethereum`), not a chain ID.

**How to avoid:**
- Build the message and the request body from **one value object**. For example, `RedeemOrder{Amount, Currency, IBAN, Chain, At}` with methods `.Message()` and `.Request(signature)`, so amount, currency and IBAN can never drift between the signed text and the JSON.
- Take the timestamp as an explicit `time.Time` argument (no hidden `time.Now()`). Format it with `t.UTC().Format(time.RFC3339)` so output is always `Z` and never a local offset. Decide once whether to truncate to the minute, and document it.
- Normalize the IBAN (strip all whitespace, uppercase) *before* both the message and the body. Offer full form as the default and short form as an explicit option.
- Validate the amount against `^\d+(\.\d{1,2})?$` and `>= 0.01` before building. Do **not** reformat what the caller passed (no `strconv.FormatFloat`).
- Golden-file tests against the exact doc examples:
  - `Send EUR 1.23 to EE127310138155512606682602 at 2024-07-12T12:02:49Z`
  - `Send EUR 1.23 to EE12...2602 at 2024-07-12T12:02:49Z`
  - `Send EUR 1.23 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on ethereum at 2024-07-12T12:02:49Z`
- One sandbox integration test that actually signs (test-only key, in the integration build tag) and places a redeem order.

**Warning signs:** `400` from `POST /orders` with a signature/message error. Tests that build the message in one place and the amount string in another. Any `time.Now()` or `time.Local` inside the builder.

**Phase to address:** P3 (Orders & signature messages). Golden tests are a phase exit criterion.

**Confidence:** HIGH for the format strings (spec plus JS source agree). MEDIUM on whether the server compares amount strings literally, so the safe design assumes it does.

---

### Pitfall 2: Treating `POST /orders` as returning an Order, and retrying it blindly

**What goes wrong:**
- **Lost orders:** the SDK returns a zero `Order{}` (empty `ID`) for multisig/Safe orders. Real case: `POST /orders` returns **202 `{"code":202,"status":"Accepted"}` with no `id`** for orders pending signature confirmation (js-monorepo #153, Feb 2026; Monerium confirmed no id is returned).
- **Double payouts:** a retry after a timeout places a second redeem, sending the SEPA payout twice.

**Why it happens:**
- **Response shape:** the spec documents `200 → Order` *and* `202 → {code,status}`. The original JS types only modeled the Order.
- **No idempotency key:** there is no `Idempotency-Key` header. The only handle is the optional client-supplied UUID `id` in `NewOrder*` (added to JS SDK 3.4.5 after #151).
- **Retry middleware** treats every 5xx or timeout the same way.

**How to avoid:**
- **Model the result as a sum type.** Use `PlaceOrderResult{Order *Order; Accepted bool}` or an explicit `ErrOrderAccepted` sentinel, so callers can't mistake a 202 for a complete order.
- **Always send an `id`.** If the caller omits one, generate a UUIDv4 with `crypto/rand` (stdlib only), and **return it** in both the result and the error path. The caller can then `GET /orders/{id}` after a timeout instead of re-POSTing.
- **Never auto-retry `POST`.** This applies to `POST /orders`, `POST /orders/{id}/payments` (payment `externalId` can be added only once), `POST /ibans` and `POST /profiles` (409 on duplicate id). Retries are only for GET, and only for network errors, 429 and 5xx.
- **Write a "safe retry" example:**
  1. Place the order with `id`.
  2. On timeout or 5xx, `GET /orders/{id}`.
  3. Re-POST only on 404.
- **For Safe/multisig orders, document the signature path:** use `GET /signatures` (pending signature requests, `X-Total-Count` header) to find the order.

**Warning signs:** `PlaceOrder` returning `(*Order, error)` with no 202 branch. A retrying `RoundTripper` that doesn't check the method. Order tests with no 202 fixture.

**Phase to address:** P1 for the retry policy in the transport. P3 for the result type, id generation and safe-retry example.

**Confidence:**
- 202 without `id`: HIGH (spec plus maintainer comment).
- Server dedupe on a repeated `id`: **LOW** (409 vs silent vs duplicate is undocumented). Must be tested in sandbox before claiming idempotency in godoc.

---

### Pitfall 3: Relying on `GET /orders?state=placed|pending` to track in-flight orders

**What goes wrong:**
Reconciliation loops never see in-flight orders. js-monorepo #155 (open, Feb 2026, **production**) reports:
- `state=placed` and `state=pending` always return `[]`.
- An unfiltered list contains only `processed` and `rejected` orders.

**Why it happens:**
Developers trust the documented filter. An SDK "list pending orders" helper bakes the bug into consumers.

**How to avoid:**
- Track orders by **id** (client-generated, per Pitfall 2) with `GET /orders/{id}`, plus `order.created`/`order.updated` webhooks.
- Don't ship a "pending orders" convenience built on the state filter.
- Document the known issue in godoc for `ListOrders`.
- Add a sandbox integration test that asserts the filter behaviour, so a fix (or regression) is noticed.

**Warning signs:** Helpers named `PendingOrders()`, or dashboards built on state filters.

**Phase to address:** P3.

**Confidence:** MEDIUM (one open issue with no maintainer reply; it may have been fixed since).

---

### Pitfall 4: Closed enums and strict decoding break on Monerium's frequent renames

**What goes wrong:**
After a Monerium API change, the SDK starts failing every `GetProfile` or webhook parse. Callers' `switch` statements silently fall through.

**Why it happens:**
Monerium renames values in place, inside "v2", with no version bump:
- **Profile states, 2026-04-08:** `info_required` became `incomplete`. `pending` and `blocked` were removed. `submitted` was added.
- **Profile states, 2026-05-06:** `submitted` was renamed to `pending`. So **`pending` changed meaning within a month**.
- **Verification kinds:** `enhancedDueDiligence` became `sourceOfFunds`.
- **Profile form:** `taxId` became `tin`, and `taxResidenceCountry` became required.
- **Noble testnet chain:** `noble` became `grand` (2025-07-17).
- **`GET /orders` response:** changed from a bare array to `{"orders":[...]}` (2024-10/11).
- **`memo` semantics:** structured references moved to `referenceNumber` (effective 2025-12-15).

**How to avoid:**
- **Open string types:** model every enum as `type ProfileState string` with exported constants. Never `iota`.
- **No rejecting unknowns:** never return an error on unknown values, and never use `DisallowUnknownFields`.
- **Unknown events stay data:** the typed webhook event parser must surface unknown `type` values as a generic event, not an error.
- **Optional time fields:** keep them as `*time.Time`, so a missing or `null` value doesn't fail decoding of the whole response.
- **Follow the spec:** pin the OpenAPI spec version you modeled against in a comment or doc. Add a CI job (or a manual checklist step) to diff it against upstream `packages/openapi/openapi.yml`.
- Ship enum constants *with doc comments listing the date observed*, so drift is visible.

**Warning signs:** `json: cannot unmarshal`-style errors after a Monerium deploy. `String()` methods with a `default: panic`. Exhaustive switch linters enabled on API enums.

**Phase to address:** P1 sets the convention (in a contributing note or ADR). P2, P3 and P4 apply it.

**Confidence:** HIGH (all renames are in the official API changelog inside the spec).

---

### Pitfall 5: Chain naming confusion (names vs IDs, prod vs sandbox, v1 `network`)

**What goes wrong:**
Requests fail with invalid chain, or worse, go through on the wrong network.

**Why it happens:**
- **v1 vs v2:** v1 and old SDKs used a `chain` + `network` pair (e.g. `ethereum` + `goerli`). v2 uses a **single chain name**, and testnets have their own names. Blog posts and LLM-generated snippets still show v1 shapes and Goerli.
- **Testnet names:** `sepolia`, `chiado`, `amoy`, `arbitrumsepolia`, `lineasepolia`, `basesepolia`, `grand`. They are lowercase and concatenated: `arbitrumsepolia`, not `arbitrum-sepolia` or the display title "Arbitrum Sepolia".
- **Silent rewriting in the JS SDK:** in sandbox it rewrites `ethereum` to `sepolia` (`chainNameBackwardsCompatibility`). It also accepts numeric chain IDs and Cosmos IDs (`noble-1` becomes `noble`, `grand-1` becomes `grand`).
- **Drift between SDK and spec:** the JS SDK lists `scroll`/`scrollsepolia` and `camino`/`columbus`, which the current OpenAPI `Chain` enum does not. The spec adds chains over time (Arbitrum 2024-10, Base 2026-01).

**How to avoid:**
- **Open chain type:** `type Chain string` with constants for every name in the spec enum, and no closed validation. Unknown chains pass through to the API.
- **No silent rewriting.** If you want parity with JS, provide an explicit helper (e.g. `SandboxEquivalent(ChainEthereum) == ChainSepolia`) and an explicit `ChainFromID(uint64)`. Keep it out of the request path.
- **Godoc warning:** sandbox only accepts testnet names, and production only mainnet names.
- **Test fixtures:** use one table of `{name, chainID, sandbox, production}` as the single source of truth, mirroring the JS SDK's `EVM_CHAIN_PAIRS` refactor (#167/#170).

**Warning signs:** A `network` field anywhere in models. Hard-coded `goerli`/`mumbai`. A closed `switch` validation on chain.

**Phase to address:** P2 (first use: addresses/IBANs). P3 for the cross-chain message.

**Confidence:** HIGH.

---

### Pitfall 6: Wiring `golang.org/x/oauth2` incorrectly (context, HTTP client, auth style, error shape)

**What goes wrong:**
- **Context capture:** token refresh fails mysteriously hours later with `context canceled`.
- **Bypassed client:** the custom `*http.Client` (proxy, timeouts, `httptest` server, tracing) is ignored for token requests.
- **Doubled token calls:** every cold start makes *two* token requests.
- **Opaque errors:** token errors arrive as `oauth2.RetrieveError` with an empty `ErrorCode`, so callers can't inspect them.

**Why it happens:**
- **Stored context:** `clientcredentials.Config.TokenSource(ctx)` stores `ctx` and uses it for **every future refresh**. Passing a request-scoped context poisons the cached source.
- **Client via context:** x/oauth2 picks its HTTP client from `ctx.Value(oauth2.HTTPClient)`, not from your options. Without it, it uses `http.DefaultClient`.
- **Auth style:** the default `AuthStyleAutoDetect` tries HTTP Basic first, then falls back. Monerium's token endpoint (`POST /auth/token`, `application/x-www-form-urlencoded`) takes `client_id`/`client_secret` **in the body**, which is what the JS SDK sends.
- **Error shape:** Monerium returns errors as `{"code":400,"status":"Bad Request","message":"The client is not authorized…"}`, not RFC 6749 `{"error":…}`. x/oauth2 can't populate `ErrorCode`.

**How to avoid:**
- **Long-lived context:** build the token source once at client construction, with `context.WithValue(context.Background(), oauth2.HTTPClient, cfg.httpClient)`.
- **Body credentials:** set `AuthStyle: oauth2.AuthStyleInParams` and `TokenURL: baseURL + "/auth/token"`, derived from the environment option. Never hard-coded, or sandbox tokens would hit production.
- **Shared transport:** wrap with `&oauth2.Transport{Source: oauth2.ReuseTokenSource(nil, ts), Base: cfg.httpClient.Transport}`, so API calls and token calls share the caller's transport.
- **Typed token errors:** unwrap `*oauth2.RetrieveError`, parse `.Body` into the SDK's typed `*APIError`, and keep the original in the chain (`%w`) so both `errors.As` targets work.
- **Pluggable source:** the pluggable `TokenSource` option must accept any `oauth2.TokenSource` and skip the above entirely.
- **Tests:**
  - An `httptest` server counts token requests: 1 for N concurrent calls, and a refresh after expiry.
  - The token POST body contains the credentials and there is no `Authorization: Basic` header.

**Warning signs:** `TokenSource(r.Context())` anywhere. Token requests not hitting the test server. `ErrorCode == ""` in logs.

**Phase to address:** P1.

**Confidence:**
- x/oauth2 behaviour: HIGH (well-known library semantics).
- Monerium form-body auth and error shape: HIGH (spec plus JS source).
- Whether the token endpoint also requires `Accept: application/vnd.monerium.api-v2+json` (the JS SDK sends it, x/oauth2 won't): **LOW**. Verify in sandbox.

---

### Pitfall 7: Webhook verification done like the official sample (timing-unsafe, single signature, no replay or dedupe)

**What goes wrong:**
- **Forgeable or flaky signatures:** the check leaks timing, and breaks during secret rotation.
- **Duplicates processed twice:** the same event is handled more than once, e.g. crediting a user twice on `order.updated → processed`.
- **Dropped work:** processing is cancelled mid-flight.

**Why it happens:**
Monerium's own Go sample in the webhooks guide:
- Compares with `signature != expected`, which is not constant time.
- Assumes the header holds exactly one `v1,<sig>`. Standard Webhooks allows a space-separated list.
- Ignores `io.ReadAll` and base64 errors.
- Has no body size limit and no timestamp check.
- Calls `go processEvent(body)` after writing 200, so any use of `r.Context()` in it is already cancelled.

Other causes:
- **Contradictory docs:** the API reference says the HMAC is over a "minified JSON payload". The guide says it covers `webhook-id`, `webhook-timestamp` and the raw body. So people re-marshal the parsed JSON and break verification.
- **Event IDs:** `data.id` is the order/profile id, *not* the event id. Several events share it.

**How to avoid:**
- **Signed content:** `<webhook-id>.<webhook-timestamp>.<raw body bytes>`.
- **Key:** `base64.StdEncoding` decode of the secret with the `whsec_` prefix stripped. Reject a decode error at construction, not per request.
- **Comparison:** check **each** space-separated `v1,` entry with `hmac.Equal`.
- **Request checks:**
  - Read the body through `http.MaxBytesReader` (e.g. 1 MiB) *before* JSON decoding.
  - Require all three headers, returning 400 if missing.
  - Enforce a timestamp tolerance (configurable, default 5 min, `0` disables). Monerium sets none officially, and **LOW**-confidence reports say retries/replays may carry old timestamps, so expose the knob and document the trade-off.
- **Dedupe:** expose the `webhook-id` on the parsed event, and document that callers must dedupe on it. Optionally accept a small `Deduper` interface; don't ship a storage backend.
- **Handler semantics:** return 401 on bad signature and 200 only after the caller's handler returns nil. Never run caller code on a goroutine with the request context.
- **Secret helper:** `NewWebhookSecret()` returns `whsec_` + base64 of 32 random bytes from `crypto/rand`. Validate 24–64 bytes when parsing user-supplied secrets.
- **Tests:**
  - A known-answer vector built from the spec's example headers (`webhook-signature: v1,K5oZfzN95Z9UVu1EsfQmfVNQhnkZ2pj9o9NDN/H/pI4=`) if the secret and body can be reconstructed. Otherwise a self-generated vector.
  - Multi-signature header, tampered body, wrong secret, stale timestamp, missing headers, oversized body.

**Warning signs:**
- `==`/`!=` on signatures.
- `json.Unmarshal` before verification.
- `json.Marshal` of the event to recompute the HMAC.
- Dedupe on `data.id`.
- `go` statements inside the handler.

**Phase to address:** P4.

**Confidence:** HIGH for the scheme (guide, spec examples and Hookdeck agree). LOW for timestamp semantics on retries.

---

### Pitfall 8: Treating webhooks as reliable, ordered, complete delivery

**What goes wrong:**
State silently diverges. The subscription is auto-deactivated after a long outage, and missed events are **never replayed**.

**Why it happens:**
- **Limited retries:** 10 attempts over 12 hours with exponential backoff. After that the subscription goes `state: inactive` with `deactivationReason: "max delivery attempts reached"`.
- **No replay:** reactivating with `PATCH /webhooks/{id}` `{"state":"active"}` resumes delivery but doesn't replay.
- **Unclear retry scope:** the API reference words retries as applying to profile, profile-error and IBAN events, so order-event retry semantics are unclear.
- **No ordering guarantee:** ordering is undocumented.
- **Activation by callback:** `subscription.created` must get a 200, or the subscription is never created. If you reuse an endpoint already registered in another app, you get a 409 that partners don't understand (#226).
- **Opt-in event:** `profile.error` must be requested explicitly in `types`.
- **Notifications outside webhooks:** profile approval also comes by email.

**How to avoid:**
- **Types:** `WebhookSubscription.State` and `DeactivationReason` are typed and exposed.
- **Docs:** document "webhooks are hints; reconcile with GET" in package docs.
- **Reconcile example:** on startup, list subscriptions, reactivate inactive ones, then re-fetch orders and IBANs by id.
- **`http.Handler` behaviour:** answer `subscription.created` with 200 automatically.
- **Order state machine:** model it as monotonic: `placed → pending → processed | rejected`. Document that `processed` and `rejected` are terminal, and that out-of-order deliveries (`order.updated` before `order.created`) are possible.
- **409 errors:** map them on `POST /webhooks` to a clear typed error mentioning "URL already registered by another application".

**Warning signs:** No `GET /webhooks` usage in examples. Business logic that only runs inside the webhook handler.

**Phase to address:** P4 (types, handler, docs). P5 (reconcile example).

**Confidence:** HIGH (official guide and spec).

---

### Pitfall 9: Money as `float64`, or as anything other than the exact API string

**What goes wrong:**
- **Lost precision:** `0.1 + 0.2` problems.
- **Changed strings:** `1e+06` or `1000.000000` appears in requests, and signature messages no longer match (Pitfall 1).
- **Wrong decimals:** ISK gets mishandled. ISO-4217 says ISK has 0 decimals, but Monerium's order schema allows up to 2 decimals for all currencies.

**Why it happens:**
JSON amounts are strings (`"amount":"1000"`, balances too), and Go devs reach for `float64` with `json:",string"`.

**How to avoid:**
- **A string type:** `type Amount string`, plus a `ParseAmount` validator and optional `Cmp`/`IsZero` helpers on `math/big.Rat`. Stdlib only, so no shopspring dependency.
- **Round-trip exactly.** Never format through floats anywhere in the SDK.
- **Validate requests only.** Apply the order-request regex (`^\d+(\.\d{1,2})?$`, min 0.01) to requests, *not* responses. Balance strings may legitimately carry other precision (**LOW**: unverified).

**Warning signs:** `float64` or `strconv.ParseFloat` anywhere in `models`. `%f`/`%v` formatting of amounts.

**Phase to address:** P1 (type definition). P3 (validation in builders).

**Confidence:** HIGH.

---

### Pitfall 10: Forgetting or mis-scoping the versioned `Accept` header

**What goes wrong:**
Endpoints answer with a v1 shape, or with a different/legacy behaviour, and JSON decoding into v2 structs silently yields zero values.

**Why it happens:**
- **Header requirement:** the spec marks `Accept: application/vnd.monerium.api-v2+json` as **required** on every v2 operation.
- **Silent fallback:** a missing header is not necessarily an error.
- **Multipart:** file uploads use multipart. Custom code paths, like the JS SDK's separate `requestFormData`, are easy to miss.

**How to avoid:**
- **One code path:** a single internal `newRequest` sets `Accept`, `User-Agent` and `Content-Type`.
- **Assert in tests:** the test server asserts the `Accept` header on **every** handler. Use a shared test middleware that fails the test if the header is missing.
- **Token endpoint:** cover it once it is verified in sandbox (see Pitfall 6).

**Warning signs:** `http.NewRequest` called in more than one file. Tests that don't check headers.

**Phase to address:** P1.

**Confidence:** HIGH that the header is required. LOW on what the server does without it.

---

## Moderate Pitfalls

### IBAN handling
- **Normalization:**
  - The spec pattern allows spaces (`^(?:[A-Z]{2}[0-9]{2}(?:\s?[0-9A-Z]{4}){1,7}\s?[0-9A-Z]{1,4})$`) but says "should be stored without spaces".
  - Normalize (remove whitespace, uppercase) in one exported helper.
  - `PATCH /ibans/{iban}` puts the IBAN in the **path**, so a space-containing IBAN must be normalized, not just URL-escaped.
- **Status codes:** `POST /ibans` returns **202** (async provisioning) or **304** if the profile already has one; use Move IBAN instead. The Go client must not try to JSON-decode an empty 304/202 body. Return a typed result or a sentinel like `ErrIBANAlreadyExists`.
- **Short-IBAN bug:** the JS `shortenIban` checks `iban.length` *before* stripping spaces. Don't port that bug.
- **Phase:** P2 (IBANs). P3 (message).

### Link-address message and response codes
- **Exact constant:** the message is `I hereby declare that I am the address owner.`, including the trailing period. Export it as a constant and test it.
- **Response codes:** 201 means linked. 202 means onchain/ERC-1271 validation is pending (Safe). Return a result type that distinguishes them.
- **Safe signatures:** for Safe onchain signatures, `signature` is literally `"0x"` (Monerium verifies via ERC-1271 for up to 5 days). Validate EOA signatures as `^0x[0-9a-fA-F]{130}$`, but allow `0x` and longer Safe offchain signatures. Don't over-validate.
- **Phase:** P2.

### Response bodies that aren't the documented JSON
- **Empty bodies:** 202/304 can be empty or non-Order.
- **Non-JSON errors:** gateways may return HTML or plain text (the JS SDK handles this as a "Parse Error").
- **Error shape:** `errors` is `map[string]string`. The JS error type also carries an untyped `details`. `ServerError` (5xx) has only `code` and `status`.
- **Typed error rules:**
  - Always set `StatusCode` from the HTTP response, not the body.
  - Keep `RawBody []byte` (bounded size).
  - Decode `details` as `json.RawMessage`.
  - Never fail error construction because the body didn't parse.
- **Sentinels:** `ErrNotFound`, `ErrUnauthorized`, `ErrForbidden`, `ErrConflict` via `errors.Is` on status. Distinguish `ForbiddenPartnerError` (missing partner privilege or scope, e.g. issue orders need the `order.create.issue` scope) via the message.
- **Phase:** P1.

### Pagination that doesn't exist
- **What's actually there:**
  - No pagination parameters are documented on any list endpoint.
  - `GET /orders` was wrapped in `{"orders": [...]}` "to make pagination easier in future".
  - `/signatures` returns `X-Total-Count`.
  - Building cursor/offset iterators now means inventing API surface that will break when Monerium ships the real thing.
- **Recommendation:**
  - Return the wrapper struct (`OrderList{Orders []Order}`) so new metadata fields can be added non-breakingly.
  - Expose `TotalCount` where the header exists.
  - Defer iterator helpers until Monerium documents pagination. This **contradicts the PROJECT.md requirement "Pagination helpers"**, so the roadmap should downgrade it to "list wrappers + future-proof types".
- **Phase:** P2/P3.

### Sandbox vs production differences
- **Credentials are separate:**
  - Separate client credentials, apps and webhook secrets per environment.
  - Production requires KYB at monerium.app and a production application.
  - Sandbox uses fake money and simulated SEPA/peripherals.
- **Chain names differ** (Pitfall 5).
- **Base URLs:** `https://api.monerium.dev` / `https://api.monerium.app`, no `/v2` path segment. The token URL derives from the same base.
- **Safety default:**
  - `WithEnvironment(Production)` should be explicit.
  - The default may be sandbox, as in the JS SDK (`getEnv` defaults to `'sandbox'`).
  - Log or doc which environment is active. Mixing a sandbox token with the production base URL yields confusing 401s.
- **Phase:** P1.

### Validation the API enforces that the SDK should mirror (or at least document)
- **Memo:** 5–140 chars. A memo like `"abc"` is rejected.
- **`referenceNumber`:** at most 35 chars.
- **Supporting documents:**
  - Personal third-party payouts of at least EUR 15,000 require `supportingDocumentId`, from a file upload (PDF/JPEG, at most 5 MB, filename at most 100 chars).
  - Cross-chain orders of at least EUR 15,000 also require a file.
- **Issue orders:** beta, need the scope, and aren't processed until `POST /orders/{id}/payments`. The payment `externalId` must be a UUID and can be added only once.
- **Mirroring:** cheap client-side checks give better errors, but keep them **lenient**. When in doubt, let the server decide, because rules change (Pitfall 4).
- **Phase:** P3.

### Rate limits (undocumented)
- **Unknown territory:** no published limits, no documented 429 format, no `Retry-After` contract (**LOW**).
- **GET retry policy:**
  - Honor `Retry-After` if present.
  - Exponential backoff with jitter.
  - Max 3 attempts.
  - Context-aware sleeps.
  - Off by default or configurable.
- **Never** for POST/PATCH/DELETE.
- **Phase:** P1.

---

## Minor Pitfalls

- **Module and API "v2" confusion.** The module path `github.com/massigerardi/monerium-sdk` must stay `v0.x`/`v1.x`. Don't add `/v2` to the module path to signal "API v2"; Go reserves `/vN` for module major versions. The directory has a hyphen, so the package clause must be `package monerium`, with that name documented in the README import example.
- **Retry-after-auth mismatch.** Don't retry a 401 by re-fetching tokens in a loop. One forced refresh at most, then surface the error.
- **`http.Client` without timeout.** If the caller passes no client, default to one with a sane `Timeout` (e.g. 30 s). Always honor `ctx`.
- **Leaking response bodies.** Always `defer resp.Body.Close()`. Drain bounded bytes (`io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))`) before close so keep-alive connections are reused. Cap error-body reads.
- **`time.Time` decoding of `""`.** Use pointer times for optional fields; RFC3339 with fractional seconds is fine with `time.Time`.
- **Overly clever generics.** An internal `do[T any](ctx, req) (T, error)` helper is fine. Don't expose generic public APIs (`client.Get[T]`) or functional-option builders for every request. Keep per-resource methods and plain structs, which is what godoc readers expect.
- **Leaking `x/oauth2` types into too much API.** Accepting `oauth2.TokenSource` is fine (stable interface). Avoid returning `*oauth2.Token` from SDK calls.
- **v1 token contracts.** V1 tokens are named "Monerium EUR emoney"; V2 tokens are named "EURe". Never hard-code token contract addresses. Use `GET /tokens`.

---

## Technical Debt Patterns

| Shortcut | Immediate Benefit | Long-term Cost | When Acceptable |
|----------|-------------------|----------------|-----------------|
| Closed `iota` enums for states/chains | Exhaustive switches | Breaks on every Monerium rename (5+ renames in 2026 alone) | Never |
| Generic retry middleware for all methods | One place for resilience | Duplicate payouts on POST /orders | Never |
| `float64` amounts | Arithmetic convenience | Precision loss, broken signature messages | Never |
| Pagination iterators invented ahead of the API | Ticks the PROJECT.md checkbox | Breaking change when real pagination ships | Never; wrap list responses instead |
| Hand-coded models without spec reference | Faster start | Silent drift from OpenAPI | Acceptable in P2 if the modeled spec version is recorded and diffed before each release |
| Skipping sandbox integration tests | Green CI without secrets | Message-format and 202/304 bugs only found in production | Acceptable for PRs; required before each tagged release |
| Tagging v1.0.0 early | "Stable" signal | Locks API while Monerium still renames fields; `/v2` module path churn later | Only after P5 plus one real consumer (Ambulando) in production |

## Integration Gotchas

| Integration | Common Mistake | Correct Approach |
|-------------|----------------|------------------|
| `POST /auth/token` | Basic auth / auto-detect, request-scoped ctx | `AuthStyleInParams`, background ctx with injected `HTTPClient`, token URL from environment |
| `POST /orders` | Expect `Order`; retry on timeout | Handle 200 Order **and** 202 Accepted; always send client `id`; GET-by-id before re-POST |
| `GET /orders?state=` | Use `placed`/`pending` filters for monitoring | Track by id plus webhooks (filter reportedly broken, #155) |
| `POST /ibans` | Decode empty 202/304 as JSON | Status-aware result; 304 means use Move IBAN |
| `POST /addresses` | Assume 201 | 201 or 202 (Safe/ERC-1271 pending) |
| Webhook receiver | Re-marshal JSON, `!=` compare, dedupe on `data.id` | Raw bytes, `hmac.Equal` across all `v1,` entries, dedupe on `webhook-id` |
| `POST /webhooks` | Endpoint down at registration, or URL reused across apps | Deploy receiver first (`subscription.created` must 200); handle 409 |
| Sandbox | Use `ethereum`/`gnosis` chain names | `sepolia`/`chiado`/`amoy`/... |
| Errors | Assume `{code,status,message}` always | Tolerate empty, HTML, `ServerError` (no message), `errors` map |

## Performance Traps

| Trap | Symptoms | Prevention | When It Breaks |
|------|----------|------------|----------------|
| New `Client` (and token source) per request | Token endpoint hammered, possible throttling | Document `Client` as long-lived and goroutine-safe; test concurrent use with `-race` | Any request volume above trivial |
| Unbounded `io.ReadAll` of responses/webhooks | Memory spikes, DoS on webhook endpoint | `MaxBytesReader` / `LimitReader` | Malicious or misbehaving sender |
| Not draining bodies | Connection churn, TLS handshakes per call | Drain and close | Steady background polling |
| Polling instead of webhooks for order status | Hits undocumented rate limits | Webhooks plus targeted GET-by-id | Hundreds of open orders |

## Security Mistakes

| Mistake | Risk | Prevention |
|---------|------|------------|
| Logging tokens/secrets (`%+v` of config, `httputil.DumpRequest` in debug hooks, error strings containing request headers) | Credential theft; partner account takeover | Redacting `String()`/`GoString()`/`LogValue()` on credential types; never include headers in errors; test that `fmt.Sprintf("%+v", cfg)` doesn't contain the secret |
| Timing-unsafe webhook signature compare | Signature forgery via timing oracle | `hmac.Equal` |
| Verifying only one signature entry | Rotation outage, which tempts people to disable verification | Iterate all `v1,` entries |
| No webhook replay/dedupe | Double credit/settlement | Expose `webhook-id`; optional tolerance window; document idempotent handlers |
| Builder using `time.Now()` with far-future timestamps | A signed redeem message valid "any time in the future" stays replayable if leaked | Take an explicit `time.Time`; default to now; document the future-timestamp risk (needed only for slow multisig) |
| Token URL configurable separately from base URL | Credentials sent to an attacker-controlled host via misconfig | Derive the token URL from the environment/base URL; validate HTTPS unless an explicit test option is set |
| Signing inside SDK (go-ethereum) | Key custody in library | Out of scope per PROJECT.md: build messages only |

## UX Pitfalls (developer experience)

| Pitfall | User Impact | Better Approach |
|---------|-------------|-----------------|
| `PlaceOrder` returns `(*Order, nil)` with empty ID on 202 | Caller thinks the order failed or doesn't exist | Explicit `Accepted` result plus returned client id |
| Generic `error` strings | Can't branch on 409/403/422 | `*APIError` plus `errors.Is` sentinels |
| Silent prod/sandbox chain rewriting | Wrong network surprises | Explicit helpers only |
| Missing godoc on async semantics (202, webhooks, 5-day Safe window) | Integrators build wrong flows | Package-level "Order lifecycle" doc and runnable examples |

## "Looks Done But Isn't" Checklist

- [ ] **Signature builder:** golden tests for all three doc examples; UTC `Z` formatting; amount/IBAN shared with the request body; explicit time argument.
- [ ] **PlaceOrder:** 202 fixture test; client `id` auto-generated and returned on error; no retry on POST.
- [ ] **Auth:** token fetched once under concurrency (`-race`); custom `http.Client` used for token requests; credentials in body; RetrieveError mapped to `*APIError`.
- [ ] **Headers:** test middleware asserts `Accept: application/vnd.monerium.api-v2+json` on every endpoint, including multipart upload.
- [ ] **Enums:** unknown profile state, chain and webhook type decode without error.
- [ ] **Webhooks:** multi-signature header, tampered body, missing headers, oversized body, stale timestamp, unknown event type, `subscription.created` all tested; constant-time compare.
- [ ] **IBAN:** 202/304 empty-body handling; normalization helper; path escaping on move.
- [ ] **Errors:** HTML/empty error body doesn't panic or lose the status code.
- [ ] **Secrets:** `%+v` of client/config/token source contains no secret (test).
- [ ] **Sandbox integration:** link address, request IBAN, place redeem with real signature, receive a webhook (behind a build tag), run before every release.

## Recovery Strategies

| Pitfall | Recovery Cost | Recovery Steps |
|---------|---------------|----------------|
| Closed enums shipped in v1.x | HIGH | Type change is breaking; requires v2 module path. Avoid by getting it right in P1 |
| Duplicate order placed by retry | HIGH (real money) | Contact Monerium support; add client `id` and remove POST retry; postmortem |
| Signature message mismatch in production | MEDIUM | Patch release of builder; golden test for failing case |
| Webhook subscription deactivated | LOW–MEDIUM | `PATCH` state to `active`; reconcile via GET for the gap window |
| Secret found in logs | MEDIUM | Rotate client secret / webhook secret in Monerium dashboard; patch redaction |

## Pitfall-to-Phase Mapping

| Pitfall | Prevention Phase | Verification |
|---------|------------------|--------------|
| Accept header missing (10) | P1 | Header-asserting test middleware on all handlers |
| oauth2 wiring (6) | P1 | Token-count, body-auth and custom-client tests; `-race` |
| Error shape / non-JSON bodies | P1 | Table tests with HTML, empty and ServerError bodies |
| Retry policy on POST (2) | P1 | Test: transport never retries POST on 5xx/timeout |
| Money as string (9) | P1 / P3 | No `float` in models (lint grep in CI) |
| Secret logging | P1 | `%+v` redaction tests |
| Open enums (4) | P1 convention, P2–P4 | Unknown-value decode tests per enum |
| Chain naming (5) | P2 | Chain table test; no silent rewrite |
| IBAN normalization / 202-304 | P2 | Empty-body status tests; normalization table |
| Link address message / 201-202 | P2 | Constant test; status result test |
| Pagination over-engineering | P2 (roadmap scoping) | List wrappers only; requirement re-scoped |
| Signature message mismatch (1) | P3 | Golden tests plus one sandbox signed order |
| 202 without id / idempotency (2) | P3 | 202 fixture; sandbox test of duplicate `id` behaviour |
| State-filter bug (3) | P3 | Sandbox assertion test; godoc note |
| Webhook verification (7) | P4 | Vector and negative tests; `hmac.Equal` grep |
| Webhook reliability (8) | P4 / P5 | Reconcile example; inactive-subscription handling |
| Premature v1.0.0 / module path | P5 | Release checklist: stay v0.x until Ambulando runs it in production |

## Sources

- Monerium OpenAPI spec (official, `monerium/js-monorepo/packages/openapi/openapi.yml`, fetched via GitHub API 2026-12-11). Covers the `NewOrderRedeem`/`NewOrderCrossChain` message rules, `AcceptHeaderV2`, `Chain` enum, `IBAN` pattern, `Error`/`ServerError` schemas, `POST /orders` 200/202, the embedded API changelog (enum renames, `{orders:[]}` wrapper, noble→grand, memo/referenceNumber), and webhook examples.
- Monerium JS SDK source (official, `packages/sdk/src/utils.ts`, `chains.ts`, `client.ts`, `errors.ts`, `constants.ts`, `transport.ts`). Covers `placeOrderMessage`, `rfc3339` (local offset), `shortenIban`, sandbox chain rewriting, form-encoded `client_credentials`, `normalizeApiError`, and the LINK_MESSAGE constant.
- Monerium JS SDK CHANGELOG (v3.0.0 "API v2" 2024-12-09 … v4.2.0 2026-08-19) and OpenAPI CHANGELOG (v2.0.1 … v2.5.0).
- Monerium webhooks guide partial (`apps/developer/docs/_partials/webhooks.mdx`). Covers the signing scheme, the official Go/Node samples, retries, deactivation, no replay, and `profile.error` opt-in.
- https://docs.monerium.com/api: API reference, cross-check of the above, including the "minified JSON payload" wording.
- GitHub issues, monerium/js-monorepo:
  - #153 (202 without order id, Feb 2026)
  - #155 (state=placed/pending filter returns empty, production, Feb 2026)
  - #151 (client-provided order id, shipped 3.4.5/3.4.8)
  - #154 (signed message not returned; timestamp reconstruction is fragile)
  - #226 (webhook 409 conflict across apps, Sep 2026)
  - #143 (client-credentials guard regression)
  - #167/#170 (chain support refactor)
- Hookdeck, "Guide to Monerium Webhooks" and Monerium webhooks skill (secondary, LOW). Covers Standard Webhooks alignment, dedupe on `webhook-id`, and the timestamp-tolerance caveat on redeliveries.
- golang.org/x/oauth2 semantics (`clientcredentials.Config.TokenSource` ctx capture, `oauth2.HTTPClient` context key, `AuthStyleAutoDetect`, `RetrieveError`). Well-established library behaviour; verify against the pinned version in P1.

---
*Pitfalls research for: Go SDK for Monerium v2 API*
*Researched: 2026-12-11*
