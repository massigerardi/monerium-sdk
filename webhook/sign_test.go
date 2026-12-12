package webhook

import (
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/monerium-sdk"
)

// signTime is the timestamp of the Sign test deliveries.
var signTime = time.Unix(1700000000, 500_000_000)

// mustSign returns Sign's signature for the inputs or fails the test.
func mustSign(t *testing.T, secret, id string, timestamp time.Time, body []byte) string {
	t.Helper()
	signature, err := Sign(secret, id, timestamp, body)
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}
	return signature
}

func TestSignRoundTrip(t *testing.T) {
	secret := monerium.NewWebhookSecret()
	body := []byte(`{"id":"evt_1","type":"order.updated","data":{}}` + "\n")
	signature := mustSign(t, secret, "evt_1", signTime, body)
	header := signingHeader("evt_1", strconv.FormatInt(signTime.Unix(), 10), signature)
	if err := mustVerifier(t, secret).Verify(header, body); err != nil {
		t.Fatalf("Verify() error = %v, want nil", err)
	}
}

func TestSignKnownAnswer(t *testing.T) {
	signature := mustSign(t, vectorSecret, vectorID, time.Unix(1614265330, 0), []byte(vectorBody))
	if signature != vectorSignature {
		t.Errorf("Sign() = %q, want %q", signature, vectorSignature)
	}
	oracle := "v1," + testSignature(t, vectorSecret, vectorID, vectorTimestamp, vectorBody)
	if signature != oracle {
		t.Errorf("Sign() = %q, want the independent signature %q", signature, oracle)
	}
}

func TestSignRejectedWhenChanged(t *testing.T) {
	body := []byte(`{"test": 2432232314}`)
	timestamp := strconv.FormatInt(signTime.Unix(), 10)
	signature := mustSign(t, vectorSecret, vectorID, signTime, body)
	otherSecret := "whsec_" + base64.StdEncoding.EncodeToString([]byte("another-secret-of-24-byte"))
	tests := []struct {
		name, secret, id, timestamp, body string
	}{
		{"body", vectorSecret, vectorID, timestamp, `{"test": 2432232315}`},
		{"timestamp", vectorSecret, vectorID, strconv.FormatInt(signTime.Unix()+1, 10), string(body)},
		{"id", vectorSecret, "msg_p5jXN8AQM9LWM0D4loKWxJel", timestamp, string(body)},
		{"secret", otherSecret, vectorID, timestamp, string(body)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			header := signingHeader(tt.id, tt.timestamp, signature)
			assertInvalid(t, mustVerifier(t, tt.secret).Verify(header, []byte(tt.body)))
		})
	}
}

func TestSignHandler(t *testing.T) {
	handler := &handleRecorder{}
	body := eventBody(monerium.WebhookEventOrderUpdated, orderData)
	signature := mustSign(t, vectorSecret, eventID, signTime, body)
	request := deliveryRequest(body, signature)
	request.Header.Set("webhook-timestamp", strconv.FormatInt(signTime.Unix(), 10))
	recorder := serveDelivery(mustVerifier(t, vectorSecret), handler.handle, request)
	assertStatus(t, recorder, http.StatusOK)
	if len(handler.events) != 1 {
		t.Fatalf("handle called %d times, want 1", len(handler.events))
	}
}

func TestSignErrors(t *testing.T) {
	tests := []struct {
		name, secret, leak string
	}{
		{"missing prefix", "MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw", "MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"},
		{"wrong prefix", "whsk_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw", "MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"},
		{"invalid base64", "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2La!aSw", "MfKQ9r8GKYqrTwjUPD8ILPZIo2La!aSw"},
		{"unpadded base64", "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaS", "MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaS"},
		{"empty key", "whsec_", ""},
		{"empty secret", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			signature, err := Sign(tt.secret, vectorID, signTime, []byte(vectorBody))
			if err == nil || signature != "" {
				t.Fatalf("Sign(%q) = %q, %v, want \"\" and an error", tt.secret, signature, err)
			}
			if !strings.HasPrefix(err.Error(), "monerium: ") {
				t.Errorf("Sign() error = %q, want the monerium: prefix", err)
			}
			if tt.leak != "" && strings.Contains(err.Error(), tt.leak) {
				t.Errorf("Sign() error = %q contains the secret", err)
			}
			_, verifierErr := NewVerifier(tt.secret)
			if verifierErr == nil || verifierErr.Error() != err.Error() {
				t.Errorf("Sign() error = %v, want NewVerifier's error %v", err, verifierErr)
			}
		})
	}
}
