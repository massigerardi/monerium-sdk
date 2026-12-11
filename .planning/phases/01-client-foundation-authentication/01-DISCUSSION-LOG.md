# Phase 1: Client Foundation & Authentication - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-12-11
**Phase:** 01-client-foundation-authentication
**Areas discussed:** Auth setup API, Per-user clients, Error model, Types & helpers

---

## Auth setup API

| Option | Description | Selected |
|--------|-------------|----------|
| One Credentials struct | `WithCredentials(Credentials{ClientID, ClientSecret, RedirectURL, Scopes})`; both flows derive from it | ✓ |
| Separate options | `WithClientCredentials` for the partner flow, `WithRedirectURL` for the user flow | |
| Separate Authorizer type | `NewAuthorizer(env, cfg)` for the user flow, kept apart from the API client | |

| Option | Description | Selected |
|--------|-------------|----------|
| SDK generates, caller stores | `AuthCodeURL` returns `{URL, State, Verifier}`; caller checks state and calls `Exchange(ctx, code, verifier)` | ✓ |
| Caller generates | Caller supplies state and verifier; the SDK only builds the URL | |
| SDK checks state too | `Exchange` also compares state in constant time | |

| Option | Description | Selected |
|--------|-------------|----------|
| Typed struct | `AuthCodeOptions{Email, Address, Signature, Chain, ...}` | ✓ |
| Functional options | `WithLinkAddress(...)`, `WithEmail(...)` | |
| Raw oauth2 options | `oauth2.SetAuthURLParam` passthrough | |

**User's choice:** All recommended options.

---

## Per-user clients

| Option | Description | Selected |
|--------|-------------|----------|
| `client.ForUser(...)` | Returns a `*Client` that shares the base config and has its own token source | ✓ |
| Separate UserClient type | A distinct type with only user-scoped endpoints | |
| Per-call token | Token passed in each call's context | |

| Option | Description | Selected |
|--------|-------------|----------|
| `func(ctx, *oauth2.Token) error` | Synchronous; an error fails the call | ✓ |
| Fire-and-forget `func(*oauth2.Token)` | Errors are ignored | |
| TokenStore interface | `Save(ctx, userID, tok)` | |

| Option | Description | Selected |
|--------|-------------|----------|
| Typed sentinel error | `ErrReauthorizationRequired` | ✓ |
| Raw APIError | Caller inspects `invalid_grant` | |

| Option | Description | Selected |
|--------|-------------|----------|
| SDK, per client | Serialized refresh per ForUser client; docs say to reuse one client per user | ✓ |
| Caller | SDK doesn't coordinate | |
| Let me explain | Freeform | |

**User's choice:** All recommended options.

---

## Error model

| Option | Description | Selected |
|--------|-------------|----------|
| `*APIError` + sentinels via Is | `errors.Is(err, ErrNotFound)` etc.; `errors.As` for fields | ✓ |
| Predicates | `IsNotFound(err)` | |
| `*APIError` only | Caller checks `StatusCode` | |

| Option | Description | Selected |
|--------|-------------|----------|
| `Errors map[string]string` | Monerium's `errors` object as-is | ✓ |
| Typed `[]FieldError` | Slice sorted by field | |

| Option | Description | Selected |
|--------|-------------|----------|
| Wrapped, unchanged | `%w` with an operation prefix; `*APIError` only for HTTP responses | ✓ |
| Single `*Error` type | Op/Kind/Err for every failure | |

| Option | Description | Selected |
|--------|-------------|----------|
| Method, path, request ID | Plus a truncated raw body when the body isn't JSON | ✓ |
| Minimal | Status, code and message only | |

**User's choice:** All recommended options.

---

## Types & helpers

| Option | Description | Selected |
|--------|-------------|----------|
| String + math/big helpers | `ParseAmount`, `Amount.Rat()`, `AmountFromRat` | ✓ |
| Pure string | Validation only | |

| Option | Description | Selected |
|--------|-------------|----------|
| Name strings, as in the API | `type Chain string` + constants + explicit ID and environment helpers | ✓ |
| Chain IDs | Numeric EVM IDs publicly | |

| Option | Description | Selected |
|--------|-------------|----------|
| Functions on a string type | `type IBAN string`, `NormalizeIBAN`, `Short()`, `Valid()` | ✓ |
| Plain string functions | No named type | |

| Option | Description | Selected |
|--------|-------------|----------|
| None; use the http.Client | Callers wrap their own transport | ✓ |
| Optional `*slog.Logger` | `WithLogger(l)` with redacted debug logs | |

**User's choice:** All recommended options.

---

## Claude's Discretion

- Default HTTP timeout and User-Agent format
- File layout within the root package
- `RetryAfter` parsing and how much non-JSON error body to keep
- Internal token-source wiring (within the oauth2 trap constraints)

## Deferred Ideas

- Optional slog/debug hook (rejected for v1)
- Opt-in retry transport (already v2: RTRY-01)
- Cross-process refresh coordination (out of SDK scope)
