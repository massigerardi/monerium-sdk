# monerium-sdk

An unofficial Go SDK for the [Monerium](https://monerium.com) v2 API.

```
github.com/massigerardi/monerium-sdk
```

Reference documentation: [pkg.go.dev/github.com/massigerardi/monerium-sdk](https://pkg.go.dev/github.com/massigerardi/monerium-sdk).

## Status

**The SDK is pre-1.0 and not yet tested in production.** Its API may still change.

There is no installable release. Versions `v0.1.0` and `v0.1.1` are retracted and must not be used.

Requires Go 1.26 or later. Dependencies are the standard library plus `golang.org/x/oauth2` only.

## Quick start

Create a sandbox client with your partner credentials and check who it is authenticated as:

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/massigerardi/monerium-sdk"
)

func main() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	authContext, err := client.AuthContext(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("default profile:", authContext.DefaultProfile)
}
```

The environment is a required argument with no default: pass `monerium.Sandbox` for test money or `monerium.Production` for real money.

## What it covers

- **Authentication:** partner `client_credentials` with `WithCredentials`; the authorization-code + PKCE flow with `Client.AuthCodeURL`, `Client.Exchange` and `Client.ForUser`; any `oauth2.TokenSource` with `WithTokenSource`.
- **API resources:** profiles, addresses, IBANs, orders (issue, redeem and cross-chain), balances and tokens.
- **Signature messages:** the SDK builds the messages (such as `LinkAddressMessage` and `RedeemOrder.Message`) and the caller signs them. The SDK never signs.
- **Webhooks:** subscriptions on `Client` (`CreateWebhookSubscription` and friends), plus package [`webhook`](https://pkg.go.dev/github.com/massigerardi/monerium-sdk/webhook) to verify signatures, parse events and serve them with `webhook.Handler`.
- **Errors:** every non-2xx response is a typed `*monerium.APIError`, matchable with `errors.Is` against sentinels such as `monerium.ErrNotFound`.
- **Testing:** package [`moneriumtest`](https://pkg.go.dev/github.com/massigerardi/monerium-sdk/moneriumtest) is a fake Monerium server for testing code that uses the SDK.

See the package documentation and its examples for details.

## Examples

Runnable programs for the main flows are in [`examples/`](examples/): `link-address`, `redeem-order` and `webhook-receiver`. They use the sandbox only. For example:

```sh
MONERIUM_CLIENT_ID=... MONERIUM_CLIENT_SECRET=... go run ./examples/link-address -address 0x...
```

An opt-in test suite that runs the SDK against the Monerium sandbox is described in [`integration/README.md`](integration/README.md).

## Not supported

- Swap endpoints: not yet supported.
- Automatic retries of POST requests: every request is sent exactly once.
- Polling helpers: follow order state through webhooks or `Client.GetOrder`.
- Signing inside the SDK: the caller signs the messages the SDK builds.

## Releasing

Maintainers publish versions by following [`RELEASING.md`](RELEASING.md).

## License

MIT, see [`LICENSE`](LICENSE).
