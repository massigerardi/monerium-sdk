package webhook

import (
	"context"
	"net/http"
	"testing"
)

// cancelStore is a recordingStore whose Mark fails with ctx.Err() when its
// context is done, and keeps that error in markContextErr.
type cancelStore struct {
	*recordingStore
	markContextErr error
}

func (s *cancelStore) Mark(ctx context.Context, id string) error {
	s.markContextErr = ctx.Err()
	if s.markContextErr != nil {
		s.record(ctx, "Mark "+id)
		return s.markContextErr
	}
	return s.recordingStore.Mark(ctx, id)
}

func TestDedupMarkAfterClientGone(t *testing.T) {
	store := &cancelStore{recordingStore: newRecordingStore()}
	handler := &handleRecorder{}
	ctx, cancel := context.WithCancel(context.WithValue(t.Context(), contextKey{}, "request value"))
	defer cancel()
	handle := func(ctx context.Context, event *Event) error {
		cancel()
		return handler.handle(ctx, event)
	}
	request := orderRequest(t).WithContext(ctx)
	assertStatus(t, serveDedup(t, handle, request, WithDedupStore(store)), http.StatusOK)
	assertCalls(t, store.recordingStore, "Seen "+eventID, "Mark "+eventID)
	if store.markContextErr != nil {
		t.Errorf("Mark context error = %v, want a live context", store.markContextErr)
	}
	if got := store.contextValues[1]; got != "request value" {
		t.Errorf("Mark context value = %v, want %q", got, "request value")
	}
	assertStatus(t, serveDedup(t, handle, orderRequest(t), WithDedupStore(store)), http.StatusOK)
	assertHandled(t, handler, 1)
}
