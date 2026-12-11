# Feature Research

**Domain:** Go client SDK for the Monerium v2 REST API (backend partner, OAuth2 `client_credentials`, whitelabel)
**Researched:** 2026-12-11
**Confidence:** HIGH for the endpoint surface, message formats, and webhook scheme. These come from Monerium's own OpenAPI 3.1 spec (changelog entries up to 2026-12-09) and were cross-checked against the official `@monerium/sdk` v4.2.0 source and Monerium's own integration guides. MEDIUM for the feature classification, which is judgment.

> **Confidence-tier note.** The GSD `classify-confidence` seam rates the `webfetch` and `websearch` providers as LOW. The findings marked HIGH below do not rest on search snippets. They come from primary artifacts downloaded directly from the vendor: the machine-readable OpenAPI spec (`docs.monerium.com/redocusaurus/api.yaml`) and the source of `github.com/monerium/js-monorepo` at commit `21a084b` (2026-12-09). Claims supported only by prose docs or inference are marked MEDIUM or LOW inline.

---

## Part A — Monerium v2 API Surface (reference for requirements)

### A.1 Environments, headers, conventions

| Item | Value | Confidence |
|------|-------|------------|
| Production base URL | `https://api.monerium.app` (web: `https://monerium.app`) | HIGH (spec `servers` + SDK `config.ts`) |
| Sandbox base URL | `https://api.monerium.dev` (web: `https://sandbox.monerium.dev`) | HIGH |
| Version header | `Accept: application/vnd.monerium.api-v2+json`. The spec marks it required on most resource endpoints, Monerium's rules say "all requests", and the JS SDK sends it on every call. **Send it on every request.** | HIGH |
| Auth | `Authorization: Bearer <access_token>` (from `POST /auth/token`) | HIGH |
| IDs | All resource IDs are UUIDs. The zero UUID is reserved for Monerium. | HIGH |
| Amounts | Decimal **strings** (`"1000"`, `"1.23"`), max 2 decimals, min `0.01` for redeem | HIGH |
| Timestamps | RFC3339 UTC, optional fractional seconds (`2024-07-29T12:21:58.777884Z`) | HIGH |
| Error body | `{code:int, status:string, message:string, errors?:{field:msg}}`. 5xx `ServerError` is `{code, status}` only. The JS SDK also tolerates `error` and `details` keys. | HIGH |
| Rate limiting | `429` with `Retry-After` (seconds). Back off exponentially. No published quotas. | MEDIUM (guides only, not in spec) |
| Pagination | **None.** No list endpoint takes page/limit/cursor params. Lists come back wrapped (`{orders:[...]}`), some with `total`, and `/signatures` also returns `X-Total-Count`. The 2024-10-22 changelog says the wrapper was added "to make it easier to handle pagination" in the future. | HIGH (absence verified across the whole spec) |
| Profile scoping | Calls act on the **caller's default profile** unless `profile` is passed (query param on lists, body field on writes). A whitelabel partner must pass the customer's profile ID explicitly. | HIGH |
| App types | Endpoints are badged **Whitelabel**, **Private**, or unbadged (all). Calling a whitelabel-only endpoint without partner privileges returns `403 ForbiddenPartnerError`. | HIGH |
| Beta | Issue orders and `POST /orders/{id}/payments` are **Beta**. The swap endpoints are a **sandbox-only preview**. | HIGH |

### A.2 Endpoint catalogue

Legend for the Access column: **All** = any app type, **WL** = Whitelabel, **PR** = Private, **OAuth** = user OAuth flows.

#### Auth

| Method | Path | Access | Request | Response | Notes |
|---|---|---|---|---|---|
| POST | `/auth/token` | All (no bearer) | form-urlencoded: `grant_type=client_credentials`, `client_id`, `client_secret` (other grants: `authorization_code` + `code`, `code_verifier`, `redirect_uri`; `refresh_token` + `refresh_token`) | `{access_token, expires_in:3600, refresh_token?, token_type:"Bearer"}` | Client credentials: no refresh token. Re-request on expiry. 400 `Error` on bad client. |
| GET | `/auth/context` | All | — | `UserContext{userId, email, name, roles[], auth{method, subject, verified}, defaultProfile, profiles[ProfileSummary]}` | Use as a "whoami" and connectivity check. |
| POST/GET | `/auth` | OAuth | PKCE (`code_challenge`, S256) or SIWE (`authentication_method=siwe`, `message`, `signature`) | 302/307 redirect | Out of scope for v1. |
| GET | `/` | public | — | `{hello, docs, twitter}` | Optional health ping. |

#### Webhook subscriptions (WL + PR)

| Method | Path | Request | Response | Notes |
|---|---|---|---|---|
| GET | `/webhooks` | — | `{subscriptions:[WebhookSubscription]}` | |
| POST | `/webhooks` | `{url*, secret*, types?[]}` | 201 `WebhookSubscription{id, url, types[], state, deactivationReason?}` | The partner generates the secret: `whsec_` + base64 of 24–64 random bytes. Default types are `iban.updated` and `profile.updated`. `profile.error` is opt-in. Creation **synchronously** delivers `subscription.created`; if the endpoint doesn't return 200, the subscription isn't created. |
| PATCH | `/webhooks/{subscription}` | `{state?: active\|inactive, types?[]}` | 200 `WebhookSubscription` | `url` and `secret` are immutable. Setting `active` reactivates a subscription that was auto-deactivated; missed events are **not** replayed. |
| — | *(no DELETE)* | | | Deactivate with PATCH instead. |

Subscribable types: `iban.updated`, `order.created`, `order.updated`, `profile.error`, `profile.updated`.

#### Profiles and KYC/KYB onboarding

| Method | Path | Access | Request | Response | Notes |
|---|---|---|---|---|---|
| GET | `/countries` | public | — | `{countries:[{name, code, nationality, residency}], total}` | Risk tier enum: `low\|medium\|high\|restricted\|prohibited` |
| POST | `/profiles` | WL | `{kind*: personal\|corporate, id?: UUID}` | 201 `Profile` | Partner-supplied `id` → **409 "Profile already exists"** on a repeat, which gives natural idempotency. `kind` is immutable. |
| GET | `/profiles` | All | query `state?`, `kind?` | `{profiles:[ProfileSummary{id, kind, name, state, meta?}]}` | |
| GET | `/profiles/{profile}` | All | — | `Profile` = oneOf `ProfilePersonal`/`ProfileCorporate` (discriminated by `kind`) with `details{state}`, `form{state}`, `verifications[...]`, `meta{reason?, reasonCode?}` | Corporate verification items carry `personId`. |
| PATCH | `/profiles/{profile}/state` | WL | `{state:"closed"*, reasonCode*: compliance\|inactive\|user-requested\|duplicate\|other, reason?(≥5 chars, required if other)}` | 202 (no body) | 409 if already closed or there are pending orders. Closing also closes the profile's IBANs asynchronously. |
| POST | `/profiles/{profile}/share` | WL | `{provider:"sumsub"*, personal:{token} \| corporate:{token}}` | 202 | **Preferred onboarding path.** Fills `details` and `verifications`. Corporate sharing requires a per-partner flag (KYB sharing shipped 2026-12-09). Progress arrives via `profile.updated`. |
| PATCH | `/profiles/{profile}/details` | WL | `{personal: PersonalDetails+idDocument}` or `{corporate: CorporateDetails}` | 202 | KYC-reliance model only. 409 if already approved. Corporate includes `representatives[]`, `finalBeneficiaries[]`, `directors[]`. |
| PATCH | `/profiles/{profile}/form` | WL | `{personal: PersonalForm}` or `{corporate: CorporateForm}` | 202 | **Always required** (risk data: occupation, fundOrigin, monthlyTurnover, tin, taxResidenceCountry…). About 96 enum codes across the KYC schemas. |
| PATCH | `/profiles/{profile}/verifications` | WL | `{personal:[{kind, documents:[{kind, fileId, side?}]}]}` or `{corporate:[{kind, personId?, documents}]}` | 202 | `sourceOfFunds` is submitted here by all partners. Other kinds come from Sumsub or the reliance model. |
| POST | `/files` | All | `multipart/form-data` field `file` (PDF/JPEG, ≤5 MB, filename ≤100 chars) | 200 `{id, name, type, size, hash, meta{uploadedBy, createdAt, updatedAt}}` | `id` → `fileId` / `supportingDocumentId`. |

Profile states: `created → incomplete → pending → (review) → approved | rejected`, plus `closed`. Section states: `incomplete|pending|approved|rejected`. Verification states add `review`. These were renamed in 2026 (`submitted`→`pending`, `info_required`→`incomplete`), which is evidence that the **enums churn**.

Deprecated and removed (do not implement): `POST /auth/signup`, `PUT /profiles/{profile}/details|form|verifications`, `GET /profiles/{profile}/balances`.

#### Addresses (wallet linking) and balances

| Method | Path | Request | Response | Notes |
|---|---|---|---|---|
| POST | `/addresses` | `{profile?, address*, chain*, message*, signature*}` | **201** (linked, `{}`) or **202** `{code:202, status:"Accepted"}` (Safe on-chain signature pending, polled for up to 5 days) | `message` must be exactly `I hereby declare that I am the address owner.` 400 `errors` map on validation failure. |
| GET | `/addresses` | query `profile?`, `chain?` | `{addresses:[{profile, address, chains[]}]}` | |
| GET | `/addresses/{address}` | — | `{profile, address, chains[]}` | |
| GET | `/balances/{chain}/{address}` | query `currency` (repeatable; default `eur`) | `{address, chain, balances:[{currency, amount}]}` | No Accept-v2 in spec; send it anyway. |

Signature encodings: EOA `^0x[0-9a-fA-F]{130}$` (65-byte `personal_sign`, EIP-191); Safe on-chain literal `"0x"`; Safe off-chain = aggregated owner signatures (ERC-1271 checked).

#### IBANs (EUR only)

| Method | Path | Request | Response | Notes |
|---|---|---|---|---|
| POST | `/ibans` | `{address*, chain*}` | **202** (provisioning, seconds) or **304 Not Modified** (profile already has an IBAN; move it instead) | Precondition: the profile is approved and the address is linked. The JS SDK also sends `profile?` and `emailNotifications` (default `true`). Those fields are **not in the spec** (MEDIUM). Completion arrives via `iban.updated`. |
| GET | `/ibans` | query `profile?`, `chain?` | `{ibans:[IBANObject{iban, name, bic, profile, address, chain}]}` | |
| GET | `/ibans/{iban}` | — | `IBANObject` | URL-encode the IBAN path segment. |
| PATCH | `/ibans/{iban}` | `{address*, chain*}` | 200 `{}` | Re-routes incoming EUR to another address or chain. |

#### Orders and payments

| Method | Path | Request | Response | Notes |
|---|---|---|---|---|
| POST | `/orders` | oneOf **Redeem** / **Cross-chain** / **Issue** (below) | **200** `Order` or **202** `{code, status:"Accepted"}` (multisig pending) | Optional client-supplied `id` (UUID). |
| GET | `/orders` | query `address?`, `txHash?`, `profile?`, `memo?`, `state?` | `{orders:[Order]}` | No pagination. |
| GET | `/orders/{orderId}` | — | `Order` | |
| GET | `/orders/{orderId}/payments` | — | `{payments:[Payment], total}` | Added 2026-09-15. Several payments are possible (reject/refund). Cross-chain orders have none. `Payment{id, orderId, direction in\|out, currency, amount, counterpart, memo, referenceNumber, reference, type INTERNAL\|INST\|TIPS\|TARGET2\|SEPA\|SWIFT, uetr, instructionId, meta.processedAt}` |
| POST | `/orders/{orderId}/payments` | `{externalId*: UUID, amount*, currency*}` | 200 `Order` | **Beta.** Issue orders only. Requires the `order.create.issue` scope. Only once per order. |

Order body variants:
- **Redeem (SEPA payout):** `{id?, kind:"redeem", address, chain, currency, amount, counterpart:{identifier:{standard:"iban", iban}, details: Individual{firstName, lastName, country} | Corporation{companyName, country} | Own{own:true}}, message, signature, memo?(5–140), referenceNumber?(≤35), supportingDocumentId?}`. `supportingDocumentId` is required for personal third-party payouts of €15,000 or more. `memo` and `referenceNumber` are mutually exclusive (`referenceNumber` wins), and the default memo is "Powered by Monerium".
- **Cross-chain:** `kind:"redeem"` with `counterpart:{identifier:{standard:"chain", address, chain}}`, plus `message` and `signature`.
- **Issue (Beta):** `{kind:"issue", address, chain, currency, amount, counterpart(payer), memo?, referenceNumber?, supportingDocumentId?}`. No signature. The order stays unprocessed until `POST /orders/{id}/payments`.

`Order` response: `{id, kind: issue|redeem, profile, address, chain, currency, amount, counterpart: CounterpartResponse, memo, referenceNumber?, state: placed|pending|processed|rejected, meta:{placedAt, processedAt?, rejectedReason?, supportingDocumentId?, txHashes?[]}}`. `CounterpartResponse.identifier` is a oneOf of `iban` / `chain` / `account` (`{standard:"account", accountNumber, address, bic}`). `details` is a oneOf of individual / corporation / issue-sender `{name, address?}`, and is empty for cross-chain.

#### Tokens, signatures, swap

| Method | Path | Request | Response | Notes |
|---|---|---|---|---|
| GET | `/tokens` | — | bare array `[{currency, ticker, symbol, chain, address, decimals}]` | The spec says BearerAuth, but the JS SDK calls it unauthenticated. `decimals` is typed **string** but the examples show **int**, so decode it tolerantly. |
| GET | `/signatures` | query `address?`, `chain?`, `kind?: linkAddress\|order`, `profile?` | `{pending:[PendingSignature{id?, kind, chain, address, amount?, counterpart?, currency?, message?, createdAt}], total}` + `X-Total-Count` | Pending multisig and Safe signature requests. |
| GET | `/swap/{chain}/{sellToken}/{buyToken}` | query `walletAddress*`, `sellAmount` xor `buyAmount` (≥1) | `SwapQuote` + `X-Quote-Token` header | **Sandbox preview** on Arbitrum Sepolia, USDC/EURe. Replaced once already (2026-07-21). |
| POST | `/swap/accept` | header `X-Quote-Token`, no body | `SwapAcceptedQuote` (signed quote + calldata) | Preview. 409 if already accepted, 503 possible. |

### A.3 Signature message formats (exact)

| Purpose | Format | Rules | Confidence |
|---|---|---|---|
| Link address | `I hereby declare that I am the address owner.` | Fixed string, including the trailing period. Signed with `personal_sign`. | HIGH (spec + SDK `constants.ts`) |
| Redeem to IBAN | `Send <CURRENCY> <AMOUNT> to <IBAN> at <TIMESTAMP>` | `CURRENCY` is uppercase ISO (`EUR`). `AMOUNT` must equal the order `amount` string. `IBAN` is either uppercase without spaces or **shortened**: the first 4 characters + `...` + the last 4, always 11 chars (`EE12...2602`). `TIMESTAMP` is RFC3339 "accurate to the minute" and must be **within 5 minutes of now or in the future**. | HIGH |
| Cross-chain | `Send <CURRENCY> <AMOUNT> to <ADDRESS> on <CHAIN> at <TIMESTAMP>` | `ADDRESS`/`CHAIN` = `counterpart.identifier.address` / `.chain` (chain as its lowercase API name) | HIGH |

Examples from the spec: `Send EUR 1.23 to EE127310138155512606682602 at 2024-07-12T12:02:49Z`, `Send EUR 1.23 to EE12...2602 at 2024-07-12T12:02:49Z`, `Send EUR 1.23 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on ethereum at 2024-07-12T12:02:49Z`.

The sources disagree on seconds. The spec examples include them (`12:02:49Z`), the whitelabel guide says "accurate to the minute (no seconds)", and the OAuth guide says "seconds are zero". The JS SDK `placeOrderMessage` emits local time **with seconds and a numeric offset**, and shortens the IBAN only when the currency is EUR. **Recommendation:** emit UTC with seconds zeroed (`2024-07-12T12:02:00Z`). That satisfies every stated rule. Accept an injected clock so the result is deterministic. Confidence that zeroed-seconds UTC is accepted: MEDIUM; verify in sandbox integration tests.

### A.4 Chains and currencies

| Production | Sandbox | EVM chainId (prod/sandbox) | In spec `Chain` enum |
|---|---|---|---|
| `ethereum` | `sepolia` | 1 / 11155111 | yes |
| `gnosis` | `chiado` | 100 / 10200 | yes |
| `polygon` | `amoy` | 137 / 80002 | yes |
| `arbitrum` | `arbitrumsepolia` | 42161 / 421614 | yes |
| `linea` | `lineasepolia` | 59144 / 59141 | yes |
| `base` | `basesepolia` | 8453 / 84532 | yes (added 2026-01-22) |
| `noble` (Cosmos) | `grand` | n/a | yes |
| `scroll` | `scrollsepolia` | 534352 / 534351 | **no**: JS SDK only (MEDIUM) |
| `camino` | `columbus` | 500 / 501 | **no**: JS SDK only (MEDIUM) |

Currencies (lowercase on the wire): `eur`, `usd`, `gbp`, `isk`. Token symbols: `EURe`, `GBPe`, `USDe`, `ISKe` (18 decimals on EVM). IBANs and SEPA are **EUR only**. Allowed chain values differ between sandbox and production. The chain set has grown about once or twice a year, so model `Chain` as an **open string type with constants**, not a closed enum.

### A.5 Webhooks: delivery, payloads, verification

**Envelope:** `{"type": "<event>", "timestamp": "<RFC3339>", "data": <payload>}`.

| Event | `data` | Default-subscribed |
|---|---|---|
| `subscription.created` | *(none; envelope only)* | sent on create |
| `profile.updated` | `Profile` (personal/corporate oneOf) | yes |
| `profile.error` | `{id, kind, errors:[{field, reason}]}` | no (opt-in) |
| `iban.updated` | `IBANObject` | yes |
| `order.created` | `Order` | no |
| `order.updated` | `Order` (sent on processed or rejected) | no |

Profile approval is also sent by email. Monerium's guidance is to use `profile.updated` rather than polling.

**Verification follows the Standard Webhooks scheme (HIGH):**
- Headers: `webhook-id` (event ID; identical across retries, so use it for dedup), `webhook-timestamp` (unix seconds), `webhook-signature` (one or more `v1,<base64>` entries, **space-separated**; the official Node example does `split(' ')`. One whitelabel reference calls them "comma-separated", which is misleading because the comma sits inside each entry).
- Signed content: `{webhook-id}.{webhook-timestamp}.{rawBody}` (exact raw bytes, before any JSON re-encoding).
- Key: `base64decode(secret without "whsec_" prefix)`. Algorithm: HMAC-SHA256, base64 (std) digest, compared in **constant time** against each `v1,` entry.
- Tolerance: Monerium recommends rejecting timestamps more than 5 minutes off (the Node example uses ±300s).
- Retries: non-200 responses are retried with exponential backoff up to 10 times over 12 hours. After that the subscription goes `inactive` with `deactivationReason: "max delivery attempts reached"`. Reactivate with PATCH; nothing is replayed, so reconcile through the GET endpoints.

---

## Part B — Feature Landscape

### Table Stakes (users expect these)

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| **Client core**: `NewClient(opts...)` with environment (sandbox/prod), base URL override, custom `*http.Client`, user agent | Every Go API SDK has this. Sandbox and prod parity is a stated core value. | LOW | Always set the Accept-v2 header, `Content-Type`, and UA. Trim the trailing slash on a base override. |
| **client_credentials auth with caching/refresh** | The partner flow's only auth. Tokens expire in 3600s. | LOW | `golang.org/x/oauth2/clientcredentials` with `AuthStyleInParams` (Monerium expects `client_id`/`client_secret` in the form body). No refresh token, so re-grant on expiry. |
| **Pluggable `oauth2.TokenSource`** | Lets callers bring their own tokens or user OAuth tokens. Mirrors the JS SDK `getAccessToken`. | LOW | Also the escape hatch for the out-of-scope OAuth flows. |
| **`context.Context` on every call** | Idiomatic Go. Cancellation and deadlines. | LOW | |
| **Typed API error** (`*APIError{HTTPStatus, Code, Status, Message, Errors map[string]string, RetryAfter}`) usable with `errors.As`, plus sentinels/helpers (`IsNotFound`, `IsConflict`, `IsRateLimited`, `IsForbiddenPartner`) | The PROJECT requirement. Monerium relies on 400 validation maps and 409 semantics. | LOW | Tolerate non-JSON and empty bodies. Never include the token or secret in an error string. |
| **Status-code-aware results**: 201 vs 202 (link address), 200 vs 202 (place order), 202 vs **304** (request IBAN) | These distinguish "done", "pending multisig", and "already exists". Collapsing them hides real outcomes. | MEDIUM | e.g. `LinkAddress` returns `(LinkResult{Pending bool}, error)`; `RequestIBAN` returns `ErrIBANAlreadyExists` (or a result flag) on 304, with a hint to use `MoveIBAN`. |
| **Auth context** (`GET /auth/context`) | Connectivity check and default profile discovery | LOW | |
| **Profiles read/create/close** (`GET /profiles`, `GET /profiles/{id}`, `POST /profiles`, `PATCH /profiles/{id}/state`) | Whitelabel onboarding starts here. Profile ID scopes everything else. | MEDIUM | `Profile` is a personal/corporate union with `kind`. Use custom `UnmarshalJSON` or a struct with both verification shapes. |
| **KYC submission**: Sumsub `share`, `form`, `verifications`, file upload | An IBAN requires an *approved* profile, so a whitelabel partner can't move money without these | MEDIUM | `share` is the main path. `form` is always required. `verifications` is needed at least for `sourceOfFunds`. `POST /files` needs multipart from an `io.Reader`. |
| **Addresses**: link, list, get | The core value: "link an address" | LOW | Include `profile` in the body for whitelabel. Validate the address format lightly or not at all. |
| **IBANs**: request, list, get, move | The core value: "get an IBAN" | LOW | URL-escape the path segment. Normalize by stripping spaces before the path. |
| **Orders**: place redeem (SEPA), place cross-chain, list with filters, get | The core value: "place and track orders" | MEDIUM | Polymorphic counterpart (iban/chain/account; individual/corporation/own/issue-sender). Amounts as `string`, never `float64`. |
| **Order payments** (`GET /orders/{id}/payments`) | Reconciliation (SEPA reference, UETR, refunds) | LOW | JS SDK v4.2.0 claims it in the changelog, but no client method exists at HEAD. Go can lead here. |
| **Balances** (`GET /balances/{chain}/{address}`, repeatable `currency`) | Basic wallet state | LOW | |
| **Tokens** (`GET /tokens`) | Contract addresses per chain for callers who build transfers | LOW | Tolerant `decimals` decoding (string or number). |
| **Pending signatures** (`GET /signatures`) | Needed for Safe/multisig flows that return 202 | LOW | |
| **Webhook subscription CRUD** (list, create, update state/types) | Monerium's push mechanism. "Do not poll". | LOW | No delete. URL/secret immutable. Document that `POST /webhooks` blocks until your endpoint 200s `subscription.created`. |
| **Webhook signature verification** (Standard Webhooks; constant-time; timestamp tolerance; multi-signature header) | The place integrations most often go wrong. Explicit in PROJECT.md. | MEDIUM | `hmac.Equal`. Read the raw body before decoding. Default tolerance 5 min, configurable. Reject missing headers. |
| **Typed webhook event parsing** (envelope + `data` by `type`; unknown types preserved as raw JSON) | Callers need `OrderEvent`, `ProfileEvent`, `IBANEvent`, `ProfileErrorEvent`, `SubscriptionCreatedEvent` | MEDIUM | Must not fail on new event types (forward compatibility). |
| **`http.Handler` helper** that verifies, parses, and dispatches, and answers `subscription.created` with 200 | Removes the boilerplate that breaks activation | MEDIUM | Body size limit. 401 on bad signature, 400 on bad payload, 200 on success. Callback per event type. |
| **Signature message builders**: `LinkAddressMessage` constant, `RedeemMessage(...)`, `CrossChainMessage(...)` | Exact wire formats are easy to get wrong, and a wrong format means the order is rejected | LOW | UTC, seconds zeroed, injectable time. Full or short IBAN option. Uppercase currency. |
| **Chain and currency constants** (open string types) | Typed calls without a closed enum that breaks on new chains | LOW | Include sandbox names. |
| **Unit tests via `httptest` for every endpoint; gated sandbox integration tests** | PROJECT requirement. Public-module trust. | MEDIUM | Golden JSON fixtures taken from spec examples. |
| **godoc + runnable examples + README** | Public OSS module expectation | LOW | |

### Differentiators (competitive advantage)

These line up with the core value: correct types, sandbox/prod parity, and safe end-to-end money movement in Go. No maintained v2 Go SDK exists, so a complete one is already differentiated. The items below are where this SDK can beat even the JS SDK.

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| **Full v2 parity *beyond* the JS SDK**: close profile, countries, order payments, issue orders + add payment (Beta), signatures | JS SDK v4.2.0 lacks `closeProfile`, `getCountries`, order-payments, issue orders, and webhook verification | LOW–MEDIUM | Mark Beta methods clearly in godoc. |
| **Order builder that guarantees message/body consistency**: `NewRedeemOrder(...)` returns both the request and the exact message to sign, from the same amount, currency, and IBAN values | Removes the top cause of order rejections (amount, IBAN, or timestamp mismatch) | LOW | Caller signs and then sets `.Signature`. A `ValidateMessageTimestamp(now)` helper checks the 5-minute window. |
| **Client-supplied idempotency IDs**: auto-generate a UUID for `Order.id` / `Profile.id` when unset, and expose it before sending | Safe retries for money movement. `POST /profiles` returns 409 on duplicate IDs. | LOW | `crypto/rand` UUIDv4 (the spec pattern requires v4), no dependency. Order-ID dedup semantics are **not documented** (LOW). Treat 409 or duplicate as "check with GET". |
| **Rate-limit-aware retry (opt-in)** honoring `Retry-After` for 429, and for 5xx on idempotent GETs only | Production resilience without hand-rolled loops | MEDIUM | Never auto-retry non-GET requests except on 429 (the request was not processed). Configurable max attempts. |
| **Webhook secret generator** `NewWebhookSecret()` → `whsec_` + base64(32 random bytes) | The secret is partner-generated with a strict format, and a malformed secret is a common setup error | LOW | |
| **Dedup hook** in the webhook handler: an `EventStore` interface (`Seen(id) bool`/`Mark(id)`) with an in-memory default | Retries reuse `webhook-id`, so dedup is required for correctness | LOW | Interface only. Persistence is the caller's job. |
| **Test-support package** (`moneriumtest`): a fake server with canned responses, plus `SignWebhook(secret, id, ts, body)` to produce valid signed test requests | Downstream users can test their own handlers offline. No other Monerium SDK offers this. | MEDIUM | Reuses the SDK's own fixtures. |
| **Chain helpers**: EVM chainId ↔ name, sandbox ↔ production chain mapping, `Environment.ValidChains()` | Go callers usually hold numeric chain IDs from go-ethereum | LOW | Mirrors the JS `getChain`/`parseChain`. Keep it data-only. |
| **IBAN helpers**: normalize (strip spaces, uppercase), shorten (`EE12...2602`) | Used by the message builder and for display | LOW | |
| **Strongly typed KYC payloads** (PersonalDetails/Form, CorporateDetails/Form, ~96 enum code constants) | The reliance-model and form submission are tedious and error-prone without types | HIGH | Enums churn (several renames in 2026). Use string types plus constants and do no client-side validation. |
| **Reconciliation helper**: `ReconcileOrders(ctx, since/state filter)` doc pattern for after a subscription deactivates | Monerium does not replay missed events | LOW | An example or doc recipe, not much code. |

### Anti-Features (commonly requested, often problematic)

| Feature | Why Requested | Why Problematic | Alternative |
|---------|---------------|-----------------|-------------|
| **Pagination iterators / page helpers** (currently in PROJECT.md "Active") | Typical of SDKs, and the 2024 changelog hinted at future pagination | **The v2 API has no pagination parameters at all.** Iterators would be fake abstractions over a single call, and would lock in a guessed contract. | Return the full wrapped list. Revisit only if Monerium ships pagination. **Recommend moving this requirement to Out of Scope or rewording it to "list endpoints return complete typed lists".** |
| **Signing inside the SDK** (go-ethereum, key handling) | "One call does everything" | Heavy dependency. Keys in the library. Breaks the stdlib + x/oauth2 constraint. | Builders return the exact message. The caller signs (`personal_sign`/EIP-191) and passes `0x`-hex. |
| **OAuth authorization-code / PKCE / SIWE flows** | JS SDK parity | Not used by the partner backend. Browser-oriented. | Pluggable `TokenSource`. Defer to v2. |
| **WebSocket order streams** | The v1 Go SDK had them | Gone from v2. Webhooks replace them. | Webhook handler. |
| **Deprecated endpoints** (`POST /auth/signup`, `PUT /profiles/{id}/details\|form\|verifications`, `/profiles/{id}/balances`) | Old tutorials reference them | Deprecated or removed. They would rot. | PATCH variants, `POST /profiles`, `/balances/{chain}/{address}`. |
| **Swap endpoints** | They show up in the spec | Sandbox-only preview on one chain, and the contract was already replaced once (2026-07-21) | Defer until GA. At most, list it as "not yet supported" in the README. |
| **Polling helpers** (`WaitForOrderProcessed`, `WaitForIBAN`) | Convenient in scripts | Monerium explicitly says "do not poll; use webhooks". Polling risks 429s. | Webhooks + `GetOrder` for one-off checks. A sandbox test may poll locally. |
| **Closed enums that reject unknown values** (chains, states, event types) | "Type safety" | New chains and states arrive several times a year (Base, review state, renamed states). Strict decoding would break production on upgrade day. | Open string types with constants plus `Known()` helpers. Unknown webhook types passed through raw. |
| **Client-side KYC/compliance validation** (field rules, country risk) | Catch errors early | Duplicates server rules that change often. Risks false rejections. | Rely on the 400 `errors` map surfaced in `APIError.Errors`. Document `profile.error`. |
| **Automatic retries of `POST /orders` on 5xx/timeouts** | Resilience | Possible double payout. Order-ID idempotency is undocumented. | Retry only on 429. On ambiguity, look the order up via the client-supplied `id` before retrying. |
| **OpenAPI code generation as the public API** | Fast coverage | The spec is heavy on oneOf/allOf (counterparts, profiles, order variants). Generated Go is unidiomatic and adds dependencies. | Hand-written models, with the spec as the reference. Optionally a CI drift check on spec paths. |
| **Built-in persistent dedup store / queue** | "Handle webhooks for me" | Pulls in infrastructure choices (DB, Redis) | `EventStore` interface. The caller provides persistence. |
| **Float amounts** | Convenient arithmetic | Rounding errors on money. The API uses decimal strings with 2 dp. | `string` (or a tiny `Amount` string type with a validator). No decimal library dependency. |

---

## Feature Dependencies

```
Client core (options, env, Accept header, HTTP plumbing)
    ├──requires──> Typed errors (APIError, sentinels, 304/202 handling)
    └──requires──> Auth (client_credentials TokenSource, pluggable TokenSource)
                       │
                       ├──> Auth context / Profiles read
                       │        └──> Profiles create/close ──> KYC: share / form / verifications
                       │                                          └──requires──> Files upload
                       │                                          └──enhanced by──> Typed KYC payloads
                       │
                       ├──> Addresses (link/list/get) ──requires──> Signature message builders (link msg)
                       │        └──> IBANs (request/list/get/move)   [needs approved profile + linked address]
                       │                 └──> Orders: redeem / cross-chain
                       │                          ├──requires──> Order message builder (+ IBAN helpers, chain types)
                       │                          ├──requires──> Polymorphic counterpart models
                       │                          ├──> Order payments (reconciliation)
                       │                          └──> Pending signatures (Safe/multisig 202 path)
                       │
                       ├──> Balances, Tokens (independent leaf endpoints)
                       └──> Webhook subscription CRUD ──requires──> Webhook secret generator (soft)

Webhook verification (pure, no client needed)
    └──> Typed event parsing (reuses Order, Profile, IBAN models)
             └──> http.Handler helper (+ dedup EventStore hook)
                      └──enhances──> Webhook subscription CRUD (subscription.created must return 200)

moneriumtest (fake server + SignWebhook) ──enhances──> all unit tests and downstream users

Issue orders + add payment (Beta, needs order.create.issue scope) ──requires──> Orders models
Retry/backoff (opt-in) ──enhances──> Client core   ──conflicts──> auto-retrying POST /orders
Pagination iterators ──conflicts──> actual API contract (no pagination exists)
```

### Dependency Notes

- **Models before endpoints:** `Order`, `Profile`, and `IBANObject` are shared by REST responses *and* webhook payloads. Define the domain models (including the polymorphic counterpart and profile unions) before both the orders and webhooks phases.
- **Message builders require chain/currency/IBAN primitives:** the redeem message needs uppercase currency, IBAN normalization or shortening, and chain names (cross-chain).
- **IBAN requires an approved profile and a linked address (server-side precondition):** sandbox integration tests for IBANs and orders depend on the onboarding endpoints (or a pre-approved sandbox profile). Order the integration-test phases accordingly.
- **Webhook verification is independent of the HTTP client:** it can be built and tested in parallel with the REST endpoints (separate package, e.g. `webhook/`), but the typed events depend on the shared models.
- **The webhook handler enhances subscription CRUD:** `POST /webhooks` blocks on a synchronous `subscription.created` delivery, so a working handler must be deployed *before* the subscription is created. Document this ordering in the examples.
- **Retry conflicts with non-idempotent POSTs:** retry policy must be method-aware.

---

## MVP Definition

### Launch With (v1)

The minimum for Ambulando's backend to "authenticate with client credentials and move money end to end", plus the public-module basics.

- [ ] Client core: options, environments, Accept-v2 on all requests, UA, custom `*http.Client`. Foundation for everything else.
- [ ] Auth: `clientcredentials` TokenSource (params auth style) plus a pluggable TokenSource. The only partner auth flow.
- [ ] Typed `APIError` + sentinels, and explicit handling of 201/202/304. Money flows need precise outcomes.
- [ ] Shared domain models: Profile (union), Order, Counterpart (unions), IBAN, Address, Balance, Token, Payment, WebhookSubscription. Used by both REST and webhooks.
- [ ] Auth context, Profiles (list/get/create/close). The whitelabel entry point.
- [ ] Onboarding: `share` (Sumsub), `form`, `verifications`, `POST /files`. Without an approved profile, no IBAN.
- [ ] Addresses (link/list/get) + link message constant. Core value.
- [ ] IBANs (request/list/get/move). Core value.
- [ ] Orders: redeem + cross-chain place, list (filters), get, payments. Core value.
- [ ] Order message builders (UTC, minute precision, short/full IBAN, injectable clock) + IBAN/chain helpers. Prevent rejections.
- [ ] Balances, Tokens, Pending signatures. Small leaf endpoints that complete parity.
- [ ] Webhook subscription CRUD + `NewWebhookSecret`.
- [ ] Webhook verification + typed events + `http.Handler` (with `EventStore` hook). A security-critical requirement.
- [ ] `httptest` unit tests for every endpoint; gated sandbox integration tests; examples; README/godoc/CI.

### Add After Validation (v1.x)

- [ ] Typed **details** payloads for the KYC-reliance model (PersonalDetails/CorporateDetails with representatives/directors/UBOs, all enum constants). Trigger: a consumer that is not using Sumsub. HIGH effort, and the enums churn.
- [ ] Issue orders + `POST /orders/{id}/payments` (Beta, scope-gated). Trigger: Beta reaching GA or a consumer with the `order.create.issue` scope.
- [ ] Opt-in retry/backoff transport (429 `Retry-After`, GET 5xx). Trigger: observed 429s in production.
- [ ] `moneriumtest` public test-support package. Trigger: first external adopter or stabilization of the internal fixtures.
- [ ] `GET /countries` typed helper. Trigger: onboarding UX needs country risk tiers. (LOW effort; could slip into v1.)

### Future Consideration (v2+)

- [ ] OAuth authorization code + PKCE + SIWE (`/auth`, refresh grant). Deferred per PROJECT.md. A TokenSource covers it meanwhile.
- [ ] Swap quote/accept. Wait for GA, since the contract changed in 2026.
- [ ] Pagination iterators, only if Monerium adds pagination params.

---

## Feature Prioritization Matrix

| Feature | User Value | Implementation Cost | Priority |
|---------|------------|---------------------|----------|
| Client core + Accept header + options | HIGH | LOW | P1 |
| client_credentials auth + pluggable TokenSource | HIGH | LOW | P1 |
| Typed errors + 201/202/304 handling | HIGH | LOW | P1 |
| Shared domain models (unions) | HIGH | MEDIUM | P1 |
| Profiles read/create/close + auth context | HIGH | MEDIUM | P1 |
| Onboarding: share, form, verifications, files | HIGH | MEDIUM | P1 |
| Addresses + link message | HIGH | LOW | P1 |
| IBANs | HIGH | LOW | P1 |
| Orders redeem/cross-chain + list/get + payments | HIGH | MEDIUM | P1 |
| Order message builders + IBAN/chain helpers | HIGH | LOW | P1 |
| Webhook verification + typed events + handler | HIGH | MEDIUM | P1 |
| Webhook subscription CRUD + secret generator | HIGH | LOW | P1 |
| Balances, tokens, signatures | MEDIUM | LOW | P1 |
| Client-generated idempotency IDs | MEDIUM | LOW | P1 |
| Sandbox integration tests (gated) | HIGH | MEDIUM | P1 |
| Opt-in retry/backoff | MEDIUM | MEDIUM | P2 |
| Typed KYC-reliance details payloads | MEDIUM | HIGH | P2 |
| Issue orders + add payment (Beta) | LOW (for now) | LOW | P2 |
| `moneriumtest` package | MEDIUM | MEDIUM | P2 |
| Countries endpoint | LOW | LOW | P2 |
| OAuth/PKCE/SIWE | LOW (for partner) | MEDIUM | P3 |
| Swap | LOW | MEDIUM | P3 |

**Priority key:**
- P1: Must have for launch
- P2: Should have, add when possible
- P3: Nice to have, future consideration

---

## Competitor Feature Analysis

| Feature | `@monerium/sdk` v4.2.0 (official JS/TS, 2026-08) | `github.com/monerium/go-sdk` (official Go, **abandoned 2023-06-02**) | `CommonsHub/chb/providers/monerium` (Go, app-internal) | Our Approach |
|---------|------------------|------------------|-----------------|--------------|
| API version | v2 (Accept header on all requests) | **v1** (no v2 Accept header; `monerium.dev/api-docs` era) | Unknown. No license detected, pseudo-version only (pkg.go.dev, 2026-12-08). | v2 only |
| Client split | `MoneriumWhitelabelClient`, `MoneriumPrivateClient`, `MoneriumOAuthClient` | Single client | n/a | Single client. Whitelabel-only methods documented as such and surfaced as a typed 403 `ForbiddenPartner` error. |
| Auth | `clientCredentialsGrant()` returns a token; the caller supplies `getAccessToken` (no auto-refresh) | `x/oauth2/clientcredentials` (auto-refresh) | n/a | `x/oauth2` auto-refresh + pluggable TokenSource |
| Transport | Pluggable `transport` fn, no retries | `http.Client` + websocket | n/a | `*http.Client` option. Retry transport opt-in (P2). |
| Errors | `MoneriumApiError{code,status,message,errors,details}` + `MoneriumSdkError{type}` | Custom error from body | n/a | `*APIError` + `errors.As` + sentinels |
| Profiles/KYC | create, get, list, share, details, form, verifications. **No close.** | v1 profiles | n/a | All, plus close |
| Addresses/IBANs | link/get/list; request/get/list/move (sends undocumented `emailNotifications`) | v1 | n/a | Spec fields; `emailNotifications` only if verified in sandbox |
| Orders | `placeOrder` (redeem only, forces `kind:"redeem"`), get, list. **No payments, no issue.** | v1 orders + websocket stream | n/a | Redeem + cross-chain + payments (v1); issue (v1.x) |
| Files | `uploadSupportingDocument` | `files.go` | n/a | `UploadFile(ctx, name, io.Reader)` |
| Webhooks | list/create/update subscriptions. **No verification helper** (docs show hand-written Express code). | none | n/a | CRUD + verification + typed events + `http.Handler` + secret generator |
| Message helpers | `placeOrderMessage` (local time with seconds), `shortenIban`, `rfc3339`, `siweMessage`, `LINK_MESSAGE`, `getChain`/`parseChain` | none | n/a | Builders bound to the order request; UTC with zeroed seconds; injectable clock |
| Chains | Includes `scroll` and `camino`, which are not in the API spec | v1 chains | n/a | Spec chains as constants; open string type |
| Countries, swap, signatures | signatures yes; countries no; swap no | no | n/a | signatures + countries; swap deferred |

**Conclusion:** no maintained Go SDK for Monerium v2 exists (HIGH, based on GitHub repository search and pkg.go.dev). The only official Go SDK targets v1 and has had no commits since June 2023. The JS SDK is the parity reference but has gaps: no webhook verification, no profile close, no order payments, and no issue orders. A Go SDK can close those gaps.

---

## Open Questions / Gaps (flag for phase research)

1. **Order message timestamp seconds.** Will production accept `...T12:02:00Z` (zeroed seconds), and does it also accept non-zero seconds? Verify in sandbox integration tests. (MEDIUM)
2. **`POST /ibans` extra fields.** The JS SDK sends `profile` and `emailNotifications` but the spec lists only `address`/`chain`. Check whether whitelabel needs `profile` there or whether it is inferred from the linked address. (MEDIUM)
3. **Order `id` idempotency semantics** (duplicate `id` returns 409? the existing order?) are undocumented. Test in sandbox before advertising retry safety. (LOW)
4. **`/tokens` auth requirement:** the spec requires a bearer token, but the JS SDK omits it. Send the token anyway; that is harmless. (MEDIUM)
5. **Rate-limit quotas** are not published. Only the 429 + `Retry-After` behavior is documented. (MEDIUM)
6. **KYC enum catalog** (~96 codes) changes frequently. Decide in the KYC phase whether to ship constants or leave the fields as plain strings. (MEDIUM)
7. **Ambulando's onboarding path** (Sumsub share vs KYC-reliance details) decides whether typed `details` payloads are P1 or P2. Ask the user during requirements.
8. **PROJECT.md "Pagination helpers" requirement** contradicts the API (no pagination). Raise it at requirements definition.

## Sources

- Monerium OpenAPI 3.1 spec (primary, downloaded): https://docs.monerium.com/redocusaurus/api.yaml. The rendered version is at https://docs.monerium.com/api/ (`monerium.dev/api-docs/v2` redirects there).
- Monerium whitelabel guide: https://docs.monerium.com/whitelabel
- Monerium OAuth guide text (rate limits, signing details): https://docs.monerium.com/assets/files/oauth-5992afd9b0e0375303f0e595ba86ed27.txt
- Official JS monorepo at commit `21a084b` (2026-12-09): https://github.com/monerium/js-monorepo. Files used: `packages/sdk/src/{client,utils,chains,constants,config,errors,transport}.ts`, `packages/sdk/CHANGELOG.md` (v4.2.0), and `skills/monerium-{private,whitelabel,api-rules,sandbox}`, which hold the webhook verification reference code and API rules.
- npm package: https://www.npmjs.com/package/@monerium/sdk
- Official legacy Go SDK (v1, inactive since 2023-06-02): https://github.com/monerium/go-sdk
- App-internal Go provider: https://pkg.go.dev/github.com/CommonsHub/chb/providers/monerium
- Third-party webhook overview (corroborating): https://hookdeck.com/webhooks/platforms/guide-to-monerium-webhooks-features-and-best-practices
- Standard Webhooks signature scheme (`webhook-id`/`webhook-timestamp`/`webhook-signature`, `v1,` base64 HMAC-SHA256), as implemented in Monerium's reference code.

---
*Feature research for: Go client SDK for the Monerium v2 API (partner / client_credentials)*
*Researched: 2026-12-11*
