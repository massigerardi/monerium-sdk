# Sandbox integration tests

This directory is a separate Go module with opt-in tests that run the SDK against the Monerium **sandbox** (`monerium.Sandbox`, `https://api.monerium.dev`). Every client in it is built with `monerium.Sandbox`; it never talks to production. It requires `go-ethereum` to sign messages, which keeps that dependency out of the SDK's own `go.mod`. The root module's `go build`, `go vet` and `go test ./...` never build or run it.

## What it covers

| Test | What it checks |
|------|----------------|
| `TestSignMessage` | The EIP-191 `personal_sign` helper: format, V of 27 or 28, and that the signature recovers the signer's address. Offline, needs no variables. |
| `TestAuthContext` | Partner `client_credentials` auth: `AuthContext` returns a user ID. |
| `TestLinkAddress` | Links a freshly generated address with a go-ethereum signature (`LinkAddress`) and reads it back (`GetAddress`). |
| `TestRequestIBAN` | `RequestIBAN` for the test wallet succeeds as created, pending or not modified. Not modified covers both a 304 and the sandbox's 400 "IBAN already requested or provisioned" answer for a profile that already has an IBAN. |
| `TestRedeemOrder` | Places a signed EUR 1 redeem order (`PlaceOrder` of `RedeemOrder.Request`), checks Monerium echoes the order ID, reads it with `GetOrder`, and places it again with the same ID, which Monerium must either refuse with a 4xx or answer with the same order. It then checks that the order's profile list (`ListOrders` filtered by the profile `GetOrder` returns, not by address, which the sandbox answers with no orders) holds exactly one order with that ID; other orders on the profile do not matter. |
| `TestWebhookDelivery` | Serves `webhook.Handler` locally, subscribes to `order.created` and `order.updated` (`CreateWebhookSubscription`), places a signed EUR 2 redeem order, so its signed message differs from `TestRedeemOrder`'s and Monerium does not refuse it as a "Duplicate order", and waits for a verified delivery about it. The subscription is set to inactive afterwards; the API has no delete. |

The IBAN, redeem and webhook tests first link the test wallet's address on `MONERIUM_CHAIN` if `GetAddress` does not find it.

## Environment variables

Each test skips, naming the missing variables, unless every variable it needs is set. Values are never printed.

| Variable | Needed by | Meaning |
|----------|-----------|---------|
| `MONERIUM_CLIENT_ID` | every sandbox test | Sandbox partner client ID (`client_credentials`). |
| `MONERIUM_CLIENT_SECRET` | every sandbox test | Sandbox partner client secret. |
| `MONERIUM_CHAIN` | link address, IBAN, redeem, webhook | Sandbox chain name, such as `chiado` or `sepolia`. |
| `MONERIUM_PRIVATE_KEY` | IBAN, redeem, webhook | Hex secp256k1 private key of the funded test wallet; a `0x` prefix is optional. It must belong to a wallet used only for testing: its address-linking signature is sent to Monerium and can be reused to link the address on any EVM chain. |
| `MONERIUM_REDEEM_IBAN` | redeem, webhook | Payout IBAN for the redeem orders. |
| `MONERIUM_WEBHOOK_URL` | webhook | Public HTTPS URL that forwards to `MONERIUM_WEBHOOK_LISTEN_ADDR`. Each run appends a random path segment. |
| `MONERIUM_WEBHOOK_LISTEN_ADDR` | webhook | Local address the test's webhook server listens on, such as `127.0.0.1:8080`. |

## Sandbox preconditions

- The sandbox app's default profile is approved. The tests send no profile, so Monerium acts on that profile, and IBANs and orders need it approved. The app must also be allowed to manage webhook subscriptions.
- The wallet of `MONERIUM_PRIVATE_KEY` holds at least about 4 EURe on `MONERIUM_CHAIN`. One full run sends three redeem POSTs: two 1 EUR POSTs in `TestRedeemOrder` (the second reuses the first order's ID and is refused) and one 2 EUR POST in `TestWebhookDelivery`.
- A tunnel (for example ngrok or cloudflared) forwards `MONERIUM_WEBHOOK_URL`, and every path below it, to `MONERIUM_WEBHOOK_LISTEN_ADDR`.

Each run leaves behind one newly linked address (from `TestLinkAddress`) and one inactive webhook subscription.

## Running

To set the variables, copy `.env.sandbox.example` to `.env.sandbox` (gitignored), fill it in, and source the loader. It names any variable left empty and never prints values:

```sh
cp integration/.env.sandbox.example integration/.env.sandbox   # once, then edit it
source integration/sandbox-env.sh
```

Then run:

```sh
cd integration && go test -count=1 -v ./...
```

With no variables set, only `TestSignMessage` runs and the rest skip, so the command also works offline.
