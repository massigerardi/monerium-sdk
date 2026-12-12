package monerium

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// decodeErrorPrefix starts the DecodeError of a PlaceOrder whose 2xx body
// did not decode.
const decodeErrorPrefix = "monerium: POST /orders: decode response: "

// assertAcceptedUndecoded checks that got reports a placed order whose body
// did not decode: a nil error, the sent ID, DecodeError set, and no Order.
func assertAcceptedUndecoded(t *testing.T, got PlaceOrderResult, err error, sentID string) {
	t.Helper()
	if err != nil {
		t.Fatalf("PlaceOrder error = %v, want nil for an accepted order", err)
	}
	if got.ID != sentID || got.ID == "" {
		t.Errorf("result ID = %q, want the sent id %q", got.ID, sentID)
	}
	if got.DecodeError == nil || !strings.HasPrefix(got.DecodeError.Error(), decodeErrorPrefix) {
		t.Errorf("DecodeError = %v, want one starting with %q", got.DecodeError, decodeErrorPrefix)
	}
	if got.Order != nil || got.Pending {
		t.Errorf("result = %+v, want no Order and not Pending", got)
	}
}

func TestPlaceOrderUndecodableBody(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"200 not JSON", http.StatusOK, "<html>not JSON</html>"},
		{"200 meta not an object", http.StatusOK, `{"id":"` + placeOrderID + `","meta":"2024-07-12"}`},
		{"200 amount as a number", http.StatusOK, `{"id":"` + placeOrderID + `","amount":1.23}`},
		{"201 truncated", http.StatusCreated, `{"id":"` + placeOrderID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, sent := startOrderServer(t, tt.status, tt.body)
			got, err := client.PlaceOrder(t.Context(), testRedeemOrder().Request("0xsig"))
			ids := sent()
			if len(ids) != 1 {
				t.Fatalf("requests = %d, want 1", len(ids))
			}
			assertAcceptedUndecoded(t, got, err, ids[0])
		})
	}
}

// startEchoOrderServer starts an order server that answers every request
// with 200 and placedOrderBody carrying the id that request sent.
func startEchoOrderServer(t *testing.T) (*Client, func() []string) {
	t.Helper()
	return startOrderServerFunc(t, func(id string) (int, string) {
		return http.StatusOK, strings.Replace(placedOrderBody, placeOrderID, id, 1)
	})
}

func TestPlaceOrderBodyWithoutSentID(t *testing.T) {
	const otherID = "0e8d7c6b-5a4f-4e3d-9c2b-1a0f9e8d7c6b"
	tests := []struct {
		name       string
		body       string
		sentID     string
		responseID string
	}{
		{"200 empty body", "", placeOrderID, ""},
		{"200 null", "null", placeOrderID, ""},
		{"200 empty object", "{}", placeOrderID, ""},
		{"200 other id", placedOrderBody, otherID, placeOrderID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, sent := startOrderServer(t, http.StatusOK, tt.body)
			req := testRedeemOrder().Request("0xsig")
			req.ID = tt.sentID
			got, err := client.PlaceOrder(t.Context(), req)
			if ids := sent(); len(ids) != 1 {
				t.Fatalf("requests = %d, want 1", len(ids))
			}
			assertAcceptedUndecoded(t, got, err, tt.sentID)
			want := fmt.Sprintf("order id %q does not match the sent id %q", tt.responseID, tt.sentID)
			if got.DecodeError == nil || !strings.HasSuffix(got.DecodeError.Error(), want) {
				t.Errorf("DecodeError = %v, want one ending with %q", got.DecodeError, want)
			}
		})
	}
}

func TestPlaceOrderDeadlineWhileReadingBody(t *testing.T) {
	client, reached := startBlockingServer(t, func(w http.ResponseWriter) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"id":`)
		w.(http.Flusher).Flush()
	})
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	req := testRedeemOrder().Request("0xsig")
	req.ID = placeOrderID
	got, err := client.PlaceOrder(ctx, req)
	if len(reached) != 1 {
		t.Fatalf("requests = %d, want 1", len(reached))
	}
	assertAcceptedUndecoded(t, got, err, placeOrderID)
	if !errors.Is(got.DecodeError, context.DeadlineExceeded) {
		t.Errorf("DecodeError = %v, want one matching context.DeadlineExceeded", got.DecodeError)
	}
}

func TestPlaceOrderLenientMetaTimestamps(t *testing.T) {
	body := `{"id":"` + placeOrderID + `","state":"placed",` +
		`"meta":{"placedAt":"2024-07-12","processedAt":"not-a-date"}}`
	client, _ := startCaptureClient(t, http.StatusOK, body)
	req := testRedeemOrder().Request("0xsig")
	req.ID = placeOrderID
	got, err := client.PlaceOrder(t.Context(), req)
	if err != nil || got.DecodeError != nil {
		t.Fatalf("PlaceOrder error, DecodeError = %v, %v, want nil, nil", err, got.DecodeError)
	}
	if got.Order == nil || got.Order.ID != placeOrderID {
		t.Fatalf("Order = %+v, want the placed order %s", got.Order, placeOrderID)
	}
	if want := time.Date(2024, 7, 12, 0, 0, 0, 0, time.UTC); !got.Order.Meta.PlacedAt.Equal(want) {
		t.Errorf("Meta.PlacedAt = %v, want %v", got.Order.Meta.PlacedAt, want)
	}
	if !got.Order.Meta.ProcessedAt.IsZero() {
		t.Errorf("Meta.ProcessedAt = %v, want zero", got.Order.Meta.ProcessedAt)
	}
}
