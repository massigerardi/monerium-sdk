package webhook

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/massigerardi/monerium-sdk"
)

// subscriptionCreatedBody is the body of a subscription.created delivery.
const subscriptionCreatedBody = `{"type":"subscription.created","timestamp":"` + eventTimestamp + `"}`

// writeRecorder is a ResponseRecorder that notes whether anything has been
// written to it.
type writeRecorder struct {
	*httptest.ResponseRecorder
	written bool
}

func (w *writeRecorder) WriteHeader(code int) {
	w.written = true
	w.ResponseRecorder.WriteHeader(code)
}

func (w *writeRecorder) Write(body []byte) (int, error) {
	w.written = true
	return w.ResponseRecorder.Write(body)
}

// contextKey keys the request-context test value.
type contextKey struct{}

func TestHandlerSubscriptionCreated(t *testing.T) {
	body := []byte(subscriptionCreatedBody)
	tests := map[string]struct {
		signature string
		want      int
	}{
		"signed":          {signature: validSignature(t, body), want: http.StatusOK},
		"wrong signature": {signature: validSignature(t, []byte("other body")), want: http.StatusUnauthorized},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			handle := func(context.Context, *Event) error {
				t.Error("handle called for subscription.created")
				return errors.New("handle called")
			}
			recorder := serveDelivery(mustVerifier(t, vectorSecret), handle, deliveryRequest(body, test.signature))
			assertStatus(t, recorder, test.want)
		})
	}
}

func TestHandlerSynchronous(t *testing.T) {
	tests := map[string]struct {
		err  error
		want int
	}{
		"handle returns nil":   {err: nil, want: http.StatusOK},
		"handle returns error": {err: errors.New("try again"), want: http.StatusInternalServerError},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			writer := &writeRecorder{ResponseRecorder: httptest.NewRecorder()}
			calls := 0
			handle := func(context.Context, *Event) error {
				calls++
				if writer.written {
					t.Error("response written before handle returned")
				}
				return test.err
			}
			body := eventBody(monerium.WebhookEventOrderUpdated, orderData)
			Handler(mustVerifier(t, vectorSecret), handle).ServeHTTP(writer, signedRequest(t, body))
			if calls != 1 {
				t.Fatalf("handle called %d times, want 1", calls)
			}
			assertStatus(t, writer.ResponseRecorder, test.want)
		})
	}
}

func TestHandlerRequestContext(t *testing.T) {
	body := eventBody(monerium.WebhookEventOrderUpdated, orderData)
	request := signedRequest(t, body)
	request = request.WithContext(context.WithValue(request.Context(), contextKey{}, "request value"))
	var got any
	handle := func(ctx context.Context, _ *Event) error {
		got = ctx.Value(contextKey{})
		return nil
	}
	recorder := serveDelivery(mustVerifier(t, vectorSecret), handle, request)
	assertStatus(t, recorder, http.StatusOK)
	if got != "request value" {
		t.Errorf("handle context value = %v, want %q", got, "request value")
	}
}

func TestHandlerNilAndZeroVerifier(t *testing.T) {
	tests := map[string]*Verifier{"nil": nil, "zero": {}}
	for name, verifier := range tests {
		t.Run(name, func(t *testing.T) {
			handler := &handleRecorder{}
			body := eventBody(monerium.WebhookEventOrderUpdated, orderData)
			recorder := serveDelivery(verifier, handler.handle, signedRequest(t, body))
			assertStatus(t, recorder, http.StatusUnauthorized)
			assertNotCalled(t, handler)
		})
	}
}

func TestHandlerErrorBodies(t *testing.T) {
	body := eventBody(monerium.WebhookEventOrderUpdated, orderData)
	wrongSignature := validSignature(t, []byte("other body"))
	tests := map[string]struct {
		request *http.Request
		want    int
	}{
		"401 wrong signature": {request: deliveryRequest(body, wrongSignature), want: http.StatusUnauthorized},
		"400 malformed body":  {request: deliveryRequest([]byte(`[]`), validSignature(t, []byte(`[]`))), want: http.StatusBadRequest},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			signature := test.request.Header.Get("webhook-signature")
			recorder := serveDelivery(mustVerifier(t, vectorSecret), (&handleRecorder{}).handle, test.request)
			assertStatus(t, recorder, test.want)
			got := recorder.Body.String()
			if want := http.StatusText(test.want) + "\n"; got != want {
				t.Errorf("body = %q, want %q", got, want)
			}
			for _, leak := range []string{ErrInvalidSignature.Error(), "webhook-signature", signature} {
				if strings.Contains(got, leak) {
					t.Errorf("body = %q, want no %q", got, leak)
				}
			}
		})
	}
}
