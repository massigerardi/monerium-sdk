package webhook

import (
	"context"
	"io"
	"net/http"

	"github.com/massigerardi/monerium-sdk"
)

// MaxBodyBytes is the largest request body, in bytes, that [Handler]
// accepts.
const MaxBodyBytes = 1 << 20

// subscriptionCreated is the event Monerium sends to the URL while
// monerium.Client.CreateWebhookSubscription runs. The subscription is created
// only if that delivery gets a 200.
const subscriptionCreated monerium.WebhookEventType = "subscription.created"

// Handler returns an [http.Handler] that receives Monerium webhook
// deliveries. It reads at most [MaxBodyBytes] (1 MiB) of the request body,
// checks it with verifier and parses it with [Parse], then calls handle with
// the [Event]. It answers:
//
//   - 400 when the body is over MaxBodyBytes or cannot be read;
//   - 401 when [Verifier.Verify] fails, which a nil verifier always does;
//   - 401 with a dedup store when webhook-timestamp is not a plain integer;
//   - 400 when [Parse] fails;
//   - 200 for subscription.created, without calling handle, so subscriptions
//     can be created;
//   - 500 when the dedup store's Seen fails, without calling handle;
//   - 200 for an ID the dedup store has seen, without calling handle;
//   - 500 when handle returns an error;
//   - 500 when the dedup store's Mark fails;
//   - 200 when handle returns nil.
//
// Error responses carry only the status text. handle runs synchronously,
// with the request context, and the response is written only after it
// returns, so a 500 makes Monerium retry the delivery with the same
// webhook-id. handle must not be nil.
//
// Dedup is off by default. With [WithDedupStore], the handler requires a
// plain-integer webhook-timestamp even when tolerance is off, asks the store
// whether it has seen [Event.ID] before calling handle, answers 200 without
// calling handle for a seen ID, and marks the ID only after handle returns
// nil. handle must still be idempotent: concurrent deliveries of one ID, or a
// failed Mark, can call it twice for the same webhook-id. To reject stale
// deliveries, build verifier with [WithTolerance].
func Handler(verifier *Verifier, handle func(context.Context, *Event) error, opts ...HandlerOption) http.Handler {
	var config handlerConfig
	for _, opt := range opts {
		opt(&config)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		respond(w, deliver(w, r, verifier, handle, config.store))
	})
}

// deliver reads, verifies and parses the delivery in r, passes it to handle,
// deduped by store when it is not nil, and returns the status code to answer
// with.
func deliver(w http.ResponseWriter, r *http.Request, verifier *Verifier, handle func(context.Context, *Event) error, store DedupStore) int {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
	if err != nil {
		return http.StatusBadRequest
	}
	if err := verifier.Verify(r.Header, body); err != nil {
		return http.StatusUnauthorized
	}
	if store != nil && !plainTimestamp(r.Header) {
		return http.StatusUnauthorized
	}
	event, err := Parse(r.Header, body)
	if err != nil {
		return http.StatusBadRequest
	}
	if event.Type == subscriptionCreated {
		return http.StatusOK
	}
	if store != nil {
		return handleOnce(r.Context(), store, event, handle)
	}
	if err := handle(r.Context(), event); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

// respond writes code with an empty body for 200, and with only its status
// text otherwise.
func respond(w http.ResponseWriter, code int) {
	if code == http.StatusOK {
		w.WriteHeader(code)
		return
	}
	http.Error(w, http.StatusText(code), code)
}
