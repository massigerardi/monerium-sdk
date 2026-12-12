package webhook

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/massigerardi/monerium-sdk"
)

// otherEventID is a second webhook-id for dedup tests.
const otherEventID = "msg_2b4Yy9sT0bLzX8kZr1PqRwNn"

// recordingStore is an in-memory DedupStore that records its calls, the
// request-context value each call saw, and returns seenErr or markErr.
type recordingStore struct {
	mu            sync.Mutex
	marked        map[string]bool
	calls         []string
	contextValues []any
	seenErr       error
	markErr       error
}

func newRecordingStore() *recordingStore {
	return &recordingStore{marked: map[string]bool{}}
}

func (s *recordingStore) Seen(ctx context.Context, id string) (bool, error) {
	s.record(ctx, "Seen "+id)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.seenErr != nil {
		return false, s.seenErr
	}
	return s.marked[id], nil
}

func (s *recordingStore) Mark(ctx context.Context, id string) error {
	s.record(ctx, "Mark "+id)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.markErr != nil {
		return s.markErr
	}
	s.marked[id] = true
	return nil
}

// record notes call and the request-context value of ctx.
func (s *recordingStore) record(ctx context.Context, call string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, call)
	s.contextValues = append(s.contextValues, ctx.Value(contextKey{}))
}

// assertCalls checks the calls store recorded, in order.
func assertCalls(t *testing.T, store *recordingStore, want ...string) {
	t.Helper()
	store.mu.Lock()
	defer store.mu.Unlock()
	if !slices.Equal(store.calls, want) {
		t.Errorf("store calls = %q, want %q", store.calls, want)
	}
}

// assertHandled checks that handle received calls events.
func assertHandled(t *testing.T, handler *handleRecorder, calls int) {
	t.Helper()
	if len(handler.events) != calls {
		t.Errorf("handle called %d times, want %d", len(handler.events), calls)
	}
}

// serveDedup runs a Handler for vectorSecret and handle with opts on
// request.
func serveDedup(t *testing.T, handle func(context.Context, *Event) error, request *http.Request, opts ...HandlerOption) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	Handler(mustVerifier(t, vectorSecret), handle, opts...).ServeHTTP(recorder, request)
	return recorder
}

// orderRequest returns a correctly signed order.updated delivery.
func orderRequest(t *testing.T) *http.Request {
	t.Helper()
	return signedRequest(t, eventBody(monerium.WebhookEventOrderUpdated, orderData))
}

func TestDedupFirstDelivery(t *testing.T) {
	store := newRecordingStore()
	handler := &handleRecorder{}
	handle := func(ctx context.Context, event *Event) error {
		store.record(ctx, "handle "+event.ID)
		return handler.handle(ctx, event)
	}
	recorder := serveDedup(t, handle, orderRequest(t), WithDedupStore(store))
	assertStatus(t, recorder, http.StatusOK)
	assertHandled(t, handler, 1)
	assertCalls(t, store, "Seen "+eventID, "handle "+eventID, "Mark "+eventID)
}

func TestDedupRedelivery(t *testing.T) {
	store := newRecordingStore()
	handler := &handleRecorder{}
	for range 2 {
		assertStatus(t, serveDedup(t, handler.handle, orderRequest(t), WithDedupStore(store)), http.StatusOK)
	}
	assertHandled(t, handler, 1)
	assertCalls(t, store, "Seen "+eventID, "Mark "+eventID, "Seen "+eventID)
}

func TestDedupDifferentID(t *testing.T) {
	store := newRecordingStore()
	handler := &handleRecorder{}
	body := eventBody(monerium.WebhookEventOrderUpdated, orderData)
	for _, id := range []string{eventID, otherEventID} {
		request := signedDelivery(t, id, handlerTimestamp, body)
		assertStatus(t, serveDedup(t, handler.handle, request, WithDedupStore(store)), http.StatusOK)
	}
	assertHandled(t, handler, 2)
	assertCalls(t, store, "Seen "+eventID, "Mark "+eventID, "Seen "+otherEventID, "Mark "+otherEventID)
}

func TestDedupHandleError(t *testing.T) {
	store := newRecordingStore()
	handler := &handleRecorder{err: errors.New("try again")}
	assertStatus(t, serveDedup(t, handler.handle, orderRequest(t), WithDedupStore(store)), http.StatusInternalServerError)
	assertCalls(t, store, "Seen "+eventID)
	handler.err = nil
	assertStatus(t, serveDedup(t, handler.handle, orderRequest(t), WithDedupStore(store)), http.StatusOK)
	assertHandled(t, handler, 2)
	assertCalls(t, store, "Seen "+eventID, "Seen "+eventID, "Mark "+eventID)
}

func TestDedupSeenError(t *testing.T) {
	store := newRecordingStore()
	store.seenErr = errors.New("store unavailable")
	handler := &handleRecorder{}
	assertStatus(t, serveDedup(t, handler.handle, orderRequest(t), WithDedupStore(store)), http.StatusInternalServerError)
	assertNotCalled(t, handler)
	assertCalls(t, store, "Seen "+eventID)
}

func TestDedupMarkError(t *testing.T) {
	store := newRecordingStore()
	store.markErr = errors.New("store unavailable")
	handler := &handleRecorder{}
	assertStatus(t, serveDedup(t, handler.handle, orderRequest(t), WithDedupStore(store)), http.StatusInternalServerError)
	assertHandled(t, handler, 1)
	assertCalls(t, store, "Seen "+eventID, "Mark "+eventID)
}

func TestDedupUnverified(t *testing.T) {
	body := eventBody(monerium.WebhookEventOrderUpdated, orderData)
	tests := map[string]struct {
		request func(t *testing.T) *http.Request
		want    int
	}{
		"bad signature": {
			request: func(t *testing.T) *http.Request {
				return deliveryRequest(body, validSignature(t, []byte("other body")))
			},
			want: http.StatusUnauthorized,
		},
		"malformed envelope": {
			request: func(t *testing.T) *http.Request { return signedRequest(t, []byte(`[]`)) },
			want:    http.StatusBadRequest,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			store := newRecordingStore()
			handler := &handleRecorder{}
			assertStatus(t, serveDedup(t, handler.handle, test.request(t), WithDedupStore(store)), test.want)
			assertNotCalled(t, handler)
			assertCalls(t, store)
		})
	}
}

func TestDedupSubscriptionCreated(t *testing.T) {
	store := newRecordingStore()
	handler := &handleRecorder{}
	request := signedRequest(t, []byte(subscriptionCreatedBody))
	assertStatus(t, serveDedup(t, handler.handle, request, WithDedupStore(store)), http.StatusOK)
	assertNotCalled(t, handler)
	assertCalls(t, store)
}

func TestDedupOffByDefault(t *testing.T) {
	tests := map[string][]HandlerOption{
		"no option": nil,
		"nil store": {WithDedupStore(nil)},
	}
	for name, opts := range tests {
		t.Run(name, func(t *testing.T) {
			handler := &handleRecorder{}
			for range 2 {
				assertStatus(t, serveDedup(t, handler.handle, orderRequest(t), opts...), http.StatusOK)
			}
			assertHandled(t, handler, 2)
		})
	}
}

func TestDedupRequestContext(t *testing.T) {
	store := newRecordingStore()
	request := orderRequest(t)
	request = request.WithContext(context.WithValue(request.Context(), contextKey{}, "request value"))
	assertStatus(t, serveDedup(t, (&handleRecorder{}).handle, request, WithDedupStore(store)), http.StatusOK)
	assertCalls(t, store, "Seen "+eventID, "Mark "+eventID)
	for i, value := range store.contextValues {
		if value != "request value" {
			t.Errorf("store call %d context value = %v, want %q", i, value, "request value")
		}
	}
}

func TestDedupErrorBodies(t *testing.T) {
	storeErr := errors.New("store unavailable: connection refused")
	tests := map[string]func(*recordingStore){
		"Seen error": func(store *recordingStore) { store.seenErr = storeErr },
		"Mark error": func(store *recordingStore) { store.markErr = storeErr },
	}
	for name, setError := range tests {
		t.Run(name, func(t *testing.T) {
			store := newRecordingStore()
			setError(store)
			recorder := serveDedup(t, (&handleRecorder{}).handle, orderRequest(t), WithDedupStore(store))
			assertStatus(t, recorder, http.StatusInternalServerError)
			if got, want := recorder.Body.String(), http.StatusText(http.StatusInternalServerError)+"\n"; got != want {
				t.Errorf("body = %q, want %q", got, want)
			}
		})
	}
}
