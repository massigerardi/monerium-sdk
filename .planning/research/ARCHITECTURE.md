# Architecture Research

**Domain:** Public Go client SDK for a REST API (Monerium v2 e-money / IBAN / on-chain orders)
**Researched:** 2026-12-11
**Confidence:** MEDIUM overall
- Go SDK structure patterns: MEDIUM. Established idioms, cross-checked between go-github v93, stripe-go v87 and the x/oauth2 docs.
- Monerium-specific facts (endpoints, headers, webhook signing, message templates): LOW by seam tier because they were fetched with webfetch. They come from Monerium's own docs at docs.monerium.com, but each one must be confirmed against the sandbox in Phase 1 or 2.

## Standard Architecture

Well-regarded Go API clients share the same shape. go-github and stripe-go v8x (the `stripe.NewClient` style) both use:
- one root package holding a concrete `*Client`;
- per-resource service structs hung off the client (`client.Repositories.List`, `sc.V1Customers.Create`);
- one unexported request core that every service calls;
- typed errors inspected with `errors.As`;
- `context.Context` as the first argument of every call;
- webhook verification in a separate small package (stripe-go `webhook`).

For Monerium this design should be cut down further. The v2 API has about 30 endpoints, no documented pagination and no rate-limit headers, so the generated iterators and `*Response` wrappers in go-github are not worth carrying.

### System Overview

```
┌──────────────────────────────────────────────────────────────────────┐
│                     Caller (Ambulando backend, OSS users)            │
└───────────┬───────────────────────────────┬──────────────────────────┘
            │ client.Orders.Place(ctx, req) │ mux.Handle("/hooks", webhook.Handler(...))
            ▼                               ▼
┌──────────────────────────────────┐  ┌──────────────────────────────────┐
│  package monerium (root)         │  │  package webhook                 │
│ ┌──────────┐ ┌─────────┐ ┌──────┐│  │ ┌──────────┐ ┌───────┐ ┌───────┐ │
│ │Profiles  │ │Addresses│ │IBANs ││  │ │ Verifier │ │ Event │ │Handler│ │
│ │Orders    │ │Tokens   │ │Files ││  │ │ (HMAC)   │ │ Parse │ │       │ │
│ │Signatures│ │Webhooks │ │ ...  ││  │ └────┬─────┘ └───┬───┘ └───┬───┘ │
│ └────┬─────┘ └────┬────┘ └──┬───┘│  │      └── imports monerium types ─┘ │
│      └────────────┼─────────┘    │  └──────────────────────────────────┘
│                   ▼              │       (one-way: webhook → monerium)
│  ┌──────────────────────────┐    │
│  │ request core (unexported)│    │  ┌──────────────────────────────────┐
│  │ newRequest/do/send/decode│◄───┼──│ message.go: signature-message    │
│  └────────────┬─────────────┘    │  │ builders (pure functions)        │
│               ▼                  │  └──────────────────────────────────┘
│  ┌──────────────────────────┐    │
│  │ *http.Client             │    │
│  │  └ oauth2.Transport      │    │
│  │     └ ReuseTokenSource   │    │
│  │        └ clientcredentials│   │
│  └────────────┬─────────────┘    │
└───────────────┼──────────────────┘
                ▼
   Monerium API  (api.monerium.dev sandbox | api.monerium.app production)
```

### Component Responsibilities

| Component | Responsibility | Implementation |
|-----------|----------------|----------------|
| `Client` | Holds immutable config (base URL, HTTP client, user agent) and the service fields. Safe for concurrent use. | Concrete struct, built once by `NewClient`, never changed afterwards |
| Options | Validate and apply construction-time config | `type Option func(*clientConfig) error` |
| Auth | Turns client credentials or a caller-supplied `oauth2.TokenSource` into an authenticated `http.RoundTripper` | `clientcredentials.Config.TokenSource` wrapped in `oauth2.Transport` over the caller's base transport |
| Request core | Builds the URL and query, encodes JSON, sets `Accept: application/vnd.monerium.api-v2+json` and `User-Agent`, sends, maps non-2xx to `*APIError`, decodes JSON | 3–4 unexported funcs in `request.go`. This is the only code that touches `net/http` |
| Services | One struct per API resource. Each method is a thin call: build path and params, call core, return a typed result | go-github's `type service struct{ client *Client }` plus `type OrdersService service` |
| Models | Typed request/response structs and string-typed enums (`Chain`, `Currency`, `OrderState`) | Plain structs with `json` tags. Amounts are strings, never `float64` |
| Errors | `*APIError` (HTTP status, Monerium `code`, `status`, `message`, field `errors`) | One type plus `errors.As`. Transport and token errors pass through wrapped with `%w` |
| Message builders | Build the exact text the caller signs (link address, SEPA redeem, cross-chain redeem) | Pure functions and one constant in `message.go`. No crypto, no keys |
| `webhook` package | Verifies `webhook-signature` (HMAC-SHA256 over `id.timestamp.body`, `whsec_` base64 key, constant-time compare), parses the event envelope, provides `http.Handler`, and has a test-signing helper | Separate package that imports root model types. The root never imports it |

## Recommended Project Structure

The root package is `monerium`, at the module root. stripe-go does the same: package `stripe` sits at the root of `stripe-go`. The import becomes `github.com/massigerardi/monerium-sdk` and code uses it as `monerium.`.

```
monerium-sdk/
├── go.mod                  # module github.com/massigerardi/monerium-sdk; go 1.26; require golang.org/x/oauth2
├── doc.go                  # package godoc: quickstart, auth, environments, errors
├── client.go               # Client struct, NewClient, service wiring, Environment consts
├── options.go              # Option type + WithClientCredentials, WithTokenSource, WithHTTPClient, WithUserAgent
├── auth.go                 # build the oauth2 transport (unexported)
├── request.go              # newRequest, do, send, decodeJSON (unexported core)
├── errors.go               # APIError, decodeError
├── types.go                # shared enums: Chain, Currency, Kind, ... and constants
├── message.go              # LinkAddressMessage, RedeemMessage, CrossChainRedeemMessage
├── profiles.go             # ProfilesService (get, list, create, state, share, details, form, verifications)
├── profile_types.go        # Profile and request/response models (split out when profiles.go nears 300 lines)
├── addresses.go            # AddressesService (link, list, get) + Balances
├── ibans.go                # IBANsService (request, list, get, move)
├── orders.go               # OrdersService (place, list, get, payments)
├── order_types.go          # Order, Counterpart, PlaceOrderRequest, NewRedeemOrder builder
├── signatures.go           # SignaturesService (list pending)
├── tokens.go               # TokensService + countries / auth context (small reference endpoints)
├── files.go                # FilesService.Upload (multipart; uses core send directly)
├── webhooks.go             # WebhooksService: subscription list/create/update (CRUD over REST)
├── *_test.go               # one test file per service, package monerium (white-box)
├── setup_test.go           # setup(t) -> (*Client, *http.ServeMux) on httptest.Server
├── example_test.go         # godoc Example functions, package monerium_test
├── testdata/               # JSON fixtures: orders_list.json, order_get.json, error_400.json ...
├── webhook/
│   ├── doc.go
│   ├── verifier.go         # NewVerifier(secret), Verify(header, body), Sign (for tests)
│   ├── event.go            # Event, EventType consts, Parse, typed accessors (Order(), Profile(), IBAN())
│   ├── handler.go          # Handler(verifier, fn) http.Handler
│   ├── *_test.go
│   └── testdata/           # captured event payloads
├── integration/            # //go:build integration — black-box sandbox tests, env-var gated
│   └── sandbox_test.go
├── examples/
│   ├── link-address/main.go
│   ├── redeem-order/main.go
│   └── webhook-receiver/main.go
├── .github/workflows/ci.yml
└── .golangci.yml
```

### Structure Rationale

- **Single root package for the REST client.** Services, models, errors and core share unexported helpers without exporting plumbing. Splitting resources into subpackages (`orders/`, `ibans/`) creates import cycles around shared models, adds no value for 30 endpoints, and stripe-go dropped that style in favour of `stripe.Client`.
- **Only `webhook/` is a subpackage.** It has a different consumer (an HTTP server receiving pushes, not a client calling out) and a different lifecycle (no `Client`, no token). Code that only receives webhooks gets a small API. It imports root model types (`monerium.Order`, `monerium.Profile`, `monerium.IBAN`), so dependencies run one way. Subscription CRUD stays in root as `client.Webhooks` because it needs the authenticated client.
- **No `internal/` at the start.** Nothing currently needs sharing across packages. Add `internal/` only when real duplication between root and `webhook` appears. Don't pre-create it.
- **Message builders stay in root, not a `signature/` package.** They are about 40 lines of pure functions and are used together with `PlaceOrderRequest` / `LinkAddressRequest`. A separate package would be ceremony.
- **`integration/` is its own directory with a build tag.** `go test ./...` in CI never touches the network. Black-box tests there prove the public API is usable from outside.
- **`examples/` holds `main` packages inside the same module.** They add no dependencies and show realistic end-to-end flows. godoc `Example` functions live in `example_test.go`.
- **Root package at the module root makes a later `/v2` major version a plain path bump**, with no `/monerium` sub-directory to carry along.
- **File size rule (<300 lines).** Split a resource into `x.go` (service) and `x_types.go` (models) once it nears the limit. Profiles and orders will need this from the start.

## Architectural Patterns

### Pattern 1: Required environment + functional options

**What:** `NewClient(env Environment, opts ...Option) (*Client, error)`. `Environment` is a string type with `Sandbox` and `Production` constants. Any other value, such as an `httptest` URL, works as a base-URL override, so no separate `WithBaseURL` is needed.
**When to use:** Always. This is the only constructor.
**Trade-offs:** Making the environment positional and required breaks from "everything is an option". It is deliberate for a library that moves money: there is no silent default, so nobody hits production by accident or ships sandbox to prod. Options return `error` so they can validate, for example rejecting both `WithClientCredentials` and `WithTokenSource`. Settle this in the Phase 1 discussion, because PROJECT.md lists environment as an option.

**Example:**
```go
type Environment string

const (
	Sandbox    Environment = "https://api.monerium.dev"
	Production Environment = "https://api.monerium.app"
)

type Option func(*clientConfig) error

func WithClientCredentials(clientID, clientSecret string) Option {
	return func(cfg *clientConfig) error {
		if clientID == "" || clientSecret == "" {
			return errors.New("monerium: client ID and secret are required")
		}
		cfg.clientID, cfg.clientSecret = clientID, clientSecret
		return nil
	}
}

client, err := monerium.NewClient(monerium.Sandbox,
	monerium.WithClientCredentials(id, secret),
	monerium.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
)
```

### Pattern 2: Auth as an `http.RoundTripper` (x/oauth2), not in the request core

**What:** The request core never sees a token. `NewClient` builds a fresh `http.Client` whose transport is `&oauth2.Transport{Source: ts, Base: callerTransport}`.
- With client credentials, `ts` is `clientcredentials.Config{ClientID, ClientSecret, TokenURL: env+"/auth/token", AuthStyle: oauth2.AuthStyleInParams}.TokenSource(ctx)`.
- With `WithTokenSource`, `ts` is `oauth2.ReuseTokenSource(nil, callerTS)`.
- `ctx` carries `oauth2.HTTPClient` set to the caller's base client, so token fetches use the same timeouts and proxies.

**When to use:** Always. This is go-github's `WithTokenSource` approach.
**Trade-offs:**
- Caching, refresh and the 10s expiry margin come from x/oauth2, along with its mutex-guarded reuse.
- The token request uses the context captured at construction, not the per-call `ctx`, so a slow token endpoint is bounded by the base client's `Timeout`, not by the caller's deadline. Document this.
- Never mutate the caller's `*http.Client`. Copy it, then replace `Transport`.
- Set `AuthStyleInParams` explicitly. Auto-detect costs an extra failed round trip. Confirm the style Monerium expects in the sandbox.

### Pattern 3: Thin services over one request core

**What:** Each service method is about 5–10 lines: build the path with `url.PathEscape`, build query `url.Values` from a typed options struct, then call `c.do(ctx, method, path, query, body, &out)`. Only `files.go` (multipart) builds its own `*http.Request` and calls `c.send`.
**When to use:** Every endpoint.
**Trade-offs:** Hand-written rather than generated. With about 30 endpoints, codegen tooling would cost more than it saves.

**Example:**
```go
type service struct{ client *Client }
type OrdersService service

func (s *OrdersService) Get(ctx context.Context, orderID string) (*Order, error) {
	var order Order
	if err := s.client.do(ctx, http.MethodGet, "/orders/"+url.PathEscape(orderID), nil, nil, &order); err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *OrdersService) List(ctx context.Context, opts *ListOrdersOptions) ([]Order, error) {
	var resp struct {
		Orders []Order `json:"orders"`
	}
	if err := s.client.do(ctx, http.MethodGet, "/orders", opts.values(), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Orders, nil
}
```

Return `(T, error)`. Don't return go-github's `(T, *Response, error)`: Monerium has no paging or rate-limit headers worth exposing. Fold the few useful headers (for example `X-Total-Count` on `/signatures`) into the result struct. Where an endpoint can answer `202 Accepted`, return a result with a `Pending bool`. This happens for ERC-1271 / Safe on-chain signatures with signature `"0x"`, which Monerium polls for up to 5 days.

### Pattern 4: One typed API error

**What:**
```go
type APIError struct {
	StatusCode int               // HTTP status
	Code       int               `json:"code"`
	Status     string            `json:"status"`
	Message    string            `json:"message"`
	Errors     map[string]string `json:"errors"` // field -> reason
}
func (e *APIError) Error() string
```
`send` builds it for every non-2xx response. If the body isn't JSON, as with gateway HTML, it sets `Message` to a truncated body excerpt. Callers use `errors.As(err, &apiErr)`. Network, context and token errors are wrapped with `%w` (`fmt.Errorf("monerium: %s %s: %w", method, path, err)`), so `errors.Is(err, context.DeadlineExceeded)` works.
**Trade-offs:** No per-status error types such as `NotFoundError`. Add tiny predicates (`IsNotFound(err)`) only if callers actually want them. The error string must never include headers, tokens or secrets.

### Pattern 5: Message builder coupled to the request it signs

**What:** The signed text must be byte-identical to the `message` field Monerium receives. Don't make callers assemble it twice. Provide a constructor that fills `Message` in the request, so the caller signs `req.Message` and sets `req.Signature`.

```go
const LinkAddressMessage = "I hereby declare that I am the address owner."

// RedeemMessage: "Send EUR 100.00 to EE52...1285 at 2024-07-12T12:02Z"
func RedeemMessage(currency Currency, amount, iban string, at time.Time) string {
	return fmt.Sprintf("Send %s %s to %s at %s", strings.ToUpper(string(currency)), amount, iban, formatMinute(at))
}

func formatMinute(at time.Time) string { return at.UTC().Format("2006-01-02T15:04Z") }

func NewRedeemOrder(p RedeemParams) *PlaceOrderRequest // fills Message, leaves Signature empty
```
**Trade-offs:** Rules from the docs:
- the timestamp is RFC3339 to the minute;
- it must lie within 5 minutes of now or in the future (recommended 1–2 minutes ahead);
- the IBAN is either without spaces or in the shortened `EE12...2602` form.

The builder enforces format but not clock skew. `at` is a parameter, not `time.Now()`, so the builder stays testable.

### Pattern 6: Webhook verifier + handler (stripe-go `webhook.ConstructEvent` shape)

**What:**
```go
package webhook

func NewVerifier(secret string) (*Verifier, error)              // strips "whsec_", base64-decodes key
func (v *Verifier) Verify(h http.Header, body []byte) error      // HMAC-SHA256(id + "." + ts + "." + body)
func Parse(body []byte) (*Event, error)                          // {type, timestamp, data} envelope
func Handler(v *Verifier, fn func(context.Context, *Event) error) http.Handler
func Sign(secret, id string, ts time.Time, body []byte) (string, error) // for callers' tests

type Event struct {
	ID        string          // webhook-id header; dedupe key (retries reuse it)
	Type      EventType       // "order.updated", ...
	Timestamp time.Time
	Data      json.RawMessage
}
func (e *Event) Order() (*monerium.Order, error)
func (e *Event) Profile() (*monerium.Profile, error)
func (e *Event) IBAN() (*monerium.IBAN, error)
```
How `Verify` checks the signature:
- compare with `hmac.Equal`;
- accept a space-separated list of `v1,<sig>` entries, so secret rotation works under Standard Webhooks conventions;
- return a sentinel `ErrInvalidSignature`.

How the handler responds:
- wrap the body in `http.MaxBytesReader` (about 1 MiB);
- return 401 on a bad signature and 400 on a malformed envelope;
- return 2xx when `fn` succeeds and 500 when it fails, so Monerium retries (up to 10 times over 12h).

**Trade-offs:** Typed accessors over raw `Data` keep unknown future event types from breaking parsing. A type-switch over concrete event structs would. Make timestamp tolerance opt-in (`WithTolerance`) and leave it off by default until the sandbox confirms whether retries carry a fresh `webhook-timestamp`. If retries reuse the original timestamp, a 5-minute window would reject every retry.

### Pattern 7: Plain slices, no pagination iterators (for now)

**What:** Monerium v2 list endpoints (`/orders`, `/profiles`, `/addresses`, `/ibans`, `/signatures`) take filter params but have no documented `limit`, `offset` or `cursor`. They return wrapped arrays (`{"orders": [...]}`). Return `[]T`.
**When to change:** Only if the sandbox shows server-side paging. Then add an `All(ctx, opts) iter.Seq2[T, error]` method per paged resource. This is the shape of stripe-go's `for v, err := range sc.V1X.List(ctx, p)` and go-github's `*Iter` methods, and Go 1.23+ supports it natively. Adding it later doesn't break anything.
**Implication:** The "Pagination helpers" requirement in PROJECT.md should be re-scoped to "filter options on list endpoints", or deferred.

## Data Flow

### Request Flow (outbound API call)

```
caller: client.Orders.List(ctx, &ListOrdersOptions{State: OrderPending})
    ↓
OrdersService.List  → path "/orders", query url.Values{state=pending}
    ↓
core.do → newRequest(ctx): base URL + path + query, JSON body,
          Accept: application/vnd.monerium.api-v2+json, User-Agent
    ↓
http.Client → oauth2.Transport (adds Authorization: Bearer <cached token>)
    ↓                       ↘ (token missing/expired) POST {env}/auth/token, grant_type=client_credentials
Monerium API
    ↓
core.send: 2xx → json.Decode into wrapper → []Order
           non-2xx → decodeError → *APIError
           transport/ctx error → wrapped with %w
    ↓
caller receives ([]Order, error)
```

### Signing Flow (link address / redeem order)

```
caller → monerium.NewRedeemOrder(params)        // builds exact Message
       → caller's wallet signs req.Message      // EIP-191 / Safe; outside the SDK
       → req.Signature = sig  ("0x" for on-chain Safe signing)
       → client.Orders.Place(ctx, req)
       → 201 (placed) | 202 (Pending: Monerium polling ERC-1271 up to 5 days) | *APIError
```

### Webhook Flow (inbound push)

```
Monerium → caller's HTTP server → webhook.Handler
    → MaxBytesReader(body) → Verifier.Verify(headers, rawBody)  ✗ → 401
    → Parse(rawBody) → *Event{ID, Type, Timestamp, Data}        ✗ → 400
    → fn(ctx, event)  (caller dedupes on event.ID, enqueues work)
    → nil → 200   |   error → 500 (Monerium retries)
```

### Key Data Flows

1. **Token lifecycle.** The token is fetched lazily on the first request, cached in `ReuseTokenSource`, and refreshed shortly before expiry. Concurrent requests share one token. A caller-supplied `TokenSource` takes the same path, which keeps PKCE/auth-code possible in v2 without code changes.
2. **Model reuse across directions.** `Order`, `Profile` and `IBAN` decoded from REST responses are the same types decoded from webhook `data`. Get them right once (in Phase 2) and the webhook package inherits them.
3. **Raw-bytes discipline for webhooks.** Verification runs on the exact received bytes before any JSON decoding. Re-marshalled JSON would never match the HMAC.

## Scaling Considerations

An SDK's "scale" means caller load on a single `*Client`. Realistic concerns:

| Scale | Architecture Adjustments |
|-------|--------------------------|
| Single backend, low volume (Ambulando today) | One shared `*Client` per process. Defaults are fine |
| Many concurrent goroutines | `Client` is immutable and `ReuseTokenSource` is mutex-guarded, so no changes. Callers tune `http.Transport.MaxIdleConnsPerHost` through `WithHTTPClient` |
| Multi-tenant (many partner credentials) | One `*Client` per credential set. Construction is cheap and shares nothing |

### Scaling Priorities

1. **First bottleneck: token endpoint stalls.** Every request waits on a refresh. Mitigate with a base-client `Timeout`, and document that the token fetch ignores the per-call `ctx`.
2. **Second bottleneck: 429 or 5xx bursts.** Expose `StatusCode` (and `Retry-After`, if Monerium sends it) on `APIError`. Do not add built-in retries (see anti-patterns). Callers wrap the transport for idempotent GETs.

## Anti-Patterns

### Anti-Pattern 1: Built-in automatic retries

**What people do:** Add a retrying transport or loop inside the core.
**Why it's wrong:** `POST /orders` moves money and has no documented idempotency key, so a retry after a timeout can place a second redeem.
**Do this instead:** No retries in v1. Return rich errors. Document a caller-side retry pattern restricted to GETs.

### Anti-Pattern 2: `float64` for money

**What people do:** `Amount float64 \`json:"amount"\``.
**Why it's wrong:** Binary floating point corrupts decimal amounts, and the signed message's `100.00` formatting must match exactly.
**Do this instead:** Use `string` (or a `type Amount string`) on the wire and in message builders. Leave decimal arithmetic to the caller's chosen library. Don't add a decimal dependency.

### Anti-Pattern 3: Exported interfaces for every service "for mocking"

**What people do:** Ship `type OrdersAPI interface{...}` alongside each service.
**Why it's wrong:** Every method added later becomes a breaking change, and it goes against the Go idiom "accept interfaces, return structs".
**Do this instead:** Return concrete types. Consumers define the narrow interface they need, or point the client at an `httptest.Server` (the environment value takes any URL).

### Anti-Pattern 4: Mutating global state or the caller's `http.Client`

**What people do:** Use a package-level default client (the old stripe-go `stripe.Key` global), or set `Transport` on the `*http.Client` passed in.
**Why it's wrong:** Global state breaks multi-tenant callers and tests, and mutating the caller's client leaks auth into their other requests.
**Do this instead:** Keep all state on `*Client`. Shallow-copy the provided `http.Client` and wrap its transport.

### Anti-Pattern 5: Verifying webhooks after JSON decoding, or with `==`

**What people do:** Use `json.NewDecoder(r.Body)` before checking the signature, or compare signature strings with `==`.
**Why it's wrong:** The HMAC covers raw bytes, and `==` leaks timing.
**Do this instead:** `io.ReadAll` (size-capped), then `Verify` with `hmac.Equal`, then `Parse`.

### Anti-Pattern 6: Premature generality

**What people do:** Build a generic `Iterator[T]`, a codegen pipeline, a logger interface, middleware hooks, or a `Response` wrapper with rate-limit parsing.
**Why it's wrong:** None of these serve a 30-endpoint API without pagination. Each one becomes public API that must stay compatible.
**Do this instead:** Add them only when a concrete endpoint or caller needs them. Every addition listed here can be made later without breaking anything.

## Integration Points

### External Services

| Service | Integration Pattern | Notes |
|---------|---------------------|-------|
| Monerium REST v2 | HTTPS + JSON with a versioned `Accept: application/vnd.monerium.api-v2+json` header | Some samples (`/tokens`, `/balances`, `/countries`) omit the header. Send it on every request anyway. List responses wrap arrays in a named key. Error body is `{code, status, message, errors}` |
| Monerium token endpoint | `POST {env}/auth/token`, `grant_type=client_credentials`, via x/oauth2 `clientcredentials` | Confirm AuthStyle (params vs Basic) and the token lifetime in the sandbox |
| Monerium webhooks | Monerium POSTs to the caller's URL with `webhook-id`, `webhook-timestamp`, `webhook-signature: v1,<b64>` | Events: `order.created`, `order.updated`, `profile.updated`, `profile.error`, `iban.updated`, `subscription.created`. Retries reuse `webhook-id`. Subscriptions: `GET/POST /webhooks`, `PATCH /webhooks/{id}`, no delete |
| Files | `POST /files` multipart | The only non-JSON request. It builds its own request and reuses `send` for response and error handling |
| Swap (`/swap/...`) | Sandbox-only preview | Exclude from v1. Revisit when it reaches production |

### Internal Boundaries

| Boundary | Communication | Notes |
|----------|---------------|-------|
| services ↔ request core | Direct unexported calls (`c.do`, `c.send`) | Only the core imports `net/http` request plumbing. Services stay declarative |
| core ↔ auth | `http.RoundTripper` composition, set up once in `NewClient` | The core is auth-agnostic, so tests inject `oauth2.StaticTokenSource` |
| `webhook` → root | Imports model types only | Root must never import `webhook` (that would be a cycle) |
| message builders ↔ order/address requests | Constructors fill `Message` | Keeps signed text and submitted text identical |
| tests ↔ everything | `httptest.Server` + `testdata/*.json` fixtures | Assert method, path, query, `Accept` header, request body, and decoded result. `setup_test.go` builds a client with `Environment(server.URL)` and a static token |

## Suggested Build Order

Dependencies run top to bottom. Each step can be tested in isolation with `httptest`.

1. **Foundation.**
   - Contents: `go.mod`, `client.go`, `options.go`, `auth.go`, `request.go`, `errors.go`, `types.go`, `setup_test.go`, CI (test, vet, golangci-lint), and one tracer endpoint (`Tokens.List` or auth context) to prove auth, headers, decoding and errors end to end.
   - Why first: everything else depends on it.
   - Sandbox check: verify AuthStyle and the `Accept` header here.
2. **Models + read endpoints.**
   - Contents: Profiles get/list, Addresses list/get, Balances, IBANs list/get, Orders list/get/payments, Signatures, countries.
   - Fixtures: capture them from the docs and sandbox.
   - Why here: models are shared with webhooks, so they must exist before the webhook package.
3. **Message builders + write endpoints.**
   - Contents: `message.go`, link address, request/move IBAN, `NewRedeemOrder` + `Orders.Place` (including 202 Pending), create profile and profile PATCHes, `Files.Upload` (multipart).
   - Depends on: models (2) and core (1).
   - This covers the core-value path: link, IBAN, order.
4. **Webhooks.**
   - Root `WebhooksService` CRUD, plus the `webhook` package: verifier, parse, typed accessors, handler, and `Sign` test helper.
   - Verification can be built in parallel with 2–3, since it is pure HMAC. Typed accessors need the models from 2.
5. **Hardening + release.**
   - `integration/` sandbox tests (build tag + env vars), `examples/`, godoc `Example`s, README, then a `v0.1.0` tag.
   - Run the integration suite before tagging. It closes the LOW-confidence Monerium facts listed above.

## Sources

Tier as returned by the `classify-confidence` seam. webfetch is LOW, but every source below is a primary or official page.
- stripe-go README (v87, `stripe.NewClient`, service fields, range-over-func list, `webhook.ConstructEvent`): https://github.com/stripe/stripe-go — LOW
- go-github README (v93, `NewClient` options, `WithTokenSource`, `ListOptions`/`NextPage`, generated `*Iter` methods, `RateLimitError`/`AcceptedError`): https://github.com/google/go-github — LOW
- Monerium API reference (endpoints, `Accept` header, list shapes, error body, webhook subscriptions, files, swap): https://docs.monerium.com/api — LOW (verify in sandbox)
- Monerium whitelabel guide (webhook header names and HMAC scheme, `whsec_` key, link/redeem message templates, minute-precision timestamp, 5-minute window, ERC-1271 `"0x"` + 202 flow): https://docs.monerium.com/whitelabel — LOW (verify in sandbox)
- Monerium JS SDK (parity reference; client split into Private/Whitelabel/OAuth classes): https://github.com/monerium/js-monorepo/tree/main/packages/sdk — LOW
- x/oauth2 `clientcredentials` (Config fields, AuthStyle, TokenSource semantics, `oauth2.HTTPClient` context key); module at v0.38.0 (Nov 2026), and `clientcredentials` is still present on master: https://pkg.go.dev/golang.org/x/oauth2/clientcredentials — LOW
- Go 1.27 release (Aug 2026; `encoding/json/v2` GA, generic methods). With a `go 1.26` floor neither is usable, so stay on `encoding/json` v1 (`omitzero` is available since 1.24): https://go.dev/doc/go1.27 — LOW

---
*Architecture research for: Go client SDK for Monerium v2 REST API*
*Researched: 2026-12-11*
