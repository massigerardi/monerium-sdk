// Package webhook receives Monerium webhooks.
//
// Monerium signs every delivery with the "whsec_" secret given to
// monerium.Client.CreateWebhookSubscription, following the Standard Webhooks
// scheme. Build a [Verifier] once from that secret with [NewVerifier].
//
// [Handler] is the drop-in way to receive deliveries: mount it at the
// subscription URL with the verifier and a function that gets each [Event].
// It reads at most [MaxBodyBytes] of the body and answers 400 for a body it
// cannot read or parse, 401 for a bad signature, 500 when the function
// returns an error and 200 when it returns nil. It acknowledges
// subscription.created with 200 without calling the function, so Monerium
// can create the subscription.
//
//	mux.Handle("/monerium/webhooks", webhook.Handler(verifier, handle))
//
// Replay protection has two parts, both off by default. With
// [WithDedupStore], Handler acknowledges a webhook-id the [DedupStore] has
// seen with 200 without calling the function, marks an ID only after the
// function returns nil, and answers 401 to a webhook-timestamp that is not a
// plain integer. The function must still be idempotent: concurrent deliveries
// of one ID, or a failed Mark, can call it twice. With [WithTolerance],
// [Verifier.Verify] (and so Handler) rejects a webhook-timestamp that is not
// a plain integer or lies outside the window. Replay protection needs both,
// because dedup works only while the store keeps the ID. Tolerance is off by
// default because it is unconfirmed whether Monerium's retries carry a fresh
// timestamp or the original one, and a window shorter than the retry
// schedule would reject retries.
//
// To handle requests yourself, call [Verifier.Verify] for each delivery with
// the request headers and the raw request body bytes, before any JSON
// decoding, and read the body with a bounded reader:
//
//	verifier, err := webhook.NewVerifier(secret)
//	...
//	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, webhook.MaxBodyBytes))
//	...
//	if err := verifier.Verify(r.Header, body); err != nil {
//		// Reject the delivery.
//	}
//
// The signed content is the exact bytes
//
//	<webhook-id>.<webhook-timestamp>.<body>
//
// from the webhook-id and webhook-timestamp headers and the body, and the
// signature is the base64 HMAC-SHA256 of it. The webhook-signature header may
// carry several space-separated "v1,<signature>" entries, for example while a
// secret is rotated; a delivery is authentic when any one of them matches.
// Signatures are compared in constant time.
//
// Once Verify succeeds, call [Parse] with the same header and raw body to get
// an [Event]: Verify must run before Parse, on the same bytes. Its ID is the
// webhook-id header, which Monerium reuses when it retries a delivery, so it
// is the key to dedup on, as [WithDedupStore] does in Handler. Switch on [Event.Type] and decode the payload with
// [Event.Order], [Event.Profile] or [Event.IBAN], which return the monerium
// package's models:
//
//	event, err := webhook.Parse(r.Header, body)
//	...
//	switch event.Type {
//	case monerium.WebhookEventOrderCreated, monerium.WebhookEventOrderUpdated:
//		order, err := event.Order()
//		...
//	default:
//		// Read event.Data directly, or ignore the event.
//	}
//
// An event type the SDK does not know is not an error: Parse returns it as an
// Event with that Type and the raw [Event.Data], so keep a default branch.
//
// Tests can build signed deliveries with [Sign]: it returns the
// webhook-signature header value for a secret, webhook-id, timestamp and
// body, which a [Verifier] or [Handler] built from the same secret accepts.
package webhook
