// Package webhook receives Monerium webhooks.
//
// Monerium signs every delivery with the "whsec_" secret given to
// monerium.Client.CreateWebhookSubscription, following the Standard Webhooks
// scheme. Build a [Verifier] once from that secret with [NewVerifier], then
// call [Verifier.Verify] for each delivery with the request headers and the
// raw request body bytes, before any JSON decoding:
//
//	verifier, err := webhook.NewVerifier(secret)
//	...
//	body, err := io.ReadAll(r.Body)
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
// an [Event]. Its ID is the webhook-id header, which Monerium reuses when it
// retries a delivery, so use it to dedup deliveries. Switch on [Event.Type]
// and decode the payload with [Event.Order], [Event.Profile] or [Event.IBAN],
// which return the monerium package's models:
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
package webhook
