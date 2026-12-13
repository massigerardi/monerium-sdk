# AGENTS.md

`github.com/massigerardi/monerium-sdk` is a public Go SDK for the Monerium v2 API. It lets a Go backend authenticate as a Monerium partner or on behalf of users and call every API endpoint with typed requests and responses. Goals, constraints and scope are in [.planning/PROJECT.md](.planning/PROJECT.md).

## Layout

- Repo root: package `monerium`, the SDK itself (`doc.go` holds the package overview).
- `webhook/`: package `webhook`, receiving Monerium webhooks (`doc.go` holds its overview). It may import the root package; the root package never imports it.
- `integration/`: a nested Go module (`github.com/massigerardi/monerium-sdk/integration`, package `integration`, `_test.go` files only) with the opt-in sandbox tests. It is the only place `github.com/ethereum/go-ethereum` may appear, and the root package never imports it. Root `./...` commands skip it.
- `moneriumtest/`: package `moneriumtest`, a public fake Monerium server for callers' tests (`doc.go` holds its overview). It may import the root package; the root package and `webhook/` never import it.
- `examples/`: runnable `main` programs for the main flows (`link-address`, `redeem-order`, `webhook-receiver`). They use the sandbox only, import only the SDK and the stdlib, and each has a `main_test.go` that drives its flow against `httptest`.
- `README.md`: the user-facing overview (status, quick start, what the SDK covers, what it does not). It links to godoc for detail.
- `RELEASING.md`: the ordered tag and release steps, which a human follows.
- `.golangci.yml`: the golangci-lint v2 config. It keeps the `standard` linters and adds `revive`'s `exported` and `package-comments` rules, so lint enforces doc comments; `integration/` uses it too.
- `.planning/`: the GSD plan (project, requirements, roadmap, research). Do not edit it by hand.

## Setup

On a fresh checkout:

```sh
go mod download
```

## Validation

All of these must pass before a change is done:

```sh
go build ./...
go vet ./...
go test -race -shuffle=on -count=1 ./...
gofmt -l .                # must print nothing
go mod tidy -diff         # must exit 0 with no output
golangci-lint run ./...
```

To check that the suite needs no network, run vet and the tests in a container with networking disabled (run `go mod download` first if the module cache is empty):

```sh
docker run --rm --network none -e GOPROXY=off -e GOTOOLCHAIN=local \
  -v "$PWD":/src:ro -v "$(go env GOMODCACHE)":/go/pkg/mod:ro -w /src golang:1.26 \
  sh -c 'go vet ./... && go test -race -shuffle=on -count=1 ./...'
```

The root commands skip the nested `integration/` module, so check it separately when you change it. In `integration/`, after `go mod download`:

```sh
go build ./...
go vet ./...
go mod tidy -diff         # must exit 0 with no output
golangci-lint run ./...
go test -count=1 -v ./... # with no MONERIUM_* variables set: the signer test passes, the sandbox tests skip
```

From the repo root, check that the skipped run needs no network:

```sh
docker run --rm --network none -e GOPROXY=off -e GOTOOLCHAIN=local \
  -v "$PWD":/src:ro -v "$(go env GOMODCACHE)":/go/pkg/mod:ro -w /src/integration golang:1.26 \
  sh -c 'go vet ./... && go test -count=1 -v ./...'
```

## Conventions

- Every Go file stays under 300 lines; functions are small and single-purpose.
- Dependencies: the root module uses stdlib plus `golang.org/x/oauth2` only. The nested `integration/` module may also require `github.com/ethereum/go-ethereum`; the root `go.mod` never does.
- `go.mod` keeps the `go 1.26.0` floor with no `toolchain` line. Do not use Go 1.27-only APIs (`strings.CutLast`, `uuid`, `url.URL.Clone`, `httptest.NewTestServer`, `encoding/json/v2`); `go test` fails on them through the `stdversion` vet check.
- Error messages start with `monerium: `. Handle every error explicitly.
- Tokens, client secrets and other credentials never appear in errors or logs.
- Options never mutate values the caller passes in; copy them instead (for example a `*http.Client`).
- All HTTP requests go through the request core in `request.go` (`do` for JSON bodies, `doStatus` for JSON bodies when the caller needs the 2xx status code, `doEncoded` for bodies already encoded with their own `Content-Type` such as multipart, or `send` for requests built elsewhere); no other file calls `http.NewRequest*` or `httpClient.Do`, and every API method takes `ctx context.Context` as its first argument. The exception is token-endpoint requests (the partner `client_credentials` token source, the authorization-code `Exchange` and the user-token refresh of `ForUser`): `golang.org/x/oauth2` sends them through the client's same-origin copy of the HTTP client (`withSameOriginRedirects`), not through `request.go`.
- Authentication is added by the HTTP client's transport (`oauth2.Transport`, set up in `auth.go`); the request core never reads or sets `Authorization`. A caller's `WithTokenSource` source is wrapped in `oauth2.ReuseTokenSource` and goes through the same `oauth2.Transport`. Token sources are built once in `NewClient` or `ForUser` with a background context, never a request context.
- Requests are sent exactly once: no retry loop, no retrying RoundTripper, no forced token refresh, and never an `Idempotency-Key`/`X-Idempotency-Key` header (it makes net/http replay a POST).
- Types that hold a secret implement `String`, `GoString` and `LogValue` that redact it as `[REDACTED]` (see `Credentials` in `redact.go`; update them when adding fields). They also implement `Format` (`fmt.Formatter`), which writes `GoString` for `%#v` and `String` for every other verb, so every verb, including `%d`, `%o`, `%b` and `%x`, prints the redacted form. Secret fields are also tagged `json:"-"`, so `encoding/json` never outputs them. Token-endpoint errors are sanitized in `redact.go` before they become `*APIError`.
- Caller values placed in a URL path go through the path-segment helper `pathSegment` in `request.go`, which rejects blank, `.` and `..` before any I/O and escapes the value. No other file calls `url.PathEscape`.
- Non-2xx responses become `*APIError` through `newAPIError` in `errors.go`; code that calls `send` directly must use it too. Only HTTP responses produce `*APIError`; transport and context failures stay wrapped errors. An endpoint whose documented non-2xx status is a normal outcome (such as `RequestIBAN`'s 304 and its 400 whose message starts with "IBAN already requested or provisioned") maps that `*APIError` to its result after `doStatus`, without changing the request core.
- Money fields use `Amount` (never `float32`/`float64`, `json.Number` or `strconv.ParseFloat`). Every API enum is an open `type X string` with doc-commented constants: no `iota`, no custom unmarshal that rejects unknown values, and no `DisallowUnknownFields`.
- Chains are sent exactly as the caller gives them; SDK code never calls the chain helpers (`ChainFromID`, `ProductionEquivalent`, `SandboxEquivalent`).
- IBAN values the SDK sends (request bodies, URL paths, signature messages) are `IBAN` values passed through `NormalizeIBAN`, and the short form comes only from `IBAN.Short`. A signature message uses the short form only when the normalized full IBAN passes `Valid()`; otherwise it shows the full normalized IBAN. IBAN logic lives in `iban.go` and is never re-implemented elsewhere.
- Order signature messages are built only by the order value object that also builds the body (for example `RedeemOrder.Message` and `RedeemOrder.Request`), so the `message` sent always comes from the same fields. Builders take the time as a field and never call `time.Now`.
- `PlaceOrder` always sends an order `id` (the caller's, or a UUIDv4 from `crypto/rand`; never the Go 1.27 `uuid` package) and returns it in its result even when it returns an error, so callers look an order up by ID instead of placing it again. Any 2xx from `POST /orders` is a placed order and never returns an error: an undecodable body sets `PlaceOrderResult.DecodeError` (`doStatus` returns the 2xx status alongside a decode error for this), as does a body that is empty or whose order `id` differs from the sent `id` (checked in `order_place.go`). A re-placement after an ambiguous outcome reuses `result.ID` as the request `id`. Response timestamps decode leniently through `parseDate` in `date.go` (RFC 3339 or date-only, otherwise the zero time).
- Webhook verification lives only in `webhook/`, runs on the raw request body bytes (never re-encoded JSON) and compares signatures only with `hmac.Equal`. `webhook.Sign` (for callers' tests) is the only exported signer and reuses the verifier's `sign` function and secret decoding (`decodeSecret`); there is no second HMAC or secret-decoding implementation.
- Webhook events are parsed only in `webhook/` (`webhook.Parse`). Its accessors decode `data` into the root models (`monerium.Order`, `monerium.Profile`, `monerium.IBANDetails`) and never copy them, and an unknown event type is never an error: it comes back as an `Event` with raw `Data`.
- `webhook.Handler` reads the body once through `http.MaxBytesReader` (`MaxBodyBytes`), runs `Verify` before `Parse` on the same bytes, calls the caller's function synchronously with `r.Context()` and never with a `go` statement, answers `subscription.created` with 200 without calling that function, and its error responses carry only the status text.
- `webhook.Handler`'s optional `DedupStore` (`WithDedupStore`) is consulted only after `Verify` and `Parse` succeed and never for `subscription.created`; `Mark` runs only after the caller's function returns nil, with `context.WithoutCancel` of the request context, and store errors answer 500. With a store set, `Handler` answers 401 to a `webhook-timestamp` that is not all digits even when tolerance is off, so a `.` moved between `webhook-id` and `webhook-timestamp` cannot give a replay a new dedup key; docs never promise one call per `webhook-id`, because concurrent deliveries or a failed `Mark` call the function again. Timestamp tolerance lives only in `Verifier.Verify`, is off unless `WithTolerance` is set, accepts only an all-digit `webhook-timestamp`, and every rejection wraps `ErrInvalidSignature`.
- `moneriumtest` only serves canned responses registered through `Server.Respond`, plus its default `/auth/token` token and 404 answers. It keeps no resource state and sends no requests.
- `moneriumtest`'s envelope and error types (`ProfileList`, `AddressList`, `IBANList`, `OrderList`, `CountryList`, `WebhookSubscriptionList`, `Error`) mirror the root package's unexported wire types (`profileList`, `addressList`, `ibanList`, `orderList`, `countryList`, `webhookSubscriptionList`, `errorBody`), so they must change together.
- Every exported symbol has a doc comment. Examples live in `example_test.go` and, per API area, `example_<area>_test.go` files such as `example_profiles_test.go` (package `monerium_test`), in `webhook/example_test.go` (package `webhook_test`) and in `moneriumtest/example_test.go` (package `moneriumtest_test`). Runnable programs for the main flows live in `examples/<flow>/main.go` next to these `Example` functions; they keep flag and environment parsing in `main`, read credentials only from environment variables and never print them.
- Agents never create, push or delete git tags or GitHub releases. Releasing follows `RELEASING.md` and is done by a human.

## Testing

- Every endpoint method gets a `Test<Method>RequestShape` test.
- That test uses the request-shape harness in `setup_test.go`: `startCaptureClient` (a capture server plus a client with a fixed bearer token) and `assertRequest`, which checks method, path, query, `Accept`, `User-Agent`, `Authorization`, `Content-Type` and the body as canonical JSON. Multipart requests (such as `UploadFile`) check the same headers by hand with `assertQuery`, `assertHeader` and `assertOptionalHeader`, and parse the body with `mime.ParseMediaType` and `mime/multipart` instead of `assertRequest`'s JSON comparison.
- Token-endpoint requests (form bodies sent by `golang.org/x/oauth2`) check the same things by hand, as the existing `/auth/token` tests do (`TestPartnerAuthTokenRequestShape`, `TestExchangeRequestShape`, `TestForUserRefreshRequestShape`).
- Tests talk only to `httptest` servers on loopback, never to the network. The exception is the opt-in sandbox suite in the nested `integration/` module, which talks to the Monerium sandbox when its `MONERIUM_*` variables are set and skips otherwise; see [integration/README.md](integration/README.md).
- CI (`.github/workflows/ci.yml`) has three jobs, each with a 15-minute `timeout-minutes`. `test` runs on Go `oldstable` and `stable` and, with networking disabled, runs `go vet` and the tests at the root and `go vet` and `go test` in `integration/` (no `MONERIUM_*` variables, so the sandbox tests skip). `lint` runs on `stable` only: `gofmt -l .`, `go mod tidy -diff` and golangci-lint for both modules. `vuln` runs govulncheck on the root module.
