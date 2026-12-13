// Package monerium is a Go client for the Monerium v2 API.
//
// Create a client with [NewClient]. The environment is a required argument
// and has no default, so a client never talks to production by accident:
//
//	client, err := monerium.NewClient(monerium.Sandbox)
//
// Use [Sandbox] for https://api.monerium.dev and [Production] for
// https://api.monerium.app. Any other absolute base URL is accepted as a
// custom environment, for example a proxy or an [net/http/httptest] server
// in tests. A custom base URL must use https; plain http is only accepted
// for loopback hosts (localhost, 127.0.0.1, ::1). Trailing slashes are
// trimmed and a path prefix is kept. To test code that uses the client,
// point it at a fake API from package
// [github.com/massigerardi/monerium-sdk/moneriumtest], which serves the
// Monerium-shaped responses you register.
//
// The OAuth token URL is always derived from the environment as
// base URL + "/auth/token" and cannot be configured on its own, so
// credentials are only ever sent to the environment's host.
//
// By default a client sends requests through its own *http.Client with a
// 30-second timeout, never one shared with other clients. Pass [WithHTTPClient]
// to use your own client for proxies, custom timeouts or instrumentation; the
// SDK keeps a shallow copy, uses its Transport, Timeout, Jar and
// CheckRedirect as given, and never modifies your client. Requests carry the
// User-Agent monerium-sdk-go/<version>; [WithUserAgent] appends your own
// product token after it.
//
// To authenticate as a partner, pass your OAuth2 client credentials with
// [WithCredentials]. The client fetches an access token from the
// environment's /auth/token on the first request, caches it, fetches a new
// one when it expires and sends it as a bearer token on every request. Token
// requests go through the client's *http.Client, so its Timeout bounds them,
// but not through the per-call context, because the cached token outlives
// any single call. A failed token request returns an [*APIError] for the
// /auth/token response. Once credentials or a custom token source are set,
// redirects to another scheme or host are refused, so neither the token nor
// the credentials leave the environment's host. A client caches its token,
// so create one Client and reuse it rather than creating one per request.
//
// To use tokens you obtain elsewhere instead of the built-in flows, pass your
// own [oauth2.TokenSource] with [WithTokenSource]. The client reuses each
// token until it expires and sends it as a bearer token on every request;
// redirects to another host are refused. WithTokenSource cannot be combined
// with [WithCredentials].
//
// To let a user authorize your app with Monerium's authorization-code flow,
// also set RedirectURL in [Credentials] to the redirect URI registered with
// Monerium. [Client.AuthCodeURL] then returns an [AuthCodeRequest]: a URL on
// the environment's /auth with PKCE (S256), plus a fresh State and Verifier
// on every call. Store State and Verifier server-side, for example in the
// user's session, and redirect the user to the URL. On the callback, compare
// its state parameter with State yourself before using the code; Verifier is
// needed to exchange it. Linking a wallet during consent is optional: set
// Address, Chain and Signature in [AuthCodeOptions], where Signature is your
// signature of [LinkAddressMessage]. The SDK never signs anything.
// AuthCodeURL does no network I/O.
//
// After checking state, call [Client.Exchange] with the callback's code and
// the stored Verifier: Exchange(ctx, code, Verifier). It returns an
// [*oauth2.Token] with the user's access and refresh token for you to store.
// The token is a secret, so never log it. A failed exchange returns an
// [*APIError] for /auth/token with the code and verifier replaced by
// [REDACTED].
//
// To call the API on the user's behalf, pass the stored token to
// [Client.ForUser] with a [RefreshFunc]. The returned client sends the
// user's access token and refreshes it on its own once it expires. Each
// refreshed token is handed to the RefreshFunc for you to store before the
// request continues; if the RefreshFunc returns an error, the call fails
// with it. When the refresh token is missing or Monerium rejects it, calls
// return an error matching [ErrReauthorizationRequired], and the user has to
// authorize your app again. Create one user client per user and reuse it, so
// concurrent calls share one refresh.
//
// [Client.AuthContext] returns who the client is authenticated as, a partner
// or a user, its default profile and the profiles it can access. It works
// for every kind of client and is a cheap check that credentials work.
//
// [Client.ListProfiles] lists the profiles the client can access, optionally
// filtered by state and kind with [ListProfilesOptions]. [Client.GetProfile]
// returns one [Profile]; its Kind says whether it is personal or corporate.
// [Client.CreateProfile] lets a whitelabel partner create a personal or
// corporate profile, optionally with its own UUID, and returns the new
// [Profile]. A repeat with the same ID returns an [*APIError] with status 409
// and is never retried.
//
// Partners close a profile with [Client.CloseProfile], giving the reason
// code in a [CloseProfileRequest]. Monerium closes the profile and its IBANs
// asynchronously. A profile that is already closed, or has pending orders,
// returns an [*APIError] with status 409.
//
// Whitelabel partners onboard a profile in up to four calls. The preferred
// path is [Client.ShareProfileKYC], which shares a Sumsub applicant token so
// Monerium fills the profile's details and verifications from Sumsub.
// [Client.UpdateProfileForm] submits the onboarding form every profile needs,
// with typed codes such as [OccupationEmployed]. [Client.UpdateProfileDetails]
// is for the KYC-reliance model only and sends the details as raw JSON in an
// [UpdateProfileDetailsRequest]. [Client.UpdateProfileVerifications] submits
// the documents of the verifications, such as source of funds. Monerium
// accepts all four asynchronously (202 Accepted) and reports progress through
// the profile.updated webhook; read the current verifications with
// [Client.GetProfile].
//
// [Client.ListCountries] returns the countries Monerium supports with their
// nationality and residency risk categories ([CountryRisk]). It is a public
// endpoint, so it also works on a client created without credentials.
//
// [Client.UploadFile] uploads an onboarding document, a PDF or JPEG of at
// most 5 MB with a file name of at most 100 characters, from an [io.Reader].
// Monerium enforces these limits. The returned [File]'s ID is what
// onboarding verifications and orders reference.
//
// [Client.LinkAddress] links a wallet address with your signature of
// [LinkAddressMessage]; the SDK never signs. Its [LinkAddressResult]'s
// Pending tells a linked address (201) from one Monerium is still verifying
// on-chain (202), for example a Safe signing with a signature of "0x".
// [Client.ListAddresses] lists linked addresses, optionally filtered by
// profile and chain with [ListAddressesOptions], and [Client.GetAddress] gets
// one; both return [Address] values with the chains each address is linked on.
// [Client.GetBalances] returns an address's balances on a chain, optionally
// for specific currencies (Monerium defaults to eur), as [Amount] strings.
// [Client.ListTokens] returns the supported [Token]s, each with its currency,
// ticker, symbol, chain, contract address and decimals. Never hard-code token
// contract addresses; read them from ListTokens.
// [Client.ListPendingSignatures] lists the Safe/multisig signature requests
// still waiting for a signature, such as a link or order that came back 202,
// optionally filtered with [ListPendingSignaturesOptions], and returns them
// with Monerium's total count in [PendingSignatures].
//
// [Client.RequestIBAN] requests an EUR IBAN for a linked address on a chain.
// Its [IBANRequestResult]'s Outcome tells created, pending (202, finished
// through the iban.updated webhook) and not modified (304, or the sandbox's
// 400 "IBAN already requested or provisioned": the profile already has an
// IBAN) apart; both are a result, not an error. The 400 is recognised by
// Monerium's message text.
// [Client.ListIBANs] lists IBANs, optionally filtered by profile and chain
// with [ListIBANsOptions], and [Client.GetIBAN] gets one; both return
// [IBANDetails] values with the address and chain each IBAN routes incoming
// EUR to and its state. [Client.MoveIBAN] moves an IBAN to another address or
// chain with a [MoveIBANRequest], so incoming EUR is routed there.
//
// A [RedeemOrder] is one value that gives both the message to sign
// ([RedeemOrder.Message]) and the POST /orders body ([RedeemOrder.Request]),
// so the message sent always describes the order's own fields. Its time is
// injected through At and never read from the clock, the currency is
// uppercased in the message, and the IBAN is normalized. The SDK never
// signs: sign the message with your own wallet and pass the signature to
// Request. A [CrossChainOrder] works the same way for moving tokens to an
// address on another chain: [CrossChainOrder.Message] gives
// "Send <CUR> <amount> to <address> on <chain> at <time>" and
// [CrossChainOrder.Request] gives the body with a chain counterpart. Its
// addresses and chains are sent exactly as given. [Client.PlaceOrder] sends
// the body and returns a [PlaceOrderResult]. Every order is sent with an ID,
// the caller's or a generated UUIDv4, and the result carries it even when
// PlaceOrder returns an error. A 202 answer is Pending with no order: it
// waits for a Safe/multisig signature. Any 2xx is a placed order and never
// an error: when its body does not decode, is empty or carries an order ID
// other than the one sent, the result's DecodeError is set and Order is nil.
// The POST is never retried, so after a failure look the order up by
// result.ID before placing it again. A 404 from [Client.GetOrder] soon after
// a timeout or transport error is inconclusive, since Monerium may still be
// processing the POST: look again later or wait for the order webhooks. If
// you do place the order again, set the request's ID to result.ID so the
// retry carries the same order ID; never let a fresh ID be generated for it.
// [Client.ListOrders] lists orders, optionally filtered with
// [ListOrdersOptions] by address, transaction hash, profile, memo and state,
// and [Client.GetOrder] gets one by ID. [Client.ListOrderPayments] lists the
// payments Monerium processed for an order, such as the SEPA payout of a
// redeem order and any refund, with their references for reconciliation.
// [IssueOrder] (Beta, needs the application's order.create.issue scope)
// builds an unsigned issue order that mints tokens for a payment the
// application received outside Monerium; Monerium processes it only after
// [Client.AddOrderPayment] adds that payment, which is allowed once per
// order. The builders validate nothing, so validate the amount, address and
// IBAN (with [NormalizeIBAN](s).Valid()) before showing the message to the
// user for signing.
//
// Partners receive events through webhook subscriptions.
// [Client.CreateWebhookSubscription] subscribes a URL to [WebhookEventType]s
// with a secret from [NewWebhookSecret]; store the secret, because Monerium
// never returns it and it is needed to verify deliveries. During the call
// Monerium sends subscription.created to the URL and creates the
// subscription only if that gets a 200, so deploy the receiver first.
// [Client.ListWebhookSubscriptions] lists the subscriptions with their
// [WebhookSubscriptionState]. [Client.UpdateWebhookSubscription] changes a
// subscription's state or event types; its URL and secret cannot change.
// There is no delete: set [WebhookSubscriptionStateInactive] to turn a
// subscription off. Setting [WebhookSubscriptionStateActive] reactivates a
// subscription Monerium deactivated, but missed events are not replayed.
// Deliveries are verified with this module's webhook subpackage: build a
// verifier from the secret with webhook.NewVerifier. Verified deliveries are
// parsed into typed events with webhook.Parse. webhook.Handler verifies,
// parses and acknowledges subscription.created, so it is the receiver to
// deploy before creating a subscription.
//
// Every request the client sends carries this header, which selects version 2
// of the API:
//
//	Accept: application/vnd.monerium.api-v2+json
//
// Every API method takes a [context.Context] as its first argument.
// Cancelling it or passing its deadline aborts the call, and the returned
// error matches [context.Canceled] or [context.DeadlineExceeded] with
// [errors.Is]. The *http.Client timeout (30 seconds by default) still
// applies alongside the context; whichever ends first aborts the call.
//
// A response with a status outside 200-299 returns an [*APIError]. Use
// [errors.As] to read its status code, Monerium's code, status and message,
// the field errors, the Retry-After delay, the request ID and, for responses
// that are not JSON such as an HTML gateway page, an excerpt of the raw body.
// [errors.Is] matches it against [ErrNotFound], [ErrUnauthorized],
// [ErrRateLimited], [ErrValidation] and, for a rejected user token refresh,
// [ErrReauthorizationRequired]. Transport and context failures are
// not *APIErrors; they match [context.Canceled] or [context.DeadlineExceeded]
// as described above. The SDK never retries a request, including POSTs,
// token requests, transport failures and 401 responses, so the caller
// decides whether to wait for RetryAfter and try again.
//
// [Credentials] print and log with the client secret replaced by
// [REDACTED], encoding/json leaves the client secret out, and errors never
// contain the access token or client secret.
// When a failed token response echoes the client secret, it is replaced by
// [REDACTED] in the [*APIError] and in the [*oauth2.RetrieveError] it wraps,
// and that error does not keep the token request. The SDK writes no logs;
// if you log in your own transport, leave out the Authorization header.
//
// Money amounts are [Amount] values: the exact decimal strings Monerium
// sends, never floats. Validate one with [ParseAmount], and do exact
// arithmetic with [Amount.Rat] and [AmountFromRat]. Chains, currencies,
// profile kinds, verification kinds, profile reason codes, auth methods,
// onboarding form codes such as [Occupation] and [Activity], document kinds
// and sides, country risk categories, and profile, section, verification,
// order and IBAN states are open string types such as [Chain] and
// [OrderState], so values Monerium adds later decode without error; keep a
// default branch when you switch on them.
//
// [ChainFromID] maps an EVM chain ID to a [Chain], and
// [Chain.ProductionEquivalent] and [Chain.SandboxEquivalent] map between
// sandbox and production chains. They are only applied when you call them:
// the SDK sends a chain exactly as given and never rewrites it, so a sandbox
// client needs testnet chains such as [ChainSepolia].
//
// Bank account numbers are [IBAN] values. Normalize user-entered IBANs with
// [NormalizeIBAN] before sending them to the API, and check them with
// [IBAN.Valid]. [IBAN.Short] gives the short form, such as "EE12...2602",
// accepted in order signature messages. The SDK never shortens an IBAN on its
// own. It normalizes an IBAN it puts in a URL path, such as
// [Client.GetIBAN]'s and [Client.MoveIBAN]'s, with [NormalizeIBAN], and
// returns IBANs exactly as Monerium sent them.
package monerium
