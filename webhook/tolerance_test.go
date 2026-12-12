package webhook

import (
	"bytes"
	"maps"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/massigerardi/monerium-sdk"
)

// unixString returns at as a webhook-timestamp value in Unix seconds.
func unixString(at time.Time) string {
	return strconv.FormatInt(at.Unix(), 10)
}

// timestampHeader returns the signing headers of vectorBody under
// vectorSecret, with vectorID and timestamp, correctly signed.
func timestampHeader(t *testing.T, timestamp string) http.Header {
	t.Helper()
	signature := testSignature(t, vectorSecret, vectorID, timestamp, vectorBody)
	return signingHeader(vectorID, timestamp, "v1,"+signature)
}

// assertTimestampRejected checks that err matches ErrInvalidSignature and
// names webhook-timestamp, so the signature matched and the timestamp check
// rejected the delivery.
func assertTimestampRejected(t *testing.T, err error) {
	t.Helper()
	assertInvalid(t, err)
	if !strings.Contains(err.Error(), "webhook-timestamp") {
		t.Errorf("Verify() error = %q, want it to name webhook-timestamp", err)
	}
}

// signedDelivery returns a POST request carrying body, correctly signed with
// id and timestamp.
func signedDelivery(t *testing.T, id, timestamp string, body []byte) *http.Request {
	t.Helper()
	signature := "v1," + testSignature(t, vectorSecret, id, timestamp, string(body))
	request := httptest.NewRequest(http.MethodPost, "/monerium/webhooks", bytes.NewReader(body))
	maps.Copy(request.Header, signingHeader(id, timestamp, signature))
	return request
}

func TestToleranceOffByDefault(t *testing.T) {
	verifiers := map[string]func(t *testing.T) *Verifier{
		"no option":          func(t *testing.T) *Verifier { return mustVerifier(t, vectorSecret) },
		"zero tolerance":     func(t *testing.T) *Verifier { return toleranceVerifier(t, 0) },
		"negative tolerance": func(t *testing.T) *Verifier { return toleranceVerifier(t, -time.Minute) },
	}
	for name, newVerifier := range verifiers {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				verifier := newVerifier(t)
				now := time.Now()
				for _, at := range []time.Time{now.AddDate(-5, 0, 0), now.AddDate(5, 0, 0)} {
					if err := verifier.Verify(timestampHeader(t, unixString(at)), []byte(vectorBody)); err != nil {
						t.Errorf("Verify(%v) error = %v, want nil", at, err)
					}
				}
			})
		})
	}
}

func TestToleranceWindow(t *testing.T) {
	tests := map[string]struct {
		offset    time.Duration
		wantValid bool
	}{
		"now":            {offset: 0, wantValid: true},
		"5m before":      {offset: -5 * time.Minute, wantValid: true},
		"5m after":       {offset: 5 * time.Minute, wantValid: true},
		"5m1s before":    {offset: -5*time.Minute - time.Second, wantValid: false},
		"5m1s after":     {offset: 5*time.Minute + time.Second, wantValid: false},
		"12 hours stale": {offset: -12 * time.Hour, wantValid: false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				header := timestampHeader(t, unixString(time.Now().Add(test.offset)))
				err := toleranceVerifier(t, 5*time.Minute).Verify(header, []byte(vectorBody))
				if test.wantValid && err != nil {
					t.Fatalf("Verify() error = %v, want nil", err)
				}
				if !test.wantValid {
					assertTimestampRejected(t, err)
				}
			})
		})
	}
}

func TestToleranceStrictInteger(t *testing.T) {
	timestamps := map[string]func(now string) string{
		"leading plus":    func(now string) string { return "+" + now },
		"negative":        func(string) string { return "-1" },
		"leading space":   func(now string) string { return " " + now },
		"trailing space":  func(now string) string { return now + " " },
		"decimal point":   func(now string) string { return now + ".0" },
		"exponent":        func(string) string { return "9.46e8" },
		"hex":             func(string) string { return "0x3B9ACA00" },
		"letters":         func(string) string { return "abc" },
		"overflows int64": func(string) string { return "99999999999999999999" },
		"zero":            func(string) string { return "0" },
		"max int64":       func(string) string { return "9223372036854775807" },
	}
	for name, timestamp := range timestamps {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				header := timestampHeader(t, timestamp(unixString(time.Now())))
				assertTimestampRejected(t, toleranceVerifier(t, 5*time.Minute).Verify(header, []byte(vectorBody)))
			})
		})
	}
}

func TestToleranceShiftedDot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		now := unixString(time.Now())
		signature := "v1," + testSignature(t, vectorSecret, "msg_1.2", now, vectorBody)
		header := signingHeader("msg_1", "2."+now, signature)
		if err := mustVerifier(t, vectorSecret).Verify(header, []byte(vectorBody)); err != nil {
			t.Fatalf("Verify() without tolerance error = %v, want nil: the signed bytes match", err)
		}
		assertTimestampRejected(t, toleranceVerifier(t, 5*time.Minute).Verify(header, []byte(vectorBody)))
	})
}

func TestToleranceHandler(t *testing.T) {
	tests := map[string]struct {
		offset time.Duration
		want   int
		calls  int
	}{
		"stale": {offset: -10 * time.Minute, want: http.StatusUnauthorized, calls: 0},
		"fresh": {offset: 0, want: http.StatusOK, calls: 1},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				handler := &handleRecorder{}
				body := eventBody(monerium.WebhookEventOrderUpdated, orderData)
				request := signedDelivery(t, eventID, unixString(time.Now().Add(test.offset)), body)
				recorder := serveDelivery(toleranceVerifier(t, 5*time.Minute), handler.handle, request)
				assertStatus(t, recorder, test.want)
				if len(handler.events) != test.calls {
					t.Errorf("handle called %d times, want %d", len(handler.events), test.calls)
				}
			})
		})
	}
}
