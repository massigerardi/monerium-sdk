# Stack Research

**Domain:** Public, idiomatic Go client SDK for a REST API (Monerium v2: OAuth2 client credentials, e-money orders, webhooks)
**Researched:** 2026-12-11
**Confidence:** HIGH. Versions were checked against proxy.golang.org, go.dev/dl, go.dev release notes and the GitHub releases API on the research date. The key behaviours were tested with a throwaway module on the local toolchain (go1.27.4, golangci-lint 2.15).

## Recommended Stack

### Core Technologies

| Technology | Version | Purpose | Why Recommended | Confidence |
|------------|---------|---------|-----------------|------------|
| Go | `go 1.26.0` directive in go.mod; CI on 1.26.x and 1.27.x (currently 1.26.12 and 1.27.5) | Language and toolchain | Go supports only the two newest releases, and public modules follow that window. A `go 1.26.0` floor gives us `errors.AsType` (1.26), `new(expr)` for optional pointer fields (1.26), `omitzero` (1.24) and `testing/synctest` (GA in 1.25). The floor also matches what `golang.org/x/oauth2` v0.38.0 itself requires. Do not add a `toolchain` line; it only affects the main module and adds noise for a library. | HIGH |
| `golang.org/x/oauth2` (+ `/clientcredentials`) | v0.38.0 (2026-11-06) | Client-credentials token fetch, caching and refresh | The only allowed third-party dependency. `clientcredentials.Config.TokenSource` already wraps `ReuseTokenSource`, which caches tokens and refreshes them about 10s before expiry. `oauth2.Transport{Source, Base}` sets the `Authorization` header on each request. Its go.mod requires `go 1.26.0`, so it fits our floor exactly. | HIGH |
| `net/http` (stdlib) | stdlib | Transport, client, `http.Handler` for webhooks | Standard for Go SDKs (google/go-github, stripe-go). Callers expect to inject their own `*http.Client`. | HIGH |
| `encoding/json` (v1 API) | stdlib | Request/response (un)marshalling | `encoding/json/v2` only became GA in **Go 1.27**. In 1.25 and 1.26 it sat behind `GOEXPERIMENT=jsonv2`, so a module that supports 1.26 cannot import it. On 1.27 the v1 API runs on the v2 engine anyway, so we get faster unmarshalling for free. | HIGH |
| `crypto/hmac` + `crypto/sha256` + `encoding/base64` (stdlib) | stdlib | Webhook signature verification | The Monerium spec says every notification carries a `webhook-signature` header: HMAC-SHA256 with a `whsec_`-prefixed base64 secret. That is the Standard Webhooks scheme, and the stdlib covers it with about 40 lines. Compare signatures with `hmac.Equal` so the check runs in constant time. | HIGH (primitives) / MEDIUM (exact header set, see Gaps) |
| `math/big` (stdlib, optional helper only) | stdlib | Exact decimal arithmetic for callers who want it | Monerium sends amounts as JSON strings ("123.45", "999"). Keep them as strings on the wire. `big.Rat` is the only exact decimal type in the stdlib. | HIGH |

### Supporting Libraries (stdlib packages the SDK should use)

| Package | Purpose | When to Use |
|---------|---------|-------------|
| `context` | Cancellation and deadlines on every call | First parameter of every API method |
| `net/url` | Building paths and query strings for pagination and filters | Every list endpoint. `url.Values` encodes query strings. Escape path segments with `url.PathEscape`. |
| `errors` (`errors.As`, `errors.AsType`) | Typed `*APIError` inspection | Error type design. Show `errors.AsType[*monerium.APIError](err)` in godoc examples, since it exists on both supported versions. |
| `io` (`io.LimitReader`) | Bound how much of an error or response body is read | Always cap error-body reads (e.g. 1 MiB) so a misbehaving server cannot exhaust memory |
| `time` | Timestamps (`time.Time`, RFC 3339), webhook timestamp tolerance | Model fields and webhook replay window |
| `log/slog` | Optional debug logging hook | Only if a `WithLogger` option is added. Never log the Authorization header, client secret or webhook secret. |
| `net/http/httptest` | Fake Monerium server in unit tests; `httptest.NewRecorder` for webhook handler tests | All unit tests |
| `testing/synctest` | Virtual time for token-expiry, retry and webhook-timestamp tests | Tests that would otherwise sleep (GA since 1.25, so safe on both targets) |
| `flag` (in tests) | `-update` flag that regenerates golden files | Golden fixture tests |

### Development Tools (not in go.mod, CI or local only)

| Tool | Version | Purpose | Notes |
|------|---------|---------|-------|
| golangci-lint | v2.16.0 (2026-12-09) | Lint and format aggregate | v2 config schema (`version: "2"`, separate `formatters:` block). Pin `version: v2.16` in the action. A validated config is below. |
| golangci/golangci-lint-action | v9 (v9.3.0) | Runs the linter in GitHub Actions | v9 needs the node24 runner, which GitHub-hosted runners have |
| govulncheck | v1.11.0 (2026-12-10) | Known-vulnerability scan of the module and its oauth2 dependency | Run through `golang/govulncheck-action@v1` (v1.1.0) or `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...` |
| actions/checkout | v7 (v7.0.1) | CI checkout | |
| actions/setup-go | v7 (v7.1.0) | Go install plus module/build cache | Use the `go-version: [oldstable, stable]` aliases so the matrix moves forward when Go 1.28 ships, with no workflow edits. Caching is on by default. |
| Dependabot | n/a | Weekly bumps for `gomod` (oauth2) and `github-actions` | The cheapest way to keep the single dependency and the action pins current |
| gofumpt / goimports | via golangci-lint `formatters` | Formatting | Run formatters only on the `stable` Go job. Go 1.27 changed gofmt column alignment, so 1.26 and 1.27 can disagree on whitespace. |

## Installation

```bash
# Module bootstrap
go mod init github.com/massigerardi/monerium-sdk
go mod edit -go=1.26.0
go get golang.org/x/oauth2@v0.38.0
go mod tidy
# Expected go.mod (verified):
#   module github.com/massigerardi/monerium-sdk
#   go 1.26.0
#   require golang.org/x/oauth2 v0.38.0

# Dev tooling: install binaries, do NOT add them to go.mod
brew install golangci-lint            # or the official install script, pinned to v2.16.0
go install golang.org/x/vuln/cmd/govulncheck@v1.11.0

# Local check loop
go mod tidy -diff                     # fails if go.mod/go.sum are dirty
go vet ./...
go test -race -shuffle=on -count=1 ./...
go test -tags=integration -run Integration ./...   # needs sandbox credentials in env
golangci-lint run ./...
govulncheck ./...
```

### Validated `.golangci.yml` (passes `golangci-lint config verify` on v2.15)

```yaml
version: "2"
run:
  go: "1.26"            # lint against the floor so newer-API usage is flagged
  build-tags: [integration]
linters:
  default: standard     # errcheck, govet, ineffassign, staticcheck, unused
  enable:
    - bodyclose         # HTTP client SDK: unclosed bodies leak connections
    - noctx             # every outbound request must carry a context
    - errorlint         # correct errors.Is/As + %w usage
    - errname           # ErrXxx sentinels, XxxError types
    - gosec
    - revive            # exported-symbol doc comments for godoc
    - godot
    - misspell
    - usestdlibvars     # http.MethodGet, http.StatusOK
    - canonicalheader
    - nilerr
    - musttag           # every (un)marshalled struct has json tags
    - copyloopvar
    - intrange
    - modernize
    - unparam
    - thelper
    - nolintlint
    - gocritic
    - funlen            # enforces the "small functions" convention
    - containedctx      # no context.Context in structs
    - contextcheck
    - predeclared
  settings:
    funlen: { lines: 60, statements: 40 }
    revive:
      rules:
        - name: exported
        - name: package-comments
        - name: var-naming
        - name: receiver-naming
        - name: error-strings
        - name: error-naming
        - name: unused-parameter
    gosec:
      excludes: [G101]  # false positives on field names like ClientSecret
    nolintlint: { require-explanation: true, require-specific: true }
  exclusions:
    generated: lax
    presets: [std-error-handling]
    rules:
      - path: _test\.go
        linters: [funlen, gosec]
formatters:
  enable: [gofumpt, goimports]
  settings:
    goimports:
      local-prefixes: [github.com/massigerardi/monerium-sdk]
```

### CI shape (`.github/workflows/ci.yml`)

- **test** job: matrix `go-version: [oldstable, stable]` on `ubuntu-latest`, running `go mod tidy -diff`, `go vet ./...` and `go test -race -shuffle=on -count=1 -coverprofile=cover.out ./...`.
- **lint** job: `stable` only, `golangci/golangci-lint-action@v9` with `version: v2.16`.
- **vuln** job: `golang/govulncheck-action@v1`.
- **integration** job: `workflow_dispatch` and/or nightly `schedule` only, never on PRs from forks. Sandbox credentials come from repository secrets, and the job runs `go test -tags=integration ./...`.
- Set `permissions: contents: read` at the workflow level.

## Key Usage Decisions (stack-level)

### OAuth2 client credentials, wired correctly

Verified against the v0.38.0 source:

```go
conf := &clientcredentials.Config{
    ClientID:     clientID,
    ClientSecret: clientSecret,
    TokenURL:     baseURL + "/auth/token",
    AuthStyle:    oauth2.AuthStyleInParams, // Monerium expects client_id/client_secret in the form body
}
// TokenSource captures this ctx for ALL future refreshes: use a long-lived ctx,
// never a per-request ctx. Pass the caller's *http.Client via oauth2.HTTPClient.
tokenCtx := context.WithValue(context.Background(), oauth2.HTTPClient, baseHTTPClient)
source := conf.TokenSource(tokenCtx)

authed := *baseHTTPClient                    // shallow copy: never mutate the caller's client
authed.Transport = &oauth2.Transport{Source: source, Base: baseHTTPClient.Transport}
```

- Set `AuthStyle` explicitly. The zero value (`AuthStyleAutoDetect`) tries HTTP Basic first and, if that fails, makes a second request.
- Make the pluggable-token-source requirement a plain `oauth2.TokenSource` option (`WithTokenSource`). It is the standard Go interface for this and adds no new types. Wrap caller sources in `oauth2.ReuseTokenSource` so callers get caching too.
- Token errors come back as `*oauth2.RetrieveError`, wrapped in `*url.Error` by `http.Client`. The SDK's error mapping must unwrap them with `errors.As`.

### HTTP client configuration

- The default is `&http.Client{Timeout: 30 * time.Second}` with `http.DefaultTransport` cloned (`http.DefaultTransport.(*http.Transport).Clone()`). Never use `http.DefaultClient`, because it has no timeout.
- `WithHTTPClient(c)` is respected as given, apart from the oauth2 wrapping described above.
- Send `Accept: application/vnd.monerium.api-v2+json` on every request; the OpenAPI spec marks it required. Also send `User-Agent: monerium-sdk-go/<version>`. Keep the version in a `const`, because `debug.ReadBuildInfo` does not reliably report a library's own version.
- Always `defer resp.Body.Close()` and drain the body. Go 1.27 auto-drains on Close, but 1.26 does not, so connection reuse depends on it.
- Retries: none by default, or a tiny hand-rolled retry for 429/503 that honours `Retry-After`. Never retry order-creating POSTs unless the API offers idempotency.

### JSON handling

- `encoding/json` v1 API, struct tags such as `json:"amount"` and `omitzero` for optional structs/times. Use pointers only where "absent" and "zero" mean different things; `new("x")` (Go 1.26) means no `Ptr()` helper is needed.
- Do not call `DisallowUnknownFields` on responses. Monerium adding a field must not break deployed clients.
- Do not assert on `encoding/json` error message text in tests. Go 1.27's v2-backed engine changed the messages.
- Enum-like strings (order kind, state, chain, currency): use `type OrderState string` with constants, and decode unknown values without error for forward compatibility.

### Money representation

- Use `type Amount string` (named string). It keeps the exact wire value, needs no custom marshaller (Monerium sends strings), takes untyped literals (`Amount: "10.50"`) and documents the meaning in godoc.
- Optional helpers, stdlib only: `(Amount).Rat() (*big.Rat, error)` and `AmountFromRat(r *big.Rat, decimals int) Amount`. Validate against the spec's form: "digits, optionally followed by a decimal point", minimum 0.01 for orders.
- Never `float64`; it causes binary rounding errors in money and breaks signature messages that embed the amount. Never `json.Number`, because the wire type is a string, not a number.

### Testing

- **Unit:** a `httptest.NewServer` per test or table with a `http.ServeMux` that asserts method, path, query, the `Accept` header, the bearer token and the request body, then serves a fixture. No network in CI.
- **Golden fixtures:** put response bodies in `testdata/<resource>/<case>.json`, taken from the examples in the official OpenAPI 3.1 spec (`https://docs.monerium.com/redocusaurus/api.yaml`) and later from real sandbox captures. Request-body goldens are regenerated with `go test ./... -update`. Compare canonical JSON by unmarshalling both sides into `any` and using `reflect.DeepEqual`, so no go-cmp is needed.
- **Integration:** `//go:build integration` on `*_integration_test.go`, plus `t.Skip` when `MONERIUM_CLIENT_ID`/`MONERIUM_CLIENT_SECRET` are unset. The build tag keeps the tests out of normal builds; the env check gives a clear skip message.
- **Time-dependent tests** (token expiry, webhook timestamp window): `testing/synctest.Test`. `httptest.NewTestServer` (an in-memory network for synctest) is **1.27-only** and must not be used while 1.26 is supported.
- **Webhook handler:** `httptest.NewRecorder` with signed payloads built in the test.

### Docs

- `doc.go` holds the package overview. Every exported symbol has a doc comment (enforced by revive `exported`).
- `example_test.go` in package `monerium_test` with `ExampleNewClient`, `ExampleClient_PlaceOrder`, `ExampleAPIError` and so on. Examples that would hit the network leave out `// Output:`; they compile but don't run. Deterministic ones, such as signature message builders and webhook verification, include `// Output:` so they double as tests.
- `examples/` holds runnable `main` programs for the sandbox flow. They share the root module and must import only the SDK and the stdlib, so the root go.mod gains nothing.
- pkg.go.dev picks the module up automatically. The MIT LICENSE is on its redistributable list, so docs will render.

### Release and versioning

- Annotated semver tags at the repo root: `v0.1.0`, `v0.2.0` and so on. Stay on **v0.x** until the API surface has been used by Ambulando in production. `v1.0.0` is a compatibility promise, and a later `v2` would need the `/v2` module path.
- After tagging, run `GOPROXY=proxy.golang.org go list -m github.com/massigerardi/monerium-sdk@vX.Y.Z` to warm the proxy and pkg.go.dev. Then `gh release create vX.Y.Z --generate-notes`.
- Use a `retract` directive in go.mod for any broken published version; tags are immutable in the module proxy and checksum DB.

## Alternatives Considered

| Recommended | Alternative | When to Use Alternative |
|-------------|-------------|-------------------------|
| `encoding/json` v1 | `encoding/json/v2` | Once the floor is Go 1.27, i.e. after Go 1.28 ships (~Feb 2027). Even then v1 on the v2 engine is fine; migrate only if v2-only features (e.g. `embed`, stricter duplicate-name rejection) are needed. |
| `encoding/json` v1 | `github.com/go-json-experiment/json` | Never for this module; it breaks the dependency constraint |
| `type Amount string` (+ `math/big`) | `github.com/shopspring/decimal`, `cockroachdb/apd` | Fine in the caller's application. The SDK must not force a decimal library on users. |
| Hand-written models | Code generation (oapi-codegen, openapi-generator) from Monerium's OpenAPI 3.1 spec | If the API surface grows past what's practical to maintain by hand. Generated code tends to bring a runtime dependency, non-idiomatic names and weak `oneOf` handling (the spec uses `oneOf` for EOA/Safe signatures). Use the spec as the source for fixtures and field lists, not for codegen. |
| `reflect.DeepEqual` + canonical JSON in tests | `github.com/google/go-cmp` v0.7.0 | Only if test diffs become painful. It would appear in go.mod's `require` block, which breaks the "stdlib + oauth2" promise visible to consumers. |
| Binaries in CI/brew for tooling | Go 1.24+ `tool` directive in go.mod | Only in a separate nested `tools/go.mod`. In the root module, tool directives add their whole dependency tree to the SDK's go.mod. |
| Plain tags + `gh release --generate-notes` | release-please | If the changelog becomes a burden. It's a workflow-only addition with no code impact. |
| Standard-library webhook HMAC | `github.com/standard-webhooks/standard-webhooks/libraries/go`, svix | Never in the SDK, because of the dependency constraint. They are useful as a cross-check in an ad-hoc test outside the module. |

## What NOT to Use

| Avoid | Why | Use Instead |
|-------|-----|-------------|
| `http.DefaultClient` / zero-timeout clients | No timeout, so a hung Monerium endpoint blocks callers forever | A client with a 30s timeout and a cloned default transport |
| Passing the request `ctx` to `clientcredentials.Config.TokenSource` | The token source keeps that ctx for every future refresh. Once the first request's ctx is cancelled, every refresh fails. | `context.Background()` carrying `oauth2.HTTPClient` |
| `oauth2.AuthStyleAutoDetect` (zero value) | An extra failing request to `/auth/token` on first use, and confusing 401 logs | `oauth2.AuthStyleInParams` |
| `float64` for amounts | Rounding errors on money, and mismatched amounts in signed redeem messages | `type Amount string` |
| `encoding/json/v2`, `strings.CutLast`, `uuid`, `url.URL.Clone`, `httptest.NewTestServer` | **Go 1.27-only.** Since Go 1.27, `go test` runs the `stdversion` vet check by default, so the build **fails** under a `go 1.26.0` directive. Verified: `strings.CutLast requires go1.27 or later (file is go1.26)`. | 1.26-era equivalents. Treat IDs as `string`. |
| `DisallowUnknownFields` on responses | Breaks deployed clients when Monerium adds fields | Default lenient decoding |
| Logging request/response dumps (`httputil.DumpRequest`) by default | Leaks bearer tokens and client secrets, which violates a project constraint | Opt-in logger that redacts `Authorization` and form secrets |
| go-ethereum or other crypto libs | Out of scope: the caller signs. A heavy dependency. | Build the message string only |
| `github.com/hashicorp/go-retryablehttp`, `golang.org/x/time/rate` | Extra dependencies, and blind retries of money-moving POSTs are dangerous | Minimal hand-rolled retry for idempotent requests only |
| GoReleaser | Built for binaries; a library only needs tags | `git tag` + `gh release` |
| Deprecated `oauth2.NoContext`, `Transport.CancelRequest` | Deprecated in the oauth2 source | `context.Background()`, context cancellation |

## Stack Patterns by Variant

**If the caller supplies their own token (pluggable source):**
- Accept `oauth2.TokenSource` and wrap it in `oauth2.ReuseTokenSource(nil, src)`.
- This covers authorization-code/PKCE tokens obtained elsewhere without the SDK implementing that flow, as the deferred v2 plan intends.

**If the caller supplies their own `*http.Client`:**
- Shallow-copy it and wrap only `Transport` with `oauth2.Transport`, so their timeout, cookie jar and redirect policy are kept.
- Use the same client (via `oauth2.HTTPClient`) for token fetches, so proxies and mTLS apply to `/auth/token` too.

**When Go 1.28 ships (expected Feb 2027):**
- Raise the directive to `go 1.27.0`. `encoding/json/v2`, `uuid`, `strings.CutLast` and `httptest.NewTestServer` become available.
- The `oldstable`/`stable` CI aliases move forward on their own.

## Version Compatibility

| Package A | Compatible With | Notes |
|-----------|-----------------|-------|
| golang.org/x/oauth2@v0.38.0 | Go >= 1.26.0 | Its go.mod declares `go 1.26.0`. Future oauth2 releases will likely move to `go 1.27.0` once 1.28 ships, and Dependabot bumps would then raise our floor. Review oauth2 bumps for that. |
| golangci-lint v2.16.0 | Go 1.26, 1.27 | Built with go1.27. `run.go: "1.26"` makes analyzers (modernize, etc.) respect the floor. |
| golangci-lint-action v9 | node24 runners, golangci-lint v2.x | v8 and earlier target node20, which is deprecated |
| actions/setup-go v7 | `oldstable`/`stable` aliases | Resolves to 1.26.x and 1.27.x today |
| Go 1.27 `gofmt` | Go 1.26 `gofmt` | Alignment logic changed in 1.27; run the format check on one version only |

## Sources

- proxy.golang.org `@latest` / `@v/list` for golang.org/x/oauth2 (v0.38.0), golangci-lint/v2 (v2.16.0), golang.org/x/vuln (v1.11.0), go-cmp (v0.7.0). HIGH, official registry.
- https://go.dev/dl/?mode=json: stable releases go1.27.5 and go1.26.12. HIGH.
- https://go.dev/doc/go1.27: encoding/json/v2 GA, v1 backed by v2, `stdversion` in `go test`, gofmt alignment change, Response.Body auto-drain, `httptest.NewTestServer`, `uuid`, `strings.CutLast`. HIGH.
- https://go.dev/doc/go1.26: `errors.AsType`, `new(expr)`, httptest client redirect change. https://go.dev/doc/go1.25: synctest GA, jsonv2 experiment. https://go.dev/doc/go1.24: `omitzero`, `tool` directive. HIGH.
- golang.org/x/oauth2 v0.38.0 module source (clientcredentials.go, transport.go, oauth2.go): TokenSource ctx capture, ReuseTokenSource, AuthStyle, deprecations. HIGH.
- Local verification: a probe module with `go 1.26.0` + oauth2 v0.38.0 produced the expected go.mod. A `strings.CutLast` call failed `go test` through stdversion. The `.golangci.yml` above passed `golangci-lint config verify` and lint ran clean. HIGH.
- GitHub Releases API: actions/checkout v7.0.1, actions/setup-go v7.1.0, golangci-lint-action v9.3.0, govulncheck-action v1.1.0; setup-go and golangci-lint-action READMEs. HIGH.
- Monerium OpenAPI 3.1.0 spec (https://docs.monerium.com/redocusaurus/api.yaml) and https://docs.monerium.com/api: `/auth/token` form-encoded client_credentials with client_id/client_secret in body, `Accept: application/vnd.monerium.api-v2+json`, amounts as strings, `webhook-signature` HMAC-SHA256 with a `whsec_` secret. HIGH for these facts. MEDIUM that the full Standard Webhooks header set (`webhook-id`, `webhook-timestamp`, `v1,` prefix) applies; confirm in the webhook phase.

## Gaps

- Exact webhook signing input (is it `id.timestamp.body` as in Standard Webhooks? which headers?) is only partly described in the spec. Needs phase-specific research against sandbox deliveries.
- The spec describes the order amount as "digits possibly followed by a decimal point". The maximum number of decimals per currency and token (EURe is 18 decimals on-chain) is unconfirmed, so `Amount` validation should stay permissive until verified.
- Whether Monerium's rate limits or 429 responses carry `Retry-After` is unknown. It decides whether the retry helper is worth building.

---
*Stack research for: Go REST API client SDK (Monerium v2)*
*Researched: 2026-12-11*
