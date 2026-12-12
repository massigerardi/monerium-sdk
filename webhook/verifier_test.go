package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/massigerardi/monerium-sdk"
)

// The Standard Webhooks known-answer vector.
const (
	vectorSecret    = "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"
	vectorID        = "msg_p5jXN8AQM9LWM0D4loKWxJek"
	vectorTimestamp = "1614265330"
	vectorBody      = `{"test": 2432232314}`
	vectorSignature = "v1,g0hM9SsE+OTPJTGt/tmIKtSyZlE3uFJELVlNIOLJ1OE="
)

// testSignature returns the base64 HMAC-SHA256 of "id.timestamp.body" under
// the key of a "whsec_" secret, without the "v1," prefix.
func testSignature(t *testing.T, secret, id, timestamp, body string) string {
	t.Helper()
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	if err != nil {
		t.Fatalf("decoding test secret: %v", err)
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + timestamp + "." + body))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// signingHeader returns the three signing headers of a delivery.
func signingHeader(id, timestamp, signature string) http.Header {
	header := http.Header{}
	header.Set("webhook-id", id)
	header.Set("webhook-timestamp", timestamp)
	header.Set("webhook-signature", signature)
	return header
}

// mustVerifier returns a Verifier for secret or fails the test.
func mustVerifier(t *testing.T, secret string) *Verifier {
	t.Helper()
	verifier, err := NewVerifier(secret)
	if err != nil {
		t.Fatalf("NewVerifier() error = %v", err)
	}
	return verifier
}

// assertInvalid checks that err matches ErrInvalidSignature.
func assertInvalid(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("Verify() error = %v, want ErrInvalidSignature", err)
	}
	if !strings.HasPrefix(err.Error(), "monerium: ") {
		t.Errorf("Verify() error = %q, want the monerium: prefix", err)
	}
}

func TestVerifyKnownAnswer(t *testing.T) {
	header := signingHeader(vectorID, vectorTimestamp, vectorSignature)
	if err := mustVerifier(t, vectorSecret).Verify(header, []byte(vectorBody)); err != nil {
		t.Fatalf("Verify() error = %v, want nil", err)
	}
}

func TestVerifyRoundTrip(t *testing.T) {
	secret := monerium.NewWebhookSecret()
	body := `{"id":"evt_1","type":"order.updated","data":{}}` + "\n"
	signature := testSignature(t, secret, "evt_1", "1700000000", body)
	header := signingHeader("evt_1", "1700000000", "v1,"+signature)
	if err := mustVerifier(t, secret).Verify(header, []byte(body)); err != nil {
		t.Fatalf("Verify() error = %v, want nil", err)
	}
}

func TestVerifyRejectsTampering(t *testing.T) {
	otherSecret := "whsec_" + base64.StdEncoding.EncodeToString([]byte("another-secret-of-24-byte"))
	tests := []struct {
		name, secret, id, timestamp, body string
	}{
		{"body", vectorSecret, vectorID, vectorTimestamp, `{"test": 2432232315}`},
		{"body whitespace", vectorSecret, vectorID, vectorTimestamp, vectorBody + "\n"},
		{"timestamp", vectorSecret, vectorID, "1614265331", vectorBody},
		{"id", vectorSecret, "msg_p5jXN8AQM9LWM0D4loKWxJel", vectorTimestamp, vectorBody},
		{"secret", otherSecret, vectorID, vectorTimestamp, vectorBody},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			header := signingHeader(tt.id, tt.timestamp, vectorSignature)
			assertInvalid(t, mustVerifier(t, tt.secret).Verify(header, []byte(tt.body)))
		})
	}
}

func TestVerifyMultipleSignatures(t *testing.T) {
	valid := strings.TrimPrefix(vectorSignature, "v1,")
	wrong := testSignature(t, vectorSecret, vectorID, vectorTimestamp, "other body")
	tests := []struct {
		name, signatures string
		wantValid        bool
	}{
		{"second v1 matches", "v1," + wrong + " v1," + valid, true},
		{"first v1 matches", "v1," + valid + " v1," + wrong, true},
		{"only v1 entry wrong", "v1," + wrong, false},
		{"valid MAC under v1a", "v1a," + valid, false},
		{"valid MAC under v2", "v2," + valid + " v1," + wrong, false},
		{"valid MAC without version", valid, false},
		{"malformed entries then valid", "garbage v1, v1 ," + valid + " v1," + valid, true},
		{"extra spaces around entries", "  v1," + wrong + "   v1," + valid + "  ", true},
	}
	verifier := mustVerifier(t, vectorSecret)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := verifier.Verify(signingHeader(vectorID, vectorTimestamp, tt.signatures), []byte(vectorBody))
			if tt.wantValid && err != nil {
				t.Fatalf("Verify() error = %v, want nil", err)
			}
			if !tt.wantValid {
				assertInvalid(t, err)
			}
		})
	}
}

func TestVerifyMissingHeaders(t *testing.T) {
	verifier := mustVerifier(t, vectorSecret)
	for _, name := range []string{"webhook-id", "webhook-timestamp", "webhook-signature"} {
		for _, mode := range []string{"missing", "empty"} {
			t.Run(name+" "+mode, func(t *testing.T) {
				header := signingHeader(vectorID, vectorTimestamp, vectorSignature)
				header.Del(name)
				if mode == "empty" {
					header.Set(name, "")
				}
				err := verifier.Verify(header, []byte(vectorBody))
				assertInvalid(t, err)
				if !strings.Contains(err.Error(), name) {
					t.Errorf("Verify() error = %q, want it to name %s", err, name)
				}
			})
		}
	}
}

func TestVerifyEmptyKeyVerifier(t *testing.T) {
	emptyKeySignature := testSignature(t, "whsec_", vectorID, vectorTimestamp, vectorBody)
	header := signingHeader(vectorID, vectorTimestamp, "v1,"+emptyKeySignature)
	assertInvalid(t, (&Verifier{}).Verify(header, []byte(vectorBody)))
	var nilVerifier *Verifier
	assertInvalid(t, nilVerifier.Verify(header, []byte(vectorBody)))
}

func TestVerifyErrorsHideSecret(t *testing.T) {
	verifier := mustVerifier(t, vectorSecret)
	key := strings.TrimPrefix(vectorSecret, "whsec_")
	wrong := "v1," + testSignature(t, vectorSecret, vectorID, vectorTimestamp, "other body")
	err := verifier.Verify(signingHeader(vectorID, vectorTimestamp, wrong), []byte(vectorBody))
	expected := strings.TrimPrefix(vectorSignature, "v1,")
	if text := err.Error(); strings.Contains(text, key) || strings.Contains(text, expected) {
		t.Errorf("Verify() error = %q contains the secret or the expected signature", text)
	}
}

func TestNewVerifierAcceptsGeneratedSecrets(t *testing.T) {
	for range 20 {
		if _, err := NewVerifier(monerium.NewWebhookSecret()); err != nil {
			t.Fatalf("NewVerifier(NewWebhookSecret()) error = %v", err)
		}
	}
}

func TestNewVerifierErrors(t *testing.T) {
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
			verifier, err := NewVerifier(tt.secret)
			if err == nil || verifier != nil {
				t.Fatalf("NewVerifier(%q) = %v, %v, want nil and an error", tt.secret, verifier, err)
			}
			if !strings.HasPrefix(err.Error(), "monerium: ") {
				t.Errorf("NewVerifier() error = %q, want the monerium: prefix", err)
			}
			if tt.leak != "" && strings.Contains(err.Error(), tt.leak) {
				t.Errorf("NewVerifier() error = %q contains the secret", err)
			}
		})
	}
}
