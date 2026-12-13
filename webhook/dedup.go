package webhook

import (
	"context"
	"net/http"
)

// DedupStore records the deliveries [Handler] has handled, so a redelivery
// is acknowledged without calling the handle function again. Keys are
// webhook-id values ([Event.ID]). A store must be safe for concurrent use.
// The SDK ships no implementation: persistence is the caller's.
//
// Seen and Mark are separate calls, so two concurrent deliveries of the same
// ID can both reach the handle function, and a failed Mark answers 500, so
// Monerium's retry calls it again. The handle function must therefore still
// be idempotent. A replayed ID is caught only while the store keeps it, so
// keep IDs at least as long as the tolerance window, and use [WithTolerance]
// together with the store for replay protection.
type DedupStore interface {
	// Seen reports whether Mark has recorded id.
	Seen(ctx context.Context, id string) (bool, error)
	// Mark records id as handled. ctx is the request context without its
	// cancellation: it keeps the request's values, and Mark still runs when
	// the client has gone away after the handle function returned nil.
	Mark(ctx context.Context, id string) error
}

// HandlerOption configures [Handler].
type HandlerOption func(*handlerConfig)

// handlerConfig holds the settings [HandlerOption] values set.
type handlerConfig struct {
	store DedupStore
}

// WithDedupStore makes [Handler] dedup deliveries by webhook-id with store.
// It also makes Handler answer 401 to a webhook-timestamp that is not a
// plain integer, even when tolerance is off. A nil store leaves dedup off,
// which is the default.
func WithDedupStore(store DedupStore) HandlerOption {
	return func(config *handlerConfig) {
		config.store = store
	}
}

// plainTimestamp reports whether the webhook-timestamp in header is a plain
// integer. With a dedup store, [Handler] requires one even when tolerance is
// off: the signed content id.timestamp.body is not length-prefixed, so a
// timestamp holding a "." could take the end of a webhook-id that contains
// one, and a replayed delivery would get a new dedup key.
func plainTimestamp(header http.Header) bool {
	_, err := parseUnixSeconds(header.Get("webhook-timestamp"))
	return err == nil
}

// handleOnce calls handle for event unless store has seen event.ID, marks
// the ID once handle returns nil, with ctx's values but not its cancellation,
// and returns the status code to answer with.
func handleOnce(ctx context.Context, store DedupStore, event *Event, handle func(context.Context, *Event) error) int {
	seen, err := store.Seen(ctx, event.ID)
	if err != nil {
		return http.StatusInternalServerError
	}
	if seen {
		return http.StatusOK
	}
	if err := handle(ctx, event); err != nil {
		return http.StatusInternalServerError
	}
	if err := store.Mark(context.WithoutCancel(ctx), event.ID); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}
