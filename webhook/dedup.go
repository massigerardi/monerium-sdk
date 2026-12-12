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
// ID can both reach the handle function. A replayed ID is caught only while
// the store keeps it, so keep IDs at least as long as the tolerance window,
// and use [WithTolerance] together with the store for replay protection.
type DedupStore interface {
	// Seen reports whether Mark has recorded id.
	Seen(ctx context.Context, id string) (bool, error)
	// Mark records id as handled.
	Mark(ctx context.Context, id string) error
}

// HandlerOption configures [Handler].
type HandlerOption func(*handlerConfig)

// handlerConfig holds the settings [HandlerOption] values set.
type handlerConfig struct {
	store DedupStore
}

// WithDedupStore makes [Handler] dedup deliveries by webhook-id with store.
// A nil store leaves dedup off, which is the default.
func WithDedupStore(store DedupStore) HandlerOption {
	return func(config *handlerConfig) {
		config.store = store
	}
}

// handleOnce calls handle for event unless store has seen event.ID, marks
// the ID once handle returns nil and returns the status code to answer with.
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
	if err := store.Mark(ctx, event.ID); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}
