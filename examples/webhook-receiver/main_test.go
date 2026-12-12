package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/monerium-sdk"
	"github.com/massigerardi/monerium-sdk/webhook"
)

const orderEvent = `{"type":"order.updated","timestamp":"2024-07-12T12:05:01Z",` +
	`"data":{"id":"96cb9a1c-4058-11ef-b0e6-4a2b9a5e8f10","kind":"redeem","amount":"1.23","state":"processed"}}`

func TestReceiverAcceptsSignedDelivery(t *testing.T) {
	secret := monerium.NewWebhookSecret()
	var out bytes.Buffer
	handler, err := newHandler(secret, &out)
	if err != nil {
		t.Fatalf("newHandler: %v", err)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, signedDelivery(t, secret, orderEvent))

	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !strings.Contains(out.String(), "96cb9a1c-4058-11ef-b0e6-4a2b9a5e8f10") {
		t.Errorf("output does not contain the order ID:\n%s", out.String())
	}
}

func TestReceiverRejectsWrongSignature(t *testing.T) {
	var out bytes.Buffer
	handler, err := newHandler(monerium.NewWebhookSecret(), &out)
	if err != nil {
		t.Fatalf("newHandler: %v", err)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, signedDelivery(t, monerium.NewWebhookSecret(), orderEvent))

	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	if out.Len() != 0 {
		t.Errorf("output = %q, want nothing logged for a rejected delivery", out.String())
	}
}

// signedDelivery returns a POST to webhookPath carrying body, signed with
// secret at the current time.
func signedDelivery(t *testing.T, secret, body string) *http.Request {
	t.Helper()
	id := "msg_2b4Yy9sT0bLzX8kZr1PqRwNm"
	now := time.Now()
	signature, err := webhook.Sign(secret, id, now, []byte(body))
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, webhookPath, strings.NewReader(body))
	request.Header.Set("webhook-id", id)
	request.Header.Set("webhook-timestamp", strconv.FormatInt(now.Unix(), 10))
	request.Header.Set("webhook-signature", signature)
	return request
}
