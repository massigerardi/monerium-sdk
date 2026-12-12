package webhook

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/massigerardi/monerium-sdk"
)

// handlerTimestamp is the webhook-timestamp header of the handler test
// deliveries.
const handlerTimestamp = "1700000000"

// handleRecorder is a handle function that records the events it receives
// and returns err.
type handleRecorder struct {
	events []*Event
	err    error
}

func (h *handleRecorder) handle(_ context.Context, event *Event) error {
	h.events = append(h.events, event)
	return h.err
}

// validSignature returns the "v1," signature of body under vectorSecret,
// eventID and handlerTimestamp.
func validSignature(t *testing.T, body []byte) string {
	t.Helper()
	return "v1," + testSignature(t, vectorSecret, eventID, handlerTimestamp, string(body))
}

// deliveryRequest returns a POST request carrying body and the signing
// headers with signature.
func deliveryRequest(body []byte, signature string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, "/monerium/webhooks", bytes.NewReader(body))
	maps.Copy(request.Header, signingHeader(eventID, handlerTimestamp, signature))
	return request
}

// signedRequest returns a POST request carrying body, correctly signed.
func signedRequest(t *testing.T, body []byte) *http.Request {
	t.Helper()
	return deliveryRequest(body, validSignature(t, body))
}

// serveDelivery runs a Handler for verifier and handle on request.
func serveDelivery(verifier *Verifier, handle func(context.Context, *Event) error, request *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	Handler(verifier, handle).ServeHTTP(recorder, request)
	return recorder
}

// assertStatus checks the recorded status code.
func assertStatus(t *testing.T, recorder *httptest.ResponseRecorder, want int) {
	t.Helper()
	if recorder.Code != want {
		t.Errorf("status = %d, want %d (body %q)", recorder.Code, want, recorder.Body.String())
	}
}

// assertNotCalled checks that handle received no event.
func assertNotCalled(t *testing.T, handler *handleRecorder) {
	t.Helper()
	if len(handler.events) != 0 {
		t.Errorf("handle called %d times, want 0", len(handler.events))
	}
}

// paddedBody returns an order.updated body of exactly size bytes, padding
// the memo in data.
func paddedBody(t *testing.T, size int) []byte {
	t.Helper()
	empty := eventBody(monerium.WebhookEventOrderUpdated, `{"memo":""}`)
	if size < len(empty) {
		t.Fatalf("size %d is below the envelope size %d", size, len(empty))
	}
	padding := strings.Repeat("x", size-len(empty))
	return eventBody(monerium.WebhookEventOrderUpdated, `{"memo":"`+padding+`"}`)
}

func TestHandlerSuccess(t *testing.T) {
	handler := &handleRecorder{}
	body := eventBody(monerium.WebhookEventOrderUpdated, orderData)
	recorder := serveDelivery(mustVerifier(t, vectorSecret), handler.handle, signedRequest(t, body))
	assertStatus(t, recorder, http.StatusOK)
	if recorder.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", recorder.Body.String())
	}
	if len(handler.events) != 1 {
		t.Fatalf("handle called %d times, want 1", len(handler.events))
	}
	event := handler.events[0]
	if event.ID != eventID || event.Type != monerium.WebhookEventOrderUpdated {
		t.Errorf("event = {ID:%q Type:%q}, want {ID:%q Type:%q}",
			event.ID, event.Type, eventID, monerium.WebhookEventOrderUpdated)
	}
}

func TestHandlerHandleError(t *testing.T) {
	handler := &handleRecorder{err: errors.New("database unavailable")}
	body := eventBody(monerium.WebhookEventOrderUpdated, orderData)
	recorder := serveDelivery(mustVerifier(t, vectorSecret), handler.handle, signedRequest(t, body))
	assertStatus(t, recorder, http.StatusInternalServerError)
	if strings.Contains(recorder.Body.String(), "database unavailable") {
		t.Errorf("body = %q, want no handle error text", recorder.Body.String())
	}
	if len(handler.events) != 1 {
		t.Errorf("handle called %d times, want 1", len(handler.events))
	}
}

func TestHandlerBadSignature(t *testing.T) {
	body := eventBody(monerium.WebhookEventOrderUpdated, orderData)
	tests := map[string]func(t *testing.T) *http.Request{
		"wrong signature": func(t *testing.T) *http.Request {
			return deliveryRequest(body, validSignature(t, []byte("other body")))
		},
		"missing signature header": func(t *testing.T) *http.Request {
			request := signedRequest(t, body)
			request.Header.Del("webhook-signature")
			return request
		},
		"body changed after signing": func(t *testing.T) *http.Request {
			changed := bytes.Replace(body, []byte(`"1.23"`), []byte(`"9.23"`), 1)
			return deliveryRequest(changed, validSignature(t, body))
		},
	}
	for name, request := range tests {
		t.Run(name, func(t *testing.T) {
			handler := &handleRecorder{}
			recorder := serveDelivery(mustVerifier(t, vectorSecret), handler.handle, request(t))
			assertStatus(t, recorder, http.StatusUnauthorized)
			assertNotCalled(t, handler)
		})
	}
}

func TestHandlerVerifyBeforeParse(t *testing.T) {
	body := []byte("not json")
	tests := map[string]struct {
		signature string
		want      int
	}{
		"wrong signature":  {signature: validSignature(t, []byte("other body")), want: http.StatusUnauthorized},
		"correctly signed": {signature: validSignature(t, body), want: http.StatusBadRequest},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			handler := &handleRecorder{}
			recorder := serveDelivery(mustVerifier(t, vectorSecret), handler.handle, deliveryRequest(body, test.signature))
			assertStatus(t, recorder, test.want)
			assertNotCalled(t, handler)
		})
	}
}

func TestHandlerMalformedEnvelope(t *testing.T) {
	for _, body := range []string{`[]`, `{}`, `{"type":""}`} {
		t.Run(body, func(t *testing.T) {
			handler := &handleRecorder{}
			recorder := serveDelivery(mustVerifier(t, vectorSecret), handler.handle, signedRequest(t, []byte(body)))
			assertStatus(t, recorder, http.StatusBadRequest)
			assertNotCalled(t, handler)
		})
	}
}

func TestHandlerBodyLimit(t *testing.T) {
	tests := map[string]struct {
		size  int
		want  int
		calls int
	}{
		"exactly MaxBodyBytes": {size: MaxBodyBytes, want: http.StatusOK, calls: 1},
		"over MaxBodyBytes":    {size: MaxBodyBytes + 1, want: http.StatusBadRequest, calls: 0},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			body := paddedBody(t, test.size)
			if len(body) != test.size {
				t.Fatalf("body is %d bytes, want %d", len(body), test.size)
			}
			handler := &handleRecorder{}
			recorder := serveDelivery(mustVerifier(t, vectorSecret), handler.handle, signedRequest(t, body))
			assertStatus(t, recorder, test.want)
			if len(handler.events) != test.calls {
				t.Errorf("handle called %d times, want %d", len(handler.events), test.calls)
			}
		})
	}
}
