package webhook

import (
	"net/http"
	"testing"

	"github.com/massigerardi/monerium-sdk"
)

func TestDedupTimestampShiftedDot(t *testing.T) {
	body := eventBody(monerium.WebhookEventOrderUpdated, orderData)
	shifted := func(t *testing.T) *http.Request {
		request := signedDelivery(t, "msg_1.2", handlerTimestamp, body)
		request.Header.Set("webhook-id", "msg_1")
		request.Header.Set("webhook-timestamp", "2."+handlerTimestamp)
		return request
	}
	withoutStore := &handleRecorder{}
	assertStatus(t, serveDedup(t, withoutStore.handle, shifted(t)), http.StatusOK)
	assertHandled(t, withoutStore, 1)

	store := newRecordingStore()
	handler := &handleRecorder{}
	assertStatus(t, serveDedup(t, handler.handle, shifted(t), WithDedupStore(store)), http.StatusUnauthorized)
	assertNotCalled(t, handler)
	assertCalls(t, store)
}

func TestDedupTimestampNotInteger(t *testing.T) {
	body := eventBody(monerium.WebhookEventOrderUpdated, orderData)
	timestamps := map[string]string{
		"leading plus":    "+" + handlerTimestamp,
		"negative":        "-1",
		"leading space":   " " + handlerTimestamp,
		"trailing space":  handlerTimestamp + " ",
		"decimal point":   handlerTimestamp + ".0",
		"exponent":        "1.7e9",
		"letters":         "abc",
		"overflows int64": "99999999999999999999",
	}
	for name, timestamp := range timestamps {
		t.Run(name, func(t *testing.T) {
			store := newRecordingStore()
			handler := &handleRecorder{}
			request := signedDelivery(t, eventID, timestamp, body)
			assertStatus(t, serveDedup(t, handler.handle, request, WithDedupStore(store)), http.StatusUnauthorized)
			assertNotCalled(t, handler)
			assertCalls(t, store)
		})
	}
}
